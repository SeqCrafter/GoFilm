package logic

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPlayerJSONRoutes(t *testing.T) {
	const id = "647005423274033264"
	const share = "0123456789abcdef0123456789abcdef"
	for _, tc := range []struct{ action, body string }{
		{"quality", `{"shareKey":"` + share + `"}`},
		{"crowd", `{"page":"` + share + `"}`},
		{"sessions", `{"shareKey":"` + share + `","browserId":"fixture","startedAt":1}`},
		{"events", `{"token":"fixture","events":[{}]}`},
		{"windows", `{"schemaVersion":"emp.playback-quality.aggregate.v1","evidenceKind":"sample","items":[{}]}`},
		{"report", `{"kid":"fixture","nonce":"fixture","ciphertext":"fixture"}`},
	} {
		if !validPlayerBody(tc.action, []byte(tc.body)) {
			t.Errorf("应接受 %s", tc.action)
		}
	}
	for _, tc := range []struct{ site, action, id, body string }{
		{"other", "preview", id, ""}, {"95", "preview", "a/b", ""}, {"95", "unknown", "", "{}"},
		{"95", "quality", "", `{"shareKey":"` + share + `","url":"https://example.invalid"}`},
		{"95", "events", "", `{"token":"fixture","events":[]}`},
	} {
		if status, _ := JuliangPlayerJSON(context.Background(), tc.site, tc.action, tc.id, []byte(tc.body)); status != 400 {
			t.Errorf("非法请求应拒绝: %d", status)
		}
	}
}

func TestPlayerJSONResponse(t *testing.T) {
	const path = "/public/preview/contents/647005423274033264"
	for _, tc := range []struct {
		status int
		body   string
		want   int
	}{
		{200, `{"code":0}`, 200}, {403, "denied", 403}, {302, "", 502}, {200, "<html>", 502}, {200, strings.Repeat(" ", 512<<10) + "{}", 502},
	} {
		t.Run(http.StatusText(tc.status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || r.URL.Path != path || r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" {
					t.Error("请求与固定预览接口不匹配")
				}
				if tc.status == 302 {
					w.Header().Set("Location", "/redirected")
				}
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			}))
			defer server.Close()
			old := playerSites["95"]
			playerSites["95"] = server.URL
			defer func() { playerSites["95"] = old }()
			status, data := JuliangPlayerJSON(context.Background(), "95", "preview", "647005423274033264", nil)
			if status != tc.want || (status == 200 && string(data) != tc.body) || (status != 200 && len(data) != 0) {
				t.Fatalf("status=%d bytes=%d", status, len(data))
			}
		})
	}
}
