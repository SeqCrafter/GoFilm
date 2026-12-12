package controller

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestJuliangPlayerRejectsUnsupportedRequests(t *testing.T) {
	r := gin.New()
	r.POST("/api/jlplayer/:site/:action", JuliangPlayer)
	r.GET("/api/jlplayer/:site/preview/:id", JuliangPlayer)
	for _, tc := range []struct {
		method, path, origin, body string
		want                       int
	}{
		{"POST", "95/quality", "https://example.invalid", "{}", http.StatusForbidden},
		{"POST", "95/quality", "null", strings.Repeat("a", 65537), http.StatusRequestEntityTooLarge},
		{"POST", "95/quality", "null", "{}", http.StatusBadRequest},
		{"GET", "95/preview/not-a-number", "null", "", http.StatusBadRequest},
		{"GET", "unknown/preview/123", "null", "", http.StatusBadRequest},
	} {
		req := httptest.NewRequest(tc.method, "/api/jlplayer/"+tc.path, strings.NewReader(tc.body))
		req.Header.Set("Origin", tc.origin)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != tc.want || w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s %s: %d", tc.method, tc.path, w.Code)
		}
	}
}
