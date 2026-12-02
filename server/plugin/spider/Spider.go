package spider

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"log"
	"math"
	"net/url"
	"server/config"
	"server/model/collect"
	"server/model/system"
	"server/plugin/common/conver"
	"server/plugin/common/util"
	"strconv"
	"strings"
	"time"
)

/*
	采集逻辑 v3

*/

var spiderCore = &JsonCollect{}

// ======================================================= 通用采集方法  =======================================================

// CollectCategory 影视分类采集
func CollectCategory(s *system.FilmSource) error {
	// 获取分类树形数据
	categoryTree, err := spiderCore.GetCategoryTree(util.RequestInfo{Uri: s.Uri, Params: url.Values{}})
	if err != nil {
		log.Println("GetCategoryTree Error: ", err)
		return fmt.Errorf("获取影视分类失败: %w", err)
	}
	// 保存分类树到 sys_config 表
	if err = system.SaveCategoryTree(categoryTree); err != nil {
		log.Println("SaveCategoryTree Error: ", err)
		return fmt.Errorf("保存影视分类失败: %w", err)
	}
	return nil
}

// HandleCollectRefine 采集处理(改版, 新增分类筛选优化), 同时登记采集进度
func HandleCollectRefine(id string, h int) (err error) {
	// 1. 首先通过ID获取对应采集站信息
	s := system.FindCollectSourceById(id)
	if s == nil {
		log.Println("Cannot Find Collect Source Site")
		return errors.New("采集站信息不存在")
	} else if !s.State {
		log.Println(" The acquisition site was disabled ")
		return errors.New("采集站已被禁用")
	}
	if util.IsJuliangAPI(s.Uri) && h > 168 {
		return errors.New("巨量增量采集仅支持最近 1..168 小时; 请调整采集时长或定时任务")
	}
	if h == 0 {
		log.Println("Params Collect time Exception !!!")
		return errors.New("采集时长参数异常, 不能为 0")
	}
	// 在全量任务可能清理旧数据之前校验 URL 与巨量参数边界。
	params := url.Values{"ac": {"detail"}}
	if h > 0 {
		params.Set("h", strconv.Itoa(h))
	}
	if _, err := util.BuildRequestURL(s.Uri, params); err != nil {
		return err
	}
	// 同一站点同一时间只允许一个采集任务
	if !startProgress(s.Id, s.Name, h) {
		return errors.New("该站点已有采集任务正在执行")
	}
	defer func() {
		// 防止采集过程中 panic 导致进度一直停留在执行中
		if e := recover(); e != nil {
			err = fmt.Errorf("采集任务异常终止: %v", e)
		}
		finishProgress(s.Id, err)
		if err == nil {
			log.Println("Spider Task Exercise Success")
		}
	}()
	return handleCollect(s, h)
}

