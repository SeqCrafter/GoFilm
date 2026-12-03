package spider

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"server/model/system"
	"server/plugin/common/util"
	"server/plugin/db"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func testTask(t *testing.T, id string) *CollectProgress {
	t.Helper()
	p, err := startProgress(id, id, 1)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = StopCollect(id, p.TaskToken)
		finishProgress(id, p.TaskToken, context.Canceled)
		_ = RemoveProgress(id, p.TaskToken)
	})
	return p
}

func TestTaskStopLifecycleAndTokens(t *testing.T) {
	p := testTask(t, "lifecycle")
	other := testTask(t, "other")
	if _, err := startProgress(p.Id, "duplicate", 1); err == nil {
		t.Fatal("允许重复启动")
	}
	if err := StopCollect(p.Id, "old-token"); err == nil {
		t.Fatal("允许旧标识停止")
	}
	if err := StopCollect(p.Id, p.TaskToken); err != nil {
		t.Fatal(err)
	}
	if err := StopCollect(p.Id, p.TaskToken); err != nil {
		t.Fatal("重复停止不幂等:", err)
	}
	if !IsCollecting(p.Id) || admitCollect(p.Id, p.TaskToken) || admitCollect(p.Id, "") {
		t.Fatal("停止中未保持占用或仍准入")
	}
	if !admitCollect(other.Id, other.TaskToken) {
		t.Fatal("影响其他站点")
	}
	if err := RemoveProgress(p.Id, p.TaskToken); err == nil {
		t.Fatal("允许移除停止中的任务")
	}
	finishProgress(p.Id, p.TaskToken, context.Canceled)
	if IsCollecting(p.Id) {
		t.Fatal("停止后未释放")
	}
	newTask, err := startProgress(p.Id, "next", 1)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { finishProgress(p.Id, newTask.TaskToken, nil); _ = RemoveProgress(p.Id, newTask.TaskToken) })
	finishProgress(p.Id, p.TaskToken, errors.New("旧任务错误"))
	if !admitCollect(p.Id, newTask.TaskToken) {
		t.Fatal("旧任务结束覆盖新任务")
	}
	if err := RemoveProgress(p.Id, p.TaskToken); err == nil {
		t.Fatal("旧标识删除了新任务")
	}
}

func TestConcurrentTaskRegistration(t *testing.T) {
	var wg sync.WaitGroup
	var winners atomic.Int32
	var token string
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			p, err := startProgress("registration", "站点", 1)
			if err == nil {
				token = p.TaskToken
				winners.Add(1)
			}
		}()
	}
	wg.Wait()
	defer func() { finishProgress("registration", token, nil); _ = RemoveProgress("registration", token) }()
	if winners.Load() != 1 {
		t.Fatalf("登记成功数量 %d", winners.Load())
	}
}

func TestStopDrainsInFlightAndDoesNotRequestRemainingPages(t *testing.T) {
	for _, pages := range []int{3, 60} {
		t.Run(fmt.Sprint(pages), func(t *testing.T) {
			setupCollectDB(t)
			if err := db.Mdb.AutoMigrate(&system.FailureRecord{}); err != nil {
				t.Fatal(err)
			}
			task := testTask(t, fmt.Sprintf("drain-%d", pages))
			entered := make(chan struct{}, 20)
			release := make(chan struct{})
			var requests atomic.Int32
			var once sync.Once
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				n := requests.Add(1)
				if n > 1 {
					entered <- struct{}{}
					<-release
				}
				fmt.Fprintf(w, `{"code":1,"pagecount":%d,"list":[{"vod_id":%d,"vod_name":"片%d","vod_play_from":"m3u8","vod_play_url":"全集$https://example.invalid/a.m3u8"}]}`, pages, n, n)
			}))
			defer srv.Close()
			defer once.Do(func() { close(release) })
			source := system.FilmSource{Id: task.Id, Uri: srv.URL, Grade: system.SlaveCollect}
			done := make(chan error, 1)
			go func() {
				err := collectPages(&source, util.RequestInfo{Uri: srv.URL, Params: url.Values{"h": {"1"}}, Context: task.ctx, TaskToken: task.TaskToken})
				finishProgress(task.Id, task.TaskToken, err)
				done <- err
			}()
			select {
			case <-entered:
			case <-time.After(5 * time.Second):
				t.Fatal("页面未开始")
			}
			if err := StopCollect(task.Id, task.TaskToken); err != nil {
				t.Fatal(err)
			}
			if err := collectFilmRefine(&source, util.RequestInfo{Uri: srv.URL, Params: url.Values{}}); !errors.Is(err, context.Canceled) {
				t.Fatal("重试绕过停止", err)
			}
			select {
			case <-done:
				t.Fatal("在途页未完成就结束")
			default:
			}
			// 并发 SQLite 写入使用单连接排队，避免测试环境的锁冲突。
			sqlDB, _ := db.Mdb.DB()
			sqlDB.SetMaxOpenConns(1)
			once.Do(func() { close(release) })
			select {
			case err := <-done:
				if !errors.Is(err, context.Canceled) {
					t.Fatal(err)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("停止未收尾")
			}
			if requests.Load() > 11 {
				t.Fatalf("停止后仍领取新页: %d", requests.Load())
			}
			var count, failures int64
			db.Mdb.Model(&system.SlaveMovieInfo{}).Count(&count)
			db.Mdb.Model(&system.FailureRecord{}).Count(&failures)
			if count != int64(requests.Load()-1) || failures != 0 {
				t.Fatalf("在途数据丢失或停止误记失败: saved=%d requests=%d failed=%d", count, requests.Load(), failures)
			}
			for _, p := range GetProgressList() {
				if p.TaskToken == task.TaskToken && p.Status != ProgressStopped {
					t.Fatalf("停止状态错误 %+v", p)
				}
			}
		})
	}
}

func TestStopInterruptsInterval(t *testing.T) {
	setupCollectDB(t)
	task := testTask(t, "interval")
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		fmt.Fprint(w, `{"code":1,"pagecount":3,"list":[{"vod_id":1,"vod_name":"片名"}]}`)
	}))
	defer srv.Close()
	done := make(chan error, 1)
	go func() {
		done <- collectPages(&system.FilmSource{Id: task.Id, Uri: srv.URL, Grade: system.SlaveCollect, Interval: 60000}, util.RequestInfo{Uri: srv.URL, Params: url.Values{"h": {"1"}}, Context: task.ctx, TaskToken: task.TaskToken})
	}()
	deadline := time.After(5 * time.Second)
	for {
		finished := false
		for _, p := range GetProgressList() {
			if p.TaskToken == task.TaskToken && p.Done == 1 {
				finished = true
			}
		}
		if finished {
			break
		}
		select {
		case <-deadline:
			t.Fatal("首个页面未完成")
		case <-time.After(time.Millisecond):
		}
	}
	if err := StopCollect(task.Id, task.TaskToken); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("停止未中断等待")
	}
	if calls.Load() != 2 {
		t.Fatalf("停止后仍请求页面 %d", calls.Load())
	}
}
