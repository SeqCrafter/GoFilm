package system

import (
	"encoding/json"
	"fmt"
	"log"
	"reflect"
	"server/config"
	"server/plugin/common/param"
	"server/plugin/db"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

// SearchInfo 存储用于检索的信息
type SearchInfo struct {
	gorm.Model
	Mid          int64   `json:"mid,string" gorm:"index:idx_search_mid"`                               //影片ID
	Cid          int64   `json:"cid" gorm:"index:idx_search_cid;index:idx_search_cid_time,priority:1"` //分类ID
	Pid          int64   `json:"pid" gorm:"index:idx_search_pid;index:idx_search_pid_time,priority:1"` //上级分类ID
	Name         string  `json:"name"`                                                                 // 片名
	SubTitle     string  `json:"subTitle"`                                                             // 影片子标题
	CName        string  `json:"cName"`                                                                // 分类名称
	ClassTag     string  `json:"classTag"`                                                             //类型标签
	Area         string  `json:"area"`                                                                 // 地区
	Language     string  `json:"language"`                                                             // 语言
	Year         int64   `json:"year" gorm:"index:idx_search_year"`                                    // 年份
	Initial      string  `json:"initial"`                                                              // 首字母
	Score        float64 `json:"score" gorm:"index:idx_search_score"`                                  //评分
	UpdateStamp  int64   `json:"updateStamp" gorm:"index:idx_search_time;index:idx_search_pid_time,priority:2;index:idx_search_cid_time,priority:2"`
	Hits         int64   `json:"hits" gorm:"index:idx_search_hits"`            // 热度排行
	State        string  `json:"state"`                                        //状态 正片|预告
	Remarks      string  `json:"remarks"`                                      // 完结 | 更新至x集
	ReleaseStamp int64   `json:"releaseStamp" gorm:"index:idx_search_release"` //上映时间 时间戳
}

// Tag 影片分类标签结构体
type Tag struct {
	Name  string      `json:"name"`
	Value interface{} `json:"value"`
}

// ================================= Search 数据表处理 =================================

// TableName 设置默认表名
func (s *SearchInfo) TableName() string {
	return config.SearchTableName
}

// CreateSearchTable 创建存储检索信息的数据表
func CreateSearchTable() {
	// 如果不存在则创建表
	if !ExistSearchTable() {
		err := db.Mdb.AutoMigrate(&SearchInfo{})
		if err != nil {
			log.Println("Create Table SearchInfo Failed: ", err)
		}
		return
	}
	migrator := db.Mdb.Migrator()
	for _, name := range []string{"idx_search_pid_time", "idx_search_cid_time"} {
		if !migrator.HasIndex(&SearchInfo{}, name) {
			if err := migrator.CreateIndex(&SearchInfo{}, name); err != nil {
				log.Println("创建分类时间索引失败", err)
			}
		}
	}
}

// ExistSearchTable 是否存在Search Table
func ExistSearchTable() bool {
	return db.Mdb.Migrator().HasTable(&SearchInfo{})
}

// AddSearchIndex 补全 search 表的索引
// 索引已在结构体中通过 gorm tag 声明, 由 AutoMigrate 按当前数据库方言创建
func AddSearchIndex() {
	if err := db.Mdb.AutoMigrate(&SearchInfo{}); err != nil {
		log.Println("Add Search Index Failed: ", err)
	}
}

// FilmZero 删除所有库存数据
func FilmZero() {
	// 执行影片信息相关数据表的初始化重置
	ResetSearchTable()
	ResetMovieDetailTable()
	// 次级站点共用一张表, 所以目前暂不处理
	//ResetSlaveMovieInfoTable()
}

// ResetSearchTable 重置Search表
func ResetSearchTable() {
	var s SearchInfo
	if err := db.Mdb.Migrator().DropTable(&SearchInfo{}); err != nil {
		log.Println("Drop Table SearchInfo Failed: ", err)
	}
	// 重新创建 Search 表
	if err := db.Mdb.AutoMigrate(&SearchInfo{}); err != nil {
		log.Println("Create Table SearchInfo Failed: ", err)
	}
	_ = s
}

// TunCateSearchTable 截断SearchInfo数据表
func TunCateSearchTable() {
	var s SearchInfo
	if err := db.TruncateTable(s.TableName()); err != nil {
		log.Println("TRUNCATE TABLE Error: ", err)
	}
}

// ================================= Spider 数据处理(search) =================================

// SaveSearchInfo 添加影片检索信息( 无记录则保存, 有记录则更新)
func SaveSearchInfo(s SearchInfo) error {
	// 如果不存在对应记录则保存当前记录, 并记录一份tag信息
	if !ExistSearchInfo(s.Mid) {
		if err := db.Mdb.Create(&s).Error; err != nil {
			return err
		}
		BatchHandleSearchTag(s)
		return nil
	}
	// 如果已经存在当前记录则将当前记录进行更新
	return db.Mdb.Model(&SearchInfo{}).Where("mid = ?", s.Mid).Updates(SearchInfo{
		UpdateStamp: s.UpdateStamp, Hits: s.Hits, State: s.State,
		Remarks: s.Remarks, Score: s.Score, ReleaseStamp: s.ReleaseStamp}).Error
}

// BatchSaveOrUpdate 判断数据库中是否存在对应mid的数据, 如果存在则更新, 否则插入
func BatchSaveOrUpdate(ml []MovieDetail) error {
	var sl []SearchInfo
	for _, m := range ml {
		s := ConvertSearchInfo(m)
		// 如果存在对应数据则直接进行更新操作
		if ExistSearchInfo(s.Mid) {
			err := db.Mdb.Model(&SearchInfo{}).Where("mid = ?", s.Mid).Updates(SearchInfo{
				UpdateStamp: s.UpdateStamp, Hits: s.Hits, State: s.State,
				Remarks: s.Remarks, Score: s.Score, ReleaseStamp: s.ReleaseStamp}).Error
			if err != nil {
				log.Println("Save Search Info error: ", err)
			}
			continue
		}
		// 如果不存在对应信息则保存一份tag
		BatchHandleSearchTag(s)
		sl = append(sl, s)
	}
	// 将需要添加的信息切片进行整合,统一添加
	if len(sl) > 0 {
		if err := db.Mdb.Create(&sl).Error; err != nil {
			return err
		}
	}
	return nil
}

// BatchSaveSearchInfo 批量保存Search信息(全量采集时使用,不考虑更新情况)
func BatchSaveSearchInfo(ml []MovieDetail) {
	var sl []SearchInfo
	for _, m := range ml {
		s := ConvertSearchInfo(m)
		sl = append(sl, s)
	}
	if len(sl) <= 0 {
		return
	}
	// 已存在的数据直接跳过, 避免唯一约束冲突
	var mids []int64
	for _, s := range sl {
		mids = append(mids, s.Mid)
	}
	var exists []int64
	db.Mdb.Model(&SearchInfo{}).Where("mid IN ?", mids).Pluck("mid", &exists)
	existMap := make(map[int64]bool, len(exists))
	for _, id := range exists {
		existMap[id] = true
	}
	var insert []SearchInfo
	for _, s := range sl {
		if existMap[s.Mid] {
			continue
		}
		BatchHandleSearchTag(s)
		insert = append(insert, s)
	}
	if len(insert) <= 0 {
		return
	}
	// 批量保存影片检索信息
	if err := db.Mdb.CreateInBatches(&insert, 200).Error; err != nil {
		log.Println("影片检索信息保存失败: ", err)
	}
}

// ExistSearchInfo 通过Mid查询是否存在影片的检索信息
func ExistSearchInfo(mid int64) bool {
	var count int64
	db.Mdb.Model(&SearchInfo{}).Where("mid = ?", mid).Count(&count)
	return count > 0
}

// ================================= API 数据接口信息处理 =================================

// GetHotMovieByPid  获取Pid指定类别的热门影片
func GetHotMovieByPid(pid int64, page *Page) []SearchInfo {
	var s []SearchInfo
	// 当前时间偏移一个月
	t := time.Now().AddDate(0, -1, 0).Unix()
	if err := db.Mdb.Limit(page.PageSize).Offset((page.Current-1)*page.PageSize).
		Where("pid = ? AND update_stamp > ?", pid, t).Order("year DESC, hits DESC").Find(&s).Error; err != nil {
		log.Println(err)
		return nil
	}
	return s
}

// GetHotMovieByCid 获取当前分类下的热门影片
func GetHotMovieByCid(cid int64, page *Page) []SearchInfo {
	var s []SearchInfo
	// 当前时间偏移一个月
	t := time.Now().AddDate(0, -1, 0).Unix()
	if err := db.Mdb.Limit(page.PageSize).Offset((page.Current-1)*page.PageSize).
		Where("cid = ? AND update_stamp > ?", cid, t).Order("year DESC, hits DESC").Find(&s).Error; err != nil {
		log.Println(err)
		return nil
	}
	return s
}

// likeKeyword 生成模糊匹配的查询条件
func likeKeyword(keyword string) string {
	return fmt.Sprintf("%%%s%%", keyword)
}

// SearchFilmKeyword 通过关键字搜索库存中满足条件的影片名
func SearchFilmKeyword(keyword string, page *Page) []int64 {
	var ids []int64
	kw := likeKeyword(keyword)
	cond := "(name LIKE ? OR sub_title LIKE ?)"
	// 1. 先统计搜索满足条件的数据量
	var count int64
	db.Mdb.Model(&SearchInfo{}).Where(cond, kw, kw).Count(&count)
	page.Total = int(count)
	if page.PageSize > 0 {
		page.PageCount = int((page.Total + page.PageSize - 1) / page.PageSize)
	}
	// 2. 获取满足条件的数据
	db.Mdb.Model(&SearchInfo{}).Limit(page.PageSize).Offset((page.Current-1)*page.PageSize).Select("mid").
		Where(cond, kw, kw).Order("year DESC, update_stamp DESC").Find(&ids)
	return ids
}

// GetSearchInfosByTags 查询满足searchTag条件的影片分页数据
func GetSearchInfosByTags(st SearchTagsVO, page *Page) []int64 {
	var s SearchInfo
	qw := db.Mdb.Table(s.TableName()).Select(fmt.Sprintf("%s.mid", s.TableName()))
	// 通过searchTags的非空属性值, 拼接对应的查询条件
	t := reflect.TypeOf(st)
	v := reflect.ValueOf(st)
	for i := 0; i < t.NumField(); i++ {
		// 如果字段值不为空
		value := v.Field(i).Interface()
		if param.IsEmpty(value) {
			continue
		}
		// 如果value是 其它 则进行特殊处理
		var ts []string
		if str, flag := value.(string); flag && strings.EqualFold(str, "其它") {
			for _, tag := range GetTagsByTitle(st.Pid, t.Field(i).Name) {
				ts = append(ts, strings.Split(tag, ":")[1])
			}
		}
		k := strings.ToLower(t.Field(i).Name)
		switch k {
		case "pid", "cid", "year":
			qw = qw.Where(fmt.Sprintf("%s = ?", k), value)
		case "area", "language":
			if strings.EqualFold(fmt.Sprint(value), "其它") {
				qw = qw.Where(fmt.Sprintf("%s NOT IN ?", k), ts)
				break
			}
			qw = qw.Where(fmt.Sprintf("%s = ?", k), value)
		case "plot":
			if strings.EqualFold(fmt.Sprint(value), "其它") {
				for _, tag := range ts {
					qw = qw.Where("class_tag NOT LIKE ?", likeKeyword(tag))
				}
				break
			}
			qw = qw.Where("class_tag LIKE ?", likeKeyword(fmt.Sprint(value)))
		case "sort":
			qw = qw.Order(parseSortOrder(fmt.Sprint(value)))
		default:
			break
		}
	}
	// 返回分页参数
	GetPage(qw, page)
	// 查询具体的searchInfo 分页数据
	var ids []int64
	if err := qw.Limit(page.PageSize).Offset((page.Current - 1) * page.PageSize).Find(&ids).Error; err != nil {
		log.Println(err)
		return nil
	}
	return ids
}

// sortFields 允许用于排序的字段白名单
var sortFields = map[string]bool{
	"update_stamp":  true,
	"hits":          true,
	"score":         true,
	"release_stamp": true,
	"year":          true,
}

// parseSortOrder 将请求中的排序字段转换为安全的 order 语句
func parseSortOrder(value string) string {
	if !sortFields[value] {
		return "update_stamp DESC"
	}
	if value == "release_stamp" {
		return "year DESC, release_stamp DESC"
	}
	return fmt.Sprintf("%s DESC", value)
}

// GetMovieListBySort 通过排序类型返回对应的影片基本信息
func GetMovieListBySort(t int, pid int64, page *Page) []MovieBasicInfo {
	var ids []int64
	qw := db.Mdb.Model(&SearchInfo{}).Select("mid").Where("pid = ?", pid).Limit(page.PageSize).
		Offset((page.Current - 1) * page.PageSize)
	// 针对不同排序类型返回对应的分页数据
	switch t {
	case 0:
		// 最新上映 (上映时间)
		qw = qw.Order("release_stamp DESC")
	case 1:
		// 排行榜 (暂定为热度排行)
		qw = qw.Order("hits DESC")
	case 2:
		// 最近更新 (更新时间)
		qw = qw.Order("update_stamp DESC")
	}
	if err := qw.Find(&ids).Error; err != nil {
		log.Println(err)
		return nil
	}
	return GetBasicInfoByIds(ids)
}

// rankPeriodStart 返回榜单周期起始时间戳, 周期为空或非法时返回0
func rankPeriodStart(period string) int64 {
	switch strings.ToLower(period) {
	case "week", "weekly":
		return time.Now().AddDate(0, 0, -7).Unix()
	case "month", "monthly":
		return time.Now().AddDate(0, -1, 0).Unix()
	default:
		return 0
	}
}

// GetRankList 获取热度榜单分页数据
func GetRankList(period string, page *Page) []SearchInfo {
	return rankRows(period, page, true)
}

func rankRows(period string, page *Page, withTotal bool) []SearchInfo {
	qw := db.Mdb.Model(&SearchInfo{})
	if start := rankPeriodStart(period); start > 0 {
		qw = qw.Where("update_stamp >= ?", start)
	}
	// 返回分页参数
	if withTotal {
		GetPage(qw, page)
	}
	var sl []SearchInfo
	if err := qw.Order("hits DESC, update_stamp DESC").Limit(page.PageSize).
		Offset((page.Current - 1) * page.PageSize).Find(&sl).Error; err != nil {
		log.Println(err)
		return nil
	}
	// 周期内没有数据时回退为全量榜单
	if len(sl) <= 0 && rankPeriodStart(period) > 0 {
		return rankRows("", page, withTotal)
	}
	return sl
}

// GetRankTop 获取热度榜单前 limit 条
func GetRankTop(period string, limit int) []SearchInfo {
	if limit <= 0 {
		limit = config.DefaultRankSize
	}
	page := Page{PageSize: limit, Current: 1}
	return rankRows(period, &page, false)
}

// HomeMovieIDs 首页只取前几部，无需分页总数或完整的检索行。
func HomeMovieIDs(category *CategoryTree, limit int) []int64 {
	q := db.Mdb.Model(&SearchInfo{})
	if category == nil {
		q = q.Order("update_stamp DESC, id DESC")
	} else {
		if category.Children != nil {
			q = q.Where("pid = ?", category.Id)
		} else {
			q = q.Where("cid = ?", category.Id)
		}
		q = q.Order("update_stamp DESC")
	}
	var ids []int64
	if err := q.Limit(limit).Pluck("mid", &ids).Error; err != nil {
		log.Println(err)
		return nil
	}
	return ids
}

// GetLatestSearchInfos 获取最近更新的影片检索信息
func GetLatestSearchInfos(page *Page) []SearchInfo {
	if page.PageSize <= 0 {
		page.PageSize = config.DefaultRankSize
	}
	if page.Current <= 0 {
		page.Current = 1
	}
	GetPage(db.Mdb.Model(&SearchInfo{}), page)
	var sl []SearchInfo
	if err := db.Mdb.Order("update_stamp DESC, id DESC").Limit(page.PageSize).
		Offset((page.Current - 1) * page.PageSize).Find(&sl).Error; err != nil {
		log.Println(err)
		return nil
	}
	return sl
}

// ================================= Manage 管理后台 =================================

// GetSearchPage 获取影片检索分页数据
func GetSearchPage(s SearchVo) []SearchInfo {
	// 构建 query查询条件
	query := db.Mdb.Model(&SearchInfo{})
	// 如果参数不为空则追加对应查询条件
	if s.Name != "" {
		kw := likeKeyword(s.Name)
		query = query.Where("(name LIKE ? OR sub_title LIKE ?)", kw, kw)
	}
	// 分类ID为负数则默认不追加该条件
	if s.Cid > 0 {
		query = query.Where("cid = ?", s.Cid)
	} else if s.Pid > 0 {
		query = query.Where("pid = ?", s.Pid)
	}
	if s.Plot != "" {
		query = query.Where("class_tag LIKE ?", likeKeyword(s.Plot))
	}
	if s.Area != "" {
		query = query.Where("area = ?", s.Area)
	}
	if s.Language != "" {
		query = query.Where("language = ?", s.Language)
	}
	if int(s.Year) > time.Now().Year()-12 {
		query = query.Where("year = ?", s.Year)
	}
	switch s.Remarks {
	case "完结":
		query = query.Where("remarks IN ?", []string{"完结", "HD"})
	case "":
	default:
		query = query.Not(map[string]interface{}{"remarks": []string{"完结", "HD"}})
	}
	if s.BeginTime > 0 {
		query = query.Where("update_stamp >= ? ", s.BeginTime)
	}
	if s.EndTime > 0 {
		query = query.Where("update_stamp <= ? ", s.EndTime)
	}

	// 返回分页参数
	GetPage(query, s.Paging)
	// 查询具体的数据
	var sl []SearchInfo
	if err := query.Limit(s.Paging.PageSize).Offset((s.Paging.Current - 1) * s.Paging.PageSize).
		Order("update_stamp DESC").Find(&sl).Error; err != nil {
		log.Println(err)
		return nil
	}
	return sl
}

// GetSearchInfoById 查询id对应的检索信息
func GetSearchInfoById(id int64) *SearchInfo {
	s := SearchInfo{}
	if err := db.Mdb.First(&s, id).Error; err != nil {
		log.Println(err)
		return nil
	}
	return &s
}

// GetSearchInfoByMid 查询mid对应的检索信息
func GetSearchInfoByMid(mid int64) *SearchInfo {
	s := SearchInfo{}
	if err := db.Mdb.Where("mid = ?", mid).First(&s).Error; err != nil {
		return nil
	}
	return &s
}

// DelFilmSearch 删除影片检索信息, (不影响后续更新, 逻辑删除)
func DelFilmSearch(id int64) error {
	// 通过检索id对影片检索信息进行删除
	if err := db.Mdb.Delete(&SearchInfo{}, id).Error; err != nil {
		log.Println(err)
		return err
	}
	ClearPublicCache()
	return nil
}

// ShieldFilmSearch 删除所属分类下的所有影片检索信息
func ShieldFilmSearch(cid int64) error {
	// 通过检索id对影片检索信息进行删除
	if err := db.Mdb.Where("cid = ?", cid).Delete(&SearchInfo{}).Error; err != nil {
		log.Println(err)
		return err
	}
	return nil
}

// RecoverFilmSearch 恢复所属分类下的影片检索信息状态
func RecoverFilmSearch(cid int64) error {
	// 通过检索id对影片检索信息进行删除
	if err := db.Mdb.Model(&SearchInfo{}).Unscoped().Where("cid = ?", cid).Update("deleted_at", nil).Error; err != nil {
		log.Println(err)
		return err
	}
	return nil
}

// ================================= 接口数据缓存 =================================

// DataCache  API请求 数据缓存
func DataCache(key string, data map[string]interface{}) {
	val, _ := json.Marshal(data)
	if err := KVSet(key, string(val), config.IndexCacheExpired); err != nil {
		log.Println("Save DataCache Failed: ", err)
	}
}

// GetCacheData 获取API接口的缓存数据
func GetCacheData(key string) map[string]interface{} {
	data := make(map[string]interface{})
	val := KVGet(key)
	if len(val) <= 0 {
		return nil
	}
	if err := json.Unmarshal([]byte(val), &data); err != nil {
		return nil
	}
	return data
}

// RemoveCache 删除数据缓存
func RemoveCache(key string) {
	KVDel(key)
}

// ================================= OpenApi请求处理 =================================

func FindFilmIds(params map[string]string, page *Page) ([]int64, error) {
	var ids []int64
	query := db.Mdb.Model(&SearchInfo{}).Select("mid")
	for k, v := range params {
		// 如果 v 为空则直接 continue
		if len(v) <= 0 {
			continue
		}
		switch k {
		case "t":
			if cid, err := strconv.ParseInt(v, 10, 64); err == nil {
				query = query.Where("cid = ?", cid)
			}
		case "wd":
			kw := likeKeyword(v)
			query = query.Where("(name LIKE ? OR sub_title LIKE ?)", kw, kw)
		case "h":
			if h, err := strconv.ParseInt(v, 10, 64); err == nil {
				query = query.Where("update_stamp >= ?", time.Now().Unix()-h*3600)
			}
		}
	}
	// 返回分页参数
	var count int64
	query.Count(&count)
	page.Total = int(count)
	if page.PageSize > 0 {
		page.PageCount = (page.Total + page.PageSize - 1) / page.PageSize
	}
	// 返回满足条件的ids
	offset := (page.Current - 1) * page.PageSize
	if offset < 0 {
		offset = 0
	}
	err := query.Limit(page.PageSize).Offset(offset).Order("update_stamp DESC").Find(&ids).Error
	return ids, err
}
