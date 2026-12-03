package spider

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"server/model/system"
	"server/plugin/common/util"
	"server/plugin/db"
	"strconv"
	"strings"
	"testing"
)

func TestXMLCollectCategoriesDetailsAndStorage(t *testing.T) {
	setupCollectDB(t)
	var actions []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		actions = append(actions, q.Get("ac"))
		if q.Get("keep") != "yes" || q.Get("limit") != "1" {
			t.Errorf("基础参数丢失: %s", r.URL)
		}
		if q.Get("ac") == "" {
			fmt.Fprint(w, `<rss><list page="1" pagecount="2" pagesize="1" recordcount="2"/><class><ty id="2">电视剧</ty><ty id="201" pid="2"><![CDATA[内地剧]]></ty></class></rss>`)
			return
		}
		if q.Get("ac") != "videolist" {
			t.Errorf("XML 详情 action 错误: %s", r.URL)
		}
		pg, _ := strconv.Atoi(q.Get("pg"))
		fmt.Fprintf(w, `<rss version="5.1"><list page="%d" pagecount="2" pagesize="1" recordcount="2"><video><id>%d</id><tid>201</tid><name>测试影片%d</name><type>内地剧</type><year>2026</year><last>2026-12-03 04:43:22</last><actor>演员</actor><director><![CDATA[导演]]></director><note><![CDATA[更新中]]></note><des><![CDATA[<p>简介</p>]]></des><dl><dd flag="jlplayer">第1集$https://example.invalid/player/%d?x=1&amp;y=2</dd><dd flag="m3u8"><![CDATA[第2集$https://example.invalid/2.m3u8?token=a$b]]></dd></dl></video></list></rss>`, pg, int64(648847720051704240)+int64(pg), pg, pg)
	}))
	defer srv.Close()
	source := system.FilmSource{Id: "xml", Name: "XML", ResultModel: system.XmlResult, Grade: system.SlaveCollect,
		Uri: srv.URL + "?ac=detail&keep=yes&limit=1"}
	classes, err := GetRemoteClassList(&source)
	if err != nil || len(classes) != 2 || classes[1].TypePid != 2 || classes[1].TypeName != "内地剧" {
		t.Fatalf("分类: %+v %v", classes, err)
	}
	core := collectorFor(&source)
	list, err := core.GetFilmDetail(util.RequestInfo{Uri: source.Uri, Params: url.Values{"pg": {"1"}}})
	if err != nil || len(list) != 1 {
		t.Fatalf("详情: %+v %v", list, err)
	}
	film := list[0]
	if film.Mid != 648847720051704241 || film.Actor != "演员" || film.Director != "导演" || film.Content != "<p>简介</p>" || film.ReleaseDate != "2026" || film.AddTime == 0 {
		t.Fatalf("XML 字段转换错误: %+v", film)
	}
	if len(film.PlayList) != 2 || film.PlayFrom[0] != "jlplayer" || film.PlayList[0][0].Link != "https://example.invalid/player/1?x=1&y=2" || film.PlayList[1][0].Link != "https://example.invalid/2.m3u8?token=a$b" {
		t.Fatalf("播放组错位或 URL 丢失: %+v", film)
	}
	if err := CollectApiTest(source); err != nil {
		t.Fatal(err)
	}
	if err := collectPages(&source, util.RequestInfo{Uri: source.Uri, Params: url.Values{"h": {"1"}}}); err != nil {
		t.Fatal(err)
	}
	// 两页均缺豆瓣 ID，仍必须是两部不同影片；重新采集不能互相覆盖。
	if err := collectPages(&source, util.RequestInfo{Uri: source.Uri, Params: url.Values{"h": {"1"}}}); err != nil {
		t.Fatal(err)
	}
	var rows []system.SlaveMovieInfo
	if err := db.Mdb.Where("sid = ?", source.Id).Find(&rows).Error; err != nil || len(rows) != 2 {
		t.Fatalf("附站落库错误: %+v %v", rows, err)
	}
	if err := system.SaveCategoryTree(&system.CategoryTree{Category: &system.Category{Id: 0}, Children: []*system.CategoryTree{
		{Category: &system.Category{Id: 2, Name: "电视剧", Show: true}, Children: []*system.CategoryTree{
			{Category: &system.Category{Id: 201, Pid: 2, Name: "内地剧", Show: true}},
		}},
	}}); err != nil {
		t.Fatal(err)
	}
	source.Grade = system.MasterCollect
	collectFilmById("648847720051704241", &source)
	var movie system.MovieDetail
	if err := db.Mdb.Where("mid = ?", int64(648847720051704241)).First(&movie).Error; err != nil || len(movie.PlayFrom) != 2 {
		t.Fatalf("主站按 ID 更新失败: %+v %v", movie, err)
	}
	if actions[0] != "" {
		t.Fatalf("分类未删除基础 action: %v", actions)
	}
}

func TestXMLRejectsInvalidResponses(t *testing.T) {
	for _, body := range []string{
		`<rss/>`, `<html>错误</html>`, `<rss><list page="1" pagecount="-1"/></rss>`,
		`<rss><list page="1" pagecount="0" recordcount="1"><video><id>1</id><name>片名</name></video></list></rss>`,
		`<rss><list page="1" pagecount="1"><video><name>缺ID</name></video></list></rss>`,
		`<rss><list page="1" pagecount="1"><video><id>1</id><name>无播放地址</name></video></list></rss>`,
	} {
		t.Run(body, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, body) }))
			defer srv.Close()
			if err := CollectApiTest(system.FilmSource{Uri: srv.URL, ResultModel: system.XmlResult}); err == nil {
				t.Fatal("接受了无效或无法采集的 XML")
			}
		})
	}
	var fd struct {
		Value string `xml:"name"`
	}
	if err := decodeXML([]byte(`<?xml version="1.0" encoding="ISO-8859-1"?><video><name>caf`+"\xe9"+`</name></video>`), &fd); err != nil || fd.Value != "café" {
		t.Fatalf("XML 编码解析失败: %q %v", fd.Value, err)
	}
}

// 仅显式指定环境变量时读取真实资源站，默认测试不依赖外部网络、不写入片库。
func TestJuliangXMLLive(t *testing.T) {
	uri := os.Getenv("JULIANG_XML_TEST_URL")
	if uri == "" {
		t.Skip("未启用真实巨量 XML 接口验证")
	}
	source := system.FilmSource{Uri: uri, ResultModel: system.XmlResult}
	classes, err := GetRemoteClassList(&source)
	if err != nil || len(classes) == 0 {
		t.Fatalf("真实分类失败: %v", err)
	}
	foundParent := false
	for _, c := range classes {
		foundParent = foundParent || c.TypePid > 0
	}
	if !foundParent {
		t.Fatal("没有保留巨量父分类")
	}
	core := collectorFor(&source)
	count, err := core.GetPageCount(util.RequestInfo{Uri: uri, Params: url.Values{"limit": {"1"}}})
	if err != nil || count < 1 {
		t.Fatalf("真实分页失败: %d %v", count, err)
	}
	list, err := core.GetFilmDetail(util.RequestInfo{Uri: uri, Params: url.Values{"pg": {"1"}, "limit": {"1"}}})
	if err != nil || len(list) != 1 || len(list[0].PlayList) == 0 {
		t.Fatalf("真实详情失败: %+v %v", list, err)
	}
	if !strings.Contains(strings.Join(list[0].PlayFrom, ","), "jlplayer") {
		t.Fatal("未保留 jlplayer")
	}
}
