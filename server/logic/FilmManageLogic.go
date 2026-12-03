package logic

import (
	"server/model/system"
	"server/plugin/db"
	"server/plugin/spider"
)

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
