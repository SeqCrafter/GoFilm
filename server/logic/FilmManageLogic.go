package logic

import (
	"encoding/json"
	"errors"
	"server/model/system"
	"server/plugin/db"
	"server/plugin/spider"
	"strconv"
)

const FilmBatchMaxIDs = 500

type FilmBatchRequest struct {
	Mids   []int64 `json:"mids"`
	Action string  `json:"action"`
}

// 兼容十进制字符串与旧式 JSON 整数，全程不经过浮点转换。
func (r *FilmBatchRequest) UnmarshalJSON(data []byte) error {
	var raw struct {
		Mids   []json.RawMessage `json:"mids"`
		Action string            `json:"action"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	r.Action = raw.Action
	r.Mids = make([]int64, 0, len(raw.Mids))
	for _, value := range raw.Mids {
		text := string(value)
		if len(value) > 0 && value[0] == '"' {
			if err := json.Unmarshal(value, &text); err != nil {
				return err
			}
		}
		mid, err := strconv.ParseInt(text, 10, 64)
		if err != nil || mid <= 0 {
			return errors.New("影片 ID 无效")
		}
		r.Mids = append(r.Mids, mid)
	}
	return nil
}

func BatchManagedFilms(req FilmBatchRequest) error {
	if len(req.Mids) == 0 || len(req.Mids) > FilmBatchMaxIDs {
		return errors.New("一次请选择 1 - 500 部影片")
	}
	if req.Action != "delete" && req.Action != "reset_hits" && req.Action != "add_hits" {
		return errors.New("批量操作参数异常")
	}
	mids := make([]int64, 0, len(req.Mids))
	seen := make(map[int64]bool)
	for _, mid := range req.Mids {
		if mid <= 0 {
			return errors.New("影片 ID 无效")
		}
		if !seen[mid] {
			seen[mid] = true
			mids = append(mids, mid)
		}
	}
	if err := system.BatchManagedFilms(db.Mdb, mids, req.Action); err != nil {
		return err
	}
	spider.ClearCache()
	return nil
}

type FilmSourceOption struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type ManagedFilmDetail struct {
	Film       system.FilmValues   `json:"film"`
	Sources    []FilmSourceOption  `json:"sources"`
	Categories system.CategoryTree `json:"categories"`
}

func GetManagedFilm(mid int64) (ManagedFilmDetail, error) {
	result := ManagedFilmDetail{Sources: []FilmSourceOption{}, Categories: system.GetCategoryTree()}
	var movie system.MovieDetail
	// 读取数据库原值，不能替换本地海报或合并附站线路后再回写。
	if err := db.Mdb.Where("mid = ?", mid).First(&movie).Error; err != nil {
		return result, err
	}
	result.Film = system.FilmValues(movie)
	for _, s := range system.GetCollectSourceList() {
		result.Sources = append(result.Sources, FilmSourceOption{ID: s.Id, Name: s.Name})
	}
	return result, nil
}

func SaveManagedFilm(film system.FilmValues) (system.FilmValues, error) {
	movie, err := system.UpdateManagedFilm(db.Mdb, system.MovieDetail(film), system.GetCategoryTree(), system.GetCollectSourceList())
	if err == nil {
		spider.ClearCache()
	}
	return system.FilmValues(movie), err
}
