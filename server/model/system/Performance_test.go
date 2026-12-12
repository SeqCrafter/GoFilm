package system

import (
	"server/plugin/db"
	"testing"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func BenchmarkFilmPaths(b *testing.B) {
	setupSourceMigrationDB(b)
	db.Mdb.Logger = logger.Discard
	if err := InitFilmManage(db.Mdb); err != nil {
		b.Fatal(err)
	}
	if err := db.Mdb.AutoMigrate(&SearchTag{}, &FileInfo{}); err != nil {
		b.Fatal(err)
	}
	if err := SaveCollectSourceList([]FilmSource{{Id: "main", Grade: MasterCollect, SyncPictures: true}}); err != nil {
		b.Fatal(err)
	}
	var movies []MovieDetail
	var ids []int64
	for i := int64(1); i <= 100; i++ {
		m := testFilm(i, "影片", "main")
		m.ClassTag, m.Area, m.Language = "动作,剧情", "中国", "国语"
		movies = append(movies, m)
		ids = append(ids, i)
	}
	if err := collectFilmDetails(db.Mdb, movies); err != nil {
		b.Fatal(err)
	}
	b.Run("Recollect100", func(b *testing.B) {
		for b.Loop() {
			if err := collectFilmDetails(db.Mdb, movies); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("List30", func(b *testing.B) {
		for b.Loop() {
			if len(GetBasicInfoByIds(ids[:30])) != 30 {
				b.Fatal("列表不完整")
			}
		}
	})
}

func TestListPicturesUseBoundedQueries(t *testing.T) {
	setupFilmManageDB(t)
	if err := db.Mdb.AutoMigrate(&FileInfo{}); err != nil {
		t.Fatal(err)
	}
	if err := SaveCollectSourceList([]FilmSource{{Id: "main", Grade: MasterCollect, SyncPictures: true}}); err != nil {
		t.Fatal(err)
	}
	const mid = int64(9007199254740993)
	other := testFilm(2, "无封面", "main")
	other.Picture = "remote"
	if err := collectFilmDetails(db.Mdb, []MovieDetail{testFilm(mid, "影片", "main"), other}); err != nil {
		t.Fatal(err)
	}
	files := []FileInfo{{RelevanceId: mid, Link: "first"}, {RelevanceId: mid, Link: "second"}}
	if err := db.Mdb.Create(&files).Error; err != nil {
		t.Fatal(err)
	}
	queries := 0
	if err := db.Mdb.Callback().Query().After("gorm:query").Register("test:list", func(*gorm.DB) { queries++ }); err != nil {
		t.Fatal(err)
	}
	got := GetBasicInfoByIds([]int64{2, mid, 3, mid})
	if queries != 3 || len(got) != 3 || got[0].Picture != "remote" || got[1].Id != mid || got[1].Picture != "first" || got[2].Id != mid {
		t.Fatalf("查询次数 %d，结果 %+v", queries, got)
	}
}

func TestCollectBatchDuplicateAndHiddenRows(t *testing.T) {
	setupFilmManageDB(t)
	if err := db.Mdb.AutoMigrate(&SearchTag{}); err != nil {
		t.Fatal(err)
	}
	first := testFilm(1, "原名", "main")
	first.Hits, first.Actor, first.ClassTag = 99, "演员", "动作, 剧情"
	duplicate := first
	duplicate.Name, duplicate.Hits, duplicate.Remarks = "改名", 0, "更新"
	second := first
	second.Mid = 2
	if err := collectFilmDetails(db.Mdb, []MovieDetail{first, duplicate, second}); err != nil {
		t.Fatal(err)
	}
	if err := db.Mdb.Where("mid = ?", 1).Delete(&SearchInfo{}).Error; err != nil {
		t.Fatal(err)
	}
	duplicate.Actor = ""
	duplicate.Remarks = "完结"
	if err := collectFilmDetails(db.Mdb, []MovieDetail{duplicate, second}); err != nil {
		t.Fatal(err)
	}
	got := loadTestFilm(t, 1)
	if got.Revision != 3 || got.Actor != "演员" || got.Hits != 99 || got.Name != "原名" || got.Remarks != "完结" {
		t.Fatal(got)
	}
	var rows []SearchInfo
	if err := db.Mdb.Unscoped().Where("mid = ?", 1).Find(&rows).Error; err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || !rows[0].DeletedAt.Valid || rows[0].Remarks != "完结" || rows[0].Hits != 99 {
		t.Fatal(rows)
	}
	var tags []SearchTag
	if err := db.Mdb.Find(&tags).Error; err != nil {
		t.Fatal(err)
	}
	if len(tags) != 2 || tags[0].Score != 2 || tags[1].Score != 2 {
		t.Fatal(tags)
	}
}

func TestCategoryTimeIndexUpgrade(t *testing.T) {
	setupSourceMigrationDB(t)
	migrator := db.Mdb.Migrator()
	for _, name := range []string{"idx_search_pid_time", "idx_search_cid_time"} {
		if err := migrator.DropIndex(&SearchInfo{}, name); err != nil {
			t.Fatal(err)
		}
	}
	CreateSearchTable()
	CreateSearchTable()
	for _, name := range []string{"idx_search_pid_time", "idx_search_cid_time"} {
		if !migrator.HasIndex(&SearchInfo{}, name) {
			t.Fatal(name)
		}
	}
}
