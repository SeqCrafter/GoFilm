package system

import (
	"errors"
	"path/filepath"
	"reflect"
	"server/config"
	"server/plugin/common/util"
	"server/plugin/db"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func setupSourceMigrationDB(t testing.TB) {
	t.Helper()
	oldDB, oldDriver := db.Mdb, db.Driver
	connection, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "sources.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	db.Mdb, db.Driver = connection, "sqlite"
	if err := connection.AutoMigrate(&SysConfig{}, &MovieDetail{}, &SlaveMovieInfo{}, &SearchInfo{}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close(); db.Mdb, db.Driver = oldDB, oldDriver })
}

func TestJuliangSourceMigrationPreservesDataAndID(t *testing.T) {
	setupSourceMigrationDB(t)
	old := []FilmSource{
		{Id: "old", Uri: "https://example.invalid/api", Grade: MasterCollect, State: true},
		{Id: "jl-slave", Uri: util.JuliangAPIURL, Grade: SlaveCollect},
		{Id: "jl-master", Uri: "https://api.juliang.live/api/provide/vod/?sample=keep%2Bme", Grade: MasterCollect, State: true, Interval: 2500, SyncPictures: true},
	}
	if err := SaveCollectSourceList(old); err != nil {
		t.Fatal(err)
	}
	for _, s := range old {
		if err := SaveCategoryMapping(CategoryMapping{SourceId: s.Id, Rules: []CategoryRule{{RemoteId: 101, LocalId: 7}}}); err != nil {
			t.Fatal(err)
		}
	}
	if err := KVSet(config.SiteConfigBasic, "untouched", 0); err != nil {
		t.Fatal(err)
	}
	if err := KVSet(config.FilmCrontabKey, "untouched tasks", 0); err != nil {
		t.Fatal(err)
	}
	movie := MovieDetail{Mid: 12, Name: "existing", PlayFrom: FromList{"old"}, PlayList: MoviePlayList{{{Episode: "1", Link: "https://example.invalid/old.m3u8"}}}}
	slave := SlaveMovieInfo{Sid: "old", Mid: "existing", PlayList: movie.PlayList}
	search := SearchInfo{Mid: 12, Name: "existing"}
	for _, row := range []any{&movie, &slave, &search} {
		if err := db.Mdb.Create(row).Error; err != nil {
			t.Fatal(err)
		}
	}
	// Compare persisted values, excluding differences from driver's time round-trip.
	db.Mdb.First(&movie)
	db.Mdb.First(&slave)
	db.Mdb.First(&search)
	mapping := *GetCategoryMapping("jl-master")
	if err := MigrateJuliangSource(); err != nil {
		t.Fatal(err)
	}
	got := GetCollectSourceList()
	if len(got) != 1 || got[0].Id != "jl-master" || got[0].Grade != MasterCollect || got[0].State || got[0].Interval != 2500 || !got[0].SyncPictures || got[0].Uri != util.JuliangAPIURL+"?sample=keep%2Bme" {
		t.Fatalf("migration source: %+v", got)
	}
	if GetCategoryMapping("old") != nil || GetCategoryMapping("jl-slave") != nil || !reflect.DeepEqual(*GetCategoryMapping("jl-master"), mapping) {
		t.Fatal("wrong mappings removed or retained")
	}
	var afterMovie MovieDetail
	var afterSlave SlaveMovieInfo
	var afterSearch SearchInfo
	db.Mdb.First(&afterMovie)
	db.Mdb.First(&afterSlave)
	db.Mdb.First(&afterSearch)
	if !reflect.DeepEqual(movie, afterMovie) || !reflect.DeepEqual(slave, afterSlave) || !reflect.DeepEqual(search, afterSearch) {
		t.Fatal("migration modified films")
	}
	if KVGet(config.SiteConfigBasic) != "untouched" || KVGet(config.FilmCrontabKey) != "untouched tasks" {
		t.Fatal("unrelated config changed")
	}
	// Later administrator edits (including deleting the entire list) must survive restart.
	ClearAllCollectSource()
	if err := MigrateJuliangSource(); err != nil {
		t.Fatal(err)
	}
	if len(GetCollectSourceList()) != 0 {
		t.Fatal("one-time migration reran")
	}
}

