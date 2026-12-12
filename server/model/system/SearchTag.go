package system

import (
	"fmt"
	"log"
	"regexp"
	"server/config"
	"server/plugin/cache"
	"server/plugin/db"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

/*
	SearchTag 影片检索标签
	原项目使用 redis 的 ZSet 存储剧情, 地区, 语言等检索标签并按出现次数排序, 现统一落地到数据表
*/

// SearchTag 检索标签
type SearchTag struct {
	Id    int64   `gorm:"primaryKey" json:"id"`
	Pid   int64   `gorm:"uniqueIndex:idx_tag_pid_kind_value;not null" json:"pid"`           // 一级分类ID
	Kind  string  `gorm:"uniqueIndex:idx_tag_pid_kind_value;size:32;not null" json:"kind"`  // 标签类型 Plot|Area|Language
	Name  string  `gorm:"size:64" json:"name"`                                              // 展示名称
	Value string  `gorm:"uniqueIndex:idx_tag_pid_kind_value;size:64;not null" json:"value"` // 标签取值
	Score float64 `gorm:"index" json:"score"`                                               // 出现次数, 用于排序
}

// TableName 设置表名
func (st *SearchTag) TableName() string {
	return config.SearchTagTableName
}

// CreateSearchTagTable 创建检索标签表
func CreateSearchTagTable() {
	if !db.Mdb.Migrator().HasTable(&SearchTag{}) {
		if err := db.Mdb.AutoMigrate(&SearchTag{}); err != nil {
			log.Println("Create Table SearchTag Failed: ", err)
		}
	}
}

// searchTagTitle 检索标签类型与标题
var searchTagTitle = map[string]string{
	"Category": "类型",
	"Plot":     "剧情",
	"Area":     "地区",
	"Language": "语言",
	"Year":     "年份",
	"Initial":  "首字母",
	"Sort":     "排序",
}

// SaveSearchTag 记录单部影片的检索标签, 已存在的标签分值加一
func SaveSearchTag(search SearchInfo) {
	if search.Pid <= 0 {
		return
	}
	HandleSearchTags(search.Pid, "Plot", search.ClassTag)
	HandleSearchTags(search.Pid, "Area", search.Area)
	HandleSearchTags(search.Pid, "Language", search.Language)
}

// BatchHandleSearchTag 批量记录影片检索标签
func BatchHandleSearchTag(infos ...SearchInfo) {
	for _, info := range infos {
		SaveSearchTag(info)
	}
}

// HandleSearchTags 拆分标签字符串并按分值累加
func HandleSearchTags(pid int64, kind, preTags string) {
	if err := handleSearchTagsDB(db.Mdb, pid, kind, preTags); err != nil {
		log.Println("Save SearchTag Failed: ", err)
	}
}

var tagWhitespace = regexp.MustCompile(`[\s\n\r]+`)

func splitSearchTags(preTags string) []string {
	// 先处理字符串中的空白符
	preTags = tagWhitespace.ReplaceAllString(preTags, "")
	if len(preTags) <= 0 {
		return nil
	}
	sep := ""
	switch {
	case strings.Contains(preTags, "/"):
		sep = "/"
	case strings.Contains(preTags, ","):
		sep = ","
	case strings.Contains(preTags, "，"):
		sep = "，"
	case strings.Contains(preTags, "、"):
		sep = "、"
	}
	if sep == "" {
		return []string{preTags}
	}
	return strings.Split(preTags, sep)
}

func handleSearchTagsDB(database *gorm.DB, pid int64, kind, preTags string) error {
	for _, t := range splitSearchTags(preTags) {
		if err := addSearchTagScoreDB(database, pid, kind, t); err != nil {
			return err
		}
	}
	return nil
}

// 同一批中每个冲突键只写一次，避免 PostgreSQL 在同一条 INSERT 中重复更新目标行。
func addNewFilmTags(tx *gorm.DB, inserts []SearchInfo) error {
	type key struct {
		pid         int64
		kind, value string
	}
	positions := make(map[key]int)
	var tags []SearchTag
	for _, s := range inserts {
		if s.Pid <= 0 {
			continue
		}
		for _, field := range []struct{ kind, value string }{{"Plot", s.ClassTag}, {"Area", s.Area}, {"Language", s.Language}} {
			for _, raw := range splitSearchTags(field.value) {
				value := strings.TrimSpace(raw)
				if value == "" {
					continue
				}
				k := key{s.Pid, field.kind, value}
				if pos, ok := positions[k]; ok {
					tags[pos].Score++
					continue
				}
				positions[k] = len(tags)
				tags = append(tags, SearchTag{Pid: s.Pid, Kind: field.kind, Name: value, Value: value, Score: 1})
			}
		}
	}
	if len(tags) == 0 {
		return nil
	}
	return tx.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "pid"}, {Name: "kind"}, {Name: "value"}},
		DoUpdates: clause.Assignments(map[string]any{
			"score": gorm.Expr("? + ?", clause.Column{Table: clause.CurrentTable, Name: "score"}, clause.Column{Table: "excluded", Name: "score"}),
			"name":  clause.Column{Table: "excluded", Name: "name"},
		}),
	}).CreateInBatches(&tags, 200).Error
}

