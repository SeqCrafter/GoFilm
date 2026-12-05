package system

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrFilmConflict = errors.New("影片版本已过期，请重新加载后重试")

// 编辑和采集共用短事务写守卫，避免刚读取的版本在保存前被其他写入覆盖。
// SQLite 和 InnoDB 都通过先更新这一行取得写锁，不持锁发起网络请求。
type FilmWriteGuard struct {
	ID      int `gorm:"primaryKey"`
	Version int64
}

var filmWriteMutex sync.Mutex

func WithFilmWrite(database *gorm.DB, fn func(*gorm.DB) error) error {
	filmWriteMutex.Lock()
	defer filmWriteMutex.Unlock()
	return database.Transaction(func(tx *gorm.DB) error {
		r := tx.Model(&FilmWriteGuard{}).Where("id = 1").UpdateColumn("version", gorm.Expr("version + 1"))
		if r.Error != nil {
			return r.Error
		}
		if r.RowsAffected != 1 {
			return errors.New("影片写守卫尚未初始化")
		}
		return fn(tx)
	})
}

// 只初始化编辑需要的来源、版本及写守卫，不扫描片库或生成查重索引。
func InitFilmManage(database *gorm.DB) error {
	if err := database.AutoMigrate(&MovieDetail{}, &FilmWriteGuard{}); err != nil {
		return err
	}
	return database.Clauses(clause.OnConflict{DoNothing: true}).Create(&FilmWriteGuard{ID: 1}).Error
}

func syncFilmSearch(tx *gorm.DB, m MovieDetail) error {
	s := ConvertSearchInfo(m)
	s.Year, _ = strconv.ParseInt(m.Year, 10, 64)
	values := map[string]any{"cid": s.Cid, "pid": s.Pid, "name": s.Name, "sub_title": s.SubTitle, "c_name": s.CName, "class_tag": s.ClassTag, "area": s.Area, "language": s.Language, "year": s.Year, "initial": s.Initial, "score": s.Score, "hits": s.Hits, "update_stamp": s.UpdateStamp, "state": s.State, "remarks": s.Remarks, "release_stamp": s.ReleaseStamp, "updated_at": time.Now()}
	var count int64
	if err := tx.Unscoped().Model(&SearchInfo{}).Where("mid = ?", m.Mid).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		if err := tx.Create(&s).Error; err != nil {
			return err
		}
		if s.Pid > 0 && tx.Migrator().HasTable(&SearchTag{}) {
			for _, tag := range []struct{ kind, value string }{{"Plot", s.ClassTag}, {"Area", s.Area}, {"Language", s.Language}} {
				if err := handleSearchTagsDB(tx, s.Pid, tag.kind, tag.value); err != nil {
					return err
				}
			}
		}
		return nil
	}
	// 更新所有同 mid 的检索行，但不解除原有的软删除或分类屏蔽状态。
	return tx.Unscoped().Model(&SearchInfo{}).Where("mid = ?", m.Mid).Updates(values).Error
}

func collectFilmDetails(database *gorm.DB, movies []MovieDetail) error {
	for start := 0; start < len(movies); start += 200 {
		end := start + 200
		if end > len(movies) {
			end = len(movies)
		}
		if err := WithFilmWrite(database, func(tx *gorm.DB) error {
			for _, incoming := range movies[start:end] {
				var old MovieDetail
				err := tx.Where("mid = ?", incoming.Mid).First(&old).Error
				if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
					return err
				}
				if err == nil {
					if old.SourceID != "" && old.SourceID != incoming.SourceID {
						return errors.New("同一 mid 属于不同采集来源，拒绝覆盖")
					}
					// 保留原有采集更新字段策略，不推断历史来源，不覆盖手工修改的名称与分类。
					old.PlayList, old.PlayFrom, old.DownloadList = incoming.PlayList, incoming.PlayFrom, incoming.DownloadList
					old.Remarks, old.State, old.UpdateTime = incoming.Remarks, incoming.State, incoming.UpdateTime
					old.AddTime, old.DbScore = incoming.AddTime, incoming.DbScore
					// 热度只增不减: 源站热度恒为 0 时会清掉手动设置的热度, 仅当源站热度更高时才更新。
					if incoming.Hits > old.Hits {
						old.Hits = incoming.Hits
					}
					old.Picture, old.Content, old.ClassTag = incoming.Picture, incoming.Content, incoming.ClassTag
					incoming = old
				} else {
					incoming.Id, incoming.Revision = 0, 0
				}
				incoming.Revision++
				if err := tx.Save(&incoming).Error; err != nil {
					return err
				}
				if err := syncFilmSearch(tx, incoming); err != nil {
					return err
				}
			}
			return nil
		}); err != nil {
			return err
		}
	}
	return nil
}

// 管理 API 的整数以十进制字符串传输，避免大 ID 被 JavaScript 转为浮点数。
type FilmValues MovieDetail

var filmStringFields = []string{"id", "mid", "cid", "pid", "dbId", "hits", "addTime"}

func (v FilmValues) MarshalJSON() ([]byte, error) {
	b, err := json.Marshal(MovieDetail(v))
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err = json.Unmarshal(b, &fields); err != nil {
		return nil, err
	}
	m := MovieDetail(v)
	values := []int64{m.Id, m.Mid, m.Cid, m.Pid, m.DbId, m.Hits, m.AddTime}
	for i, key := range filmStringFields {
		fields[key], _ = json.Marshal(strconv.FormatInt(values[i], 10))
	}
	return json.Marshal(fields)
}

