package system

import (
	"encoding/json"
	"errors"
	"log"
	"server/config"
	"server/plugin/common/util"
	"sort"
)

/*
	影视采集站点信息
	原项目使用 redis ZSet 存储采集站列表, 现保存到 sys_config 表中
*/

type SourceGrade int

const (
	MasterCollect SourceGrade = iota
	SlaveCollect
)

type CollectResultModel int

const (
	JsonResult CollectResultModel = iota
	XmlResult
)

type ResourceType int

func (rt ResourceType) GetActionType() string {
	var ac string = ""
	switch rt {
	case CollectVideo:
		ac = "detail"
	case CollectArticle:
		ac = "article"
	case CollectActor:
		ac = "actor"
	case CollectRole:
		ac = "role"
	case CollectWebSite:
		ac = "web"
	default:
		ac = "detail"
	}
	return ac
}

const (
	CollectVideo = iota
	CollectArticle
	CollectActor
	CollectRole
	CollectWebSite
)

// FilmSource 影视站点信息保存结构体
type FilmSource struct {
	Id           string             `json:"id"`           // 唯一ID
	Name         string             `json:"name"`         // 采集站点备注名
	Uri          string             `json:"uri"`          // 采集链接
	ResultModel  CollectResultModel `json:"resultModel"`  // 接口返回类型, json || xml
	Grade        SourceGrade        `json:"grade"`        // 采集站等级 主站点 || 附属站
	SyncPictures bool               `json:"syncPictures"` // 是否同步图片到服务器
	CollectType  ResourceType       `json:"collectType"`  // 采集资源类型
	State        bool               `json:"state"`        // 是否启用
	Interval     int                `json:"interval"`     // 采集时间间隔 单位/ms
}

// SaveCollectSourceList 保存采集站Api列表
func SaveCollectSourceList(list []FilmSource) error {
	sort.SliceStable(list, func(i, j int) bool { return list[i].Grade < list[j].Grade })
	data, _ := json.Marshal(list)
	return KVSet(config.FilmSourceListKey, string(data), config.ManageConfigExpired)
}

// GetCollectSourceList 获取采集站API列表
func GetCollectSourceList() []FilmSource {
	var l []FilmSource
	if data := KVGet(config.FilmSourceListKey); len(data) > 0 {
		if err := json.Unmarshal([]byte(data), &l); err != nil {
			log.Println("Get CollectSourceList Error: ", err)
			return nil
		}
	}
	return l
}

// GetCollectSourceListByGrade 返回指定类型的采集Api信息 Master | Slave
func GetCollectSourceListByGrade(grade SourceGrade) []FilmSource {
	var l []FilmSource
	for _, s := range GetCollectSourceList() {
		if s.Grade == grade {
			l = append(l, s)
		}
	}
	return l
}

// FindCollectSourceById 通过Id标识获取对应的资源站信息
func FindCollectSourceById(id string) *FilmSource {
	for _, v := range GetCollectSourceList() {
		if v.Id == id {
			fs := v
			return &fs
		}
	}
	return nil
}

// DelCollectResource 通过Id删除对应的采集站点信息
func DelCollectResource(id string) {
	var l []FilmSource
	changed := false
	for _, v := range GetCollectSourceList() {
		if v.Id == id {
			changed = true
			continue
		}
		l = append(l, v)
	}
	if changed {
		if err := SaveCollectSourceList(l); err != nil {
			log.Println("Delete CollectSource Failed: ", err)
		}
	}
}

// AddCollectSource 添加采集站信息
func AddCollectSource(s FilmSource) error {
	l := GetCollectSourceList()
	for _, v := range l {
		if v.Uri == s.Uri {
			return errors.New("当前采集站点信息已存在, 请勿重复添加")
		}
	}
	// 生成一个短uuid
	s.Id = util.GenerateSalt()
	l = append(l, s)
	return SaveCollectSourceList(l)
}

// UpdateCollectSource 更新采集站信息
func UpdateCollectSource(s FilmSource) error {
	l := GetCollectSourceList()
	for _, v := range l {
		if v.Id != s.Id && v.Uri == s.Uri {
			return errors.New("当前采集站链接已存在其他站点中, 请勿重复添加")
		}
	}
	for i, v := range l {
		if v.Id == s.Id {
			l[i] = s
			return SaveCollectSourceList(l)
		}
	}
	return errors.New("采集站点信息不存在")
}

// ClearAllCollectSource 删除所有采集站信息
func ClearAllCollectSource() {
	KVDel(config.FilmSourceListKey)
}

// ExistCollectSourceList 查询是否已经存在站点list相关数据
func ExistCollectSourceList() bool {
	return len(GetCollectSourceList()) > 0
}
