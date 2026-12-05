package system

import (
	"log"
	"server/config"
	"server/plugin/db"
	"strconv"
	"strings"

	"gorm.io/gorm"
)

/*
	Topic 专题合集
	按系列聚合多部影片, 例如 "敢死队系列", 由管理后台维护
*/

// Topic 专题合集
type Topic struct {
	gorm.Model
	Name   string `json:"name" gorm:"size:64"`     // 专题名称
	Cover  string `json:"cover" gorm:"type:text"`  // 专题封面
	Sort   int    `json:"sort" gorm:"index"`       // 排序值, 越小越靠前
	Mids   string `json:"mids" gorm:"type:text"`   // 关联影片ID, 逗号分隔
	Remark string `json:"remark" gorm:"type:text"` // 专题描述
}

// TableName 设置专题表表名
func (t *Topic) TableName() string {
	return config.TopicTableName
}

// TopicVo 专题返回数据
type TopicVo struct {
	Id     uint             `json:"id"`
	Name   string           `json:"name"`
	Cover  string           `json:"cover"`
	Sort   int              `json:"sort"`
	Remark string           `json:"remark"`
	Mids   []int64          `json:"mids"`
	List   []MovieBasicInfo `json:"list"`
	Total  int              `json:"total"`
}

// CreateTopicTable 创建专题表
func CreateTopicTable() {
	if !db.Mdb.Migrator().HasTable(&Topic{}) {
		if err := db.Mdb.AutoMigrate(&Topic{}); err != nil {
			log.Println("Create Table Topic Failed: ", err)
		}
	}
}

// ParseTopicMids 解析专题中保存的影片ID
func ParseTopicMids(mids string) []int64 {
	var ids []int64
	for _, s := range strings.Split(mids, ",") {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if id, err := strconv.ParseInt(s, 10, 64); err == nil && id > 0 {
			ids = append(ids, id)
		}
	}
	return ids
}

// JoinTopicMids 将影片ID切片序列化为字符串
func JoinTopicMids(ids []int64) string {
	strs := make([]string, 0, len(ids))
	for _, id := range ids {
		strs = append(strs, strconv.FormatInt(id, 10))
	}
	return strings.Join(strs, ",")
}

// GetTopics 获取专题列表
func GetTopics() []TopicVo {
	var tl []Topic
	db.Mdb.Order("sort ASC, id DESC").Find(&tl)
	var res []TopicVo
	for _, t := range tl {
		res = append(res, TopicVo{Id: t.ID, Name: t.Name, Cover: t.Cover, Sort: t.Sort,
			Remark: t.Remark, Mids: ParseTopicMids(t.Mids), Total: len(ParseTopicMids(t.Mids))})
	}
	return res
}

// GetTopicById 获取专题详情, 含关联影片
func GetTopicById(id uint) *TopicVo {
	var t Topic
	if err := db.Mdb.First(&t, id).Error; err != nil {
		log.Println("Find Topic Failed: ", err)
		return nil
	}
	ids := ParseTopicMids(t.Mids)
	return &TopicVo{Id: t.ID, Name: t.Name, Cover: t.Cover, Sort: t.Sort, Remark: t.Remark,
		Mids: ids, List: GetBasicInfoByIds(ids), Total: len(ids)}
}

// SaveTopic 新增或更新专题
func SaveTopic(t Topic) error {
	err := db.Mdb.Save(&t).Error
	if err == nil {
		ClearPublicCache()
	}
	return err
}

// DelTopic 删除专题
func DelTopic(id uint) error {
	err := db.Mdb.Delete(&Topic{}, id).Error
	if err == nil {
		ClearPublicCache()
	}
	return err
}
