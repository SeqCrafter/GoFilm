package system

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"server/plugin/db"
)

func setupFilmManageDB(t *testing.T) {
	t.Helper()
	setupSourceMigrationDB(t)
	if err := InitFilmManage(db.Mdb); err != nil {
		t.Fatal(err)
	}
}

func filmTestTree() CategoryTree {
	return CategoryTree{Category: &Category{Id: 0}, Children: []*CategoryTree{{Category: &Category{Id: 1, Name: "root"}, Children: []*CategoryTree{{Category: &Category{Id: 2, Pid: 1, Name: "分类"}}}}}}
}

func testFilm(mid int64, name, source string) MovieDetail {
	return MovieDetail{Mid: mid, Name: name, SourceID: source, Cid: 2, Pid: 1, CName: "分类", Year: "2026", PlayFrom: FromList{"a", "jlplayer"}, PlayList: MoviePlayList{{{Episode: "1", Link: "https://example.invalid/one.m3u8"}}, {{Episode: "1", Link: "https://example.invalid/watch/one"}, {Episode: "2", Link: "https://example.invalid/watch/two"}}}}
}

func loadTestFilm(t *testing.T, mid int64) MovieDetail {
	t.Helper()
	var m MovieDetail
	if err := db.Mdb.Where("mid = ?", mid).First(&m).Error; err != nil {
		t.Fatal(err)
	}
	return m
}

func TestFilmManageInitializationPreservesHistoricalRows(t *testing.T) {
	setupSourceMigrationDB(t)
	m := testFilm(205, "历史影片", "")
	if err := db.Mdb.Create(&m).Error; err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := InitFilmManage(db.Mdb); err != nil {
			t.Fatal(err)
		}
	}
	got := loadTestFilm(t, m.Mid)
	if got.SourceID != "" || got.Revision != 0 || got.Name != m.Name || len(got.PlayList) != 2 {
		t.Fatal("初始化修改了历史影片", got)
	}
}

func TestFilmRawUpdateClearingSearchAndLargeIDs(t *testing.T) {
	setupFilmManageDB(t)
	const mid = int64(9007199254740993)
	m := testFilm(mid, "Original", "old-deleted-site")
	m.Actor, m.Picture, m.Hits = strings.Repeat("Actor", 100), "https://example.invalid/raw.jpg", 99
	m.DbId, m.AddTime = 9007199254740994, 123
	if err := UpsertMovieDetails([]MovieDetail{m}); err != nil {
		t.Fatal(err)
	}
	m = loadTestFilm(t, mid)
	blocked := SearchInfo{Mid: mid, Name: "blocked"}
	if err := db.Mdb.Create(&blocked).Error; err != nil {
		t.Fatal(err)
	}
	db.Mdb.Delete(&blocked)
	m.Name, m.Actor = "Edited", strings.Repeat("演员", 300)
	m.Hits, m.DbId, m.AddTime = 0, 0, 0
	m.Year, m.ReleaseDate = "1999", "2025-01-01"
	m.Remarks, m.Content, m.Picture, m.Pid, m.CName = "", "", "", 999, "fake"
	updated, err := UpdateManagedFilm(db.Mdb, m, filmTestTree(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Pid != 1 || updated.CName != "分类" || updated.Actor != m.Actor || updated.Hits != 0 || updated.Picture != "" {
		t.Fatal(updated)
	}
	var search []SearchInfo
	db.Mdb.Unscoped().Where("mid = ?", mid).Order("id").Find(&search)
	if len(search) != 2 || !search[1].DeletedAt.Valid {
		t.Fatalf("屏蔽状态丢失 %+v", search)
	}
	for _, s := range search {
		if s.Name != "Edited" || s.Year != 1999 || s.Hits != 0 {
			t.Fatal(s)
		}
	}
	if _, err = UpdateManagedFilm(db.Mdb, m, filmTestTree(), nil); !errors.Is(err, ErrFilmConflict) {
		t.Fatalf("未拒绝旧版本: %v", err)
	}
	b, err := json.Marshal(FilmValues(updated))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"mid":"9007199254740993"`) || !strings.Contains(string(b), `"cid":"2"`) {
		t.Fatal(string(b))
	}
	var decoded FilmValues
	if err = json.Unmarshal(b, &decoded); err != nil || decoded.Mid != mid {
		t.Fatal(decoded.Mid, err)
	}
	b = []byte(strings.Replace(string(b), `"hits":"0"`, `"hits":0`, 1))
	if json.Unmarshal(b, &decoded) == nil {
		t.Fatal("接受了非字符串整数")
	}
	updated.SourceID = "missing"
	if _, err = UpdateManagedFilm(db.Mdb, updated, filmTestTree(), nil); err == nil {
		t.Fatal("接受了未知来源")
	}
	updated.SourceID, updated.PlayList, updated.PlayFrom = "", nil, nil
	updated.DownloadList, updated.DownFrom = nil, ""
	if _, err = UpdateManagedFilm(db.Mdb, updated, filmTestTree(), nil); err != nil {
		t.Fatal(err)
	}
}

func TestFilmCollectPreservesUnknownRejectsSourceConflict(t *testing.T) {
	setupFilmManageDB(t)
	if err := UpsertMovieDetails([]MovieDetail{testFilm(1, "Historical", ""), testFilm(2, "Known", "first")}); err != nil {
		t.Fatal(err)
	}
	incoming := testFilm(1, "renamed", "first")
	incoming.Remarks = "new"
	if err := UpsertMovieDetails([]MovieDetail{incoming}); err != nil {
		t.Fatal(err)
	}
	if m := loadTestFilm(t, 1); m.SourceID != "" || m.Name != "Historical" || m.Remarks != "new" || m.Revision != 2 {
		t.Fatal(m)
	}
	if err := UpsertMovieDetails([]MovieDetail{testFilm(2, "bad", "second")}); err == nil {
		t.Fatal("接受了不同来源的 ID 冲突")
	}
	m := loadTestFilm(t, 1)
	m.SourceID = "first"
	m, err := UpdateManagedFilm(db.Mdb, m, filmTestTree(), []FilmSource{{Id: "first"}})
	if err != nil || m.SourceID != "first" {
		t.Fatal(m, err)
	}
	var count int64
	db.Mdb.Model(&MovieDetail{}).Count(&count)
	if count != 2 {
		t.Fatal("同一 ID 重采生成了重复影片")
	}
}