// handleCollect 执行采集站的具体采集流程
func handleCollect(s *system.FilmSource, h int) error {
	// 如果是主站点则先获取分类tree信息
	if s.Grade == system.MasterCollect && !system.ExistsCategoryTree() {
		setStage(s.Id, "获取影视分类")
		if err := CollectCategory(s); err != nil {
			return err
		}
	}
	// 生成 RequestInfo
	r := util.RequestInfo{Uri: s.Uri, Params: url.Values{}}
	// 通过 采集时长 h 的不同来执行不同前置出处理方式
	if h < 0 {
		setStage(s.Id, "清理旧数据")
		// 采集时长为负数则先执行对应数据表的重置
		if s.Grade == system.MasterCollect {
			// 重置主站信息表
			system.FilmZero()
			// 主站点触发重置时, 清除次级站点数据表
			system.ResetSlaveMovieInfoTable()
		} else {
			// 如果存在则删除表中对应的当前站点所有数据
			system.DelSlaveInfoBySid(s.Id)
		}
	} else {
		// 如果采集时长是正常数值, 则设置参数 h
		r.Params.Set("h", fmt.Sprint(h))
	}
	// 通过采集类型分别执行不同的采集方法
	switch s.CollectType {
	case system.CollectVideo:
		// 本次任务使用的分类规则, 任务结束后移除缓存
		cr := newCategoryResolver(s)
		resolverCache.Store(s.Id, cr)
		defer resolverCache.Delete(s.Id)
		if cr.master && cr.matcher.Empty() {
			return errors.New("本站还没有影视分类, 请先在该站点的「分类映射」中初始化本站分类")
		}
		if targets := cr.targets(); targets != nil {
			// 已保存分类映射: 只逐个采集需要采集的分类, 不采集的分类不会发起请求
			if len(targets) == 0 {
				return errors.New("没有需要采集的分类, 请检查该站点的「分类映射」: 分类均被设为不采集, 或未对应到展示中的本站分类")
			}
			for _, t := range targets {
				setStage(s.Id, fmt.Sprintf("采集分类「%s」", t.Name))
				r.Params.Set("t", fmt.Sprint(t.RemoteId))
				if err := collectPages(s, r); err != nil {
					return err
				}
			}
		} else {
			// 未保存分类映射: 不按分类采集全部影片, 主站点按分类名称自动匹配本站分类, 匹配不到的影片跳过
			setStage(s.Id, "采集影片")
			if err := collectPages(s, r); err != nil {
				return err
			}
		}

		// 视频数据采集完成后 对暂存数据进行处理和优化
		if s.Grade == system.MasterCollect {
			// 全量采集时补全数据表索引
			if h < 0 {
				setStage(s.Id, "补全数据索引")
				system.AddSearchIndex()
				system.AddMovieDetailIndex()
			}
			// 开启图片同步
			if s.SyncPictures {
				setStage(s.Id, "同步图片")
				system.SyncFilmPicture()
			}
			// 每次成功执行完都清理API接口数据缓存
			ClearCache()
		} else if s.Grade == system.SlaveCollect {
			if h < 0 {
				setStage(s.Id, "补全数据索引")
				system.AddSlaveMovieInfoIndex()
			}
		}

	case system.CollectArticle, system.CollectActor, system.CollectRole, system.CollectWebSite:
		log.Println("暂未开放此采集功能!!!")
		return errors.New("暂未开放此采集功能")
	}
	return nil
}

// collectPages 获取分页数后逐页采集, 页数获取失败时重试一次
func collectPages(s *system.FilmSource, r util.RequestInfo) error {
	pageCount, err := spiderCore.GetPageCount(r)
	if err != nil {
		// 如果第二次获取分页页数依旧获取失败则关闭当前采集任务
		if pageCount, err = spiderCore.GetPageCount(r); err != nil {
			return fmt.Errorf("获取分页信息失败: %w", err)
		}
	}
	addTotal(s.Id, pageCount)
	switch {
	case s.Interval > 500:
		// 如果采集源参数中采集间隔参数大于500ms,则使用单线程采集, 每页之间休眠指定时长
		for i := 1; i <= pageCount; i++ {
			r.Params.Set("pg", fmt.Sprint(i))
			collectFilmRefine(s, r)
			time.Sleep(time.Duration(s.Interval) * time.Millisecond)
		}
	case pageCount <= config.MAXGoroutine*5:
		// 少量数据不开启协程
		for i := 1; i <= pageCount; i++ {
			r.Params.Set("pg", fmt.Sprint(i))
			collectFilmRefine(s, r)
		}
	default:
		// 如果分页数量较大则开启协程
		collectFilmMT(pageCount, s, r, collectFilmRefine)
	}
	return nil
}

