package system

import (
	"encoding/json"
	"math"
	"net/http/httptest"
	"reflect"
	"server/model/collect"
	"strconv"
	"testing"

	"github.com/gin-gonic/gin"
)

const largeMovieID int64 = 648699567637856689

func TestMovieIDsHTTPJSONStrings(t *testing.T) {
	for _, id := range []int64{0, 1001, largeMovieID, math.MaxInt64} {
		basic := ConvertBasicInfo(MovieDetail{Id: 1, Mid: id, Cid: 2, Pid: 3, Name: "影片"})
		if basic.Id != id {
			t.Fatal("MovieBasicInfo.id must be the upstream mid, not the row id")
		}
		cases := []struct {
			name   string
			value  any
			fields []string
		}{
			{"movie", Movie{Id: id, Cid: 2}, []string{"id"}},
			{"basic", basic, []string{"id"}},
			{"detail", MovieDetail{Id: id, Mid: id, Cid: 2}, []string{"id", "mid"}},
			{"detailVO", MovieDetailVo{Id: id, Mid: id, Cid: 2}, []string{"id", "mid"}},
			{"filmVO", FilmDetailVo{Id: id, Cid: 2}, []string{"id"}},
			{"comment", Comment{ID: 7, Mid: id, UserID: 11}, []string{"mid"}},
			{"favorite", Favorite{Mid: id}, []string{"mid"}},
			{"history", WatchHistory{Mid: id}, []string{"mid"}},
			{"favoriteVO", FavoriteInfo{Mid: id, Movie: basic}, []string{"mid"}},
			{"historyVO", HistoryInfo{WatchHistory: WatchHistory{Mid: id}, Movie: basic}, []string{"mid"}},
			{"banner", Banner{Id: "banner", Mid: id, Year: 2026}, []string{"mid"}},
			{"file", FileInfo{RelevanceId: id, Type: 0}, []string{"relevanceId"}},
			{"picture", VirtualPicture{Id: id}, []string{"id"}},
			{"queue", PictureQueue{Id: 7, Mid: id}, []string{"mid"}},
			{"search", SearchInfo{Mid: id, Cid: 2, Pid: 3}, []string{"mid"}},
		}
		for _, tc := range cases {
			t.Run(tc.name+"/"+strconv.FormatInt(id, 10), func(t *testing.T) {
				w := httptest.NewRecorder()
				c, _ := gin.CreateTestContext(w)
				Success(tc.value, "ok", c)
				var response struct {
					Data map[string]any `json:"data"`
				}
				if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
					t.Fatal(err)
				}
				for _, field := range tc.fields {
					if response.Data[field] != strconv.FormatInt(id, 10) {
						t.Fatalf("%s must be an exact decimal string: %s", field, w.Body.String())
					}
				}
				if movie, ok := response.Data["movie"].(map[string]any); ok && movie["id"] != strconv.FormatInt(id, 10) {
					t.Fatalf("nested movie id lost precision: %s", w.Body.String())
				}
				for _, field := range []string{"cid", "pid", "userId", "dbId", "hits"} {
					if value, ok := response.Data[field]; ok && reflect.TypeOf(value).Kind() != reflect.Float64 {
						t.Fatalf("non-movie field %s changed JSON type: %s", field, w.Body.String())
					}
				}
			})
		}
	}
}

func TestTopicMovieIDsJSONStrings(t *testing.T) {
	value := TopicVo{Id: 7, Mids: []int64{1001, largeMovieID}, List: []MovieBasicInfo{{Id: largeMovieID}}}
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		ID   uint     `json:"id"`
		Mids []string `json:"mids"`
		List []struct {
			ID string `json:"id"`
		} `json:"list"`
	}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got.ID != 7 || !reflect.DeepEqual(got.Mids, []string{"1001", "648699567637856689"}) || got.List[0].ID != "648699567637856689" {
		t.Fatalf("unexpected topic JSON: %s", data)
	}
	for _, mids := range [][]int64{nil, {}} {
		data, err := json.Marshal(TopicVo{Mids: mids})
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(data, &fields); err != nil {
			t.Fatal(err)
		}
		want := "[]"
		if mids == nil {
			want = "null"
		}
		if string(fields["mids"]) != want {
			t.Fatalf("nil/empty changed: %s", data)
		}
	}
}

func TestMovieIDJSONRequestCompatibility(t *testing.T) {
	for _, value := range []string{`"648699567637856689"`, `648699567637856689`, `"1001"`, `1001`, `"9223372036854775807"`, `9223372036854775807`} {
		var banner Banner
		if err := json.Unmarshal([]byte(`{"id":"b","mid":`+value+`,"name":"影片","year":2026}`), &banner); err != nil {
			t.Fatalf("banner %s: %v", value, err)
		}
		var film FilmDetailVo
		if err := json.Unmarshal([]byte(`{"id":`+value+`,"name":"影片","cid":2,"playFrom":["a","b"]}`), &film); err != nil {
			t.Fatalf("film %s: %v", value, err)
		}
		want, _ := strconv.ParseInt(stringTrimQuotes(value), 10, 64)
		if banner.Mid != want || film.Id != want || film.Cid != 2 || banner.Name != "影片" || !reflect.DeepEqual(film.PlayFrom, []string{"a", "b"}) {
			t.Fatalf("request fields lost: %+v %+v", banner, film)
		}
	}
	for _, value := range []string{`"9223372036854775808"`, `9223372036854775808`, `1.5`, `"1.5"`, `1e3`, `"1e3"`, `"bad"`, `""`, `true`, `{}`, `[]`} {
		var banner Banner
		var film FilmDetailVo
		if json.Unmarshal([]byte(`{"mid":`+value+`}`), &banner) == nil || json.Unmarshal([]byte(`{"id":`+value+`}`), &film) == nil {
			t.Errorf("invalid ID accepted: %s", value)
		}
	}
}

func stringTrimQuotes(s string) string {
	if s[0] == '"' {
		return s[1 : len(s)-1]
	}
	return s
}

func TestBannerStorageKeepsNumericMovieIDs(t *testing.T) {
	data, err := marshalStoredBanners(Banners{{Id: "b", Mid: largeMovieID, Name: "影片"}})
	if err != nil {
		t.Fatal(err)
	}
	var fields []map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	if string(fields[0]["mid"]) != "648699567637856689" {
		t.Fatalf("storage representation changed: %s", data)
	}
	var banners Banners
	if err := json.Unmarshal(data, &banners); err != nil {
		t.Fatal(err)
	}
	if banners[0].Mid != largeMovieID || banners[0].Name != "影片" {
		t.Fatalf("legacy storage decode failed: %+v", banners)
	}
	for _, value := range []Banners{nil, {}} {
		data, err := marshalStoredBanners(value)
		if err != nil {
			t.Fatal(err)
		}
		want := "[]"
		if value == nil {
			want = "null"
		}
		if string(data) != want {
			t.Fatalf("empty storage changed: %s", data)
		}
	}
}

func TestExternalCMSMovieIDsRemainNumbers(t *testing.T) {
	data, err := json.Marshal(collect.FilmDetail{VodID: largeMovieID})
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	if string(fields["vod_id"]) != "648699567637856689" {
		t.Fatalf("CMS model changed: %s", data)
	}
	var got collect.FilmDetail
	if err := json.Unmarshal(data, &got); err != nil || got.VodID != largeMovieID {
		t.Fatalf("CMS ID decode changed: %+v %v", got, err)
	}
}
