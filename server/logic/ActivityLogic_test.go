package logic_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"server/logic"
	"server/model/system"
	"server/plugin/db"
	"server/router"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

func setupActivityTestDB(t *testing.T) {
	t.Helper()
	if db.Mdb != nil {
		_ = db.Close()
	}
	connection, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "activity.db")), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{SingularTable: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	db.Mdb = connection
	db.Driver = "sqlite"
	if err := db.Mdb.AutoMigrate(&system.User{}, &system.UserToken{}, &system.MovieDetail{}, &system.Comment{}, &system.Favorite{}, &system.WatchHistory{}, &system.SysConfig{}, &system.SlaveMovieInfo{}); err != nil {
		t.Fatal(err)
	}
	movie := system.MovieDetail{
		Mid: 1001, Name: "测试影片", CName: "电影", PlayList: system.MoviePlayList{{
			{Episode: "第一集", Link: "https://example.invalid/1"},
			{Episode: "第二集", Link: "https://example.invalid/2"},
		}},
	}
	if err := db.Mdb.Create(&movie).Error; err != nil {
		t.Fatal(err)
	}
	users := []system.User{
		{Model: gorm.Model{ID: 11}, UserName: "one", NickName: "用户一", Email: "one@example.invalid"},
		{Model: gorm.Model{ID: 12}, UserName: "two", NickName: "用户二", Email: "two@example.invalid"},
	}
	if err := db.Mdb.Create(&users).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close(); db.Mdb = nil })
}

func TestActivityPublicCommentsAndIsolation(t *testing.T) {
	setupActivityTestDB(t)
	if err := logic.AL.CreateComment(11, 1001, 0, "  很好看  "); err != nil {
		t.Fatal(err)
	}
	if err := logic.AL.CreateComment(12, 1001, 0, "第二条"); err != nil {
		t.Fatal(err)
	}
	list, page, err := logic.AL.ListComments(1001, 0, 1, 10)
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 2 || len(list) != 2 {
		t.Fatalf("comments=%d/%d", page.Total, len(list))
	}
	if list[0].NickName == "" || list[0].Content == "" {
		t.Fatalf("missing public comment fields: %+v", list[0])
	}
	if list[0].UserID == 11 && list[0].NickName == "one@example.invalid" {
		t.Fatal("comment exposed email")
	}

	unauthenticated := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/user/favorites?current=1&pageSize=10", nil)
	r := router.SetupRouter()
	r.ServeHTTP(unauthenticated, request)
	if unauthenticated.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated status=%d", unauthenticated.Code)
	}
}

func TestActivityCommentDeleteOwnership(t *testing.T) {
	setupActivityTestDB(t)
	if err := logic.AL.CreateComment(11, 1001, 1, "仅作者可删除"); err != nil {
		t.Fatal(err)
	}
	var comment system.Comment
	if err := db.Mdb.First(&comment).Error; err != nil {
		t.Fatal(err)
	}
	if err := logic.AL.DeleteComment(12, comment.ID); err == nil {
		t.Fatal("cross-user delete succeeded")
	}
	if err := logic.AL.DeleteComment(11, comment.ID); err != nil {
		t.Fatal(err)
	}
}

func TestActivityFavoriteIdempotency(t *testing.T) {
	setupActivityTestDB(t)
	if favorite, err := logic.AL.SetFavorite(11, 1001, true); err != nil || !favorite {
		t.Fatalf("first favorite: %v %v", favorite, err)
	}
	if favorite, err := logic.AL.SetFavorite(11, 1001, true); err != nil || !favorite {
		t.Fatalf("second favorite: %v %v", favorite, err)
	}
	var count int64
	if err := db.Mdb.Model(&system.Favorite{}).Where("user_id = ? AND mid = ?", 11, 1001).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("favorite count=%d", count)
	}
	if favorite, err := logic.AL.SetFavorite(11, 1001, false); err != nil || favorite {
		t.Fatalf("unfavorite: %v %v", favorite, err)
	}
}

