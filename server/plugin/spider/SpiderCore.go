package spider

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"server/model/collect"
	"server/model/system"
	"server/plugin/common/conver"
	"server/plugin/common/util"
)

/*
	Spider 数据 爬取 & 处理 & 转换
*/

type FilmCollect interface {
	GetClassList(r util.RequestInfo) ([]collect.FilmClass, error)
	// GetCategoryTree 获取影视分类数据
	GetCategoryTree(r util.RequestInfo) (*system.CategoryTree, error)
	// GetPageCount 获取API接口的分页页数
	GetPageCount(r util.RequestInfo) (count int, err error)
	// GetFilmDetail 获取影片详情信息,返回影片详情列表
	GetFilmDetail(r util.RequestInfo) (list []system.MovieDetail, err error)
}

// respEmptyError 响应为空时返回请求错误, 没有请求错误则说明采集站返回了空内容
func respEmptyError(r util.RequestInfo) error {
	if len(r.Err) > 0 {
		return errors.New(r.Err)
	}
	return errors.New("采集站返回内容为空")
}

// ------------------------------------------------- JSON Collect -------------------------------------------------

// JsonCollect 处理返回值为JSON格式的采集数据
type JsonCollect struct {
}

// GetClassList 获取采集站原始分类列表
func (jc *JsonCollect) GetClassList(r util.RequestInfo) ([]collect.FilmClass, error) {
	r = util.CopyRequestInfo(r)
	// 设置请求参数信息
	r.Params.Set(`ac`, "list")
	r.Params.Set(`pg`, "1")
	// 执行请求, 获取一次list数据
	util.ApiGet(&r)
	if len(r.Resp) <= 0 {
		log.Println("filmListPage 数据获取异常 : Resp Is Empty")
		return nil, respEmptyError(r)
	}
	filmListPage := collect.FilmListPage{}
	if err := json.Unmarshal(r.Resp, &filmListPage); err != nil {
		return nil, errors.New("分类数据解析失败: " + err.Error())
	}
	if filmListPage.Code != 1 {
		return nil, fmt.Errorf("采集站分类请求失败: %s", filmListPage.Msg)
	}
	if len(filmListPage.Class) == 0 {
		return nil, errors.New("采集站没有返回分类信息")
	}
	return filmListPage.Class, nil
}

// GetCategoryTree 获取分类树形数据
func (jc *JsonCollect) GetCategoryTree(r util.RequestInfo) (*system.CategoryTree, error) {
	cl, err := jc.GetClassList(r)
	if err != nil {
		return nil, err
	}
	// 组装分类数据信息树形结构
	return conver.GenCategoryTree(cl), nil
}

// GetPageCount 获取分页总页数
func (jc *JsonCollect) GetPageCount(r util.RequestInfo) (count int, err error) {
	r = util.CopyRequestInfo(r)
	// 页数与后续详情请求必须使用相同 action 与 limit。
	r.Params.Set("ac", "detail")
	r.Params.Set("pg", "1")
	util.ApiGet(&r)
	//  判断请求结果是否为空, 如果为空直接输出错误并终止
	if len(r.Resp) <= 0 {
		err = respEmptyError(r)
		return
	}
	// 获取pageCount
	res := collect.CommonPage{}
	err = json.Unmarshal(r.Resp, &res)
	if err != nil {
		return
	}
	if res.Code != 1 {
		return 0, fmt.Errorf("采集站分页请求失败: %s", res.Msg)
	}
	if res.PageCount < 0 {
		return 0, errors.New("采集站返回无效页数")
	}
	count = int(res.PageCount)
	return
}

// GetFilmDetail 通过 RequestInfo 获取并解析出对应的 MovieDetail list
func (jc *JsonCollect) GetFilmDetail(r util.RequestInfo) (list []system.MovieDetail, err error) {
	r = util.CopyRequestInfo(r)
	// 防止json解析异常引发panic
	defer func() {
		if e := recover(); e != nil {
			err = fmt.Errorf("影片详情转换失败: %v", e)
			log.Println("GetMovieDetail Failed : ", e)
		}
	}()
	// 设置分页请求参数
	r.Params.Set(`ac`, `detail`)
	util.ApiGet(&r)
	// 影视详情信息
	var detailPage collect.FilmDetailLPage
	//details := system.DetailListInfo{}
	// 如果返回数据为空则直接结束本次循环
	if len(r.Resp) <= 0 {
		err = respEmptyError(r)
		return
	}
	// 序列化详情数据
	if err = json.Unmarshal(r.Resp, &detailPage); err != nil {
		return
	}
	if detailPage.Code != 1 {
		return nil, fmt.Errorf("采集站详情请求失败: %s", detailPage.Msg)
	}
	// 原始详情数据不再单独缓存, 直接转换后返回
	// 获取主站点uri
	//mc := system.GetCollectSourceListByGrade(system.MasterCollect)[0]
	//if mc.Uri == r.Uri {
	//	collect.BatchSaveOriginalDetail(detailPage.List)
	//}

	// 处理details信息
	list = conver.ConvertFilmDetails(detailPage.List)
	return
}

// CustomSearch 自定义搜索, 通过特定的搜索参数获取满足条件的影片数据
func (jc *JsonCollect) CustomSearch(r util.RequestInfo) {
	// 设置固定参数 ac 请求类型 pg 页数
	if len(r.Params.Get("ac")) <= 0 {
		r.Params.Set("ac", "detail")
	}
	r.Params.Set("pg", "1")
	// 设置搜索参数 wd (影片名模糊搜索)
}

// GetSingleFilm 获取单一影片信息
func (jc *JsonCollect) GetSingleFilm(r util.RequestInfo, ids string) {
	// 设置固定参数 ac 请求类型 pg 页数
	r.Params.Set("ac", "detail")
	r.Params.Set("pg", "1")
	r.Params.Set("ids", ids)
	//
}

// FailureRecord 记录失败采集的相关信息, 用于后续采集重试操作
func (jc *JsonCollect) FailureRecord(r util.RequestInfo) {
	// 记录采集失败时的采集参数

	// 1. 采集站信息 (ID)

	// 2. 采集参数, h 最新x小时影片, pg 页码

	// 3. 失败信息由 system.SaveFailureRecord 写入 failure_records 表

}

// FilmDetailRetry 影片详情重试机制
func (jc *JsonCollect) FilmDetailRetry(r util.RequestInfo) {

}

// ------------------------------------------------- XML Collect -------------------------------------------------

// XmlCollect 处理返回值为XML格式的采集数据
type XmlCollect struct {
}
