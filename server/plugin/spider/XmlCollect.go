package spider

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"net/url"
	"server/model/collect"
	"server/model/system"
	"server/plugin/common/conver"
	"server/plugin/common/util"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/html/charset"
)

// collectorFor 所有采集入口按站点已保存的格式分派，不自动猜测或降级格式。
func collectorFor(s *system.FilmSource) FilmCollect {
	switch s.ResultModel {
	case system.JsonResult:
		return &JsonCollect{}
	case system.XmlResult:
		return &XmlCollect{}
	default:
		return nil
	}
}

func decodeXML(data []byte, target any) error {
	d := xml.NewDecoder(bytes.NewReader(data))
	d.CharsetReader = charset.NewReaderLabel
	return d.Decode(target)
}

func (xc *XmlCollect) GetClassList(r util.RequestInfo) ([]collect.FilmClass, error) {
	r = util.CopyRequestInfo(r)
	// 巨量及苹果 CMS 的默认列表返回分类；明确删除基础 URL 里可能携带的 ac。
	r.Params["ac"] = nil
	r.Params.Set("pg", "1")
	util.ApiGet(&r)
	if len(r.Resp) == 0 {
		return nil, respEmptyError(r)
	}
	var rss collect.RssL
	if err := decodeXML(r.Resp, &rss); err != nil {
		return nil, fmt.Errorf("XML 分类数据解析失败: %w", err)
	}
	if len(rss.ClassXL.ClassX) == 0 {
		return nil, errors.New("采集站没有返回 XML 分类信息")
	}
	list := make([]collect.FilmClass, 0, len(rss.ClassXL.ClassX))
	for _, c := range rss.ClassXL.ClassX {
		name := strings.TrimSpace(c.Value)
		if c.ID <= 0 || name == "" || c.Pid == c.ID {
			return nil, errors.New("采集站返回无效 XML 分类")
		}
		list = append(list, collect.FilmClass{TypeID: c.ID, TypePid: c.Pid, TypeName: name})
	}
	return list, nil
}

func (xc *XmlCollect) GetCategoryTree(r util.RequestInfo) (*system.CategoryTree, error) {
	classes, err := xc.GetClassList(r)
	if err != nil {
		return nil, err
	}
	return conver.GenCategoryTree(classes), nil
}

func (xc *XmlCollect) detailPage(r util.RequestInfo) (*collect.FilmDetailPageX, error) {
	r = util.CopyRequestInfo(r)
	// XML 详情 action 与 JSON 不同，分页探测必须与实际详情保持一致。
	r.Params.Set("ac", "videolist")
	util.ApiGet(&r)
	if len(r.Resp) == 0 {
		return nil, respEmptyError(r)
	}
	var rss collect.RssD
	if err := decodeXML(r.Resp, &rss); err != nil {
		return nil, fmt.Errorf("XML 影片数据解析失败: %w", err)
	}
	p := &rss.List
	page, err := strconv.Atoi(p.Page)
	if p.XMLName.Local != "list" || err != nil || page < 1 || p.PageCount < 0 || p.RecordCount < 0 ||
		(p.PageCount == 0 && (p.RecordCount > 0 || len(p.Videos) > 0)) {
		return nil, errors.New("采集站返回无效 XML 分页信息")
	}
	return p, nil
}

func (xc *XmlCollect) GetPageCount(r util.RequestInfo) (int, error) {
	r = util.CopyRequestInfo(r)
	r.Params.Set("pg", "1")
	p, err := xc.detailPage(r)
	if err != nil {
		return 0, err
	}
	return p.PageCount, nil
}

func (xc *XmlCollect) GetFilmDetail(r util.RequestInfo) ([]system.MovieDetail, error) {
	p, err := xc.detailPage(r)
	if err != nil {
		return nil, err
	}
	list := make([]system.MovieDetail, 0, len(p.Videos))
	for _, v := range p.Videos {
		if v.ID <= 0 || strings.TrimSpace(v.Name.Text) == "" {
			return nil, errors.New("采集站返回的 XML 影片缺少有效 ID 或名称")
		}
		fd := collect.FilmDetail{
			VodID: v.ID, TypeID: v.Tid, TypeName: strings.TrimSpace(v.Type),
			VodName: strings.TrimSpace(v.Name.Text), VodPic: strings.TrimSpace(v.Pic),
			VodActor: v.Actor.Text, VodDirector: v.Director.Text, VodContent: v.Des.Text,
			VodRemarks: v.Note.Text, VodSerial: v.State, VodLang: v.Lang, VodArea: v.Area,
			VodYear: v.Year, VodPubDate: v.PubDate, VodTime: v.Last,
			VodDouBanID: v.DoubanID, VodDouBanScore: v.Score,
		}
		if fd.VodPubDate == "" {
			fd.VodPubDate = v.Year
		}
		if last, err := time.ParseInLocation("2006-01-02 15:04:05", v.Last, time.Local); err == nil {
			fd.VodTimeAdd = last.Unix()
		}
		var from, groups []string
		for _, dd := range v.DL.DD {
			from = append(from, strings.TrimSpace(dd.Flag))
			groups = append(groups, strings.TrimSpace(dd.Value))
		}
		fd.VodPlayFrom, fd.VodPlayURL = strings.Join(from, "$$$"), strings.Join(groups, "$$$")
		list = append(list, conver.ConvertFilmDetail(fd))
	}
	return list, nil
}

// testCollector 使用真实详情转换验证接口，防止仅根元素合法的 XML 被误判为可采集。
func testCollector(s system.FilmSource) error {
	core := collectorFor(&s)
	if core == nil {
		return errors.New("不支持的采集接口格式")
	}
	list, err := core.GetFilmDetail(util.RequestInfo{Uri: s.Uri, Params: url.Values{"pg": {"1"}}})
	if err != nil {
		return fmt.Errorf("资源接口测试失败: %w", err)
	}
	if len(list) == 0 {
		return errors.New("资源接口没有返回可验证的影片详情")
	}
	if s.ResultModel == system.XmlResult {
		for _, film := range list {
			if len(film.PlayList) > 0 {
				return nil
			}
		}
		return errors.New("XML 接口没有返回受支持的播放地址，请确认提供的是详情采集接口")
	}
	return nil
}
