// Package cache 为可重建的公共数据提供可选 Redis 缓存，不保存业务持久化数据。
package cache

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/singleflight"
)

const (
	MaxEntryBytes    = 512 * 1024
	operationTimeout = 150 * time.Millisecond
	failureBackoff   = 5 * time.Second
	generationTTL    = 24 * time.Hour
)

// Store 使用随机世代隔离失效前正在回源的请求，避免旧数据重新写回当前缓存。
// 世代标识也可过期或被淘汰；每次重新创建都使用随机值，不会复用旧键。
type Store struct {
	client       *redis.Client
	prefix       string
	groups       singleflight.Group
	retryAt      atomic.Int64
	dirty        atomic.Bool
	invalidation sync.Mutex
}

var Default = &Store{}

// InitFromEnv 未配置 REDIS_URL 时保持原有数据库模式，连接失败不阻止启动。
func InitFromEnv() {
	raw := strings.TrimSpace(os.Getenv("REDIS_URL"))
	if raw == "" {
		return
	}
	store, err := New(raw, os.Getenv("REDIS_KEY_PREFIX"), os.Getenv("REDIS_PASSWORD"))
	if err != nil {
		// 不打印 URL 或错误详情，避免泄露密码。
		log.Print("Redis 配置无效，使用数据库回退")
		return
	}
	Default = store
	ctx, cancel := context.WithTimeout(context.Background(), operationTimeout)
	defer cancel()
	if err := store.client.Ping(ctx).Err(); err != nil {
		store.failed()
		log.Print("Redis 暂不可用，使用数据库回退并自动重试")
	} else {
		log.Print("Redis 公共数据缓存已启用")
	}
}

// New 的 password 非空时覆盖 URL 密码，避免 Compose 中密码的 URL 转义问题。
func New(rawURL, prefix, password string) (*Store, error) {
	opts, err := redis.ParseURL(rawURL)
	if err != nil {
		return nil, err
	}
	if password != "" {
		opts.Password = password
	}
	opts.DialTimeout = operationTimeout
	opts.ReadTimeout = operationTimeout
	opts.WriteTimeout = operationTimeout
	opts.PoolTimeout = operationTimeout
	opts.ContextTimeoutEnabled = true
	opts.MaxRetries = -1
	opts.PoolSize = 8
	opts.MaxActiveConns = 8
	opts.MinIdleConns = 0
	opts.Protocol = 2
	opts.DisableIdentity = true
	prefix = strings.TrimSpace(prefix)
	if prefix == "" {
		prefix = "gofilm:public:v1"
	}
	return &Store{client: redis.NewClient(opts), prefix: prefix}, nil
}

func (s *Store) Close() error {
	if s.client != nil {
		return s.client.Close()
	}
	return nil
}

func Enabled() bool { return Default.client != nil }

func (s *Store) failed() {
	s.retryAt.Store(time.Now().Add(failureBackoff).UnixNano())
}

func (s *Store) available() bool {
	return s.client != nil && time.Now().UnixNano() >= s.retryAt.Load()
}

func (s *Store) generation(ctx context.Context) (string, error) {
	// 失效期间 Redis 断开时，恢复后先换世代，再允许读取旧缓存。
	key := s.prefix + ":generation"
	if s.dirty.Load() {
		s.invalidation.Lock()
		if s.dirty.Load() {
			if err := s.client.Set(ctx, key, uuid.NewString(), generationTTL).Err(); err != nil {
				s.invalidation.Unlock()
				return "", err
			}
			s.dirty.Store(false)
		}
		s.invalidation.Unlock()
	}
	generation, err := s.client.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		if err = s.client.SetNX(ctx, key, uuid.NewString(), generationTTL).Err(); err != nil {
			return "", err
		}
		return s.client.Get(ctx, key).Result()
	}
	return generation, err
}

// Invalidate 只切换本应用命名空间，不使用 KEYS、FLUSHDB 或清理其他服务的数据。
// 旧键会按各自 TTL 自行回收，容量由 Redis maxmemory 限制。
func Invalidate() { Default.Invalidate() }

func (s *Store) Invalidate() {
	if s.client == nil {
		return
	}
	s.invalidation.Lock()
	defer s.invalidation.Unlock()
	s.dirty.Store(true)
	if !s.available() {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), operationTimeout)
	defer cancel()
	if err := s.client.Set(ctx, s.prefix+":generation", uuid.NewString(), generationTTL).Err(); err != nil {
		s.failed()
		return
	}
	s.dirty.Store(false)
}

// Remember 按需缓存 JSON，合并同进程的热点回源；返回独立解码的值，避免调用方修改共享对象。
// 回源失败、无效 JSON 或超大条目不缓存，Redis 错误只导致回源。
func Remember[T any](key string, ttl time.Duration, load func() (T, error)) (T, error) {
	return remember(Default, key, ttl, load)
}

func remember[T any](s *Store, key string, ttl time.Duration, load func() (T, error)) (T, error) {
	if !s.available() || ttl <= 0 {
		return load()
	}
	ctx, cancel := context.WithTimeout(context.Background(), operationTimeout)
	generation, err := s.generation(ctx)
	cancel()
	if err != nil {
		s.failed()
		return load()
	}
	fullKey := s.prefix + ":" + generation + ":" + key
	// 仅执行回调的请求复用已解码结果，等待者各自解码，避免共享可变对象。
	var hit *T
	data, err, _ := s.groups.Do(fullKey, func() (any, error) {
		ctx, cancel := context.WithTimeout(context.Background(), operationTimeout)
		raw, err := s.client.Get(ctx, fullKey).Bytes()
		cancel()
		if err == nil && len(raw) <= MaxEntryBytes {
			var value T
			if json.Unmarshal(raw, &value) == nil {
				hit = &value
				return raw, nil
			}
		}
		if err != nil && !errors.Is(err, redis.Nil) {
			s.failed()
		}
		value, err := load()
		if err != nil {
			return nil, err
		}
		raw, err = json.Marshal(value)
		if err != nil {
			return nil, err
		}
		if len(raw) <= MaxEntryBytes && s.available() {
			ctx, cancel = context.WithTimeout(context.Background(), operationTimeout)
			// 增加少量 TTL 抖动，避免一批数据同时过期。
			jitter := time.Duration(time.Now().UnixNano() % int64(ttl/10+1))
			err = s.client.Set(ctx, fullKey, raw, ttl+jitter).Err()
			cancel()
			if err != nil {
				s.failed()
			}
		}
		return raw, nil
	})
	var value T
	if err != nil {
		return value, err
	}
	if hit != nil {
		return *hit, nil
	}
	return value, json.Unmarshal(data.([]byte), &value)
}
