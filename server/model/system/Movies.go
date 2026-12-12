package system

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"log"
	"regexp"
	"server/config"
	"server/plugin/common/util"
	"server/plugin/db"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

// Movie 影片基本信息
type Movie struct {
	Id       int64  `json:"id,string"` // 影片ID
	Name     string `json:"name"`      // 影片名
	Cid      int64  `json:"cid"`       // 所属分类ID
	CName    string `json:"CName"`     // 所属分类名称
	EnName   string `json:"enName"`    // 英文片名
	Time     string `json:"time"`      // 更新时间
	Remarks  string `json:"remarks"`   // 备注 | 清晰度
	PlayFrom string `json:"playFrom"`  // 播放来源
}

// MovieBasicInfo 影片基本信息
type MovieBasicInfo struct {
	Id       int64   `json:"id,string"` //影片Id
	Cid      int64   `json:"cid"`       //分类ID
	Pid      int64   `json:"pid"`       //一级分类ID
	Name     string  `json:"name"`      //片名
	SubTitle string  `json:"subTitle"`  //子标题
	CName    string  `json:"cName"`     //分类名称
	State    string  `json:"state"`     //影片状态 正片|预告...
	Picture  string  `json:"picture"`   //简介图片
	Actor    string  `json:"actor"`     //主演
	Director string  `json:"director"`  //导演
	Blurb    string  `json:"blurb"`     //简介, 不完整
	Remarks  string  `json:"remarks"`   // 更新情况
	Area     string  `json:"area"`      // 地区
	Year     string  `json:"year"`      //年份
	Score    float64 `json:"score"`     //评分
	Hits     int64   `json:"hits"`      //热度
}

// PlayItem 影视资源url信息
type PlayItem struct {
	Episode string `json:"episode"` // 集数
	Link    string `json:"link"`    // 播放地址
}

// MoviePlayList 播放列表信息, 二维切片
type MoviePlayList [][]PlayItem

// FromList 播放来源切片
type FromList []string

// MovieDetail 影片详情信息
type MovieDetail struct {
	Id           int64         `json:"id,string" gorm:"primaryKey;index:idx_detail_dedup,priority:2"` //影片Id
	Mid          int64         `json:"mid,string" gorm:"uniqueIndex:idx_detail_mid"`                  //采集站影片ID
	Cid          int64         `json:"cid" gorm:"index:idx_detail_cid"`                               //分类ID
	Pid          int64         `json:"pid" gorm:"index:idx_detail_pid"`                               //一级分类ID
	Name         string        `json:"name" gorm:"type:text"`                                         //片名
	Picture      string        `json:"picture" gorm:"type:text"`                                      //简介图片
	SubTitle     string        `json:"subTitle"`                                                      //子标题
	CName        string        `json:"cName"`                                                         //分类名称
	EnName       string        `json:"enName"`                                                        //英文名
	Initial      string        `json:"initial"`                                                       //首字母
	ClassTag     string        `json:"classTag"`                                                      //分类标签
	Actor        string        `json:"actor" gorm:"type:text"`                                        //主演
	Director     string        `json:"director"`                                                      //导演
	Writer       string        `json:"writer"`                                                        //作者
	Blurb        string        `json:"blurb" gorm:"type:text"`                                        //简介, 残缺,不建议使用
	Remarks      string        `json:"remarks"`                                                       // 更新情况
	ReleaseDate  string        `json:"releaseDate"`                                                   //上映时间
	Area         string        `json:"area"`                                                          // 地区
	Language     string        `json:"language"`                                                      //语言
	Year         string        `json:"year"`                                                          //年份
	State        string        `json:"state"`                                                         //影片状态 正片|预告...
	UpdateTime   string        `json:"updateTime"`                                                    //更新时间
	AddTime      int64         `json:"addTime"`                                                       //资源添加时间戳
	DbId         int64         `json:"dbId" gorm:"index:idx_detail_dbid"`                             //豆瓣id
	DbScore      string        `json:"dbScore"`                                                       // 豆瓣评分
	Hits         int64         `json:"hits"`                                                          //影片热度
	Content      string        `json:"content" gorm:"type:text"`                                      //内容简介
	PlayFrom     FromList      `json:"playFrom" gorm:"type:text"`                                     // 播放来源
	DownFrom     string        `json:"DownFrom"`                                                      //下载来源 例: http
	PlayList     MoviePlayList `json:"playList" gorm:"type:text"`                                     //播放地址url
	DownloadList MoviePlayList `json:"downloadList" gorm:"type:text"`                                 // 下载url地址
	SourceID     string        `json:"sourceId" gorm:"size:191;not null;default:'';index:idx_detail_source"`
	Revision     int64         `json:"revision" gorm:"not null;default:0"`
}

