package controller

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"server/config"
	"server/model/system"
	"server/plugin/db"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestManagedFilmHTTPContract(t *testing.T) {
	oldDB, oldDriver := db.Mdb, db.Driver
	connection, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "manage.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	db.Mdb, db.Driver = connection, "sqlite"
	t.Cleanup(func() { _ = db.Close(); db.Mdb, db.Driver = oldDB, oldDriver })
	if err = connection.AutoMigrate(&system.SysConfig{}, &system.SearchInfo{}, &system.FileInfo{}); err != nil {
		t.Fatal(err)
	}
	if err = system.InitFilmManage(connection); err != nil {
		t.Fatal(err)
	}
	tree := system.CategoryTree{Category: &system.Category{Id: 0}, Children: []*system.CategoryTree{{Category: &system.Category{Id: 1, Name: "电影"}, Children: []*system.CategoryTree{{Category: &system.Category{Id: 2, Pid: 1, Name: "动作"}}}}}}
	if err = system.SaveCategoryTree(&tree); err != nil {
		t.Fatal(err)
	}
	if err = system.SaveCollectSourceList([]system.FilmSource{{Id: "site", Name: "来源"}}); err != nil {
		t.Fatal(err)
	}
	movies := []system.MovieDetail{{Mid: 9007199254740993, Name: "原值", Cid: 2, SourceID: "site", Picture: "https://example.invalid/raw.jpg"}, {Mid: 2, Name: "原值", Cid: 2, SourceID: "site"}}
	if err = system.UpsertMovieDetails(movies); err != nil {
		t.Fatal(err)
	}
	file := system.FileInfo{RelevanceId: movies[0].Mid, Link: "local.jpg", Fid: "local", Type: 0}
	if err = connection.Create(&file).Error; err != nil {
		t.Fatal(err)
	}
	router := gin.New()
	router.GET("/detail", ManagedFilmDetail)
	router.POST("/update", ManagedFilmUpdate)
	request := func(method, path, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)
		return w
	}
	raw := request(http.MethodGet, "/detail?id=9007199254740993", "")
	if raw.Code != 200 || !strings.Contains(raw.Body.String(), `"picture":"https://example.invalid/raw.jpg"`) || !strings.Contains(raw.Body.String(), `"mid":"9007199254740993"`) || !strings.Contains(raw.Body.String(), `"sources":[{"id":"site","name":"来源"}]`) {
		t.Fatal(raw.Code, raw.Body.String())
	}
	var response struct {
		Data struct {
			Film json.RawMessage `json:"film"`
		} `json:"data"`
	}
	if err = json.Unmarshal(raw.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	var values system.FilmValues
	if err = json.Unmarshal(response.Data.Film, &values); err != nil {
		t.Fatal(err)
	}
	if err = system.KVSet(config.IndexCacheKey, "cached", 0); err != nil {
		t.Fatal(err)
	}
	values.Remarks = "更新"
	body, err := json.Marshal(values)
	if err != nil {
		t.Fatal(err)
	}
	updated := request(http.MethodPost, "/update", string(body))
	if updated.Code != 200 {
		t.Fatal(updated.Code, updated.Body.String())
	}
	if system.KVExists(config.IndexCacheKey) {
		t.Fatal("cache not invalidated")
	}
	stale := request(http.MethodPost, "/update", string(body))
	if stale.Code != 409 || !strings.Contains(stale.Body.String(), `"code":-1`) {
		t.Fatal(stale.Code, stale.Body.String())
	}
}
