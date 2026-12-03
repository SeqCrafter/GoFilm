package spider

import (
	"context"
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
)

// 进度和停止信号仅保存在内存中，服务重启后清空，不提供断点恢复。
const (
	ProgressRunning  = "running"
	ProgressStopping = "stopping"
	ProgressStopped  = "stopped"
	ProgressSuccess  = "success"
	ProgressPartial  = "partial"
	ProgressFailed   = "failed"
	progressKeep     = 30 * time.Minute
)

// CollectProgress 单个采集站的一次任务实例。
type CollectProgress struct {
	Id        string `json:"id"`
	TaskToken string `json:"taskToken"`
	Name      string `json:"name"`
	Hour      int    `json:"hour"`
	Status    string `json:"status"`
	Stage     string `json:"stage"`
	Total     int    `json:"total"`
	Done      int    `json:"done"`
	Failed    int    `json:"failed"`
	Skipped   int    `json:"skipped"`
	Message   string `json:"message"`
	StartAt   int64  `json:"startAt"`
	EndAt     int64  `json:"endAt"`
	ctx       context.Context
	cancel    context.CancelFunc
}

var progress = struct {
	sync.Mutex
	m map[string]*CollectProgress
}{m: map[string]*CollectProgress{}}

func activeStatus(status string) bool {
	return status == ProgressRunning || status == ProgressStopping
}

func IsCollecting(id string) bool {
	progress.Lock()
	defer progress.Unlock()
	p := progress.m[id]
	return p != nil && activeStatus(p.Status)
}

// startProgress 在返回启动成功前原子占用站点，避免立即停止或重复启动的竞态。
func startProgress(id, name string, h int) (*CollectProgress, error) {
	progress.Lock()
	defer progress.Unlock()
	if p := progress.m[id]; p != nil && activeStatus(p.Status) {
		return nil, errors.New("该站点已有采集任务正在执行或停止中")
	}
	ctx, cancel := context.WithCancel(context.Background())
	p := &CollectProgress{Id: id, TaskToken: uuid.NewString(), Name: name, Hour: h,
		Status: ProgressRunning, Stage: "准备中", StartAt: time.Now().Unix(), ctx: ctx, cancel: cancel}
	progress.m[id] = p
	// 返回副本，执行线程不直接读取锁保护下的可变状态。
	copy := *p
	return &copy, nil
}

// StopCollect 只停止指定任务实例；信号发出后，已准入的页面仍完整收尾。
func StopCollect(id, token string) error {
	progress.Lock()
	defer progress.Unlock()
	p := progress.m[id]
	if token == "" || p == nil || p.TaskToken != token {
		return errors.New("采集任务已变更或不存在，请刷新后重试")
	}
	if p.Status == ProgressStopping || p.Status == ProgressStopped {
		return nil
	}
	if p.Status != ProgressRunning {
		return errors.New("采集任务已经结束")
	}
	p.Status, p.Stage = ProgressStopping, "正在停止"
	p.Message = "正在等待已开始的请求和写入完成，已采集数据将保留"
	p.cancel()
	return nil
}

// admitCollect 与停止操作共用锁：停止之后不再准入新页面。
// 无任务标识的按 ID 更新及单页重试不允许穿过同站正在运行的常规任务。
func admitCollect(id, token string) bool {
	progress.Lock()
	defer progress.Unlock()
	p := progress.m[id]
	if token == "" {
		return p == nil || !activeStatus(p.Status)
	}
	return p != nil && p.TaskToken == token && p.Status == ProgressRunning
}

func updateProgress(id, token string, fn func(*CollectProgress)) {
	progress.Lock()
	defer progress.Unlock()
	if p := progress.m[id]; p != nil && token != "" && p.TaskToken == token && activeStatus(p.Status) {
		fn(p)
	}
}

func setStage(id, token, stage string) {
	updateProgress(id, token, func(p *CollectProgress) {
		if p.Status == ProgressRunning {
			p.Stage = stage
		}
	})
}

func addTotal(id, token string, n int) {
	updateProgress(id, token, func(p *CollectProgress) { p.Total += n })
}

func addSkipped(id, token string, n int) {
	if n > 0 {
		updateProgress(id, token, func(p *CollectProgress) { p.Skipped += n })
	}
}

func RemoveProgress(id string, tokens ...string) error {
	progress.Lock()
	defer progress.Unlock()
	p := progress.m[id]
	if p == nil {
		return nil
	}
	if len(tokens) > 0 && tokens[0] != "" && p.TaskToken != tokens[0] {
		return errors.New("采集任务已变更，请刷新后重试")
	}
	if activeStatus(p.Status) {
		return errors.New("采集任务仍在执行或停止中，无法移除")
	}
	delete(progress.m, id)
	return nil
}

func pageDone(id, token string, err error) {
	updateProgress(id, token, func(p *CollectProgress) {
		if err != nil {
			p.Failed++
			if p.Status == ProgressRunning {
				p.Message = err.Error()
			}
		} else {
			p.Done++
		}
	})
}

// finishProgress 仅在该实例的执行线程及所有 worker 退出后调用。
func finishProgress(id, token string, err error) {
	updateProgress(id, token, func(p *CollectProgress) {
		p.cancel()
		p.EndAt, p.Stage = time.Now().Unix(), "已结束"
		switch {
		case err != nil && !errors.Is(err, context.Canceled):
			p.Status, p.Message = ProgressFailed, err.Error()
		case p.Status == ProgressStopping || errors.Is(err, context.Canceled):
			p.Status, p.Stage = ProgressStopped, "已停止"
			p.Message = "本次采集已停止，已采集数据保留；如需再次采集，请重新发起任务"
		case p.Failed > 0 && p.Done == 0:
			p.Status = ProgressFailed
			p.Message = "所有分页均采集失败，最近一次错误: " + p.Message
		case p.Failed > 0:
			p.Status = ProgressPartial
			p.Message = "部分分页采集失败，可在「失效记录」中重试，最近一次错误: " + p.Message
		default:
			p.Status, p.Message = ProgressSuccess, "采集完成"
		}
	})
}

func GetProgressList() []CollectProgress {
	progress.Lock()
	defer progress.Unlock()
	now := time.Now()
	list := make([]CollectProgress, 0, len(progress.m))
	for id, p := range progress.m {
		if p.EndAt > 0 && now.Sub(time.Unix(p.EndAt, 0)) > progressKeep {
			delete(progress.m, id)
			continue
		}
		list = append(list, *p)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].StartAt > list[j].StartAt })
	return list
}
