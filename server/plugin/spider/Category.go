package spider

import (
	"fmt"
	"net/url"
	"server/model/collect"
	"server/model/system"
	"server/plugin/common/util"
	"sync"
)

/*
	采集时的分类处理: 根据采集站的分类映射决定影片是否入库, 以及入库到本站的哪个分类
*/

// categoryResolver 单个采集站在一次采集任务中使用的分类规则
type categoryResolver struct {
	master  bool
	saved   bool // 是否保存过分类映射
	matcher *system.CategoryMatcher
	rules   map[int64]system.CategoryRule
	order   []int64 // 保持采集站返回的分类顺序
}

// 采集任务执行期间缓存的分类规则, 避免每页都重新读取配置
var resolverCache sync.Map

func newCategoryResolver(s *system.FilmSource) *categoryResolver {
	cr := &categoryResolver{master: s.Grade == system.MasterCollect, matcher: system.NewCategoryMatcher(), rules: map[int64]system.CategoryRule{}}
	if m := system.GetCategoryMapping(s.Id); m != nil {
		cr.saved = true
		for _, r := range m.Rules {
			cr.rules[r.RemoteId] = r
			cr.order = append(cr.order, r.RemoteId)
		}
	}
	return cr
}

// resolverFor 获取采集站的分类规则, 采集任务执行中时使用缓存
func resolverFor(s *system.FilmSource) *categoryResolver {
	if v, ok := resolverCache.Load(s.Id); ok {
		return v.(*categoryResolver)
	}
	return newCategoryResolver(s)
}

// skipped 采集站分类(或其上级分类)是否被设置为不采集
func (cr *categoryResolver) skipped(remoteId int64) bool {
	r, ok := cr.rules[remoteId]
	if !ok {
		return false
	}
	if r.Skip {
		return true
	}
	if p, ok := cr.rules[r.RemotePid]; ok && r.RemotePid != r.RemoteId {
		return p.Skip
	}
	return false
}

// target 采集站分类对应的本站分类: 优先使用手动映射, 否则按名称自动匹配
func (cr *categoryResolver) target(remoteId, remotePid int64, remoteName string) *system.Category {
	parentName := ""
	if r, ok := cr.rules[remoteId]; ok {
		if r.LocalId > 0 {
			if c := cr.matcher.Find(r.LocalId); c != nil {
				return c
			}
		}
		remotePid, remoteName = r.RemotePid, r.RemoteName
	}
	if p, ok := cr.rules[remotePid]; ok {
		parentName = p.RemoteName
	}
	return cr.matcher.Match(remoteName, parentName)
}

// filter 过滤不采集的影片, 主站点同时将影片分类改写为本站分类; 返回保留的影片和跳过的数量
func (cr *categoryResolver) filter(list []system.MovieDetail) ([]system.MovieDetail, int) {
	kept := list[:0]
	for _, md := range list {
		if cr.skipped(md.Cid) {
			continue
		}
		if cr.master {
			// 采集主站: 转换前 Cid/Pid/CName 为采集站的分类信息
			c := cr.target(md.Cid, md.Pid, md.CName)
			if c == nil || !cr.matcher.Visible(c) {
				continue
			}
			cr.matcher.Apply(&md, c)
		}
		kept = append(kept, md)
	}
	return kept, len(list) - len(kept)
}

// collectTarget 按分类采集时的单个分类
type collectTarget struct {
	RemoteId int64
	Name     string
}

// targets 已保存映射时, 返回需要逐个采集的采集站末级分类; 未保存映射时返回 nil, 表示不按分类全量采集
func (cr *categoryResolver) targets() []collectTarget {
	if !cr.saved {
		return nil
	}
	hasChild := map[int64]bool{}
	for _, r := range cr.rules {
		if r.RemotePid != r.RemoteId {
			hasChild[r.RemotePid] = true
		}
	}
	list := []collectTarget{}
	for _, id := range cr.order {
		r := cr.rules[id]
		if hasChild[id] || cr.skipped(id) {
			continue
		}
		name := r.RemoteName
		if cr.master {
			c := cr.target(r.RemoteId, r.RemotePid, r.RemoteName)
			if c == nil || !cr.matcher.Visible(c) {
				continue
			}
			if c.Name != r.RemoteName {
				name = r.RemoteName + " → " + c.Name
			}
		}
		list = append(list, collectTarget{RemoteId: id, Name: name})
	}
	return list
}

// GetRemoteClassList 获取采集站的原始分类列表
func GetRemoteClassList(s *system.FilmSource) ([]collect.FilmClass, error) {
	core := collectorFor(s)
	if core == nil {
		return nil, fmt.Errorf("不支持的采集接口格式: %d", s.ResultModel)
	}
	return core.GetClassList(util.RequestInfo{Uri: s.Uri, Params: url.Values{}})
}