type SlaveMovieInfo struct {
	Id       int64         `json:"id" gorm:"primaryKey"`             // 自增ID
	Sid      string        `json:"sid" gorm:"index:idx_slave_sid"`   // 采集站标识ID
	Mid      string        `json:"mid" gorm:"index:idx_slave_mid"`   // 归一匹配ID
	DbId     int64         `json:"dbId" gorm:"index:idx_slave_dbid"` //豆瓣ID 可能为空
	PlayList MoviePlayList `json:"playList" gorm:"type:text"`        // 播放地址
	PlayFrom FromList      `json:"playFrom" gorm:"type:text"`        // 与播放组对应的标识
}

// TableName 设置MovieDetail表的表名
func (m *MovieDetail) TableName() string {
	return config.MovieDetailName
}

// TableName 设置slaveMovieInfo 表名
func (m *SlaveMovieInfo) TableName() string {
	return config.SlaveMovieInfo
}

// ================================= 数据表处理 =================================

// CreateMovieDetailTable 创建存储检索信息的数据表
func CreateMovieDetailTable() {
	if err := InitFilmManage(db.Mdb); err != nil {
		log.Println("Initialize MovieDetails Failed: ", err)
	}
}

// ExistMovieDetailTable 检测是否存在 MovieDetails表
func ExistMovieDetailTable() bool {
	return db.Mdb.Migrator().HasTable(&MovieDetail{})
}

// ResetMovieDetailTable 重置 MovieDetailTable
func ResetMovieDetailTable() {
	var m MovieDetail
	if err := db.TruncateTable(m.TableName()); err != nil {
		log.Println("MovieDetailTable Reset Error: ", err)
	}
}

// CreateSlaveMovieInfoTable 创建附属站点信息表
func CreateSlaveMovieInfoTable() {
	if !ExistSlaveMovieInfoTable() {
		if err := db.Mdb.AutoMigrate(&SlaveMovieInfo{}); err != nil {
			log.Println("Create Table SlaveMovieInfoTable Failed: ", err)
		}
	} else if !db.Mdb.Migrator().HasColumn(&SlaveMovieInfo{}, "PlayFrom") {
		// 已安装数据库仅添加播放组标识列, 保留全部旧播放数据。
		if err := db.Mdb.Migrator().AddColumn(&SlaveMovieInfo{}, "PlayFrom"); err != nil {
			log.Println("Add SlaveMovieInfo PlayFrom Failed: ", err)
		}
	}
}

// ExistSlaveMovieInfoTable 检测是否存在 SlaveMovieInfo 表
func ExistSlaveMovieInfoTable() bool {
	return db.Mdb.Migrator().HasTable(&SlaveMovieInfo{})
}

// ResetSlaveMovieInfoTable 重置 SlaveMovieInfoTable (附属站点数据表一般不会单独重置)
func ResetSlaveMovieInfoTable() {
	var s SlaveMovieInfo
	if err := db.TruncateTable(s.TableName()); err != nil {
		log.Println("SlaveMovieInfoTable Reset Error: ", err)
	}
}

