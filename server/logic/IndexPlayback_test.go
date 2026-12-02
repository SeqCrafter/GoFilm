package logic_test

import (
	"server/logic"
	"server/model/system"
	"server/plugin/db"
	"testing"
)

func TestIndexPlaybackGroupsAndRemovedSources(t *testing.T) {
	setupActivityTestDB(t)
	if err := db.Mdb.AutoMigrate(&system.SysConfig{}, &system.SlaveMovieInfo{}); err != nil {
		t.Fatal(err)
	}
	if err := system.SaveCollectSourceList([]system.FilmSource{
		{Id: "juliang", Name: "巨量资源", Grade: system.MasterCollect},
		{Id: "configured-slave", Name: "configured", Grade: system.SlaveCollect, State: true},
	}); err != nil {
		t.Fatal(err)
	}
	groups := system.MoviePlayList{
		{{Episode: "1", Link: "https://example.invalid/player?x=1"}},
		{{Episode: "1", Link: "https://example.invalid/smart.m3u8?x=2"}},
	}
	if err := db.Mdb.Model(&system.MovieDetail{}).Where("mid = ?", 1001).Updates(map[string]any{"play_list": groups, "play_from": system.FromList{"jlplayer", "jlm3u8"}}).Error; err != nil {
		t.Fatal(err)
	}
	for _, sid := range []string{"removed", "configured-slave"} {
		row := system.SlaveMovieInfo{Sid: sid, Mid: system.GenerateHashKey("测试影片"), PlayFrom: system.FromList{"jlplayer", "jlm3u8"}, PlayList: groups}
		if err := db.Mdb.Create(&row).Error; err != nil {
			t.Fatal(err)
		}
	}
	got := logic.IL.GetFilmDetail(1001)
	if len(got.List) != 4 {
		t.Fatalf("groups: %+v", got.List)
	}
	for _, item := range got.List {
		if item.Id == "removed" {
			t.Fatal("removed source resurrected")
		}
	}
	if got.List[0].Id != "juliang" || got.List[0].PlayFrom != "jlplayer" || got.List[1].Id != "juliang:1" || got.List[1].PlayFrom != "jlm3u8" {
		t.Fatalf("master groups: %+v", got.List)
	}
	if got.List[2].PlayFrom != "jlplayer" || got.List[3].PlayFrom != "jlm3u8" {
		t.Fatalf("slave groups: %+v", got.List)
	}
	// 播放详情返回的每条线路都必须能保存观看记录，不能退回仅有 default 的列表。
	for _, source := range got.List {
		t.Run(source.Id, func(t *testing.T) {
			history, err := logic.AL.UpsertHistory(11, 1001, source.Id, 0, "", 0, 0)
			if err != nil {
				t.Fatalf("save history for playback source %q: %v", source.Id, err)
			}
			if history.SourceID != source.Id || history.Episode != source.LinkList[0].Episode {
				t.Fatalf("history does not match playback source: %+v", history)
			}
		})
	}
	if _, err := logic.AL.ValidateHistoryEpisode(1001, "removed", 0); err == nil {
		t.Fatal("removed source accepted for history")
	}
}
