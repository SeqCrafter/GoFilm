package system

import (
	"bytes"
	"log"
	"strings"
	"testing"

	"server/plugin/db"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestCollectRepeatedFilmsWithSharedSearchTags(t *testing.T) {
	setupFilmManageDB(t)
	if err := db.Mdb.AutoMigrate(&SearchTag{}); err != nil {
		t.Fatal(err)
	}

	first := testFilm(1, "影片一", "source")
	first.ClassTag, first.Area, first.Language = "剧情", "中国大陆", "汉语普通话"
	if err := UpsertMovieDetails([]MovieDetail{first}); err != nil {
		t.Fatal(err)
	}
	first.Remarks = "更新至第二集"
	second := testFilm(2, "影片二", "source")
	second.ClassTag, second.Area, second.Language = first.ClassTag, first.Area, first.Language
	for i := 0; i < 2; i++ {
		if err := UpsertMovieDetails([]MovieDetail{first, second}); err != nil {
			t.Fatalf("第 %d 次重复采集失败：%v", i+1, err)
		}
	}

	var tags []SearchTag
	if err := db.Mdb.Order("kind").Find(&tags).Error; err != nil {
		t.Fatal(err)
	}
	if len(tags) != 3 {
		t.Fatalf("应保存三个共享标签，实际为 %+v", tags)
	}
	for _, tag := range tags {
		if tag.Score != 2 || tag.Name != tag.Value {
			t.Fatalf("标签应按新增影片累加，重采不应重复计数：%+v", tag)
		}
	}
	for _, model := range []any{&MovieDetail{}, &SearchInfo{}} {
		var count int64
		if err := db.Mdb.Model(model).Count(&count).Error; err != nil {
			t.Fatal(err)
		}
		if count != 2 {
			t.Fatalf("%T 重复采集后应仍为两条记录，实际为 %d", model, count)
		}
	}
	if got := loadTestFilm(t, first.Mid); got.Remarks != first.Remarks || got.Revision != 3 {
		t.Fatalf("已有影片未正确更新：%+v", got)
	}
}

func TestAddSearchTagScoreQualifiesPostgresColumn(t *testing.T) {
	var queries bytes.Buffer
	database, err := gorm.Open(postgres.Open("host=127.0.0.1 sslmode=disable"), &gorm.Config{
		DryRun:                 true,
		DisableAutomaticPing:   true,
		SkipDefaultTransaction: true,
		Logger:                 logger.New(log.New(&queries, "", 0), logger.Config{LogLevel: logger.Info}),
	})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := database.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })

	if err := addSearchTagScoreDB(database, 1, "Area", "中国大陆"); err != nil {
		t.Fatal(err)
	}
	if want := `"score"="search_tags"."score" + 1`; !strings.Contains(queries.String(), want) {
		t.Fatalf("冲突更新应使用目标表的分值 %s，实际 SQL：%s", want, queries.String())
	}
}