// DelSlaveMovieInfos 删除表中对应站点的数据信息
func DelSlaveMovieInfos(id string) {
	// 一次删除过多数据会锁表, 因此此处不做处理
}

// AddMovieDetailIndex 补全详情表索引
func AddMovieDetailIndex() {
	if err := db.Mdb.AutoMigrate(&MovieDetail{}); err != nil {
		log.Println("Add MovieDetail Index Failed: ", err)
	}
}

// AddSlaveMovieInfoIndex 补全附属站点信息表索引
func AddSlaveMovieInfoIndex() {
	if err := db.Mdb.AutoMigrate(&SlaveMovieInfo{}); err != nil {
		log.Println("Add SlaveMovieInfo Index Failed: ", err)
	}
}

// =================================== column序列化 接口========================================================

func (m *MoviePlayList) Scan(value interface{}) error {
	b, ok := toBytes(value)
	if !ok {
		*m = nil
		return nil
	}
	return json.Unmarshal(b, m)
}

func (m MoviePlayList) Value() (driver.Value, error) {
	if m == nil {
		return nil, nil
	}
	return json.Marshal(m)
}

func (fl *FromList) Scan(value interface{}) error {
	b, ok := toBytes(value)
	if !ok {
		*fl = nil
		return nil
	}
	return json.Unmarshal(b, fl)
}

func (fl FromList) Value() (driver.Value, error) {
	if fl == nil {
		return nil, nil
	}
	return json.Marshal(fl)
}

// toBytes 兼容不同数据库驱动返回的 []byte / string 类型
func toBytes(value interface{}) ([]byte, bool) {
	switch v := value.(type) {
	case nil:
		return nil, false
	case []byte:
		return v, true
	case string:
		return []byte(v), true
	default:
		return nil, false
	}
}

// =================================== Spider数据处理 ========================================================

// SaveDetails 批量保存影片详情与检索信息
func SaveDetails(ml []MovieDetail) error {
	return UpsertMovieDetails(ml)
}

// UpsertMovieDetails 采集到的影片详情直接写入数据表, 已存在则更新
func UpsertMovieDetails(ml []MovieDetail) error {
	err := collectFilmDetails(db.Mdb, ml)
	if err == nil && len(ml) > 0 {
		ClearPublicCache()
	}
	return err
}

// SaveDetail 保存单部影片信息
func SaveDetail(m MovieDetail) error {
	return UpsertMovieDetails([]MovieDetail{m})
}

// BatchUpdateDetails 保存或更新detail数据
func BatchUpdateDetails(ml []MovieDetail) error {
	return UpsertMovieDetails(ml)
}

// ExistMovieDetailByMid 通过mid判断是否存在对应信息
func ExistMovieDetailByMid(mid int64) bool {
	var count int64
	db.Mdb.Model(&MovieDetail{}).Where("mid = ?", mid).Count(&count)
	return count > 0
}

// SaveSitePlayList 保存附属站点影片信息
func SaveSitePlayList(sl []SlaveMovieInfo) (err error) {
	if len(sl) <= 0 {
		return nil
	}
	if err = db.Mdb.CreateInBatches(&sl, 200).Error; err != nil {
		log.Println("附属站点影片信息保存失败: ", err)
	}
	return err
}

