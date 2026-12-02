package logic

import (
	"errors"
	"log"
	"server/model/system"
	"server/plugin/spider"
)

type SpiderLogic struct {
}

var SL *SpiderLogic

// 附属站点只保存播放地址, 影片本身的信息来自采集主站, 没有启用的主站时附属站点采集不会产生任何可展示的影片
var errNoMaster = errors.New("当前没有已启用的采集主站。附属站点只采集播放地址, 影片信息需要由主站采集入库, 请先编辑一个站点将「站点权重」设为主站点并启用")

// hasEnabledMaster 是否存在已启用的采集主站
func hasEnabledMaster() bool {
	for _, s := range system.GetCollectSourceListByGrade(system.MasterCollect) {
		if s.State {
			return true
		}
	}
	return false
}

// BatchCollect 批量采集
func (sl *SpiderLogic) BatchCollect(time int, ids []string) error {
	if !hasEnabledMaster() {
		return errNoMaster
	}
	go spider.BatchCollect(time, ids...)
	return nil
}

// StartCollect 执行对指定站点的采集任务
func (sl *SpiderLogic) StartCollect(id string, h int) error {
	// 先判断采集站是否存在于系统数据中
	fs := system.FindCollectSourceById(id)
	if fs == nil {
		return errors.New("采集站信息不存在")
	}
	if !fs.State {
		return errors.New("采集站未启用, 请先开启「启用」开关")
	}
	if fs.Grade == system.SlaveCollect && !hasEnabledMaster() {
		return errNoMaster
	}
	if spider.IsCollecting(id) {
		return errors.New("该站点已有采集任务正在执行")
	}
	// 存在则开启协程执行采集方法
	go func() {
		err := spider.HandleCollectRefine(id, h)
		if err != nil {
			log.Printf("资源站[%s]采集任务执行失败: %s", id, err)
		}
	}()
	return nil
}

// AutoCollect 自动采集
func (sl *SpiderLogic) AutoCollect(time int) {
	go spider.AutoCollect(time)
}

// ClearFilms 删除采集的数据信息
func (sl *SpiderLogic) ClearFilms() {
	go spider.ClearSpider()
}

// ZeroCollect 数据清除从零开始采集
func (sl *SpiderLogic) ZeroCollect(time int) {
	go spider.StarZero(time)
}

// SyncCollect 同步采集
func (sl *SpiderLogic) SyncCollect(ids string) {
	go spider.CollectSingleFilm(ids)
}

// CollectProgress 获取采集任务进度列表
func (sl *SpiderLogic) CollectProgress() []spider.CollectProgress {
	return spider.GetProgressList()
}

// FilmClassCollect 影视分类采集, 直接覆盖当前分类数据
func (sl *SpiderLogic) FilmClassCollect() error {
	l := system.GetCollectSourceListByGrade(system.MasterCollect)
	if l == nil {
		return errors.New("未获取到主采集站信息")
	}
	// 获取主站点信息, 只取第一条有效
	for _, fs := range l {
		if fs.State {
			// 同步执行, 让失败原因直接返回给前端
			return spider.CollectCategory(&fs)
		}
	}
	return errors.New("未获取到已启用的主采集站信息")
}