func TestActivityHistoryUpsertClearAndIsolation(t *testing.T) {
	setupActivityTestDB(t)
	item, err := logic.AL.UpsertHistory(11, 1001, "default", 1, "", 2, 100)
	if err != nil {
		t.Fatal(err)
	}
	if item.Episode != "第二集" {
		t.Fatalf("episode=%q", item.Episode)
	}
	if _, err = logic.AL.UpsertHistory(11, 1001, "default", 0, "第一集", 5, 100); err != nil {
		t.Fatal(err)
	}
	list, page, err := logic.AL.ListHistory(11, 1, 10)
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 1 || len(list) != 1 || list[0].Progress != 5 || list[0].EpisodeIndex != 0 {
		t.Fatalf("history=%+v page=%+v", list, page)
	}
	other, page, err := logic.AL.ListHistory(12, 1, 10)
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 0 || len(other) != 0 {
		t.Fatalf("history leaked between users: %+v", other)
	}
	if err := logic.AL.ClearHistory(11); err != nil {
		t.Fatal(err)
	}
	found, err := logic.AL.FindHistory(11, 1001)
	if err != nil {
		t.Fatal(err)
	}
	if found != nil {
		t.Fatal("history was not cleared")
	}
}

func TestActivityFindHistoryMissingDoesNotLogError(t *testing.T) {
	setupActivityTestDB(t)
	var output bytes.Buffer
	db.Mdb = db.Mdb.Session(&gorm.Session{Logger: logger.New(log.New(&output, "", 0), logger.Config{
		LogLevel: logger.Warn,
	})})

	found, err := logic.AL.FindHistory(11, 1001)
	if err != nil || found != nil {
		t.Fatalf("missing history: found=%+v err=%v", found, err)
	}
	if strings.Contains(output.String(), "record not found") {
		t.Fatalf("missing history logged as an error: %s", output.String())
	}

	if _, err := logic.AL.UpsertHistory(11, 1001, "default", 1, "第二集", 25, 100); err != nil {
		t.Fatal(err)
	}
	found, err = logic.AL.FindHistory(11, 1001)
	if err != nil || found == nil || found.Progress != 25 || found.EpisodeIndex != 1 {
		t.Fatalf("existing history: found=%+v err=%v", found, err)
	}
	if other, err := logic.AL.FindHistory(12, 1001); err != nil || other != nil {
		t.Fatalf("history isolation: found=%+v err=%v", other, err)
	}

	// 仅正常空结果不报错，真实数据库故障仍必须向调用方返回。
	if err := db.Mdb.Migrator().DropTable(&system.WatchHistory{}); err != nil {
		t.Fatal(err)
	}
	if _, err := logic.AL.FindHistory(11, 1001); err == nil {
		t.Fatal("database error was suppressed")
	}
}

func TestActivityCanRemoveRecordsForUnavailableMovie(t *testing.T) {
	setupActivityTestDB(t)
	if _, err := logic.AL.SetFavorite(11, 1001, true); err != nil {
		t.Fatal(err)
	}
	if _, err := logic.AL.UpsertHistory(11, 1001, "default", 0, "第一集", 1, 10); err != nil {
		t.Fatal(err)
	}
	if err := db.Mdb.Where("mid = ?", 1001).Delete(&system.MovieDetail{}).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := logic.AL.SetFavorite(11, 1001, false); err != nil {
		t.Fatalf("remove unavailable movie favorite: %v", err)
	}
	if err := logic.AL.DeleteHistory(11, 1001); err != nil {
		t.Fatalf("remove unavailable movie history: %v", err)
	}
}

