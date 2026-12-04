package util

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"
)

func TestVerifyTurnstile(t *testing.T) {
	var (
		mu     sync.Mutex
		posted url.Values
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("解析表单失败: %v", err)
		}
		mu.Lock()
		posted = r.PostForm
		mu.Unlock()
		switch r.PostForm.Get("response") {
		case "boom":
			w.WriteHeader(http.StatusInternalServerError)
		case "bad":
			_, _ = w.Write([]byte(`{"success":false,"error-codes":["invalid-input-response"]}`))
		case "garbled":
			_, _ = w.Write([]byte(`not json`))
		default:
			_, _ = w.Write([]byte(`{"success":true}`))
		}
	}))
	defer server.Close()
	oldURL := turnstileVerifyURL
	turnstileVerifyURL = server.URL
	t.Cleanup(func() { turnstileVerifyURL = oldURL })

	if err := VerifyTurnstile("secret", "good", "203.0.113.9"); err != nil {
		t.Fatalf("校验通过时不应返回错误: %v", err)
	}
	mu.Lock()
	got := posted
	mu.Unlock()
	if got.Get("secret") != "secret" || got.Get("response") != "good" || got.Get("remoteip") != "203.0.113.9" {
		t.Fatalf("上报参数不完整: %v", got)
	}
	if err := VerifyTurnstile("secret", "good", ""); err != nil {
		t.Fatalf("缺少客户端地址时不应影响校验: %v", err)
	}
	for _, token := range []string{"", "  "} {
		if err := VerifyTurnstile("secret", token, ""); err == nil {
			t.Fatal("空令牌应校验失败")
		}
	}
	if err := VerifyTurnstile("", "good", ""); err == nil {
		t.Fatal("缺少私有密钥应校验失败")
	}
	if err := VerifyTurnstile("secret", "bad", ""); err == nil {
		t.Fatal("官方判定令牌无效时应返回错误")
	}
	if err := VerifyTurnstile("secret", "boom", ""); err == nil {
		t.Fatal("官方接口返回异常状态时应报错")
	}
	if err := VerifyTurnstile("secret", "garbled", ""); err == nil {
		t.Fatal("响应无法解析时应报错")
	}
}