// 影片信息采集, 改进版
func collectFilmRefine(s *system.FilmSource, r util.RequestInfo) {
	// 执行采集方法 获取影片详情list
	//log.Printf("%s?%s", r.Uri, r.Params.Encode())
	list, err := spiderCore.GetFilmDetail(r)
	// 获取采集时长信息
	h, _ := strconv.Atoi(r.Params.Get("h"))
	if err == nil && len(list) <= 0 {
		err = errors.New("采集站返回的影片数据为空")
	}
	// 记录当前分页的采集结果, 用于进度展示
	pageDone(s.Id, err)
	if err != nil {
		// 添加采集失败记录
		//uri := fmt.Sprintf("%s?%s", r.Uri, r.Params.Encode())
		//  h < 2 时会被定时任务覆盖,因此不做处理0
		if h > 2 || h < 0 {
			fr := system.FailureRecord{OriginId: s.Id, OriginName: s.Name, Uri: s.Uri, Params: r.Params.Encode(), Hour: h, Cause: fmt.Sprintln(err), Status: 1}
			system.SaveFailureRecord(fr)
			log.Println("GetMovieDetail Error: ", err)
		}
		return
	}
	// 按分类映射过滤影片, 主站点同时改写为本站分类
	list, dropped := resolverFor(s).filter(list)
	addSkipped(s.Id, dropped)
	if len(list) == 0 {
		return
	}
	// 通过采集站 Grade 类型, 执行不同的存储逻辑
	switch s.Grade {
	case system.MasterCollect:
		// 影片详情直接写入数据表, 已存在则更新
		if err = system.UpsertMovieDetails(list); err != nil {
			log.Println("SaveDetails Error: ", err)
		}
		// 同步更新影片检索信息
		if err = system.BatchSaveOrUpdate(list); err != nil {
			log.Println("BatchSaveOrUpdate Search Error: ", err)
		}
		// 如果主站点开启了图片同步, 则记录待同步的图片信息
		if s.SyncPictures {
			if err = system.SaveVirtualPic(conver.ConvertVirtualPicture(list)); err != nil {
				log.Println("SaveVirtualPic Error: ", err)
			}
		}
	case system.SlaveCollect:
		// 附属站点仅保存播放地址信息
		if err = system.UpdateSitePlayList(s.Id, list); err != nil {
			log.Println("SaveDetails Error: ", err)
		}
	}
}

// collectFilmMT 并发采集影片信息
func collectFilmMT(capacity int, s *system.FilmSource, r util.RequestInfo, collectFunc func(s *system.FilmSource, r util.RequestInfo)) {
	// 初始化 channel, 容量为 capacity
	ch := make(chan int, capacity)

	// 收集结束标识
	waitCh := make(chan int)
	// 循环将所有需采集的页码写入 ch
	for i := 1; i <= capacity; i++ {
		ch <- i
	}
	close(ch)
	// 开启 MAXGoroutine 数量的协程, 如果分页页数小于设定的最大线程数, 则将线程数设置为1
	var GoroutineNum = config.MAXGoroutine
	if capacity < GoroutineNum*5 {
		GoroutineNum = 1
	}
	// 如果满足开启并发的条件, 则开启GoroutineNum数量的协程进行并发采集
	for i := 0; i < GoroutineNum; i++ {
		go func() {
			defer func() { waitCh <- 0 }()
			for {
				// 从channel中获取 pageNumber
				pg, ok := <-ch
				if !ok {
					break
				}
				// 执行对应的采集方法, 并发时不同使用同一个requestInfo
				requestInfo := util.CopyRequestInfo(r)
				requestInfo.Params.Set("pg", fmt.Sprint(pg))
				collectFunc(s, requestInfo)
			}
		}()
	}
	// 等待所有协程执行完毕
	for i := 0; i < GoroutineNum; i++ {
		<-waitCh
	}
}

// BatchCollect 批量采集, 采集指定的所有站点最近x小时内更新的数据
func BatchCollect(h int, ids ...string) {
	for _, id := range ids {
		// 如果查询到对应Id的资源站信息, 且资源站处于启用状态
		if fs := system.FindCollectSourceById(id); fs != nil && fs.State {
			// 采用协程并发执行, 每个站点单独开启一个协程执行
			go func() {
				err := HandleCollectRefine(fs.Id, h)
				if err != nil {
					log.Println(err)
				}
			}()
			// 执行当前站点的采集任务
			//if err := HandleCollect(fs.Id, h); err != nil {
			//	log.Println(err)
			//}
		}
	}
}

// AutoCollect 自动进行对所有已启用站点的采集任务
func AutoCollect(h int) {
	// 获取采集站中所有站点, 进行遍历
	for _, s := range system.GetCollectSourceList() {
		// 如果当前站点为启用状态 则执行 HandleCollect 进行数据采集
		if s.State {
			if err := HandleCollectRefine(s.Id, h); err != nil {
				log.Println(err)
			}
		}
	}
}

// ClearSpider  删除所有已采集的影片信息
func ClearSpider() {
	system.FilmZero()
}