func (v *FilmValues) UnmarshalJSON(b []byte) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(b, &fields); err != nil {
		return err
	}
	// 编辑提交完整原值，缺字段时拒绝保存，避免意外清空未加载的资料。
	typ := reflect.TypeOf(MovieDetail{})
	for i := 0; i < typ.NumField(); i++ {
		key := strings.Split(typ.Field(i).Tag.Get("json"), ",")[0]
		if key == "-" {
			continue
		}
		raw, ok := fields[key]
		if !ok || (string(raw) == "null" && typ.Field(i).Type.Kind() != reflect.Slice) {
			return fmt.Errorf("缺少字段 %s", key)
		}
	}
	for i, key := range filmStringFields {
		var s string
		if err := json.Unmarshal(fields[key], &s); err != nil {
			return fmt.Errorf("%s 必须是十进制字符串", key)
		}
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return fmt.Errorf("%s 无效", key)
		}
		if i > 1 {
			fields[key] = json.RawMessage(strconv.FormatInt(n, 10))
		}
	}
	normalized, err := json.Marshal(fields)
	if err != nil {
		return err
	}
	var m MovieDetail
	if err = json.Unmarshal(normalized, &m); err != nil {
		return err
	}
	*v = FilmValues(m)
	return nil
}

func validateFilm(m *MovieDetail, old MovieDetail, tree CategoryTree, sources []FilmSource) error {
	if m.Id != old.Id || m.Mid != old.Mid || m.Revision != old.Revision {
		return ErrFilmConflict
	}
	if strings.TrimSpace(m.Name) == "" {
		return errors.New("影片名称不能为空")
	}
	if m.DbId < 0 || m.Hits < 0 || m.AddTime < 0 {
		return errors.New("豆瓣 ID、热度和添加时间戳必须为非负整数")
	}
	found := false
	var visit func(*CategoryTree, int64)
	visit = func(t *CategoryTree, top int64) {
		if t == nil || t.Category == nil {
			return
		}
		if t.Id != 0 && top == 0 {
			top = t.Id
		}
		if t.Id == m.Cid && t.Id != 0 {
			m.Pid, m.CName, found = top, t.Name, true
		}
		for _, child := range t.Children {
			visit(child, top)
		}
	}
	visit(&tree, 0)
	if !found {
		return errors.New("影片分类不存在")
	}
	if m.SourceID != "" && m.SourceID != old.SourceID {
		valid := false
		for _, s := range sources {
			valid = valid || s.Id == m.SourceID
		}
		if !valid {
			return errors.New("采集来源不存在")
		}
	}
	if len(m.PlayFrom) != len(m.PlayList) {
		return errors.New("播放来源与播放组数量不一致")
	}
	if m.DownFrom != "" && len(strings.Split(m.DownFrom, "$$$")) != len(m.DownloadList) {
		return errors.New("下载来源与下载组数量不一致")
	}
	for _, list := range []MoviePlayList{m.PlayList, m.DownloadList} {
		for _, group := range list {
			for _, item := range group {
				if !filmHTTPURL(item.Link) {
					return errors.New("资源地址仅允许 HTTP(S)")
				}
			}
		}
	}
	if m.Picture != "" && !filmHTTPURL(m.Picture) {
		return errors.New("海报地址仅允许 HTTP(S)")
	}
	return nil
}

// BatchManagedFilms 只处理明确选中的影片，整批操作失败时回滚。
// 删除沿用检索表软删除；热度同步详情和检索行，并递增编辑版本。
func BatchManagedFilms(database *gorm.DB, mids []int64, action string) error {
	return WithFilmWrite(database, func(tx *gorm.DB) error {
		var films []MovieDetail
		if err := tx.Where("mid IN ?", mids).Find(&films).Error; err != nil {
			return err
		}
		if len(films) != len(mids) {
			return errors.New("部分影片不存在，请刷新后重试")
		}
		var count int64
		if err := tx.Model(&SearchInfo{}).Where("mid IN ?", mids).Distinct("mid").Count(&count).Error; err != nil {
			return err
		}
		if count != int64(len(mids)) {
			return errors.New("部分影片已删除，请刷新后重试")
		}
		switch action {
		case "delete":
			return tx.Where("mid IN ?", mids).Delete(&SearchInfo{}).Error
		case "reset_hits", "add_hits":
			for _, film := range films {
				var hits int64
				if action == "add_hits" {
					if film.Hits == int64(^uint64(0)>>1) {
						return errors.New("影片热度已达上限")
					}
					hits = film.Hits + 1
				}
				if err := tx.Model(&MovieDetail{}).Where("mid = ?", film.Mid).
					Updates(map[string]any{"hits": hits, "revision": gorm.Expr("revision + 1")}).Error; err != nil {
					return err
				}
				// 包括屏蔽的检索行，避免分类恢复后回显旧热度，不解除软删除。
				if err := tx.Unscoped().Model(&SearchInfo{}).Where("mid = ?", film.Mid).Update("hits", hits).Error; err != nil {
					return err
				}
			}
			return nil
		default:
			return errors.New("批量操作参数异常")
		}
	})
}

func filmHTTPURL(s string) bool {
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != "" && u.User == nil
}

func UpdateManagedFilm(database *gorm.DB, m MovieDetail, tree CategoryTree, sources []FilmSource) (MovieDetail, error) {
	err := WithFilmWrite(database, func(tx *gorm.DB) error {
		var old MovieDetail
		if err := tx.Where("mid = ?", m.Mid).First(&old).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrFilmConflict
			}
			return err
		}
		if err := validateFilm(&m, old, tree, sources); err != nil {
			return err
		}
		m.Revision++
		if err := tx.Save(&m).Error; err != nil {
			return err
		}
		return syncFilmSearch(tx, m)
	})
	return m, err
}