// UpdateSitePlayList 仅保存播放url列表信息到当前站点
func UpdateSitePlayList(id string, ml []MovieDetail) (err error) {
	// 如果ml 为空则直接返回
	if len(ml) <= 0 {
		return nil
	}
	var sl []SlaveMovieInfo
	for _, m := range ml {
		s := SlaveMovieInfo{Sid: id, Mid: GenerateHashKey(m.Name), DbId: m.DbId, PlayList: m.PlayList, PlayFrom: m.PlayFrom}
		// 查询表中是否已经存在对应的数据记录, 如果有则更新, 无则追加到切片中统一处理
		if sid := ExistSlaveMovieInfo(s); sid > 0 {
			if err = db.Mdb.Model(&SlaveMovieInfo{}).Where("id = ?", sid).Updates(map[string]interface{}{
				"play_list": s.PlayList, "play_from": s.PlayFrom, "mid": s.Mid}).Error; err != nil {
				log.Println("附属站点影片信息更新失败: ", err)
			}
			continue
		}
		sl = append(sl, s)
	}
	// 将处理后的结果存储到 SlaveMovieInfo表中
	if len(sl) > 0 {
		if err = db.Mdb.CreateInBatches(&sl, 200).Error; err != nil {
			log.Println("附属站点影片信息保存失败: ", err)
		}
	}
	return
}

// BatchUpdateSlaveInfo 批量更新SlaveMovieInfo
func BatchUpdateSlaveInfo(sl []SlaveMovieInfo) (err error) {
	if len(sl) <= 0 {
		return nil
	}
	var insert []SlaveMovieInfo
	for _, s := range sl {
		if id := ExistSlaveMovieInfo(s); id > 0 {
			if err = db.Mdb.Model(&SlaveMovieInfo{}).Where("id = ?", id).Updates(map[string]interface{}{
				"play_list": s.PlayList, "play_from": s.PlayFrom}).Error; err != nil {
				log.Println("附属站点影片信息更新失败: ", err)
			}
			continue
		}
		insert = append(insert, s)
	}
	if len(insert) > 0 {
		if err = db.Mdb.CreateInBatches(&insert, 200).Error; err != nil {
			log.Println("附属站点影片信息保存失败: ", err)
		}
	}
	return err
}

// DelSlaveInfoBySid 删除sid对应的采集站的所有数据
func DelSlaveInfoBySid(id string) {
	// 查询表中是否存在对应采集站的数据信息
	var count int64
	db.Mdb.Model(&SlaveMovieInfo{}).Where("sid = ?", id).Count(&count)
	if count <= 0 {
		return
	}
	for {
		res := db.Mdb.Where("sid = ?", id).Limit(5000).Delete(&SlaveMovieInfo{})
		if res.Error != nil {
			log.Println("Delete SlaveMovieInfo Failed: ", res.Error)
			break
		}
		if res.RowsAffected == 0 {
			log.Println("Delete SlaveMovieInfo Over !!!")
			break
		}
		// 短暂休眠, 防止数据库压力过大
		time.Sleep(50 * time.Millisecond)
	}
}

// ExistSlaveMovieInfo 查询对应记录, 如果存在则返还id, 不存在则返还 0
func ExistSlaveMovieInfo(s SlaveMovieInfo) int64 {
	var id int64
	query := db.Mdb.Model(&SlaveMovieInfo{}).Select("id").Where("sid = ?", s.Sid)
	// 未提供豆瓣 ID 的资源不能通过 db_id=0 匹配到同站的其他影片。
	if s.DbId > 0 {
		query = query.Where("mid = ? OR db_id = ?", s.Mid, s.DbId)
	} else {
		query = query.Where("mid = ?", s.Mid)
	}
	if err := query.First(&id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0
		}
		log.Println("Find SlaveMovieInfo Failed: ", err)
		return 0
	}
	return id
}

// =================================== Spider数据处理--缓存 ========================================================

// SyncMovieDetail 同步采集数据(数据已直接入库, 保留方法以兼容定时任务)
func SyncMovieDetail(sid string, grade SourceGrade, mode int) {
	log.Printf("SyncMovieDetail: collect data is written directly to database, skip [%s]\n", sid)
}

// =================================== APi接口 ==================================================

// GetDetailByMid 获取影片对应的详情信息
func GetDetailByMid(mid int64) MovieDetail {
	var m MovieDetail
	if err := db.Mdb.Where("mid = ?", mid).Limit(1).Find(&m).Error; err != nil {
		log.Println("Find MovieDetail Failed: ", err)
		return m
	}
	// 执行本地图片匹配
	ReplaceDetailPic(&m)
	return m
}