// StarZero 情况站点内所有影片信息
func StarZero(h int) {
	// 首先清除影视信息
	system.FilmZero()
	// 开启自动采集
	AutoCollect(h)
}

// CollectSingleFilm 通过影片唯一ID获取影片信息
func CollectSingleFilm(ids string) {
	// 获取采集站列表信息
	fl := system.GetCollectSourceList()
	// 循环遍历所有采集站信息
	for _, f := range fl {
		// 目前仅对主站点进行处理
		if f.Grade == system.MasterCollect && f.State {
			collectFilmById(ids, &f)
			return
		}
	}
}

// collectFilmById 采集指定ID的影片信息
func collectFilmById(ids string, s *system.FilmSource) {
	var values []string
	for _, id := range strings.Split(ids, ",") {
		if id = strings.TrimSpace(id); id != "" {
			values = append(values, id)
		}
	}
	// 巨量每次 ids 最多 50 个, 批量详情全部保存而不是只写入第一部。
	for start := 0; start < len(values); start += 50 {
		end := start + 50
		if end > len(values) {
			end = len(values)
		}
		collectFilmIDBatch(strings.Join(values[start:end], ","), s)
	}
}

func collectFilmIDBatch(ids string, s *system.FilmSource) {
	// 生成请求参数
	r := util.RequestInfo{Uri: s.Uri, Params: url.Values{}}
	// 设置分页页数
	r.Params.Set("pg", "1")
	// 设置影片IDS参数信息
	r.Params.Set("ids", ids)
	// 执行采集方法 获取影片详情list
	list, err := spiderCore.GetFilmDetail(r)
	if err != nil || len(list) <= 0 {
		log.Println("GetMovieDetail Error: ", err)
		return
	}
	// 按分类映射改写分类, 被设为不采集或未对应本站分类的影片不更新
	if list, _ = resolverFor(s).filter(list); len(list) == 0 {
		log.Println("CollectSingleFilm: 影片所属分类未映射或已设为不采集")
		return
	}
	// 通过采集站 Grade 类型, 执行不同的存储逻辑
	switch s.Grade {
	case system.MasterCollect:
		// 主站点 	保存完整影片详情及检索信息到数据库
		if err = system.BatchUpdateDetails(list); err != nil {
			log.Println("SaveDetails Error: ", err)
		}
		// 如果主站点开启了图片同步, 则将图片url以及对应的mid存入ZSet集合中
		if s.SyncPictures {
			if err = system.SaveVirtualPic(conver.ConvertVirtualPicture(list)); err != nil {
				log.Println("SaveVirtualPic Error: ", err)
			}
		}
	case system.SlaveCollect:
		// 附属站点	仅保存影片播放信息到 slave_infos 表
		if err = system.UpdateSitePlayList(s.Id, list); err != nil {
			log.Println("SaveDetails Error: ", err)
		}
	}
}