// 使用真实 JWT 中间件验证接口归属，而不是只在业务函数中传用户 ID。
func TestActivityAuthenticatedAPIIsolation(t *testing.T) {
	setupActivityTestDB(t)
	r := router.SetupRouter()
	tokenFor := func(id uint) string {
		t.Helper()
		token, err := system.GenToken(id, fmt.Sprintf("user%d", id))
		if err != nil {
			t.Fatal(err)
		}
		if err = system.SaveUserToken(token, id); err != nil {
			t.Fatal(err)
		}
		return token
	}
	a, b := tokenFor(11), tokenFor(12)
	call := func(method, path, token, body string) system.Response {
		t.Helper()
		request := httptest.NewRequest(method, path, strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("auth-token", token)
		response := httptest.NewRecorder()
		r.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("%s: status %d: %s", path, response.Code, response.Body.String())
		}
		var result system.Response
		if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	for _, path := range []string{"/api/user/comments", "/api/user/favorites", "/api/user/history"} {
		response := httptest.NewRecorder()
		r.ServeHTTP(response, httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{}`)))
		if response.Code != http.StatusUnauthorized {
			t.Fatalf("%s accepts unauthenticated writes", path)
		}
	}
	result := call("POST", "/api/user/comments", a, `{"mid":1001,"episode":0,"content":"用户一的第一集评论","userId":12}`)
	if result.Code != 0 {
		t.Fatalf("publish: %+v", result)
	}
	var comment system.Comment
	if err := db.Mdb.First(&comment).Error; err != nil {
		t.Fatal(err)
	}
	if comment.UserID != 11 {
		t.Fatal("body userId overrides authenticated identity")
	}
	if result = call("POST", "/api/user/comments/delete", b, fmt.Sprintf(`{"id":%d}`, comment.ID)); result.Code == 0 {
		t.Fatal("cross-user comment delete succeeded")
	}
	result = call("GET", "/api/comments?mid=1001&episode=0", "", "")
	data, _ := json.Marshal(result.Data)
	if result.Code != 0 || !bytes.Contains(data, []byte("用户一的第一集评论")) || bytes.Contains(data, []byte("email")) {
		t.Fatalf("public comments: %s", data)
	}
	result = call("GET", "/api/comments?mid=1001&episode=1", "", "")
	data, _ = json.Marshal(result.Data)
	if bytes.Contains(data, []byte("用户一的第一集评论")) {
		t.Fatal("comment leaked into a different episode")
	}
	if result = call("POST", "/api/user/favorites", a, `{"mid":1001,"favorite":true,"userId":12}`); result.Code != 0 {
		t.Fatal(result.Msg)
	}
	result = call("GET", "/api/user/favorites", b, "")
	data, _ = json.Marshal(result.Data)
	if bytes.Contains(data, []byte("测试影片")) {
		t.Fatal("favorites leaked between users")
	}
	if result = call("POST", "/api/user/history", a, `{"mid":1001,"sourceId":"default","episodeIndex":1,"progress":23,"duration":90,"userId":12}`); result.Code != 0 {
		t.Fatal(result.Msg)
	}
	if result = call("GET", "/api/user/history/find?mid=1001", b, ""); result.Data != nil {
		t.Fatal("history leaked between users")
	}
	call("POST", "/api/user/history/clear", b, `{}`)
	if result = call("GET", "/api/user/history/find?mid=1001", a, ""); result.Data == nil {
		t.Fatal("user B cleared user A history")
	}
	if result = call("POST", "/api/user/comments", a, `{"mid":1001,"episode":0,"content":"`+strings.Repeat("中", 1001)+`"}`); result.Code == 0 {
		t.Fatal("overlong Unicode comment accepted")
	}
}

func TestActivityValidationAndPagination(t *testing.T) {
	setupActivityTestDB(t)
	if _, err := logic.NormalizeActivityPage(0, 10); err == nil {
		t.Fatal("zero current accepted")
	}
	if _, err := logic.NormalizeActivityPage(1, 51); err == nil {
		t.Fatal("page size over max accepted")
	}
	if err := logic.AL.CreateComment(11, 1001, -1, "x"); err == nil {
		t.Fatal("negative episode accepted")
	}
	if err := logic.AL.CreateComment(11, 1001, 0, " "); err == nil {
		t.Fatal("blank comment accepted")
	}
	if _, err := logic.AL.UpsertHistory(11, 1001, "default", 8, "", 0, 1); err == nil {
		t.Fatal("invalid episode accepted")
	}
	if _, err := logic.AL.UpsertHistory(11, 1001, "default", 0, "", 2, 1); err == nil {
		t.Fatal("progress over duration accepted")
	}
}