// GetBasicInfoByMid 获取Id对应的影片基本信息
func GetBasicInfoByMid(mid int64) MovieBasicInfo {
	var basic MovieBasicInfo
	var d MovieDetail
	// 查询mid对应的影片详情信息, 只查询部分字段
	if err := db.Mdb.Model(&MovieDetail{}).Select("id, mid, cid, pid, name, sub_title, c_name, state, picture, actor, director,"+
		" content, remarks, area, year, db_score, hits").Where("mid = ?", mid).First(&d).Error; err != nil {
		log.Println("Find MovieDetail Failed: ", err)
		return basic
	}
	// 匹配本地图片
	ReplaceDetailPic(&d)
	// 将 MovieDetail转化为 BasicInfo
	basic = ConvertBasicInfo(d)
	return basic
}

// GetBasicInfoByIds 通过searchInfo 获取影片的基本信息, 返回顺序与传入的ids一致
func GetBasicInfoByIds(ids []int64) []MovieBasicInfo {
	return BasicInfoMap(ids).Ordered(ids)
}

type BasicFilms map[int64]MovieBasicInfo

func BasicInfoMap(ids []int64) BasicFilms {
	if len(ids) == 0 {
		return nil
	}
	var ml []MovieDetail
	if err := db.Mdb.Model(&MovieDetail{}).Select("id, mid, cid, pid, name, sub_title, c_name, state, picture, actor, director,"+
		" content, remarks, area, year, db_score, hits").Where("mid IN ?", ids).Find(&ml).Error; err != nil {
		log.Println("BatchFind BasicInfo Failed: ", err)
		return nil
	}
	// 按传入的 ids 顺序组装返回数据
	bMap := make(BasicFilms, len(ml))
	replaceListPictures(ml)
	for _, m := range ml {
		bMap[m.Mid] = ConvertBasicInfo(m)
	}
	return bMap
}

func (bMap BasicFilms) Ordered(ids []int64) []MovieBasicInfo {
	var l []MovieBasicInfo
	for _, id := range ids {
		if b, ok := bMap[id]; ok {
			l = append(l, b)
		}
	}
	return l
}

// GetMovieListByPid  通过Pid 分类ID 获取对应影片的数据信息
func GetMovieListByPid(pid int64, page *Page) []MovieBasicInfo {
	// 返回分页参数
	var count int64
	db.Mdb.Model(&SearchInfo{}).Where("pid = ?", pid).Count(&count)
	page.Total = int(count)
	page.PageCount = int((page.Total + page.PageSize - 1) / page.PageSize)
	// 通过Search表查询
	var ids []int64
	if err := db.Mdb.Model(&SearchInfo{}).Limit(page.PageSize).Offset((page.Current-1)*page.PageSize).
		Select("mid").Where("pid = ?", pid).Order("update_stamp DESC").Find(&ids).Error; err != nil {
		log.Println(err)
		return nil
	}
	// 通过ids查询影片基本信息并返回
	return GetBasicInfoByIds(ids)
}

// GetMovieListByCid 通过Cid查找对应的影片分页数据, 不适合GetMovieListByPid 糅合
func GetMovieListByCid(cid int64, page *Page) []MovieBasicInfo {
	// 返回分页参数
	var count int64
	db.Mdb.Model(&SearchInfo{}).Where("cid = ?", cid).Count(&count)
	page.Total = int(count)
	page.PageCount = int((page.Total + page.PageSize - 1) / page.PageSize)
	// 进行具体的信息查询
	var ids []int64
	if err := db.Mdb.Model(&SearchInfo{}).Limit(page.PageSize).Offset((page.Current-1)*page.PageSize).
		Select("mid").Where("cid = ?", cid).Order("update_stamp DESC").Find(&ids).Error; err != nil {
		log.Println(err)
		return nil
	}
	return GetBasicInfoByIds(ids)
}