// ======================================================= 待废弃采集方法  =======================================================
//
//// HandleCollect 影视采集  id-采集站ID h-时长/h
//func HandleCollect(id string, h int) error {
//	// 1. 首先通过ID获取对应采集站信息
//	s := system.FindCollectSourceById(id)
//	if s == nil {
//		log.Println("Cannot Find Collect Source Site")
//		return errors.New(" Cannot Find Collect Source Site ")
//	} else if !s.State {
//		log.Println(" The acquisition site was disabled ")
//		return errors.New(" The acquisition site was disabled ")
//	}
//	// 如果是主站点且状态为启用则先获取分类tree信息
//	if s.Grade == system.MasterCollect && s.State {
//		// 是否存在分类树信息, 不存在则获取
//		if !system.ExistsCategoryTree() {
//			CollectCategory(s)
//		}
//	}
//
//	// 生成 RequestInfo
//	r := util.RequestInfo{Uri: s.Uri, Params: url.Values{}}
//	// 通过 采集时长 h 的不同来执行不同出处理方式
//	switch {
//	case h < 0:
//		// 采集时长为负数则先执行对应数据表的重置
//		if s.Grade == system.MasterCollect {
//			system.FilmZero()
//		} else {
//			// 如果所处站点是次级站点, 则删除对应站点在表中的数据
//			system.ResetSlaveMovieInfoTable()
//		}
//	case h > 0:
//		// 如果采集时长是正常数值, 则设置参数 h
//		r.Params.Set("h", fmt.Sprint(h))
//	default:
//		log.Println("Params Collect time Exception !!!")
//		return errors.New(" Params Collect time Exception !!! ")
//	}
//	// 2. 首先获取分页采集的页数
//	pageCount, err := spiderCore.GetPageCount(r)
//	// 分页页数失败 则再进行一次尝试
//	if err != nil {
//		// 如果第二次获取分页页数依旧获取失败则关闭当前采集任务
//		pageCount, err = spiderCore.GetPageCount(r)
//		if err != nil {
//			return err
//		}
//	}
//	// 通过采集类型分别执行不同的采集方法
//	switch s.CollectType {
//	case system.CollectVideo:
//		// 采集视频资源
//		// 如果采集源参数中采集间隔参数大于500ms,则使用单线程采集
//		if s.Interval > 500 {
//			// 少量数据不开启协程
//			for i := 1; i <= pageCount; i++ {
//				collectFilm(s, h, i)
//				// 执行一次采集后休眠指定时长
//				time.Sleep(time.Duration(s.Interval) * time.Millisecond)
//			}
//		} else if pageCount <= config.MAXGoroutine*2 {
//			// 少量数据不开启协程
//			for i := 1; i <= pageCount; i++ {
//				collectFilm(s, h, i)
//			}
//		} else {
//			// 如果分页数量较大则开启协程
//			ConcurrentPageSpider(pageCount, s, h, collectFilm)
//		}
//		// 视频数据采集完成后 对暂存数据进行处理和优化
//		if s.Grade == system.MasterCollect {
//			// 如果采集时长为负, (全量采集), 则在数据采集完成后为search表添加索引
//			if h < 0 {
//				// 全量采集时进行数据同步(仅保存)
//				system.SyncMovieDetail(s.Id, s.Grade)
//				system.AddSearchIndex()
//			}
//			// 采集时长在一定阈值内时执行redis数据同步 (存在则更新, 不存在则新增)
//
//			// 开启图片同步
//			if s.SyncPictures {
//				system.SyncFilmPicture()
//			}
//			// 每次成功执行完都清理redis中的相关API接口数据缓存
//			ClearCache()
//		} else if s.Grade == system.SlaveCollect {
//			// 如果采集时长为负, (全量采集), 则在数据采集完成后为search表添加索引
//			if h < 0 {
//				// 全量采集时进行数据同步
//				system.SyncMovieDetail(s.Id, s.Grade)
//			}
//		}
//
//	case system.CollectArticle, system.CollectActor, system.CollectRole, system.CollectWebSite:
//		log.Println("暂未开放此采集功能!!!")
//		return errors.New("暂未开放此采集功能")
//	}
//	log.Println("Spider Task Exercise Success")
//	return nil
//}
//
//// collectFilm 影视详情采集 (单一源分页全采集)
//func collectFilm(s *system.FilmSource, h, pg int) {
//	// 生成请求参数
//	r := util.RequestInfo{Uri: s.Uri, Params: url.Values{}}
//	// 设置分页页数
//	r.Params.Set("pg", fmt.Sprint(pg))
//	// 如果 h = -1 则进行全量采集
//	if h > 0 {
//		r.Params.Set("h", fmt.Sprint(h))
//	}
//	// 执行采集方法 获取影片详情list
//	list, err := spiderCore.GetFilmDetail(r)
//	if err != nil || len(list) <= 0 {
//		// 添加采集失败记录
//		fr := system.FailureRecord{OriginId: s.Id, OriginName: s.Name, Uri: s.Uri, CollectType: system.CollectVideo, PageNumber: pg, Hour: h, Cause: fmt.Sprintln(err), Status: 1}
//		system.SaveFailureRecord(fr)
//		log.Println("GetMovieDetail Error: ", err)
//		return
//	}
//	// 通过采集站 Grade 类型, 执行不同的存储逻辑
//	switch s.Grade {
//	case system.MasterCollect:
//		// 将数据缓存到redis中
//		if err = system.MovieDetailCache(list); err != nil {
//			log.Println("SaveDetails Error: ", err)
//		}
//		//break
//		// 如果 采集时长 h 小于阈值, 则将主体数据缓存到redis
//		//if h > 0 && h < config.FilmSaveCacheThreshold {
//		//	// 主站点 	执行保存或更新
//		//	if err = system.BatchUpdateDetails(list); err != nil {
//		//		log.Println("SaveDetails Error: ", err)
//		//	}
//		//} else {
//		//	// 主站点 	从零开始只执行保存逻辑
//		//	if err = system.MovieDetailCache(list); err != nil {
//		//		log.Println("SaveDetails Error: ", err)
//		//	}
//		//}
//		// 如果主站点开启了图片同步, 则将图片url以及对应的mid存入ZSet集合中
//		if s.SyncPictures {
//			if err = system.SaveVirtualPic(conver.ConvertVirtualPicture(list)); err != nil {
//				log.Println("SaveVirtualPic Error: ", err)
//			}
//		}
//	case system.SlaveCollect:
//		// 将采集数据缓存到redis中
//		if err = system.SlaveDetailCache(s.Id, list); err != nil {
//			log.Println("SaveDetails Error: ", err)
//		}
//		//if h > 0 && h < config.FilmSaveCacheThreshold {
//		//	// 附属站点	仅保存影片播放信息到mysql
//		//	if err = system.UpdateSitePlayList(s.Id, list); err != nil {
//		//		log.Println("SaveDetails Error: ", err)
//		//	}
//		//} else {
//		//	// 附属站点	仅保存影片播放信息到mysql
//		//	if err = system.SlaveDetailCache(s.Id, list); err != nil {
//		//		log.Println("SaveDetails Error: ", err)
//		//	}
//		//}
//
//	}
//}
//
//// ConcurrentPageSpider 并发分页采集, 不限类型
//func ConcurrentPageSpider(capacity int, s *system.FilmSource, h int, collectFunc func(s *system.FilmSource, hour, pageNumber int)) {
//	// 开启协程并发执行
//	ch := make(chan int, capacity)
//	waitCh := make(chan int)
//	for i := 1; i <= capacity; i++ {
//		ch <- i
//	}
//	close(ch)
//	// 开启 MAXGoroutine 数量的协程, 如果分页页数小于协程数则将协程数限制为分页页数
//	var GoroutineNum = config.MAXGoroutine
//	if capacity < GoroutineNum {
//		GoroutineNum = capacity
//	}
//	for i := 0; i < GoroutineNum; i++ {
//		go func() {
//			defer func() { waitCh <- 0 }()
//			for {
//				// 从channel中获取 pageNumber
//				pg, ok := <-ch
//				if !ok {
//					break
//				}
//				// 执行对应的采集方法
//				collectFunc(s, h, pg)
//			}
//		}()
//	}
//	for i := 0; i < GoroutineNum; i++ {
//		<-waitCh
//	}
//}

