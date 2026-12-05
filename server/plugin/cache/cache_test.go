package cache

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
)

func testStore(t *testing.T) (*Store, *miniredis.Miniredis) {
	t.Helper()
	server := miniredis.RunT(t)
	store, err := New("redis://"+server.Addr()+"/0", "test:public", "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return store, server
}

func TestRememberHitExpiryAndCopy(t *testing.T) {
	store, server := testStore(t)
	calls := 0
	load := func() (map[string]string, error) {
		calls++
		return map[string]string{"mid": "648699567637856689", "name": "原名"}, nil
	}
	first, err := remember(store, "home", time.Minute, load)
	if err != nil {
		t.Fatal(err)
	}
	first["name"] = "修改"
	second, err := remember(store, "home", time.Minute, load)
	if err != nil || calls != 1 || second["name"] != "原名" || second["mid"] != "648699567637856689" {
		t.Fatalf("缓存命中或对象隔离异常: %+v, calls=%d, err=%v", second, calls, err)
	}
	for _, key := range server.Keys() {
		if server.TTL(key) <= 0 {
			t.Fatalf("键没有 TTL: %s", key)
		}
	}
	server.FastForward(2 * time.Minute)
	_, _ = remember(store, "home", time.Minute, load)
	if calls != 2 {
		t.Fatalf("过期未回源: %d", calls)
	}
}

func TestRememberCoalescesConcurrentMisses(t *testing.T) {
	store, _ := testStore(t)
	var calls atomic.Int32
	var wg sync.WaitGroup
	start := make(chan struct{})
	for n := 0; n < 32; n++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			value, err := remember(store, "hot", time.Minute, func() (string, error) {
				calls.Add(1)
				return "ok", nil
			})
			if err != nil || value != "ok" {
				t.Errorf("读取失败: %q %v", value, err)
			}
		}()
	}
	close(start)
	wg.Wait()
	if calls.Load() != 1 {
		t.Fatalf("并发回源次数: %d", calls.Load())
	}
}

func TestInvalidateCannotResurrectInFlightValue(t *testing.T) {
	store, server := testStore(t)
	started, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		_, _ = remember(store, "home", time.Minute, func() (string, error) {
			close(started)
			<-release
			return "old", nil
		})
	}()
	<-started
	server.Set("another-service", "untouched")
	store.Invalidate()
	close(release)
	<-done
	value, err := remember(store, "home", time.Minute, func() (string, error) { return "new", nil })
	if err != nil || value != "new" {
		t.Fatalf("失效后旧值复活: %q %v", value, err)
	}
	if value, _ := server.Get("another-service"); value != "untouched" {
		t.Fatal("影响了其他服务")
	}
}

func TestGenerationEvictionDoesNotReuseOldKeys(t *testing.T) {
	store, server := testStore(t)
	_, _ = remember(store, "home", time.Minute, func() (string, error) { return "old", nil })
	server.Del(store.prefix + ":generation")
	value, err := remember(store, "home", time.Minute, func() (string, error) { return "new", nil })
	if err != nil || value != "new" {
		t.Fatalf("世代淘汰后复用旧键: %q %v", value, err)
	}
}

func TestRememberRejectsErrorOversizeAndCorruptValues(t *testing.T) {
	store, server := testStore(t)
	_, err := remember(store, "error", time.Minute, func() (string, error) { return "", errors.New("数据库不可用") })
	if err == nil {
		t.Fatal("丢失回源错误")
	}
	big := strings.Repeat("x", MaxEntryBytes+1)
	value, err := remember(store, "big", time.Minute, func() (string, error) { return big, nil })
	if err != nil || value != big {
		t.Fatal("超大条目应正常返回但不缓存")
	}
	for _, key := range server.Keys() {
		if strings.HasSuffix(key, ":big") || strings.HasSuffix(key, ":error") {
			t.Fatalf("不应缓存: %s", key)
		}
	}
	ctx := context.Background()
	generation, err := store.generation(ctx)
	if err != nil {
		t.Fatal(err)
	}
	server.Set(store.prefix+":"+generation+":bad", `{"broken":`)
	value, err = remember(store, "bad", time.Minute, func() (string, error) { return "repaired", nil })
	if err != nil || value != "repaired" {
		t.Fatalf("损坏缓存没有回源: %q %v", value, err)
	}
}

func TestUnavailableFallbackAndRecoveryInvalidation(t *testing.T) {
	store, server := testStore(t)
	_, _ = remember(store, "home", time.Minute, func() (string, error) { return "old", nil })
	// 模拟断线退避期间发生写入；恢复后必须先清除旧世代。
	store.failed()
	store.Invalidate()
	value, err := remember(store, "home", time.Minute, func() (string, error) { return "database", nil })
	if err != nil || value != "database" {
		t.Fatalf("没有数据库回退: %q %v", value, err)
	}
	store.retryAt.Store(0)
	value, err = remember(store, "home", time.Minute, func() (string, error) { return "new", nil })
	if err != nil || value != "new" {
		t.Fatalf("恢复后读取旧值: %q %v", value, err)
	}
	server.Close()
	store.retryAt.Store(0)
	start := time.Now()
	value, err = remember(store, "home", time.Minute, func() (string, error) { return "offline", nil })
	if err != nil || value != "offline" {
		t.Fatalf("断线未回退: %q %v", value, err)
	}
	if time.Since(start) > time.Second {
		t.Fatal("Redis 故障回退过慢")
	}
	if store.available() {
		t.Fatal("Redis 故障未退避")
	}
}

func TestDisabledAndPassword(t *testing.T) {
	value, err := remember(&Store{}, "home", time.Minute, func() (string, error) { return "db", nil })
	if err != nil || value != "db" {
		t.Fatal("未配置 Redis 时不能读取")
	}
	server := miniredis.RunT(t)
	server.RequireAuth("test:password@with/slashes")
	store, err := New("redis://"+server.Addr(), "auth-test", "test:password@with/slashes")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	value, err = remember(store, "home", time.Minute, func() (string, error) { return "ok", nil })
	if err != nil || value != "ok" || len(server.Keys()) != 2 {
		t.Fatalf("独立密码配置失败: %v", err)
	}
}
