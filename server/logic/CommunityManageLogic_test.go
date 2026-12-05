package logic_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"server/logic"
	"server/model/system"
	"server/plugin/common/util"
	"server/plugin/db"
	"server/router"
	"strings"
	"sync"
	"testing"

	"gorm.io/gorm"
)

func seedManagedAdmin(t *testing.T, id uint) string {
	t.Helper()
	user := system.User{Model: gorm.Model{ID: id}, UserName: fmt.Sprintf("admin%d", id), Role: system.RoleAdmin, Salt: "private-salt"}
	user.Password = util.PasswordEncrypt("TestPass123!", user.Salt)
	if err := db.Mdb.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	return managedToken(t, id)
}

func managedToken(t *testing.T, id uint) string {
	t.Helper()
	token, err := system.GenToken(id, fmt.Sprintf("user%d", id))
	if err != nil {
		t.Fatal(err)
	}
	if err := system.SaveUserToken(token, id); err != nil {
		t.Fatal(err)
	}
	return token
}

func managedCall(t *testing.T, r http.Handler, method, path, token, body string) (*httptest.ResponseRecorder, system.Response) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("auth-token", token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	var response system.Response
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %s: %v", w.Body.String(), err)
	}
	return w, response
}

func TestManageEndpointsRequireActiveAdmin(t *testing.T) {
	setupActivityTestDB(t)
	adminToken := seedManagedAdmin(t, 21)
	memberToken := managedToken(t, 11)
	r := router.SetupRouter()
	endpoints := []struct{ method, path, body string }{
		{http.MethodGet, "/api/manage/user/list", ""},
		{http.MethodPost, "/api/manage/user/status", `{"id":12,"status":1}`},
		{http.MethodPost, "/api/manage/user/delete", `{"id":12}`},
		{http.MethodPost, "/api/manage/film/batch", `{"mids":["1001"],"action":"delete"}`},
		{http.MethodGet, "/api/manage/comments/list", ""},
		{http.MethodPost, "/api/manage/comments/delete", `{"id":1}`},
	}
	for _, endpoint := range endpoints {
		for _, auth := range []struct {
			token string
			want  int
		}{{"", http.StatusUnauthorized}, {memberToken, http.StatusForbidden}} {
			w, _ := managedCall(t, r, endpoint.method, endpoint.path, auth.token, endpoint.body)
			if w.Code != auth.want {
				t.Fatalf("%s status=%d want=%d", endpoint.path, w.Code, auth.want)
			}
		}
	}
	if err := db.Mdb.Model(&system.User{}).Where("id = ?", 21).Update("status", system.UserDisabled).Error; err != nil {
		t.Fatal(err)
	}
	w, _ := managedCall(t, r, http.MethodGet, "/api/manage/user/list", adminToken, "")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("disabled admin retained access: %d", w.Code)
	}
	// 已删除/不存在的用户即使留下 token 也必须失去权限。
	missingToken := managedToken(t, 999)
	w, _ = managedCall(t, r, http.MethodGet, "/api/user/info", missingToken, "")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("missing user retained access: %d", w.Code)
	}
}