// ======================================================= 采集拓展内容  =======================================================

// SingleRecoverSpider 二次采集
func SingleRecoverSpider(fr *system.FailureRecord) {
	source := system.FindCollectSourceById(fr.OriginId)
	if source == nil || !source.State {
		// 已删除来源的历史失败记录保留, 但不能触发对新来源的采集。
		return
	}
	// 获取采集参数中的h时间参数
	h := fr.Hour
	// 通过采集时长范围执行不同的采集方式
	switch {
	case h > 2 && h < 360:
		// 将此记录之后的所有同类采集记录变更为已重试
		system.ChangeRecord(fr, 0)
		// 如果采集的内容是 7~15 天之内更新的内容,则采集此记录之后的所有更新内容
		// 获取采集参数h, 采集时长变更为 原采集时长 + 采集记录距现在的时长
		h := h + int(math.Ceil(time.Since(fr.CreatedAt).Hours()))
		// 对当前所有已启用的站点 更新最新 h 小时的内容
		AutoCollect(h)
	case h < 0, h > 4320:
		// 将此记录状态修改为已重试
		system.ChangeRecord(fr, 0)
		// 如果采集的是 最近180天以上更新的内容 或全部内容, 则只对当前一条记录进行二次采集
		s := source
		// 初始化请求参数
		params, err := url.ParseQuery(fr.Params)
		if err != nil {
			log.Println("SingleRecoverSpider Error: ", err)
			return
		}
		r := util.RequestInfo{Uri: s.Uri, Params: params}
		collectFilmRefine(s, r)
	default:
		// 其余范围,暂不处理
		break
	}
}

