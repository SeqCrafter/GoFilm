package logic_test

import (
	"encoding/json"
	"net/http"
	"server/config"
	"server/logic"
	"server/model/system"
	"server/plugin/db"
	"server/router"
	"strings"
	"testing"
)

func TestLargeMovieIDActivityRoundTrip(t *testing.T) {
	setupActivityTestDB(t)
	const mid int64 = 648699567637856689
	const id = "648699567637856689"
	movie := system.MovieDetail{Mid: mid, Name: "大ID影片", PlayList: system.MoviePlayList{{{Episode: "第一集", Link: "https://example.invalid/1"}}}}
	if err := db.Mdb.Create(&movie).Error; err != nil {
		t.Fatal(err)
	}
	token := managedToken(t, 11)
	admin := seedManagedAdmin(t, 21)
	r := router.SetupRouter()
	for _, value := range []string{`"` + id + `"`, id} {
		for _, endpoint := range []struct{ path, body string }{
			{"/api/user/comments", `{"mid":` + value + `,"episode":0,"content":"好看"}`},
			{"/api/user/favorites", `{"mid":` + value + `,"favorite":true}`},
			{"/api/user/history", `{"mid":` + value + `,"sourceId":"default","episodeIndex":0,"progress":2,"duration":10}`},
		} {
			w, response := managedCall(t, r, http.MethodPost, endpoint.path, token, endpoint.body)
			if w.Code != http.StatusOK || response.Code != system.SUCCESS {
				t.Fatalf("%s: %s", endpoint.path, w.Body.String())
			}
			if endpoint.path == "/api/user/history" && !strings.Contains(w.Body.String(), `"mid":"`+id+`"`) {
				t.Fatalf("history output lost precision: %s", w.Body.String())
			}
		}
	}
	var favorite system.Favorite
	var history system.WatchHistory
	var comment system.Comment
	if err := db.Mdb.First(&favorite, "mid = ?", mid).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Mdb.First(&history, "mid = ?", mid).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Mdb.First(&comment, "mid = ?", mid).Error; err != nil {
		t.Fatal(err)
	}
	if favorite.Mid != mid || history.Mid != mid || comment.Mid != mid {
		t.Fatal("database int64 ID changed")
	}
	for _, endpoint := range []struct{ path, token string }{
		{"/api/user/favorites", token},
		{"/api/user/history", token},
		{"/api/user/history/find?mid=" + id, token},
		{"/api/manage/comments/list?mid=" + id, admin},
	} {
		w, response := managedCall(t, r, http.MethodGet, endpoint.path, endpoint.token, "")
		if response.Code != 0 || !strings.Contains(w.Body.String(), `"mid":"`+id+`"`) {
			t.Fatalf("%s: %s", endpoint.path, w.Body.String())
		}
		if strings.Contains(endpoint.path, "/manage/") && !strings.Contains(w.Body.String(), `"movieName":"大ID影片"`) {
			t.Fatalf("embedded comment lost management fields: %s", w.Body.String())
		}
		if !strings.Contains(endpoint.path, "/manage/") && !strings.Contains(w.Body.String(), `"id":"`+id+`"`) {
			t.Fatalf("nested movie id missing: %s", w.Body.String())
		}
	}
	for _, value := range []string{`"` + id + `"`, id} {
		_, response := managedCall(t, r, http.MethodPost, "/api/user/history/delete", token, `{"mid":`+value+`}`)
		if response.Code != 0 {
			t.Fatalf("history delete rejected %s", value)
		}
	}
	if item, err := logic.AL.FindHistory(11, mid); err != nil || item != nil {
		t.Fatalf("history was not deleted: %+v %v", item, err)
	}
}

func TestMovieIDBannerPersistenceAndCache(t *testing.T) {
	setupActivityTestDB(t)
	if err := db.Mdb.AutoMigrate(&system.SysConfig{}); err != nil {
		t.Fatal(err)
	}
	const id = "648699567637856689"
	const mid int64 = 648699567637856689
	admin := seedManagedAdmin(t, 21)
	r := router.SetupRouter()
	for _, value := range []string{`"` + id + `"`, id} {
		w, response := managedCall(t, r, http.MethodPost, "/api/manage/banner/add", admin, `{"mid":`+value+`,"name":"影片","year":2026}`)
		if response.Code != 0 {
			t.Fatal(w.Body.String())
		}
	}
	banners := system.GetBanners()
	if len(banners) != 2 || banners[0].Mid != mid || banners[1].Mid != mid {
		t.Fatalf("banner int64 storage changed: %+v", banners)
	}
	stored := system.KVGet(config.BannersKey)
	if !strings.Contains(stored, `"mid":`+id) || strings.Contains(stored, `"mid":"`) {
		t.Fatalf("banner storage representation changed: %s", stored)
	}
	w, response := managedCall(t, r, http.MethodGet, "/api/manage/banner/list", admin, "")
	if response.Code != 0 || !strings.Contains(w.Body.String(), `"mid":"`+id+`"`) {
		t.Fatalf("banner response lost precision: %s", w.Body.String())
	}

	// 旧版首页缓存是数字ID，升级后必须重建，不能先解为float64再转字符串。
	if err := system.KVSet("cache.index", `{"trending":[{"id":`+id+`}]}`, 0); err != nil {
		t.Fatal(err)
	}
	if system.GetCacheData(config.IndexCacheKey) != nil {
		t.Fatal("old numeric-ID cache was reused")
	}
	system.DataCache(config.IndexCacheKey, map[string]any{
		"trending": []system.MovieBasicInfo{{Id: mid}},
		"rank":     []system.SearchInfo{{Mid: mid}},
		"topics":   []system.TopicVo{{Mids: []int64{mid}}},
		"banners":  banners,
	})
	cached := system.GetCacheData(config.IndexCacheKey)
	data, err := json.Marshal(cached)
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{`"id":"` + id + `"`, `"mid":"` + id + `"`, `"mids":["` + id + `"]`} {
		if !strings.Contains(string(data), field) {
			t.Fatalf("cache round-trip lost ID: %s", data)
		}
	}
	system.RemoveCache(config.IndexCacheKey)
	if system.GetCacheData(config.IndexCacheKey) != nil {
		t.Fatal("cache invalidation failed")
	}
}
