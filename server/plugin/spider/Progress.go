package spider

import (
	"errors"
	"sort"
	"sync"
	"time"
)

/*
	采集任务进度追踪
	进度只保存在内存中, 供后台轮询展示; 服务重启后清空
*/

// 采集任务状态
const (
	ProgressRunning = "running" // 执行中
	ProgressSuccess = "success" // 全部成功
	ProgressPartial = "partial" // 部分分页失败
	ProgressFailed  = "failed"  // 任务失败
)

// 已结束任务的保留时长, 超时后从进度列表中移除
const progressKeep = 30 * time.Minute

// CollectProgress 单个采集站的采集进度
type CollectProgress struct {
	Id      string `json:"id"`      // 采集站ID
	Name    string `json:"name"`    // 采集站名称
	Hour    int    `json:"hour"`    // 采集时长参数
	Status  string `json:"status"`  // 任务状态
	Stage   string `json:"stage"`   // 当前执行阶段
	Total   int    `json:"total"`   // 已知的总页数, 主站按分类逐个累加
	Done    int    `json:"done"`    // 已成功的页数
	Failed  int    `json:"failed"`  // 失败的页数
	Skipped int    `json:"skipped"` // 按分类映射跳过的影片数
	Message string `json:"message"` // 结果信息或最近一次错误
	StartAt int64  `json:"startAt"` // 开始时间 (unix 秒)
	EndAt   int64  `json:"endAt"`   // 结束时间 (unix 秒), 0 表示未结束
}

var progress = struct {
	sync.Mutex
	m map[string]*CollectProgress
}{m: map[string]*CollectProgress{}}

// IsCollecting 指定站点是否有正在执行的采集任务
func IsCollecting(id string) bool {
	progress.Lock()
	defer progress.Unlock()
	p, ok := progress.m[id]
	return ok && p.Status == ProgressRunning
}

// startProgress 登记采集任务, 若该站点已有任务在执行则返回 false
func startProgress(id, name string, h int) bool {
	progress.Lock()
	defer progress.Unlock()
	if p, ok := progress.m[id]; ok && p.Status == ProgressRunning {
		return false
	}
	progress.m[id] = &CollectProgress{Id: id, Name: name, Hour: h, Status: ProgressRunning, Stage: "准备中", StartAt: time.Now().Unix()}
	return true
}

// updateProgress 在锁内修改进度信息
func updateProgress(id string, fn func(p *CollectProgress)) {
	progress.Lock()
	defer progress.Unlock()
	if p, ok := progress.m[id]; ok {
		fn(p)
	}
}

func setStage(id, stage string) {
	updateProgress(id, func(p *CollectProgress) { p.Stage = stage })
}

func addTotal(id string, n int) {
	updateProgress(id, func(p *CollectProgress) { p.Total += n })
}

// addSkipped 累加按分类映射跳过的影片数
func addSkipped(id string, n int) {
	if n > 0 {
		updateProgress(id, func(p *CollectProgress) { p.Skipped += n })
	}
}

// RemoveProgress 移除已结束的采集任务进度, 执行中的任务不能移除
func RemoveProgress(id string) error {
	progress.Lock()
	defer progress.Unlock()
	p, ok := progress.m[id]
	if !ok {
		return nil
	}
	if p.Status == ProgressRunning {
		return errors.New("采集任务仍在执行中, 无法移除")
	}
	delete(progress.m, id)
	return nil
}

// pageDone 记录一页采集结果
func pageDone(id string, err error) {
	updateProgress(id, func(p *CollectProgress) {
		if err != nil {
			p.Failed++
			p.Message = err.Error()
		} else {
			p.Done++
		}
	})
}

// finishProgress 根据任务返回的错误和分页失败数确定最终状态
func finishProgress(id string, err error) {
	updateProgress(id, func(p *CollectProgress) {
		p.EndAt = time.Now().Unix()
		p.Stage = "已结束"
		switch {
		case err != nil:
			p.Status = ProgressFailed
			p.Message = err.Error()
		case p.Failed > 0 && p.Done == 0:
			p.Status = ProgressFailed
			p.Message = "所有分页均采集失败, 最近一次错误: " + p.Message
		case p.Failed > 0:
			p.Status = ProgressPartial
			p.Message = "部分分页采集失败, 可在「失效记录」中重试, 最近一次错误: " + p.Message
		default:
			p.Status = ProgressSuccess
			p.Message = "采集完成"
		}
	})
}

// GetProgressList 获取当前所有采集任务进度, 按开始时间倒序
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
