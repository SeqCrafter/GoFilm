package system

import (
	"server/plugin/db"
	"testing"
)

func TestBatchManagedFilms(t *testing.T) {
	setupFilmManageDB(t)
	const mid = int64(9007199254740993)
	first, second := testFilm(mid, "同名", "site"), testFilm(2, "同名", "site")
	first.Hits, second.Hits = 5, 10
	if err := UpsertMovieDetails([]MovieDetail{first, second}); err != nil {
		t.Fatal(err)
	}
	before := loadTestFilm(t, mid)
	if err := BatchManagedFilms(db.Mdb, []int64{mid}, "add_hits"); err != nil {
		t.Fatal(err)
	}
	got := loadTestFilm(t, mid)
	if got.Hits != 6 || got.Revision != before.Revision+1 || loadTestFilm(t, 2).Hits != 10 {
		t.Fatal("未精确更新所选影片", got)
	}
	var search SearchInfo
	if err := db.Mdb.Where("mid = ?", mid).First(&search).Error; err != nil {
		t.Fatal(err)
	}
	if search.Hits != 6 {
		t.Fatal("检索热度未同步")
	}
	if err := BatchManagedFilms(db.Mdb, []int64{mid, 2}, "reset_hits"); err != nil {
		t.Fatal(err)
	}
	if loadTestFilm(t, mid).Hits != 0 || loadTestFilm(t, 2).Hits != 0 {
		t.Fatal("归零失败")
	}
	if err := BatchManagedFilms(db.Mdb, []int64{mid, 999}, "add_hits"); err == nil {
		t.Fatal("不存在的影片应拒绝整批操作")
	}
	if loadTestFilm(t, mid).Hits != 0 {
		t.Fatal("整批操作未回滚")
	}
	if err := BatchManagedFilms(db.Mdb, []int64{mid}, "delete"); err != nil {
		t.Fatal(err)
	}
	var count int64
	db.Mdb.Model(&SearchInfo{}).Where("mid = ?", mid).Count(&count)
	if count != 0 {
		t.Fatal("检索行未删除")
	}
	db.Mdb.Unscoped().Model(&SearchInfo{}).Where("mid = ?", mid).Count(&count)
	if count != 1 || loadTestFilm(t, mid).Mid != mid {
		t.Fatal("未沿用软删除")
	}
	if err := BatchManagedFilms(db.Mdb, []int64{mid, 2}, "add_hits"); err == nil {
		t.Fatal("已删除影片应拒绝修改")
	}
	if loadTestFilm(t, 2).Hits != 0 {
		t.Fatal("误改其他影片")
	}
}
