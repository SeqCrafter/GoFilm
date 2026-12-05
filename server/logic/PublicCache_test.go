package logic_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"server/config"
	"server/logic"
	"server/model/system"
	"server/plugin/cache"
	"server/plugin/db"
	"server/router"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"gorm.io/gorm"
)

func setupPublicCacheTest(t *testing.T) (*miniredis.Miniredis, *atomic.Int32) {
	t.Helper()
	setupActivityTestDB(t)
	if err := db.Mdb.AutoMigrate(&system.SearchInfo{}, &system.SearchTag{}, &system.Topic{}); err != nil {
		t.Fatal(err)
	}
	const mid int64 = 648699567637856689
	stamp := time.Now().Unix()
	movie := system.MovieDetail{Mid: mid, Name: "缓存测试影片", Pid: 1, Cid: 2, Hits: 100, Year: "2026", UpdateTime: time.Now().Format(time.DateTime)}
	if err := db.Mdb.Create(&movie).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Mdb.Create(&system.SearchInfo{Mid: mid, Name: movie.Name, Pid: 1, Cid: 2, Hits: 100, Year: 2026, UpdateStamp: stamp}).Error; err != nil {
		t.Fatal(err)
	}
	tree := system.CategoryTree{Category: &system.Category{Id: 0, Name: "分类信息"}, Children: []*system.CategoryTree{
		{Category: &system.Category{Id: 1, Name: "电影", Show: true}, Children: []*system.CategoryTree{
			{Category: &system.Category{Id: 2, Pid: 1, Name: "动作片", Show: true}},
		}},
	}}
	if err := system.SaveCategoryTree(&tree); err != nil {
		t.Fatal(err)
	}
	if err := system.SaveBanners(system.Banners{{Id: "test", Mid: mid, Name: movie.Name}}); err != nil {
		t.Fatal(err)
	}
	if err := system.SaveTopic(system.Topic{Name: "测试专题", Mids: "648699567637856689"}); err != nil {
		t.Fatal(err)
	}
	for _, tag := range []system.SearchTag{
		{Pid: 1, Kind: "Area", Name: "中国大陆", Value: "中国大陆", Score: 10},
		{Pid: 1, Kind: "Area", Name: "美国", Value: "美国", Score: 20},
		{Pid: 1, Kind: "Plot", Name: "动作", Value: "动作", Score: 10},
		{Pid: 1, Kind: "Language", Name: "国语", Value: "国语", Score: 10},
	} {
		if err := db.Mdb.Create(&tag).Error; err != nil {
			t.Fatal(err)
		}
	}
	server := miniredis.RunT(t)
	store, err := cache.New("redis://"+server.Addr(), "integration:public", "")
	if err != nil {
		t.Fatal(err)
	}
	old := cache.Default
	cache.Default = store
	t.Cleanup(func() { cache.Default = old; _ = store.Close() })
	queries := new(atomic.Int32)
	if err := db.Mdb.Callback().Query().After("gorm:query").Register("test:public_cache_queries", func(*gorm.DB) { queries.Add(1) }); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Mdb.Callback().Query().Remove("test:public_cache_queries") })
	return server, queries
}