func TestJuliangSourceMigrationFreshAndRollback(t *testing.T) {
	setupSourceMigrationDB(t)
	if err := MigrateJuliangSource(); err != nil {
		t.Fatal(err)
	}
	s := GetCollectSourceList()
	if len(s) != 1 || s[0].Id == "" || s[0].Uri != util.JuliangAPIURL || s[0].State || s[0].Grade != MasterCollect {
		t.Fatalf("fresh defaults: %+v", s)
	}
	KVDel(juliangSourceMigrationKey)
	if err := SaveCollectSourceList([]FilmSource{{Id: "old", Uri: "https://example.invalid/api"}}); err != nil {
		t.Fatal(err)
	}
	if err := SaveCategoryMapping(CategoryMapping{SourceId: "old"}); err != nil {
		t.Fatal(err)
	}
	before := KVGet(config.FilmSourceListKey)
	if err := db.Mdb.Callback().Create().Before("gorm:create").Register("fail-migration-marker", func(tx *gorm.DB) {
		if row, ok := tx.Statement.Dest.(*SysConfig); ok && row.Key == juliangSourceMigrationKey {
			tx.AddError(errors.New("fixture marker write failure"))
		}
	}); err != nil {
		t.Fatal(err)
	}
	if err := MigrateJuliangSource(); err == nil {
		t.Fatal("expected failure")
	}
	_ = db.Mdb.Callback().Create().Remove("fail-migration-marker")
	if KVGet(config.FilmSourceListKey) != before || GetCategoryMapping("old") == nil || KVExists(juliangSourceMigrationKey) {
		t.Fatal("partial migration persisted")
	}
	if err := MigrateJuliangSource(); err != nil {
		t.Fatalf("retry: %v", err)
	}
}

func TestPlaybackSourceUpdatesAndLegacySlaveColumn(t *testing.T) {
	setupSourceMigrationDB(t)
	if err := InitFilmManage(db.Mdb); err != nil {
		t.Fatal(err)
	}
	movie := MovieDetail{Mid: 648699567637856689, Name: "fixture", PlayFrom: FromList{"jlplayer"}, PlayList: MoviePlayList{{{Episode: "1", Link: "https://example.invalid/player"}}}}
	if err := UpsertMovieDetails([]MovieDetail{movie}); err != nil {
		t.Fatal(err)
	}
	movie.PlayFrom = FromList{"jlm3u8"}
	movie.PlayList[0][0].Link = "https://example.invalid/smart.m3u8"
	if err := UpsertMovieDetails([]MovieDetail{movie}); err != nil {
		t.Fatal(err)
	}
	var stored MovieDetail
	db.Mdb.Where("mid = ?", movie.Mid).First(&stored)
	if !reflect.DeepEqual(stored.PlayFrom, movie.PlayFrom) || !reflect.DeepEqual(stored.PlayList, movie.PlayList) {
		t.Fatal("upsert left stale playback group identity")
	}
	slave := SlaveMovieInfo{Sid: "existing", Mid: "fixture", PlayList: movie.PlayList}
	if err := db.Mdb.Create(&slave).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Mdb.Migrator().DropColumn(&SlaveMovieInfo{}, "PlayFrom"); err != nil {
		t.Fatal(err)
	}
	CreateSlaveMovieInfoTable()
	if !db.Mdb.Migrator().HasColumn(&SlaveMovieInfo{}, "PlayFrom") {
		t.Fatal("missing legacy column upgrade")
	}
	var storedSlave SlaveMovieInfo
	db.Mdb.First(&storedSlave)
	if !reflect.DeepEqual(storedSlave.PlayList, slave.PlayList) || storedSlave.Sid != slave.Sid {
		t.Fatal("legacy schema upgrade lost playback data")
	}
}

func TestJuliangSourceMigrationRejectsCorruptConfig(t *testing.T) {
	setupSourceMigrationDB(t)
	if err := KVSet(config.FilmSourceListKey, "not json", 0); err != nil {
		t.Fatal(err)
	}
	if err := MigrateJuliangSource(); err == nil {
		t.Fatal("corrupt config overwritten")
	}
	if KVGet(config.FilmSourceListKey) != "not json" || KVExists(juliangSourceMigrationKey) {
		t.Fatal("corrupt config modified")
	}
}

func TestUpgradeJuliangDefaultOnlyOnce(t *testing.T) {
	setupSourceMigrationDB(t)
	if err := KVSet(juliangSourceMigrationKey, "done", 0); err != nil {
		t.Fatal(err)
	}
	sources := []FilmSource{
		{Id: "main", Name: "主站", Uri: legacyJuliangURL, Grade: MasterCollect, State: true, Interval: 3000, SyncPictures: true},
		{Id: "slave", Uri: legacyJuliangURL, Grade: SlaveCollect},
		{Id: "custom", Uri: "https://example.invalid/api", Grade: SlaveCollect},
	}
	if err := SaveCollectSourceList(sources); err != nil {
		t.Fatal(err)
	}
	if err := SaveCategoryMapping(CategoryMapping{SourceId: "slave"}); err != nil {
		t.Fatal(err)
	}
	if err := MigrateJuliangSource(); err != nil {
		t.Fatal(err)
	}
	sources[0].Uri = "https://api.juliang.live/api/provide/vod/from/jlplayer/at/json/"
	if !reflect.DeepEqual(GetCollectSourceList(), sources) || GetCategoryMapping("slave") == nil {
		t.Fatal("升级应只修改默认主站地址")
	}
	sources[0].Uri = legacyJuliangURL
	if err := SaveCollectSourceList(sources); err != nil {
		t.Fatal(err)
	}
	if err := MigrateJuliangSource(); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(GetCollectSourceList(), sources) {
		t.Fatal("管理员改回的线路不应再次被覆盖")
	}
}
