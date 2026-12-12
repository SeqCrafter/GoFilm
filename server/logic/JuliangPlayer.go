package logic

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"time"
)

// 仅支持完整播放页使用的公开 JSON 接口。目标域名和路径均由服务端决定。
var playerSites = map[string]string{
	"95": "https://jimaoys95.com",
	"97": "https://jimaoys97.com",
	"99": "https://jimaoys99.com",
}

var playerEndpoints = map[string]string{
	"quality":  "/public/playback/quality-grant",
	"windows":  "/public/playback/quality-windows",
	"crowd":    "/open-api/v1/operations/crowd/session",
	"report":   "/open-api/v1/operations/crowd/report",
	"sessions": "/open-api/v1/analytics/sessions",
	"events":   "/open-api/v1/analytics/events",
}

var (
	playerID     = regexp.MustCompile("^[0-9]{1,20}$")
	playerKey    = regexp.MustCompile("^[a-fA-F0-9]{32}$")
	playerSlots  = make(chan struct{}, 32)
	playerClient = &http.Client{
		Timeout:       6 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
)

func validPlayerBody(action string, body []byte) bool {
	var data map[string]json.RawMessage
	if json.Unmarshal(body, &data) != nil {
		return false
	}
	field := func(name string) string {
		var s string
		_ = json.Unmarshal(data[name], &s)
		return s
	}
	list := func(name string) bool {
		var items []json.RawMessage
		return json.Unmarshal(data[name], &items) == nil && len(items) > 0 && len(items) <= 16
	}
	switch action {
	case "quality":
		return len(data) == 1 && playerKey.MatchString(field("shareKey"))
	case "crowd":
		return len(data) == 1 && playerKey.MatchString(field("page"))
	case "sessions":
		return len(data) == 3 && playerKey.MatchString(field("shareKey")) && data["startedAt"] != nil && data["browserId"] != nil
	case "events":
		return len(data) == 2 && field("token") != "" && list("events")
	case "windows":
		return len(data) == 3 && field("schemaVersion") == "emp.playback-quality.aggregate.v1" && field("evidenceKind") != "" && list("items")
	case "report":
		return len(data) == 3 && data["kid"] != nil && field("nonce") != "" && field("ciphertext") != ""
	}
	return false
}

// JuliangPlayerJSON 不转发本站 Cookie、登录凭证、来源头或上游 Set-Cookie；只返回原站 JSON。
func JuliangPlayerJSON(ctx context.Context, site, action, id string, body []byte) (int, []byte) {
	origin := playerSites[site]
	if origin == "" {
		return http.StatusBadRequest, nil
	}
	method, path := http.MethodPost, playerEndpoints[action]
	if action == "preview" && playerID.MatchString(id) {
		method, path = http.MethodGet, "/public/preview/contents/"+id
	} else if path == "" || !validPlayerBody(action, body) {
		return http.StatusBadRequest, nil
	}
	select {
	case playerSlots <- struct{}{}:
		defer func() { <-playerSlots }()
	default:
		return http.StatusServiceUnavailable, nil
	}
	req, err := http.NewRequestWithContext(ctx, method, origin+path, bytes.NewReader(body))
	if err != nil {
		return http.StatusBadRequest, nil
	}
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := playerClient.Do(req)
	if err != nil {
		return http.StatusBadGateway, nil
	}
	defer res.Body.Close()
	if res.StatusCode >= 400 {
		return res.StatusCode, nil
	}
	if res.StatusCode == http.StatusNoContent {
		return res.StatusCode, nil
	}
	if res.StatusCode != http.StatusOK {
		return http.StatusBadGateway, nil
	}
	const maxSize = 512 << 10
	data, err := io.ReadAll(io.LimitReader(res.Body, maxSize+1))
	if err != nil || len(data) > maxSize || !json.Valid(data) {
		return http.StatusBadGateway, nil
	}
	return res.StatusCode, data
}