func TestPublicCacheHotReadsAvoidDatabaseAndPreserveIDs(t *testing.T) {
	server, queries := setupPublicCacheTest(t)
	r := router.SetupRouter()
	for _, path := range []string{
		"/api/index", "/api/navCategory", "/api/filmClassifySearch?Pid=1&Sort=hits",
		"/api/filmClassify?Pid=1", "/api/rank?period=week", "/api/rank/top?period=month",
	} {
		t.Run(path, func(t *testing.T) {
			get := func() string {
				w := httptest.NewRecorder()
				r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
				if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"code":0`) {
					t.Fatalf("API 失败: %s", w.Body.String())
				}
				return w.Body.String()
			}
			first := get()
			queries.Store(0)
			second := get()
			if queries.Load() != 0 {
				t.Fatalf("命中仍查询数据库 %d 次", queries.Load())
			}
			if path != "/api/navCategory" && (!strings.Contains(second, `"648699567637856689"`) || strings.Contains(second, `:648699567637856689`)) {
				t.Fatalf("缓存导致影片 ID 精度丢失: %s", second)
			}
			// map 与结构体重编码字段顺序可能不同，比较 JSON 语义而不是字节顺序。
			var a, b any
			if json.Unmarshal([]byte(first), &a) != nil || json.Unmarshal([]byte(second), &b) != nil {
				t.Fatal("无效 JSON")
			}
			one, _ := json.Marshal(a)
			two, _ := json.Marshal(b)
			if string(one) != string(two) {
				t.Fatalf("命中改变 API 数据: %s / %s", one, two)
			}
		})
	}
	// Redis 模式不得把首页响应再存回数据库，否则缓存命中仍依赖 SQL。
	if system.KVExists(config.IndexCacheKey) {
		t.Fatal("Redis 模式写入了旧首页数据库缓存")
	}
	for _, key := range server.Keys() {
		if server.TTL(key) <= 0 {
			t.Fatalf("缓存键没有过期时间: %s", key)
		}
	}
}

func TestPublicCachePaginationLimitsAndTags(t *testing.T) {
	_, queries := setupPublicCacheTest(t)
	params := system.SearchTagsVO{Pid: 1, Sort: "score"}
	page := system.Page{Current: 1, PageSize: 30}
	first := logic.IL.GetFilmsByTags(params, &page)
	queries.Store(0)
	cachedPage := system.Page{Current: 1, PageSize: 30}
	second := logic.IL.GetFilmsByTags(params, &cachedPage)
	if queries.Load() != 0 || page != cachedPage || page.Total != 1 || len(first) != len(second) {
		t.Fatalf("分页缓存错误: %+v %+v", page, cachedPage)
	}
	for _, p := range []system.Page{{Current: 4, PageSize: 30}, {Current: 1, PageSize: 100}} {
		logic.IL.GetFilmsByTags(params, &p)
		queries.Store(0)
		logic.IL.GetFilmsByTags(params, &p)
		if queries.Load() == 0 {
			t.Fatal("不应缓存深页或大分页")
		}
	}
	params.Area = "中国大陆"
	page = system.Page{Current: 1, PageSize: 30}
	logic.IL.GetFilmsByTags(params, &page)
	queries.Store(0)
	logic.IL.GetFilmsByTags(params, &page)
	if queries.Load() == 0 {
		t.Fatal("任意筛选组合不应缓存")
	}
	tags := system.GetTagsByTitle(1, "Area")
	if len(tags) != 2 || tags[0] != "美国:美国" {
		t.Fatalf("标签排序变化: %+v", tags)
	}
	queries.Store(0)
	system.GetTagsByTitle(1, "Area")
	if queries.Load() != 0 {
		t.Fatal("标签命中仍访问数据库")
	}
	years := system.GetTagsByTitle(1, "Year")
	if len(years) != 12 || !strings.HasPrefix(years[0], time.Now().Format("2006")) {
		t.Fatalf("年份异常: %+v", years)
	}
}

func TestPublicCacheWriteInvalidationAndPrivateConfig(t *testing.T) {
	server, _ := setupPublicCacheTest(t)
	logic.IL.IndexPage()
	if err := system.SaveBanners(system.Banners{{Id: "new", Name: "新轮播"}}); err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(logic.IL.IndexPage())
	if !strings.Contains(string(data), "新轮播") {
		t.Fatal("轮播更新未失效首页")
	}
	if err := system.SaveTopic(system.Topic{Name: "新增专题"}); err != nil {
		t.Fatal(err)
	}
	data, _ = json.Marshal(logic.IL.IndexPage())
	if !strings.Contains(string(data), "新增专题") {
		t.Fatal("专题更新未失效首页")
	}
	tree := system.GetCategoryTree()
	tree.Children[0].Name = "电影新名称"
	if err := system.SaveCategoryTree(&tree); err != nil {
		t.Fatal(err)
	}
	if got := logic.IL.GetNavCategory(); len(got) != 1 || got[0].Name != "电影新名称" {
		t.Fatalf("分类未失效: %+v", got)
	}
	if err := system.SaveSiteBasic(system.BasicConfig{SiteName: "私密测试", TurnstileSecretKey: "test-private-secret"}); err != nil {
		t.Fatal(err)
	}
	if system.GetSiteBasic().TurnstileSecretKey != "test-private-secret" {
		t.Fatal("私有配置读取变化")
	}
	for _, key := range server.Keys() {
		value, _ := server.Get(key)
		if strings.Contains(value, "test-private-secret") {
			t.Fatal("私钥进入 Redis")
		}
	}
	logic.IL.SearchTags(1)
	if err := db.Mdb.Model(&system.SearchTag{}).Where("kind = ? AND value = ?", "Area", "中国大陆").Update("score", 100).Error; err != nil {
		t.Fatal(err)
	}
	logic.IL.ClearIndexCache()
	if got := system.GetTagsByTitle(1, "Area"); got[0] != "中国大陆:中国大陆" {
		t.Fatalf("手动清理未失效标签: %+v", got)
	}
}

func TestCacheClearRequiresAdmin(t *testing.T) {
	setupPublicCacheTest(t)
	r := router.SetupRouter()
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/cache/del", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("匿名清理缓存未被拒绝: %d", w.Code)
	}
	member := managedToken(t, 11)
	w, _ = managedCall(t, r, http.MethodGet, "/api/cache/del", member, "")
	if w.Code != http.StatusForbidden {
		t.Fatalf("普通用户可清理缓存: %d", w.Code)
	}
	admin := seedManagedAdmin(t, 21)
	w, response := managedCall(t, r, http.MethodGet, "/api/cache/del", admin, "")
	if w.Code != http.StatusOK || response.Code != 0 {
		t.Fatalf("管理员清理失败: %s", w.Body.String())
	}
}
