package logic_test

import (
	"server/logic"
	"server/model/system"
	"server/plugin/db"
	"testing"
)

// 不同资源站的影片 ID 无需一致：附站按名称或豆瓣 ID 匹配到同一部主站影片。
func TestDifferentUpstreamIDsMergeIntoOneFilm(t *testing.T) {
	setupActivityTestDB(t)
	if err := system.SaveCollectSourceList([]system.FilmSource{
		{Id: "master", Name: "主站", Grade: system.MasterCollect, State: true},
		{Id: "by-name", Name: "名称匹配站", Grade: system.SlaveCollect, State: true},
		{Id: "by-douban", Name: "豆瓣匹配站", Grade: system.SlaveCollect, State: true},
	}); err != nil {
		t.Fatal(err)
	}
	if err := db.Mdb.Model(&system.MovieDetail{}).Where("mid = ?", 1001).Update("db_id", 123).Error; err != nil {
		t.Fatal(err)
	}
	nameMatch := system.MovieDetail{Mid: 9007199254740993, Name: "测试 影片", PlayFrom: system.FromList{"m3u8"},
		PlayList: system.MoviePlayList{{{Episode: "第一集", Link: "https://example.invalid/a.m3u8"}}}}
	idMatch := system.MovieDetail{Mid: 8002, Name: "不同片名但同豆瓣影片", DbId: 123, PlayFrom: system.FromList{"jlplayer"},
		PlayList: system.MoviePlayList{{{Episode: "第一集", Link: "https://example.invalid/player/b"}}}}
	for i := 0; i < 2; i++ {
		if err := system.UpdateSitePlayList("by-name", []system.MovieDetail{nameMatch}); err != nil {
			t.Fatal(err)
		}
		if err := system.UpdateSitePlayList("by-douban", []system.MovieDetail{idMatch}); err != nil {
			t.Fatal(err)
		}
	}
	var movieCount, slaveCount int64
	db.Mdb.Model(&system.MovieDetail{}).Count(&movieCount)
	db.Mdb.Model(&system.SlaveMovieInfo{}).Count(&slaveCount)
	if movieCount != 1 || slaveCount != 2 {
		t.Fatalf("重采生成重复记录: 影片=%d 附站资源=%d", movieCount, slaveCount)
	}
	got := logic.IL.GetFilmDetail(1001)
	if len(got.List) != 3 {
		t.Fatalf("未合并主站及两个附站线路: %+v", got.List)
	}
	ids := map[string]bool{}
	for _, line := range got.List {
		ids[line.Id] = true
		if len(line.LinkList) == 0 {
			t.Fatal("返回空线路", line.Id)
		}
	}
	if !ids["master"] || !ids["by-name"] || !ids["by-douban"] {
		t.Fatalf("缺失可切换的来源: %+v", ids)
	}
}
