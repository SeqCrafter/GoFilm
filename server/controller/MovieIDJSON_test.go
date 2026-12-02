package controller

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestActivityMovieIDJSONBinding(t *testing.T) {
	cases := []struct {
		name        string
		makeRequest func() any
		mid         func(any) int64
	}{
		{"comment", func() any { return &commentRequest{} }, func(v any) int64 { return v.(*commentRequest).Mid }},
		{"favorite", func() any { return &favoriteRequest{} }, func(v any) int64 { return v.(*favoriteRequest).Mid }},
		{"history", func() any { return &historyRequest{} }, func(v any) int64 { return v.(*historyRequest).Mid }},
		{"historyDelete", func() any { return &historyDeleteRequest{} }, func(v any) int64 { return v.(*historyDeleteRequest).Mid }},
	}
	values := []string{`"648699567637856689"`, `648699567637856689`, `"1001"`, `1001`, `"9223372036854775807"`, `9223372036854775807`}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, value := range values {
				for _, key := range []string{"mid", "Mid"} {
					episode := `1`
					if tc.name == "history" {
						episode = `"第一集"`
					}
					body := `{"` + key + `":` + value + `,"episode":` + episode + `,"content":"好看","favorite":true,"sourceId":"a","episodeIndex":2,"progress":12.5,"duration":90}`
					w := httptest.NewRecorder()
					c, _ := gin.CreateTestContext(w)
					c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
					c.Request.Header.Set("Content-Type", "application/json")
					request := tc.makeRequest()
					if err := c.ShouldBindJSON(request); err != nil {
						t.Fatalf("%s: %v", body, err)
					}
					want, _ := strconv.ParseInt(strings.Trim(value, `"`), 10, 64)
					if tc.mid(request) != want {
						t.Fatalf("ID lost precision: %s -> %d", body, tc.mid(request))
					}
					switch req := request.(type) {
					case *commentRequest:
						if req.Episode != 1 || req.Content != "好看" {
							t.Fatalf("comment fields lost: %+v", req)
						}
					case *favoriteRequest:
						if !req.Favorite {
							t.Fatal("favorite field lost")
						}
					case *historyRequest:
						if req.SourceID != "a" || req.EpisodeIndex != 2 || req.Progress != 12.5 || req.Duration != 90 {
							t.Fatalf("history fields lost: %+v", req)
						}
					}
				}
			}
			for _, value := range []string{`9223372036854775808`, `"9223372036854775808"`, `1.5`, `"1.5"`, `1e3`, `"1e3"`, `true`, `{}`, `[]`, `"bad"`, `""`} {
				c, _ := gin.CreateTestContext(httptest.NewRecorder())
				c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"mid":`+value+`}`))
				if err := c.ShouldBindJSON(tc.makeRequest()); err == nil {
					t.Errorf("invalid ID accepted: %s", value)
				}
			}
		})
	}
}
