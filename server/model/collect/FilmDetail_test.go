package collect

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestFilmDetailScoreNumJSON(t *testing.T) {
	tests := []struct {
		name    string
		field   string
		want    int64
		wantErr bool
	}{
		{name: "数字", field: `"vod_score_num":123`, want: 123},
		{name: "数字字符串", field: `"vod_score_num":"123"`, want: 123},
		{name: "零字符串", field: `"vod_score_num":"0"`},
		{name: "空字符串", field: `"vod_score_num":""`},
		{name: "空白字符串", field: `"vod_score_num":"  "`},
		{name: "带空白的数字", field: `"vod_score_num":" 123 "`, want: 123},
		{name: "null", field: `"vod_score_num":null`},
		{name: "缺失"},
		{name: "整数上限", field: `"vod_score_num":"9223372036854775807"`, want: 9223372036854775807},
		{name: "非法字符串", field: `"vod_score_num":"abc"`, wantErr: true},
		{name: "小数字符串", field: `"vod_score_num":"1.5"`, wantErr: true},
		{name: "小数", field: `"vod_score_num":1.5`, wantErr: true},
		{name: "字符串溢出", field: `"vod_score_num":"9223372036854775808"`, wantErr: true},
		{name: "数字溢出", field: `"vod_score_num":9223372036854775808`, wantErr: true},
		{name: "布尔值", field: `"vod_score_num":true`, wantErr: true},
		{name: "对象", field: `"vod_score_num":{}`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fields := `"vod_id":42,"vod_name":"测试影片","vod_serial":12`
			if tt.field != "" {
				fields += "," + tt.field
			}
			var page FilmDetailLPage
			err := json.Unmarshal([]byte(`{"code":1,"list":[{`+fields+`}]}`), &page)
			if tt.wantErr {
				if err == nil || !strings.Contains(err.Error(), "vod_score_num") {
					t.Fatalf("应返回字段解析错误，实际为 %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			fd := page.List[0]
			if fd.VodScoreNum != tt.want || fd.VodSerial != "12" || fd.VodID != 42 || fd.VodName != "测试影片" {
				t.Fatalf("字段解析异常: %+v", fd)
			}
			encoded, err := json.Marshal(fd)
			if err != nil {
				t.Fatal(err)
			}
			var roundTrip FilmDetail
			if err := json.Unmarshal(encoded, &roundTrip); err != nil {
				t.Fatal(err)
			}
			if roundTrip.VodScoreNum != tt.want || roundTrip.VodSerial != "12" {
				t.Fatalf("重新编解码后字段发生变化: %+v", roundTrip)
			}
		})
	}
}
