package logic_test

import (
	"encoding/json"
	"net/http"
	"server/logic"
	"server/model/system"
	"server/plugin/db"
	"server/router"
	"testing"
)

func TestDeleteManagedUser(t *testing.T) {
	setupActivityTestDB(t)
	adminToken := seedManagedAdmin(t, 21)
	memberToken := managedToken(t, 11)
	for _, model := range []any{&system.Comment{UserID: 11, Mid: 1001, Content: "test"}, &system.Favorite{UserID: 11, Mid: 1001}, &system.WatchHistory{UserID: 11, Mid: 1001}} {
		if err := db.Mdb.Create(model).Error; err != nil {
			t.Fatal(err)
		}
	}
	r := router.SetupRouter()
	_, resp := managedCall(t, r, http.MethodPost, "/api/manage/user/delete", adminToken, `{"id":21}`)
	if resp.Code == 0 {
		t.Fatal("允许删除自身")
	}
	for _, body := range []string{`{}`, `{"id":0}`, `{"id":999}`, `{"id":-1}`} {
		_, resp = managedCall(t, r, http.MethodPost, "/api/manage/user/delete", adminToken, body)
		if resp.Code == 0 {
			t.Fatal("接受无效用户", body)
		}
	}
	_, resp = managedCall(t, r, http.MethodPost, "/api/manage/user/delete", adminToken, `{"id":11}`)
	if resp.Code != 0 {
		t.Fatal(resp)
	}
	for _, model := range []any{&system.UserToken{}, &system.Comment{}, &system.Favorite{}, &system.WatchHistory{}} {
		var count int64
		if err := db.Mdb.Model(model).Where("user_id = ?", 11).Count(&count).Error; err != nil || count != 0 {
			t.Fatal("关联数据未清理", model, count, err)
		}
	}
	var user system.User
	if err := db.Mdb.First(&user, 11).Error; err == nil {
		t.Fatal("用户未删除")
	}
	if err := db.Mdb.First(&user, 12).Error; err != nil {
		t.Fatal("误删其他用户", err)
	}
	w, _ := managedCall(t, r, http.MethodGet, "/api/user/info", memberToken, "")
	if w.Code != http.StatusUnauthorized {
		t.Fatal("删除后凭证仍有效", w.Code)
	}
	if err := logic.DeleteManagedUser(12, 21); err == nil {
		t.Fatal("普通用户可以删除管理员")
	}
	seedManagedAdmin(t, 22)
	if err := logic.DeleteManagedUser(21, 22); err != nil {
		t.Fatal("无法删除其他管理员", err)
	}
}

func TestFilmBatchRequestIDs(t *testing.T) {
	for _, input := range []string{`{"mids":["9007199254740993",2],"action":"add_hits"}`, `{"mids":[9007199254740993,"2"],"action":"add_hits"}`} {
		var req logic.FilmBatchRequest
		if err := json.Unmarshal([]byte(input), &req); err != nil {
			t.Fatal(err)
		}
		if req.Mids[0] != 9007199254740993 || req.Mids[1] != 2 {
			t.Fatal("ID 精度丢失", req)
		}
	}
	for _, input := range []string{`{"mids":[0]}`, `{"mids":[null]}`, `{"mids":[1.5]}`, `{"mids":["9223372036854775808"]}`} {
		var req logic.FilmBatchRequest
		if err := json.Unmarshal([]byte(input), &req); err == nil {
			t.Fatal("接受无效 ID", input)
		}
	}
	for _, req := range []logic.FilmBatchRequest{{}, {Mids: []int64{1}, Action: "invalid"}, {Mids: make([]int64, 501), Action: "delete"}} {
		if err := logic.BatchManagedFilms(req); err == nil {
			t.Fatal("接受无效批量请求", req)
		}
	}
}
