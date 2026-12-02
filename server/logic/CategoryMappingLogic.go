package logic

import (
	"errors"
	"fmt"
	"server/model/system"
	"server/plugin/common/conver"
	"server/plugin/spider"
)

/*
	采集站分类映射: 查看 / 保存 / 用采集站分类初始化本站分类
*/

// CategoryRuleVo 映射页面展示的单个采集站分类
type CategoryRuleVo struct {
	system.CategoryRule
	AutoId int64 `json:"autoId"` // 按名称自动匹配到的本站分类ID, 0 表示未匹配
	Leaf   bool  `json:"leaf"`   // 是否为末级分类 (影片实际所属的分类)
	New    bool  `json:"new"`    // 已保存过映射, 但该分类是采集站新增的
}

// LocalCategoryVo 可选择的本站分类
type LocalCategoryVo struct {
	Id    int64  `json:"id"`
	Pid   int64  `json:"pid"`
	Name  string `json:"name"`
	Label string `json:"label"` // 带上级分类名称的展示文本
	Show  bool   `json:"show"`  // 是否展示 (本身及上级分类均展示)
}

// CategoryMappingVo 分类映射页面数据
type CategoryMappingVo struct {
	SourceId  string             `json:"sourceId"`
	Grade     system.SourceGrade `json:"grade"`
	Saved     bool               `json:"saved"`     // 是否保存过映射
	UpdatedAt int64              `json:"updatedAt"` // 上次保存时间
	Warning   string             `json:"warning"`   // 采集站分类获取失败时的提示
	Remote    []CategoryRuleVo   `json:"remote"`
	Local     []LocalCategoryVo  `json:"local"`
}

// GetCategoryMapping 获取采集站分类与本站分类的映射信息
func (cl *CollectLogic) GetCategoryMapping(id string) (*CategoryMappingVo, error) {
	s := system.FindCollectSourceById(id)
	if s == nil {
		return nil, errors.New("采集站信息不存在")
	}
	vo := &CategoryMappingVo{SourceId: s.Id, Grade: s.Grade, Remote: []CategoryRuleVo{}, Local: localCategoryOptions()}
	saved := system.GetCategoryMapping(s.Id)
	savedRules := map[int64]system.CategoryRule{}
	if saved != nil {
		vo.Saved, vo.UpdatedAt = true, saved.UpdatedAt
		for _, r := range saved.Rules {
			savedRules[r.RemoteId] = r
		}
	}

	// 以采集站当前的分类列表为准, 合并已保存的设置
	var rules []system.CategoryRule
	classes, err := spider.GetRemoteClassList(s)
	switch {
	case err == nil:
		for _, c := range classes {
			r := system.CategoryRule{RemoteId: c.TypeID, RemotePid: c.TypePid, RemoteName: c.TypeName}
			if old, ok := savedRules[c.TypeID]; ok {
				r.LocalId, r.Skip = old.LocalId, old.Skip
			}
			rules = append(rules, r)
		}
	case saved != nil:
		// 采集站暂时无法访问时展示已保存的映射
		rules = saved.Rules
		vo.Warning = "采集站分类获取失败, 当前显示的是上次保存的映射: " + err.Error()
	default:
		return nil, fmt.Errorf("采集站分类获取失败: %w", err)
	}

	matcher := system.NewCategoryMatcher()
	names, hasChild := map[int64]string{}, map[int64]bool{}
	for _, r := range rules {
		names[r.RemoteId] = r.RemoteName
		if r.RemotePid != r.RemoteId {
			hasChild[r.RemotePid] = true
		}
	}
	for _, r := range rules {
		item := CategoryRuleVo{CategoryRule: r, Leaf: !hasChild[r.RemoteId]}
		if c := matcher.Match(r.RemoteName, names[r.RemotePid]); c != nil {
			item.AutoId = c.Id
		}
		_, known := savedRules[r.RemoteId]
		item.New = saved != nil && !known
		vo.Remote = append(vo.Remote, item)
	}
	return vo, nil
}

// SaveCategoryMapping 保存采集站分类映射
func (cl *CollectLogic) SaveCategoryMapping(id string, rules []system.CategoryRule) error {
	if system.FindCollectSourceById(id) == nil {
		return errors.New("采集站信息不存在")
	}
	if len(rules) == 0 {
		return errors.New("分类映射不能为空")
	}
	matcher := system.NewCategoryMatcher()
	seen := map[int64]bool{}
	for _, r := range rules {
		if seen[r.RemoteId] {
			return fmt.Errorf("采集站分类「%s」重复", r.RemoteName)
		}
		seen[r.RemoteId] = true
		if r.LocalId > 0 && matcher.Find(r.LocalId) == nil {
			return fmt.Errorf("采集站分类「%s」对应的本站分类不存在, 请重新选择", r.RemoteName)
		}
	}
	if err := system.SaveCategoryMapping(system.CategoryMapping{SourceId: id, Rules: rules}); err != nil {
		return fmt.Errorf("分类映射保存失败: %w", err)
	}
	return nil
}

// InitLocalCategory 本站还没有分类时, 使用采集站的分类初始化本站分类
func (cl *CollectLogic) InitLocalCategory(id string) error {
	s := system.FindCollectSourceById(id)
	if s == nil {
		return errors.New("采集站信息不存在")
	}
	if !system.NewCategoryMatcher().Empty() {
		return errors.New("本站已有影视分类, 请直接配置映射; 如需调整本站分类请前往「影视分类」")
	}
	classes, err := spider.GetRemoteClassList(s)
	if err != nil {
		return fmt.Errorf("采集站分类获取失败: %w", err)
	}
	return system.SaveCategoryTree(conver.GenCategoryTree(classes))
}

// localCategoryOptions 本站分类列表, 一级分类在前, 其子分类紧随其后
func localCategoryOptions() []LocalCategoryVo {
	list := []LocalCategoryVo{}
	for _, t := range system.GetCategoryTree().Children {
		if t.Category == nil {
			continue
		}
		list = append(list, LocalCategoryVo{Id: t.Id, Pid: t.Pid, Name: t.Name, Label: t.Name, Show: t.Show})
		for _, c := range t.Children {
			if c.Category == nil {
				continue
			}
			list = append(list, LocalCategoryVo{Id: c.Id, Pid: c.Pid, Name: c.Name, Label: t.Name + " / " + c.Name, Show: t.Show && c.Show})
		}
	}
	return list
}
