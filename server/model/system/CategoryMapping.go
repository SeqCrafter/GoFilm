package system

import (
	"encoding/json"
	"log"
	"strings"
	"time"
)

/*
	采集站分类映射
	不同采集站的分类 ID 和名称各不相同 (例如 A 站「动作片」ID 为 6, B 站为 21, C 站叫「动作」),
	每个采集站单独保存一份 "采集站分类 -> 本站分类" 的映射, 以及哪些分类不采集
	采集主站: 影片写入数据库前, 分类改写为映射到的本站分类
	附属站点: 只使用「不采集」设置过滤影片
*/

const categoryMappingKeyPrefix = "collect.category.map."

// CategoryRule 单个采集站分类的映射规则
type CategoryRule struct {
	RemoteId   int64  `json:"remoteId"`   // 采集站分类ID
	RemotePid  int64  `json:"remotePid"`  // 采集站上级分类ID, 0 为一级分类
	RemoteName string `json:"remoteName"` // 采集站分类名称
	LocalId    int64  `json:"localId"`    // 映射到的本站分类ID, 0 表示按名称自动匹配
	Skip       bool   `json:"skip"`       // 是否不采集该分类
}

// CategoryMapping 采集站的分类映射配置
type CategoryMapping struct {
	SourceId  string         `json:"sourceId"`
	Rules     []CategoryRule `json:"rules"`
	UpdatedAt int64          `json:"updatedAt"`
}

// GetCategoryMapping 获取采集站的分类映射, 未配置时返回 nil
func GetCategoryMapping(sourceId string) *CategoryMapping {
	data := KVGet(categoryMappingKeyPrefix + sourceId)
	if len(data) == 0 {
		return nil
	}
	var m CategoryMapping
	if err := json.Unmarshal([]byte(data), &m); err != nil {
		log.Println("GetCategoryMapping Error: ", err)
		return nil
	}
	return &m
}

// SaveCategoryMapping 保存采集站的分类映射
func SaveCategoryMapping(m CategoryMapping) error {
	m.UpdatedAt = time.Now().Unix()
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return KVSet(categoryMappingKeyPrefix+m.SourceId, string(data), 0)
}

// DelCategoryMapping 删除采集站的分类映射
func DelCategoryMapping(sourceId string) {
	KVDel(categoryMappingKeyPrefix + sourceId)
}

// ------------------------------------------------- 分类匹配 -------------------------------------------------

// 常见的同义分类名, 统一成同一个比较键 (只用于自动匹配, 用户可在映射中手动修改)
var categoryAlias = map[string]string{
	"电影": "电影片", "电视剧": "连续剧", "剧集": "连续剧", "综艺": "综艺片", "动漫": "动漫片",
	"纪录片": "记录片", "纪录": "记录片", "理论片": "伦理片", "伦理": "伦理片",
	"韩剧": "韩国剧", "日剧": "日本剧", "港剧": "香港剧", "台剧": "台湾剧", "泰剧": "泰国剧", "美剧": "欧美剧",
	"大陆剧": "国产剧", "内地剧": "国产剧", "短剧大全": "短剧",
}

// categoryKey 分类名称的比较键: 去空白, 套用同义词, 再去掉结尾的「片」
func categoryKey(name string) string {
	k := strings.Join(strings.Fields(name), "")
	if a, ok := categoryAlias[k]; ok {
		k = a
	}
	return strings.TrimSuffix(k, "片")
}

// CategoryMatcher 基于本站分类树的分类查找与名称匹配
type CategoryMatcher struct {
	byId  map[int64]*Category
	byKey map[string][]*Category
}

// NewCategoryMatcher 使用当前本站分类树创建匹配器
func NewCategoryMatcher() *CategoryMatcher {
	m := &CategoryMatcher{byId: map[int64]*Category{}, byKey: map[string][]*Category{}}
	for _, t := range GetCategoryTree().Children {
		m.add(t.Category)
		for _, c := range t.Children {
			m.add(c.Category)
		}
	}
	return m
}

func (m *CategoryMatcher) add(c *Category) {
	if c == nil {
		return
	}
	m.byId[c.Id] = c
	k := categoryKey(c.Name)
	m.byKey[k] = append(m.byKey[k], c)
}

// Empty 本站是否还没有任何分类
func (m *CategoryMatcher) Empty() bool {
	return len(m.byId) == 0
}

// Find 通过ID查找本站分类
func (m *CategoryMatcher) Find(id int64) *Category {
	return m.byId[id]
}

// Visible 本站分类及其上级分类是否均为展示状态
func (m *CategoryMatcher) Visible(c *Category) bool {
	if c == nil || !c.Show {
		return false
	}
	if p, ok := m.byId[c.Pid]; ok && c.Pid != c.Id {
		return p.Show
	}
	return true
}

// Match 按名称匹配本站分类; 同名分类有多个时优先选择上级分类名称也相同的
func (m *CategoryMatcher) Match(name, parentName string) *Category {
	list := m.byKey[categoryKey(name)]
	if len(list) == 0 {
		return nil
	}
	if len(list) > 1 && parentName != "" {
		pk := categoryKey(parentName)
		for _, c := range list {
			if p, ok := m.byId[c.Pid]; ok && categoryKey(p.Name) == pk {
				return c
			}
		}
	}
	return list[0]
}

// Apply 将影片分类改写为本站分类
func (m *CategoryMatcher) Apply(md *MovieDetail, c *Category) {
	md.Cid = c.Id
	md.CName = c.Name
	if _, ok := m.byId[c.Pid]; ok {
		md.Pid = c.Pid
	} else {
		// 映射到一级分类时, 一级分类ID同时作为影片的 pid
		md.Pid = c.Id
	}
}