// GetRelateMovieBasicInfo 根据 name, cid, pid, classTag 获取相关影片
func GetRelateMovieBasicInfo(search SearchInfo, page *Page) []MovieBasicInfo {
	/*
		根据当前影片信息匹配相关的影片
		1. 名称相似
		2. 同属二级分类且剧情标签有交集
	*/
	if page.Current <= 0 {
		page.Current = 1
	}
	if page.PageSize <= 0 {
		page.PageSize = 14
	}
	// 名称精简后用于模糊匹配同系列影片
	name := util.CleanFilmName(search.Name)
	if len(name) <= 0 {
		name = search.Name
	}
	kw := likeKeyword(name)
	conds := []string{"name LIKE ?", "sub_title LIKE ?"}
	args := []interface{}{kw, kw}
	// classTag 分隔符统一后按标签匹配
	tags := strings.ReplaceAll(util.FormatSpecialChar(strings.ReplaceAll(search.ClassTag, " ", "")), ",", ",")
	for _, t := range strings.Split(tags, ",") {
		if len(t) <= 0 {
			continue
		}
		conds = append(conds, "class_tag LIKE ?")
		args = append(args, likeKeyword(t))
	}
	qw := db.Mdb.Model(&SearchInfo{}).Select("mid").Where("cid = ?", search.Cid).
		Where("("+strings.Join(conds, " OR ")+")", args...).
		Where("mid <> ?", search.Mid)
	// 排除当前影片后不足一页时, 退回同一分类下的热门影片
	var ids []int64
	if err := qw.Order("hits DESC, update_stamp DESC").Limit(page.PageSize).
		Offset((page.Current - 1) * page.PageSize).Find(&ids).Error; err != nil {
		log.Println("Find RelateMovie Failed: ", err)
		return nil
	}
	if len(ids) <= 0 {
		db.Mdb.Model(&SearchInfo{}).Select("mid").Where("cid = ? AND mid <> ?", search.Cid, search.Mid).
			Order("hits DESC").Limit(page.PageSize).Find(&ids)
	}
	return GetBasicInfoByIds(ids)
}

// GetMultiplePlay 通过影片名的ID值匹配播放源, 不区分站点
func GetMultiplePlay(mIds []string, dbId int64) []SlaveMovieInfo {
	var l []SlaveMovieInfo
	for _, c := range GetCollectSourceListByGrade(SlaveCollect) {
		if !c.State {
			continue
		}
		var s SlaveMovieInfo
		// 优先使用 dbId 匹配
		if dbId > 0 {
			if err := db.Mdb.Select("id, sid, mid, play_list, play_from").Where("sid = ? AND db_id = ?", c.Id, dbId).
				Limit(1).Find(&s).Error; err == nil && s.Id > 0 {
				l = append(l, s)
				continue
			}
		}
		// 再使用名称生成的 mid 匹配
		if len(mIds) > 0 {
			if err := db.Mdb.Select("id, sid, mid, play_list, play_from").Where("sid = ? AND mid IN ?", c.Id, mIds).
				Limit(1).Find(&s).Error; err == nil && s.Id > 0 {
				l = append(l, s)
			}
		}
	}
	return l
}

// ============================ 数据处理 ==================================================

// 批量热度匹配结果状态
const (
	FilmHitsUpdated   = "updated"   // 名称精确命中
	FilmHitsSimilar   = "similar"   // 模糊命中, 名称与输入略有差异
	FilmHitsAmbiguous = "ambiguous" // 模糊匹配到多个候选, 未做修改
	FilmHitsMissing   = "missing"   // 未匹配到影片
)

