package conver

import (
	"encoding/json"
	"server/model/collect"
	"testing"
)

func TestJuliangDetailAndPlaybackGroups(t *testing.T) {
	// Real response shape: large int64 ID, numeric serial, no play-note separator.
	const raw = `{"vod_id":648699567637856689,"type_id":502,"type_id_1":5,"vod_serial":0,"vod_name":"fixture","vod_play_from":"unsupported$$$jlplayer$$$jlm3u8","vod_play_note":"","vod_play_url":"全集$https://example.invalid/page$$$第1集$https://example.invalid/player?id=1&sign=a$b#第2集$https://example.invalid/player?id=2$$$第1集$https://example.invalid/smart.m3u8?key=a%2Bb&part=1#第2集$https://example.invalid/2/smart.m3u8"}`
	var detail collect.FilmDetail
	if err := json.Unmarshal([]byte(raw), &detail); err != nil {
		t.Fatal(err)
	}
	if detail.VodID != 648699567637856689 || detail.VodSerial != "0" {
		t.Fatalf("decoded: %+v", detail)
	}
	got := ConvertFilmDetail(detail)
	if len(got.PlayFrom) != 2 || got.PlayFrom[0] != "jlplayer" || got.PlayFrom[1] != "jlm3u8" || len(got.PlayList) != 2 {
		t.Fatalf("groups not aligned: %+v", got)
	}
	if len(got.PlayList[0]) != 2 || got.PlayList[0][0].Link != "https://example.invalid/player?id=1&sign=a$b" {
		t.Fatalf("player URL altered: %+v", got.PlayList)
	}
	if got.PlayList[1][0].Link != "https://example.invalid/smart.m3u8?key=a%2Bb&part=1" {
		t.Fatal(got.PlayList)
	}
}

func TestFilmSerialCompatibility(t *testing.T) {
	for _, tc := range []struct{ value, want string }{{`"12"`, "12"}, {`12`, "12"}, {`null`, ""}} {
		var d collect.FilmDetail
		if err := json.Unmarshal([]byte(`{"vod_serial":`+tc.value+`}`), &d); err != nil || d.VodSerial != tc.want {
			t.Fatalf("%s: %q %v", tc.value, d.VodSerial, err)
		}
	}
	got := ConvertFilmDetail(collect.FilmDetail{VodPlayFrom: "jlm3u8", VodPlayURL: "全集$https://example.invalid/smart.m3u8"})
	if len(got.PlayFrom) != 1 || got.PlayFrom[0] != "jlm3u8" {
		t.Fatal(got.PlayFrom)
	}
}
