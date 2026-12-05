package logic_test

import (
	"server/logic"
	"server/model/system"
	"server/plugin/db"
	"strings"
	"testing"
)

// seedHitsToolData 在测试影片(1001)之外补充影片与对应的检索行
func seedHitsToolData(t *testing.T) {
	t.Helper()
	if err := db.Mdb.AutoMigrate(&system.SearchInfo{}); err != nil {
		t.Fatal(err)
	}
	movies := []system.MovieDetail{
		{Mid: 1002, Name: "测试影片二", Hits: 20},
		{Mid: 1003, Name: "繁花 (2023)", Hits: 0},
	}
	if err := db.Mdb.Create(&movies).Error; err != nil {
		t.Fatal(err)
	}
	// 测试影片由 setupActivityTestDB 建入, 初始热度为 0
	searches := []system.SearchInfo{
		{Mid: 1001, Name: "测试影片", Hits: 0},
		{Mid: 1003, Name: "繁花 (2023)", Hits: 0},
	}
	if err := db.Mdb.Create(&searches).Error; err != nil {
		t.Fatal(err)
	}
}

func hitsByMid(t *testing.T, mid int64) (int64, int64) {
	t.Helper()
	var movie system.MovieDetail
	if err := db.Mdb.Where("mid = ?", mid).First(&movie).Error; err != nil {
		t.Fatal(err)
	}
	var search system.SearchInfo
	if err := db.Mdb.Where("mid = ?", mid).First(&search).Error; err != nil {
		t.Fatal(err)
	}
	return movie.Hits, search.Hits
}

func TestToolBatchHitsMatchAndUpdate(t *testing.T) {
	setupActivityTestDB(t)
	seedHitsToolData(t)
	// 详情表初始热度为 0, 增加 500 后应为 500
	results, err := logic.TL.BatchFilmHits(logic.HitsToolRequest{
		Names:   []string{"测试影片", " 繁花 ", "测试", "不存在的影片", "测试影片"},
		Value:   500,
		Mode:    "add",
		Refresh: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 4 {
		t.Fatalf("重复名称未去重: %+v", results)
	}
	if results[0].Status != system.FilmHitsUpdated || results[0].Hits != 500 {
		t.Fatalf("精确匹配失败: %+v", results[0])
	}
	if results[1].Status != system.FilmHitsSimilar || results[1].Hits != 500 ||
		len(results[1].Matches) != 1 || results[1].Matches[0] != "繁花 (2023)" {
		t.Fatalf("模糊匹配失败: %+v", results[1])
	}
	if results[2].Status != system.FilmHitsAmbiguous || len(results[2].Matches) != 2 {
		t.Fatalf("候选冲突未拦截: %+v", results[2])
	}
	if results[3].Status != system.FilmHitsMissing {
		t.Fatalf("未匹配状态异常: %+v", results[3])
	}
	if movieHits, searchHits := hitsByMid(t, 1001); movieHits != 500 || searchHits != 500 {
		t.Fatalf("热度未同步到两张表: movie=%d search=%d", movieHits, searchHits)
	}
	// 冲突的候选不能被修改
	var conflicted system.MovieDetail
	if err := db.Mdb.Where("mid = ?", 1002).First(&conflicted).Error; err != nil {
		t.Fatal(err)
	}
	if conflicted.Hits != 20 {
		t.Fatalf("候选影片被误改: %d", conflicted.Hits)
	}
	// 勾选刷新时同步更新时间, 使影片进入本周热播榜
	var refreshed system.SearchInfo
	if err := db.Mdb.Where("mid = ?", 1001).First(&refreshed).Error; err != nil {
		t.Fatal(err)
	}
	if refreshed.UpdateStamp <= 0 {
		t.Fatal("勾选刷新后 update_stamp 未更新")
	}
}

func TestToolBatchHitsAddsOne(t *testing.T) {
	setupActivityTestDB(t)
	seedHitsToolData(t)
	results, err := logic.TL.BatchFilmHits(logic.HitsToolRequest{
		Names: []string{"测试影片"}, Value: 1, Mode: "add", Refresh: false,
	})
	if err != nil || len(results) != 1 || results[0].Hits != 1 {
		t.Fatalf("增加 1 热度失败: %v %+v", err, results)
	}
	if movieHits, searchHits := hitsByMid(t, 1001); movieHits != 1 || searchHits != 1 {
		t.Fatalf("热度未同步: movie=%d search=%d", movieHits, searchHits)
	}
}

func TestToolBatchHitsSetModeKeepsUpdateStamp(t *testing.T) {
	setupActivityTestDB(t)
	seedHitsToolData(t)
	results, err := logic.TL.BatchFilmHits(logic.HitsToolRequest{
		Names: []string{"测试影片"}, Value: 0, Mode: "set", Refresh: false,
	})
	if err != nil || len(results) != 1 || results[0].Hits != 0 {
		t.Fatalf("设为指定值失败: %v %+v", err, results)
	}
	var search system.SearchInfo
	if err := db.Mdb.Where("mid = ?", 1001).First(&search).Error; err != nil {
		t.Fatal(err)
	}
	if search.UpdateStamp != 0 {
		t.Fatalf("未勾选刷新时不应修改更新时间: %d", search.UpdateStamp)
	}
}

func TestToolBatchHitsRejectsInvalidRequest(t *testing.T) {
	setupActivityTestDB(t)
	seedHitsToolData(t)
	cases := []logic.HitsToolRequest{
		{Names: nil, Value: 100, Mode: "add"},
		{Names: []string{"  ", ""}, Value: 100, Mode: "add"},
		{Names: []string{"测试影片"}, Value: 100, Mode: "unknown"},
		{Names: []string{"测试影片"}, Value: -1, Mode: "add"},
		{Names: []string{"测试影片"}, Value: logic.HitsToolMaxValue + 1, Mode: "add"},
		{Names: []string{strings.Repeat("影", 101)}, Value: 100, Mode: "add"},
		{Names: make([]string, logic.HitsToolMaxNames+1), Value: 100, Mode: "add"},
	}
	for _, req := range cases {
		if _, err := logic.TL.BatchFilmHits(req); err == nil {
			t.Errorf("非法参数未被拒绝: %+v", req)
		}
	}
}