// FilmHitsResult 单个名称的批量热度处理结果
type FilmHitsResult struct {
	Name    string   `json:"name"`              // 输入的名称
	Status  string   `json:"status"`            // 处理状态
	Count   int      `json:"count"`             // 更新成功的影片数量
	Hits    int64    `json:"hits"`              // 更新后的热度
	Matches []string `json:"matches,omitempty"` // 实际命中的影片名称, 候选冲突时为候选列表
}

// BatchUpdateFilmHits 按影片名称批量调整热度。add 为 true 时在原有热度上累加,
// 否则直接设为 hits; refresh 为 true 时把 search 表的更新时间刷新为 now,
// 使影片进入按周期统计的热播榜。热度同时写入详情表与检索表, 榜单读取的是检索表。
func BatchUpdateFilmHits(names []string, hits int64, add, refresh bool, now int64) ([]FilmHitsResult, error) {
	results := make([]FilmHitsResult, 0, len(names))
	err := db.Mdb.Transaction(func(tx *gorm.DB) error {
		for _, name := range names {
			var films []MovieDetail
			if err := tx.Select("id, mid, name, hits").Where("name = ?", name).Find(&films).Error; err != nil {
				return err
			}
			status := FilmHitsUpdated
			// 没有精确命中时退回模糊匹配, 只在唯一命中时采用, 避免误改同系列影片
			if len(films) == 0 {
				if err := tx.Select("id, mid, name, hits").Where("name LIKE ?", likeKeyword(name)).Limit(6).Find(&films).Error; err != nil {
					return err
				}
				status = FilmHitsSimilar
			}
			if len(films) == 0 {
				results = append(results, FilmHitsResult{Name: name, Status: FilmHitsMissing})
				continue
			}
			if status == FilmHitsSimilar && len(films) > 1 {
				candidates := make([]string, 0, len(films))
				for _, f := range films {
					candidates = append(candidates, f.Name)
				}
				results = append(results, FilmHitsResult{Name: name, Status: FilmHitsAmbiguous, Matches: candidates})
				continue
			}
			result := FilmHitsResult{Name: name, Status: status, Count: len(films)}
			for _, film := range films {
				value := hits
				if add {
					value += film.Hits
				}
				if err := tx.Model(&MovieDetail{}).Where("id = ?", film.Id).Update("hits", value).Error; err != nil {
					return err
				}
				search := map[string]any{"hits": value}
				if refresh {
					search["update_stamp"] = now
				}
				if err := tx.Model(&SearchInfo{}).Where("mid = ?", film.Mid).Updates(search).Error; err != nil {
					return err
				}
				result.Hits = value
				if status == FilmHitsSimilar {
					result.Matches = append(result.Matches, film.Name)
				}
			}
			results = append(results, result)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return results, nil
}

var releaseYearPattern = regexp.MustCompile(`[1-9][0-9]{3}`)

// ConvertSearchInfo 将detail信息处理成 searchInfo
func ConvertSearchInfo(m MovieDetail) SearchInfo {
	score, _ := strconv.ParseFloat(m.DbScore, 64)
	stamp, _ := time.ParseInLocation(time.DateTime, m.UpdateTime, time.Local)
	// detail中的年份信息并不准确, 因此采用 ReleaseDate中的年份
	year, err := strconv.ParseInt(releaseYearPattern.FindString(m.ReleaseDate), 10, 64)
	if err != nil {
		year = 0
	}
	return SearchInfo{
		Mid:         m.Mid,
		Cid:         m.Cid,
		Pid:         m.Pid,
		Name:        m.Name,
		SubTitle:    m.SubTitle,
		CName:       m.CName,
		ClassTag:    m.ClassTag,
		Area:        m.Area,
		Language:    m.Language,
		Year:        year,
		Initial:     m.Initial,
		Score:       score,
		Hits:        m.Hits,
		UpdateStamp: stamp.Unix(),
		State:       m.State,
		Remarks:     m.Remarks,
		// ReleaseDate 部分影片缺失该参数, 所以使用添加时间作为上映时间排序
		ReleaseStamp: m.AddTime,
	}
}

// ConvertBasicInfo 将Detail信息转化为basic信息
func ConvertBasicInfo(m MovieDetail) MovieBasicInfo {
	score, _ := strconv.ParseFloat(m.DbScore, 64)
	return MovieBasicInfo{Id: m.Mid, Cid: m.Cid, Pid: m.Pid, Name: m.Name, SubTitle: m.SubTitle,
		CName: m.CName, State: m.State, Picture: m.Picture, Actor: m.Actor, Director: m.Director, Blurb: m.Content,
		Remarks: m.Remarks, Area: m.Area, Year: m.Year, Score: score, Hits: m.Hits}
}

/*
	对附属播放源入库时的name|dbID进行处理,保证唯一性
1. 去除name中的所有空格
2. 去除name中含有的别名～.*～
3. 去除name首尾的标点符号
4. 将处理完成后的name转化为hash值作为存储时的key
*/
// GenerateHashKey 存储播放源信息时对影片名称进行处理-生成id, 提高各站点间同一影片的匹配度
func GenerateHashKey[K string | ~int | int64](key K) string {
	mName := fmt.Sprint(key)
	//1. 去除name中的所有空格
	mName = regexp.MustCompile(`\s`).ReplaceAllString(mName, "")
	//2. 添加常用的名称标准化替换规则
	rules := []string{
		// 中文季数标签统一
		"season", "s", "第", "s", "季", "", "期", "", "画", "",
		// --- 3. 剧场版标准化 ---
		"剧场版", "ovo", "映画", "ovo", "电影版", "ovo", "The Movie", "ovo", "Movie", "ovo", "(Movie)", "ovo", "〔映画〕", "ovo",
		// 特殊数学符号 (用户常用来代替数字，如 ∬ 代表 2)
		"Ⅰ", "1", "Ⅱ", "2", "Ⅲ", "3",
		"∫", "1", "∬", "2", "∮", "3", "Ⅳ", "4", "Ⅴ", "5", "Ⅵ", "6", "Ⅶ", "7", "Ⅷ", "8", "Ⅸ", "9", "Ⅹ", "10", // 用户可能用积分号代表季数
		"一", "1", "二", "2", "三", "3", "四", "4", "五", "5", "六", "6", "七", "7", "八", "8", "九", "9",
		// 移除或替换无意义的装饰符号，这些符号在搜索中通常不仅无用还会阻碍匹配
		"★", "", "☆", "", "◆", "", "◇", "", "●", "", "○", "",
		"【", "", "】", "", "〖", "", "〗", "", "〔", "", "〕", "",
		"「", "", "」", "", "『", "", "』", "",
		"|", "", "｜", "", // 竖线分隔符
		"~", "", "～", "", // 波浪号
		"...", "", "……", "", // 省略号
		"!", "", "！", "", "?", "", "？", "",
		"(", "", ")", "", "（", "", "）", "",
		"[", "", "]", "", "［", "", "］", "",
		"{", "", "}", "", "｛", "", "｝", "",
		"＆", "&", "＋", "+",
		"-", "", "－", "", "—", "", "–", "", // 策略：通常移除所有标点，让 "A-B" 变成 "AB"
		"_", "", "＿", "",
		".", "", "．", "", "。", "",
		",", "", "，", "",
		":", "", "：", "",
		";", "", "；", "",
		"'", "", "’", "", "\"", "", "“", "", "”", "",
		"`", "", "｀", "",
	}
	mName = strings.NewReplacer(rules...).Replace(mName)
	//3. 去除name首尾的标点符号
	mName = regexp.MustCompile(`^[[:punct:]]+|[[:punct:]]+$`).ReplaceAllString(mName, "")
	//4. 将处理完成后的name转化为hash值作为存储时的key
	h := fnv.New32a()
	_, err := h.Write([]byte(mName))
	if err != nil {
		return ""
	}
	return fmt.Sprint(h.Sum32())
}
