package spider

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"server/model/system"
	"server/plugin/common/util"
	"server/plugin/db"
	"strconv"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func setupCollectDB(t *testing.T) {
	t.Helper()
	oldDB, oldDriver := db.Mdb, db.Driver
	connection, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "collect.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	db.Mdb, db.Driver = connection, "sqlite"
	if err := connection.AutoMigrate(&system.SysConfig{}, &system.SlaveMovieInfo{}, &system.MovieDetail{}, &system.SearchInfo{}); err != nil {
		t.Fatal(err)
	}
	if err := system.InitFilmManage(connection); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close(); db.Mdb, db.Driver = oldDB, oldDriver })
}

func TestCollectPageAndCategoryRequests(t *testing.T) {
	setupCollectDB(t)
	var pages []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("sample") != "keep" || q.Get("limit") != "1" {
			t.Errorf("lost base params: %s", r.URL)
		}
		if q.Get("ac") == "list" {
			fmt.Fprint(w, `{"code":1,"pagecount":2,"class":[{"type_id":1,"type_pid":0,"type_name":"电影"},{"type_id":101,"type_pid":1,"type_name":"动作片"}],"list":[]}`)
			return
		}
		if q.Get("ac") != "detail" {
			t.Errorf("wrong action: %s", r.URL)
		}
		pages = append(pages, q.Get("pg"))
		mid, _ := strconv.Atoi(q.Get("pg"))
		fmt.Fprintf(w, `{"code":1,"pagecount":2,"limit":1,"list":[{"vod_id":%d,"vod_douban_id":%d,"vod_name":"fixture-%d","vod_serial":0,"vod_score_num":"123","vod_play_from":"jlm3u8","vod_play_note":"","vod_play_url":"全集$https://example.invalid/%d/smart.m3u8"}]}`, mid, mid, mid, mid)
	}))
	defer server.Close()
	source := system.FilmSource{Id: "fixture", Uri: server.URL + "?sample=keep&limit=1", Grade: system.SlaveCollect}
	classes, err := GetRemoteClassList(&source)
	if err != nil || len(classes) != 2 || classes[1].TypePid != 1 {
		t.Fatalf("classes: %+v %v", classes, err)
	}
	if err := collectPages(&source, util.RequestInfo{Uri: source.Uri, Params: url.Values{"h": {"1"}, "ac": {"list"}}}); err != nil {
		t.Fatal(err)
	}
	if strings.Join(pages, ",") != "1,1,2" {
		t.Fatalf("wrong detail pagination: %v", pages)
	}
	var rows []system.SlaveMovieInfo
	if err := db.Mdb.Order("id").Find(&rows).Error; err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || len(rows[0].PlayFrom) != 1 || rows[0].PlayFrom[0] != "jlm3u8" {
		t.Fatalf("saved groups: %+v", rows)
	}
}

func TestCollectIDsBatchesAndSavesEveryFilm(t *testing.T) {
	setupCollectDB(t)
	var counts []int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		ids := strings.Split(q.Get("ids"), ",")
		counts = append(counts, len(ids))
		if q.Get("ac") != "detail" || q.Get("pg") != "1" {
			t.Errorf("request: %s", r.URL)
		}
		fmt.Fprint(w, `{"code":1,"pagecount":1,"list":[`)
		for i, id := range ids {
			if i > 0 {
				fmt.Fprint(w, ",")
			}
			fmt.Fprintf(w, `{"vod_id":%s,"vod_douban_id":%s,"type_id":101,"type_id_1":1,"type_name":"动作片","vod_name":"fixture-%s","vod_serial":0,"vod_play_from":"jlm3u8","vod_play_url":"全集$https://example.invalid/%s/smart.m3u8"}`, id, id, id, id)
		}
		fmt.Fprint(w, `]}`)
	}))
	defer server.Close()
	var ids []string
	for i := 1; i <= 101; i++ {
		ids = append(ids, strconv.Itoa(i))
	}
	collectFilmById(strings.Join(ids, ","), &system.FilmSource{Id: "fixture", Uri: server.URL, Grade: system.SlaveCollect})
	if fmt.Sprint(counts) != "[50 50 1]" {
		t.Fatalf("batches: %v", counts)
	}
	var count int64
	db.Mdb.Model(&system.SlaveMovieInfo{}).Count(&count)
	if count != 101 {
		t.Fatalf("only saved %d films", count)
	}
	if err := system.SaveCategoryTree(&system.CategoryTree{Category: &system.Category{Id: 0}, Children: []*system.CategoryTree{
		{Category: &system.Category{Id: 1, Name: "电影", Show: true}, Children: []*system.CategoryTree{
			{Category: &system.Category{Id: 101, Pid: 1, Name: "动作片", Show: true}},
		}},
	}}); err != nil {
		t.Fatal(err)
	}
	collectFilmById(strings.Join(ids, ","), &system.FilmSource{Id: "master", Uri: server.URL, Grade: system.MasterCollect})
	db.Mdb.Model(&system.MovieDetail{}).Count(&count)
	if count != 101 {
		t.Fatalf("master batch only saved %d films", count)
	}
	var collected system.MovieDetail
	if err := db.Mdb.Where("mid = ?", 1).First(&collected).Error; err != nil {
		t.Fatal(err)
	}
	if collected.SourceID != "master" || collected.Revision != 1 {
		t.Fatalf("missing collector provenance: %+v", collected)
	}
	// The ordinary page path assigns provenance too, preserving prior XML behavior.
	if err := collectFilmRefine(&system.FilmSource{Id: "master", Uri: server.URL, Grade: system.MasterCollect}, util.RequestInfo{Uri: server.URL, Params: url.Values{"ids": {"102"}, "pg": {"1"}}}); err != nil {
		t.Fatal(err)
	}
	var ordinary system.MovieDetail
	if err := db.Mdb.Where("mid = ?", 102).First(&ordinary).Error; err != nil {
		t.Fatal(err)
	}
	if ordinary.SourceID != "master" {
		t.Fatal("ordinary page missing source")
	}
}

func TestCollectResponseErrorsAndRemovedSourceRetry(t *testing.T) {
	setupCollectDB(t)
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		fmt.Fprint(w, `{"code":0,"msg":"bad parameter","pagecount":0,"list":[]}`)
	}))
	defer server.Close()
	r := util.RequestInfo{Uri: server.URL, Params: url.Values{}}
	spiderCore := &JsonCollect{}
	if _, err := spiderCore.GetPageCount(r); err == nil {
		t.Fatal("ignored API error")
	}
	if _, err := spiderCore.GetFilmDetail(r); err == nil {
		t.Fatal("ignored detail API error")
	}
	if err := CollectApiTest(system.FilmSource{Uri: server.URL}); err == nil {
		t.Fatal("test accepted API error")
	}
	before := requests
	SingleRecoverSpider(&system.FailureRecord{OriginId: "removed", Uri: server.URL, Hour: -1, Params: "pg=1"})
	if requests != before {
		t.Fatal("retried removed source")
	}
}