// FullRecoverSpider 扫描记录表中的失败记录, 并进行处理 (用于定时任务定期处理失败采集) 每天凌晨4点处理一次
func FullRecoverSpider() {
	/*
		获取待处理的记录数据
		1. 采集时长 > 168h (一周,7天)  状态-1 待处理, | 只获取满足条件的最早的待处理记录
		2. 采集时长 > 4320h (半年,180天)  状态-1 待处理,   | 获取满足条件的所有数据
	*/
	list := system.PendingRecord()

	// 遍历记录信息切片, 针对不同时长进行不同处理
	for _, fr := range list {
		source := system.FindCollectSourceById(fr.OriginId)
		if source == nil || !source.State {
			continue
		}
		// 处理时间参数, 计算偏移量
		h := fr.Hour + int(math.Ceil(time.Since(fr.CreatedAt).Hours()))
		switch {
		case fr.Hour > 0 && fr.Hour < 4320:
			// 将此记录之后的所有同类采集记录变更为已重试
			system.ChangeRecord(&fr, 0)
			// 如果采集的内容是 0~180 天之内更新的内容,则采集此记录之后的所有更新内容
			// 获取采集参数h, 采集时长变更为 原采集时长 + 采集记录距现在的时长
			// 对当前所有已启用的站点 更新最新 h 小时的内容
			AutoCollect(h)
		case fr.Hour < 0, fr.Hour > 4320:
			// 将此记录状态修改为已重试
			system.ChangeRecord(&fr, 0)
			// 如果采集的是 180天之前更新的内容 或全部内容, 则只对当前一条记录进行二次采集
			s := source
			// 初始化请求参数
			params, err := url.ParseQuery(fr.Params)
			if err != nil {
				log.Println("SingleRecoverSpider Error: ", err)
				break
			}
			// 对Hour参数进行偏移处理
			r := util.RequestInfo{Uri: s.Uri, Params: params}
			r.Params.Set("h", strconv.Itoa(h))
			collectFilmRefine(s, r)
		default:
			// 其余范围,暂不处理
			break
		}
	}

}

// FullSyncMovieDetail 同步全部采集数据
// 采集数据现已直接写入数据库, 该方法仅保留用于任务类型兼容
func FullSyncMovieDetail() {
	log.Println("FullSyncMovieDetail: collect data is written directly to database, nothing to sync")
}

// ======================================================= 公共方法  =======================================================

// CollectApiTest 测试采集接口是否可用
func CollectApiTest(s system.FilmSource) error {
	// 使用当前采集站接口采集一页数据
	r := util.RequestInfo{Uri: s.Uri, Params: url.Values{}}
	r.Params.Set("ac", s.CollectType.GetActionType())
	r.Params.Set("pg", "1")
	err := util.ApiTest(&r)
	// 首先核对接口返回值类型
	if err == nil {
		// 如果返回值类型为Json则执行Json序列化
		if s.ResultModel == system.JsonResult {
			var dp = collect.FilmDetailLPage{}
			if err = json.Unmarshal(r.Resp, &dp); err != nil {
				return errors.New(fmt.Sprint("测试失败, 返回数据异常, JSON序列化失败: ", err))
			}
			if dp.Code != 1 {
				return fmt.Errorf("测试失败, 采集接口返回错误: %s", dp.Msg)
			}
			return nil
		} else if s.ResultModel == system.XmlResult {
			// 如果返回值类型为XML则执行XML序列化
			var rd = collect.RssD{}
			if err = xml.Unmarshal(r.Resp, &rd); err != nil {
				return errors.New(fmt.Sprint("测试失败, 返回数据异常, XML序列化失败", err))
			}
			return nil
		}
		return errors.New("测试失败, 接口返回值类型不符合规范")
	}
	return errors.New(fmt.Sprint("测试失败, 请求响应异常 : ", err.Error()))
}