// AddSearchTagScore 标签分值累加, 不存在则新增
func AddSearchTagScore(pid int64, kind, value string) {
	if err := addSearchTagScoreDB(db.Mdb, pid, kind, value); err != nil {
		log.Println("Save SearchTag Failed: ", err)
	}
}

func addSearchTagScoreDB(database *gorm.DB, pid int64, kind, value string) error {
	value = strings.TrimSpace(value)
	if len(value) <= 0 {
		return nil
	}
	tag := SearchTag{Pid: pid, Kind: kind, Name: value, Value: value, Score: 1}
	return database.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "pid"}, {Name: "kind"}, {Name: "value"}},
		// PostgreSQL 的冲突更新同时可见目标行和 excluded 行，需明确读取目标行的分值。
		DoUpdates: clause.Assignments(map[string]interface{}{
			"score": gorm.Expr("? + 1", clause.Column{Table: clause.CurrentTable, Name: "score"}),
			"name":  tag.Name,
		}),
	}).Create(&tag).Error
}

// GetTagsByTitle 返回指定分类与标签类型下的标签取值
func GetTagsByTitle(pid int64, t string) []string {
	var tags []string
	switch t {
	case "Category":
		for _, c := range GetChildrenTree(pid) {
			if c.Show {
				tags = append(tags, fmt.Sprintf("%s:%d", c.Name, c.Id))
			}
		}
	case "Plot", "Area", "Language":
		limit := map[string]int{"Plot": 11, "Area": 12, "Language": 7}[t]
		sl, _ := cache.Remember(fmt.Sprintf("tags:%d:%s", pid, t), 10*time.Minute, func() ([]SearchTag, error) {
			var list []SearchTag
			err := db.Mdb.Where("pid = ? AND kind = ?", pid, t).Order("score DESC, id ASC").Limit(limit).Find(&list).Error
			return list, err
		})
		for _, s := range sl {
			tags = append(tags, fmt.Sprintf("%s:%s", s.Name, s.Value))
		}
	case "Year":
		currentYear := time.Now().Year()
		for i := 0; i < 12; i++ {
			tags = append(tags, fmt.Sprintf("%d:%d", currentYear-i, currentYear-i))
		}
	case "Initial":
		for i := 65; i <= 90; i++ {
			tags = append(tags, fmt.Sprintf("%c:%c", i, i))
		}
	case "Sort":
		tags = []string{"时间排序:update_stamp", "人气排序:hits", "评分排序:score", "最新上映:release_stamp"}
	}
	return tags
}

// GetSearchTag 通过影片分类 Pid 返回对应分类的tag信息
func GetSearchTag(pid int64) map[string]interface{} {
	res := make(map[string]interface{})
	res["titles"] = searchTagTitle
	tagMap := make(map[string]interface{})
	for t := range searchTagTitle {
		tagMap[t] = HandleTagStr(t, GetTagsByTitle(pid, t)...)
	}
	res["tags"] = tagMap
	res["sortList"] = []string{"Category", "Plot", "Area", "Language", "Year", "Sort"}
	return res
}

// GetSearchOptions 获取全部影片的检索标签信息
func GetSearchOptions(pid int64) map[string]interface{} {
	tagMap := make(map[string]interface{})
	for _, t := range []string{"Plot", "Area", "Language", "Year"} {
		tagMap[t] = HandleTagStr(t, GetTagsByTitle(pid, t)...)
	}
	return tagMap
}

// HandleTagStr 处理tag数据格式
func HandleTagStr(title string, tags ...string) []map[string]string {
	var r []map[string]string
	if !strings.EqualFold(title, "Sort") {
		r = append(r, map[string]string{
			"Name":  "全部",
			"Value": "",
		})
	}
	for _, t := range tags {
		if sl := strings.Split(t, ":"); len(sl) > 1 {
			r = append(r, map[string]string{
				"Name":  sl[0],
				"Value": sl[1],
			})
		}
	}
	if !strings.EqualFold(title, "Sort") && !strings.EqualFold(title, "Year") && !strings.EqualFold(title, "Category") {
		r = append(r, map[string]string{
			"Name":  "其它",
			"Value": "其它",
		})
	}
	return r
}