func TestManageUsersPaginationSearchAndSecrets(t *testing.T) {
	setupActivityTestDB(t)
	token := seedManagedAdmin(t, 21)
	r := router.SetupRouter()
	w, response := managedCall(t, r, http.MethodGet, "/api/manage/user/list?current=1&pageSize=1&keyword=example.invalid&role=member&status=0", token, "")
	if response.Code != 0 || w.Code != http.StatusOK {
		t.Fatalf("list failed: %s", w.Body.String())
	}
	var result struct {
		Data struct {
			List   []logic.ManagedUser `json:"list"`
			Paging system.Page         `json:"paging"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Data.Paging.Total != 2 || result.Data.Paging.PageCount != 2 || len(result.Data.List) != 1 || result.Data.List[0].ID != 12 {
		t.Fatalf("unexpected pagination: %+v", result.Data)
	}
	w, response = managedCall(t, r, http.MethodGet, "/api/manage/user/list?keyword=admin21", token, "")
	if response.Code != 0 {
		t.Fatal(w.Body.String())
	}
	for _, secret := range []string{"password", "salt", "reserve", "private-salt", "TestPass123!"} {
		if strings.Contains(strings.ToLower(w.Body.String()), strings.ToLower(secret)) {
			t.Fatalf("user list leaked %q: %s", secret, w.Body.String())
		}
	}
	for _, query := range []string{"current=0", "pageSize=51", "current=bad", "status=2", "status=bad", "role=owner", "current=9223372036854775807&pageSize=50"} {
		_, resp := managedCall(t, r, http.MethodGet, "/api/manage/user/list?"+query, token, "")
		if resp.Code == 0 {
			t.Errorf("invalid filter accepted: %s", query)
		}
	}
}

func TestManageUserDisableEnableAndProtection(t *testing.T) {
	setupActivityTestDB(t)
	adminToken := seedManagedAdmin(t, 21)
	memberToken := managedToken(t, 11)
	r := router.SetupRouter()
	_, response := managedCall(t, r, http.MethodPost, "/api/manage/user/status", adminToken, `{"id":11,"status":1}`)
	if response.Code != 0 {
		t.Fatal(response.Msg)
	}
	if system.GetUserById(11).Status != system.UserDisabled || system.GetUserTokenById(11) != "" {
		t.Fatal("disable did not update status and revoke token")
	}
	w, _ := managedCall(t, r, http.MethodGet, "/api/user/info", memberToken, "")
	if w.Code != http.StatusUnauthorized {
		t.Fatal("disabled member token still works")
	}
	// 即使写入了一个新 token，账户状态仍是最终权限依据。
	blockedToken := managedToken(t, 11)
	w, _ = managedCall(t, r, http.MethodGet, "/api/user/favorites", blockedToken, "")
	if w.Code != http.StatusUnauthorized {
		t.Fatal("disabled member can call authenticated endpoint")
	}
	for _, body := range []string{`{"id":21,"status":1}`, `{"id":11}`, `{"id":11,"status":2}`, `{"id":999,"status":1}`, `{"id":0,"status":1}`, `{"id":-1,"status":1}`} {
		_, response = managedCall(t, r, http.MethodPost, "/api/manage/user/status", adminToken, body)
		if response.Code == 0 {
			t.Errorf("unsafe status change accepted: %s", body)
		}
	}
	if system.GetUserById(21).Status != system.UserEnabled {
		t.Fatal("last administrator was disabled")
	}
	// 清理测试手工植入的 token；启用不应签发或恢复任何凭证。
	if err := system.ClearUserToken(11); err != nil {
		t.Fatal(err)
	}
	_, response = managedCall(t, r, http.MethodPost, "/api/manage/user/status", adminToken, `{"id":11,"status":0}`)
	if response.Code != 0 || system.GetUserById(11).Status != system.UserEnabled || system.GetUserTokenById(11) != "" {
		t.Fatalf("enable failed: %+v", response)
	}
	seedManagedAdmin(t, 22)
	if err := logic.ChangeManagedUserStatus(21, 22, system.UserDisabled); err != nil {
		t.Fatal(err)
	}
	if err := logic.ChangeManagedUserStatus(22, 21, system.UserDisabled); err == nil {
		t.Fatal("disabled administrator changed another administrator")
	}
	if err := logic.ChangeManagedUserStatus(11, 12, system.UserDisabled); err == nil {
		t.Fatal("member invoked administrator status logic")
	}
	userLogic := &logic.UserLogic{}
	if _, _, err := userLogic.UserLogin("admin22", "TestPass123!", true); err == nil {
		t.Fatal("disabled administrator can log in")
	}
	if _, _, err := userLogic.UserLogin("admin22", "TestPass123!", false); err == nil {
		t.Fatal("disabled administrator can log in as a member")
	}
}

func TestManageUserStatusRollsBackWhenTokenRevocationFails(t *testing.T) {
	setupActivityTestDB(t)
	seedManagedAdmin(t, 21)
	if err := db.Mdb.Migrator().DropTable(&system.UserToken{}); err != nil {
		t.Fatal(err)
	}
	if err := logic.ChangeManagedUserStatus(21, 11, system.UserDisabled); err == nil {
		t.Fatal("token revocation failure was ignored")
	}
	if system.GetUserById(11).Status != system.UserEnabled {
		t.Fatal("status changed despite failed token revocation")
	}
}

func TestManageConcurrentAdminDisableKeepsAnActiveAdmin(t *testing.T) {
	setupActivityTestDB(t)
	seedManagedAdmin(t, 21)
	seedManagedAdmin(t, 22)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for _, pair := range [][2]uint{{21, 22}, {22, 21}} {
		wg.Add(1)
		go func(actor, target uint) {
			defer wg.Done()
			<-start
			// 锁竞争可返回失败，但不能导致两个管理员都被禁用。
			_ = logic.ChangeManagedUserStatus(actor, target, system.UserDisabled)
		}(pair[0], pair[1])
	}
	close(start)
	wg.Wait()
	var active int64
	if err := db.Mdb.Model(&system.User{}).Where("role = ? AND status = ?", system.RoleAdmin, system.UserEnabled).Count(&active).Error; err != nil {
		t.Fatal(err)
	}
	if active < 1 {
		t.Fatal("concurrent updates disabled every administrator")
	}
}

func TestManagePlaybackReportCommentLength(t *testing.T) {
	setupActivityTestDB(t)
	prefix := "[播放报错] "
	content := prefix + strings.Repeat("错", 1000-len([]rune(prefix)))
	if err := logic.AL.CreateComment(11, 1001, 0, content); err != nil {
		t.Fatalf("1000-character report rejected: %v", err)
	}
	if err := logic.AL.CreateComment(11, 1001, 0, content+"错"); err == nil {
		t.Fatal("1001-character report accepted")
	}
	comments, page, err := logic.ListManagedComments(logic.CommentManageFilter{Keyword: "[播放报错]"}, 1, 10)
	if err != nil || page.Total != 1 || len(comments) != 1 || comments[0].Content != content {
		t.Fatalf("report not visible to administrators: %v %+v", err, page)
	}
}

func TestManageCommentsFilterDeleteAndValidation(t *testing.T) {
	setupActivityTestDB(t)
	token := seedManagedAdmin(t, 21)
	for _, comment := range []system.Comment{
		{UserID: 11, Mid: 1001, Episode: 0, Content: "精彩的评论"},
		{UserID: 12, Mid: 1001, Episode: 1, Content: "不同集数"},
		{UserID: 11, Mid: 9999, Episode: 0, Content: "影片已删除但仍可管理"},
	} {
		if err := db.Mdb.Create(&comment).Error; err != nil {
			t.Fatal(err)
		}
	}
	r := router.SetupRouter()
	path := "/api/manage/comments/list?current=1&pageSize=1&userId=11&mid=1001&episode=0&keyword=" + "%E7%B2%BE%E5%BD%A9"
	w, response := managedCall(t, r, http.MethodGet, path, token, "")
	if response.Code != 0 {
		t.Fatal(w.Body.String())
	}
	var result struct {
		Data struct {
			List   []logic.ManagedComment `json:"list"`
			Paging system.Page            `json:"paging"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Data.Paging.Total != 1 || len(result.Data.List) != 1 {
		t.Fatalf("bad comment filter: %s", w.Body.String())
	}
	comment := result.Data.List[0]
	if comment.UserName != "one" || comment.MovieName != "测试影片" || comment.Episode != 0 {
		t.Fatalf("missing management context: %+v", comment)
	}
	for _, query := range []string{"episode=-1", "episode=bad", "mid=-1", "mid=bad", "userId=-1", "pageSize=51"} {
		_, response = managedCall(t, r, http.MethodGet, "/api/manage/comments/list?"+query, token, "")
		if response.Code == 0 {
			t.Errorf("invalid comment filter accepted: %s", query)
		}
	}
	_, response = managedCall(t, r, http.MethodPost, "/api/manage/comments/delete", token, fmt.Sprintf(`{"id":%d}`, comment.ID))
	if response.Code != 0 {
		t.Fatal(response.Msg)
	}
	list, page, err := logic.AL.ListComments(1001, 0, 1, 10)
	if err != nil || page.Total != 0 || len(list) != 0 {
		t.Fatalf("deleted comment remains public: %v %+v", err, list)
	}
	_, response = managedCall(t, r, http.MethodPost, "/api/manage/comments/delete", token, fmt.Sprintf(`{"id":%d}`, comment.ID))
	if response.Code == 0 {
		t.Fatal("deleting a missing comment succeeded")
	}
	for _, body := range []string{`{}`, `{"id":-1}`, `{"id":"bad"}`} {
		_, response = managedCall(t, r, http.MethodPost, "/api/manage/comments/delete", token, body)
		if response.Code == 0 {
			t.Errorf("invalid delete accepted: %s", body)
		}
	}
	orphaned, paging, err := logic.ListManagedComments(logic.CommentManageFilter{Mid: 9999}, 1, 10)
	if err != nil || paging.Total != 1 || len(orphaned) != 1 {
		t.Fatalf("orphaned comment cannot be managed: %v %+v", err, orphaned)
	}
}

func TestManageUserUpdateProfileAndRole(t *testing.T) {
	setupActivityTestDB(t)
	adminToken := seedManagedAdmin(t, 21)
	r := router.SetupRouter()
	_, response := managedCall(t, r, http.MethodPost, "/api/manage/user/update", adminToken,
		`{"id":11,"nickName":"新昵称","email":"new@example.invalid","role":"member"}`)
	if response.Code != 0 {
		t.Fatal(response.Msg)
	}
	updated := system.GetUserById(11)
	if updated.NickName != "新昵称" || updated.Email != "new@example.invalid" || updated.Role != system.RoleMember {
		t.Fatalf("用户资料未更新: %+v", updated)
	}
	// 登录同时认用户名和邮箱, 与其它账号用户名冲突的邮箱必须拒绝
	_, response = managedCall(t, r, http.MethodPost, "/api/manage/user/update", adminToken,
		`{"id":11,"nickName":"新昵称","email":"two","role":"member"}`)
	if response.Code == 0 {
		t.Fatal("与用户名冲突的邮箱被接受")
	}
	for _, body := range []string{
		`{"id":11,"role":"owner"}`,
		`{"id":21,"role":"member"}`,
		`{"id":0,"nickName":"x","role":"member"}`,
		`{"id":11,"email":"bad-email","role":"member"}`,
		`{"id":999,"role":"member"}`,
		`{"id":11,"nickName":"123456789012345678901","role":"member"}`,
	} {
		_, response = managedCall(t, r, http.MethodPost, "/api/manage/user/update", adminToken, body)
		if response.Code == 0 {
			t.Errorf("非法资料更新被接受: %s", body)
		}
	}
	// 昵称留空时回落到用户名, 角色可以提升为管理员
	_, response = managedCall(t, r, http.MethodPost, "/api/manage/user/update", adminToken,
		`{"id":11,"nickName":"   ","email":"","role":"admin"}`)
	if response.Code != 0 {
		t.Fatal(response.Msg)
	}
	updated = system.GetUserById(11)
	if updated.NickName != "one" || updated.Email != "" || updated.Role != system.RoleAdmin {
		t.Fatalf("昵称回落或角色变更失败: %+v", updated)
	}
	// 普通用户不能调用管理接口
	memberToken := managedToken(t, 12)
	_, response = managedCall(t, r, http.MethodPost, "/api/manage/user/update", memberToken,
		`{"id":12,"nickName":"自己","role":"admin"}`)
	if response.Code == 0 {
		t.Fatal("普通用户修改了自己的角色")
	}
}
