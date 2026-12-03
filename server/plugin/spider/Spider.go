package spider

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"net/url"
	"server/config"
	"server/model/system"
	"server/plugin/common/conver"
	"server/plugin/common/util"
	"strconv"
	"strings"
	"sync"
	"time"
)

/*
	采集逻辑 v3

*/

// ======================================================= 通用采集方法  =======================================================

// CollectCategory 影视分类采集
func CollectCategory(s *system.FilmSource) error {
	// 获取分类树形数据
	core := collectorFor(s)
	if core == nil {
		return errors.New("不支持的采集接口格式")
	}
	categoryTree, err := core.GetCategoryTree(util.RequestInfo{Uri: s.Uri, Params: url.Values{}})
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

// prepareCollect 同步完成校验和任务登记，返回后才能向调用者报告启动成功。
func prepareCollect(id string, h int) (*system.FilmSource, *CollectProgress, error) {
	s := system.FindCollectSourceById(id)
	if s == nil {
		return nil, nil, errors.New("采集站信息不存在")
	}
	if !s.State {
		return nil, nil, errors.New("采集站已被禁用")
	}
	if collectorFor(s) == nil || s.CollectType != system.CollectVideo {
		return nil, nil, errors.New("不支持的采集接口格式或资源类型")
	}
	if util.IsJuliangAPI(s.Uri) && h > 168 {
		return nil, nil, errors.New("巨量增量采集仅支持最近 1..168 小时; 请调整采集时长或定时任务")
	}
	if h == 0 {
		return nil, nil, errors.New("采集时长参数异常，不能为 0")
	}
	params := url.Values{}
	if h > 0 {
		params.Set("h", strconv.Itoa(h))
	}
	if _, err := util.BuildRequestURL(s.Uri, params); err != nil {
		return nil, nil, err
	}
	task, err := startProgress(s.Id, s.Name, h)
	return s, task, err
}

// StartCollectAsync 在返回前占用站点，执行过程不依赖 HTTP 请求的生命周期。
func StartCollectAsync(id string, h int) error {
	s, task, err := prepareCollect(id, h)
	if err != nil {
		return err
	}
	go func() {
		if err := runCollect(s, h, task); err != nil && !errors.Is(err, context.Canceled) {
			log.Printf("资源站[%s]采集任务执行失败: %s", id, err)
		}
	}()
	return nil
}

// HandleCollectRefine 用于定时及批量任务的同步执行入口。
func HandleCollectRefine(id string, h int) error {
	s, task, err := prepareCollect(id, h)
	if err != nil {
		return err
	}
	return runCollect(s, h, task)
}

func runCollect(s *system.FilmSource, h int, task *CollectProgress) (err error) {
	defer func() {
		if e := recover(); e != nil {
			err = fmt.Errorf("采集任务异常终止: %v", e)
		}
		finishProgress(s.Id, task.TaskToken, err)
	}()
	return handleCollect(s, h, task)
}

// handleCollect 执行采集站的具体采集流程
func handleCollect(s *system.FilmSource, h int, task *CollectProgress) error {
	ctx, token := task.ctx, task.TaskToken
	if err := ctx.Err(); err != nil {
		return err
	}
	// 如果是主站点则先获取分类tree信息
	if s.Grade == system.MasterCollect && !system.ExistsCategoryTree() {
		setStage(s.Id, token, "获取影视分类")
		if err := CollectCategory(s); err != nil {
			return err
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	// 包括停止时也执行必要的索引收尾和缓存失效，不再触发新的清库或图片同步。
	defer func() {
		if h < 0 {
			if s.Grade == system.MasterCollect {
				system.AddSearchIndex()
				system.AddMovieDetailIndex()
			} else {
				system.AddSlaveMovieInfoIndex()
			}
		}
		ClearCache()
	}()
	// 生成 RequestInfo，复制到 worker 后仍保留同一任务实例与停止信号。
	r := util.RequestInfo{Uri: s.Uri, Params: url.Values{}, Context: ctx, TaskToken: token}
	// 通过 采集时长 h 的不同来执行不同前置出处理方式
	if h < 0 {
		setStage(s.Id, token, "清理旧数据")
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
				if err := ctx.Err(); err != nil {
					return err
				}
				setStage(s.Id, token, fmt.Sprintf("采集分类「%s」", t.Name))
				r.Params.Set("t", fmt.Sprint(t.RemoteId))
				if err := collectPages(s, r); err != nil {
					return err
				}
			}
		} else {
			// 未保存分类映射: 不按分类采集全部影片, 主站点按分类名称自动匹配本站分类, 匹配不到的影片跳过
			setStage(s.Id, token, "采集影片")
			if err := collectPages(s, r); err != nil {
				return err
			}
		}

		if err := ctx.Err(); err != nil {
			return err
		}
		if s.Grade == system.MasterCollect && s.SyncPictures {
			setStage(s.Id, token, "同步图片")
			system.SyncFilmPictureContext(ctx)
		}
		return ctx.Err()

	case system.CollectArticle, system.CollectActor, system.CollectRole, system.CollectWebSite:
		log.Println("暂未开放此采集功能!!!")
		return errors.New("暂未开放此采集功能")
	}
	return nil
}

// collectPages 获取分页数后逐页采集, 页数获取失败时重试一次
func collectPages(s *system.FilmSource, r util.RequestInfo) error {
	ctx := requestContext(r)
	core := collectorFor(s)
	if core == nil {
		return errors.New("不支持的采集接口格式")
	}
	var pageCount int
	var err error
	for attempt := 0; attempt < 2; attempt++ {
		if !admitCollect(s.Id, r.TaskToken) {
			return context.Canceled
		}
		pageCount, err = core.GetPageCount(r)
		if err == nil {
			break
		}
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		return fmt.Errorf("获取分页信息失败: %w", err)
	}
	addTotal(s.Id, r.TaskToken, pageCount)
	if s.Interval <= 500 && pageCount > config.MAXGoroutine*5 {
		return collectFilmMT(pageCount, s, r)
	}
	for i := 1; i <= pageCount; i++ {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		r.Params.Set("pg", fmt.Sprint(i))
		if err := collectFilmRefine(s, r); errors.Is(err, context.Canceled) {
			return err
		}
		if s.Interval > 500 && i < pageCount {
			timer := time.NewTimer(time.Duration(s.Interval) * time.Millisecond)
			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
			}
		}
	}
	return ctx.Err()
}

func requestContext(r util.RequestInfo) context.Context {
	if r.Context != nil {
		return r.Context
	}
	return context.Background()
}

// 影片信息采集, 改进版
func collectFilmRefine(s *system.FilmSource, r util.RequestInfo) (err error) {
	if !admitCollect(s.Id, r.TaskToken) {
		return context.Canceled
	}
	// 一旦准入，本页网络请求、转换和写库完整收尾；停止不伪造失败记录。
	defer func() {
		if e := recover(); e != nil {
			err = fmt.Errorf("影片分页处理异常: %v", e)
		}
		pageDone(s.Id, r.TaskToken, err)
		if err != nil {
			h := -1
			if r.Params.Get("h") != "" {
				h, _ = strconv.Atoi(r.Params.Get("h"))
			}
			if h > 2 || h < 0 {
				system.SaveFailureRecord(system.FailureRecord{OriginId: s.Id, OriginName: s.Name,
					Uri: s.Uri, Params: r.Params.Encode(), Hour: h, Cause: err.Error(), Status: 1})
			}
			log.Println("影片分页采集失败:", err)
		}
	}()
	core := collectorFor(s)
	if core == nil {
		return errors.New("不支持的采集接口格式")
	}
	list, err := core.GetFilmDetail(r)
	if err != nil {
		return err
	}
	if len(list) == 0 {
		return errors.New("采集站返回的影片数据为空")
	}
	list, dropped := resolverFor(s).filter(list)
	addSkipped(s.Id, r.TaskToken, dropped)
	if len(list) == 0 {
		return nil
	}
	switch s.Grade {
	case system.MasterCollect:
		for i := range list {
			list[i].SourceID = s.Id
		}
		if err = system.UpsertMovieDetails(list); err != nil {
			return err
		}
		if s.SyncPictures {
			return system.SaveVirtualPic(conver.ConvertVirtualPicture(list))
		}
	case system.SlaveCollect:
		return system.UpdateSitePlayList(s.Id, list)
	}
	return nil
}

// collectFilmMT 并发采集影片信息
func collectFilmMT(capacity int, s *system.FilmSource, r util.RequestInfo) error {
	ctx := requestContext(r)
	// 按需领取页面，避免把数十万页预先堆到内存 channel 中。
	var mu sync.Mutex
	next := 1
	var wg sync.WaitGroup
	for i := 0; i < config.MAXGoroutine; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ctx.Err() == nil {
				mu.Lock()
				pg := next
				next++
				mu.Unlock()
				if pg > capacity {
					return
				}
				requestInfo := util.CopyRequestInfo(r)
				requestInfo.Params.Set("pg", fmt.Sprint(pg))
				if err := collectFilmRefine(s, requestInfo); errors.Is(err, context.Canceled) {
					return
				}
			}
		}()
	}
	wg.Wait()
	return ctx.Err()
}

// BatchCollect 批量采集, 采集指定的所有站点最近x小时内更新的数据
func BatchCollect(h int, ids ...string) {
	for _, id := range ids {
		// 如果查询到对应Id的资源站信息, 且资源站处于启用状态
		if fs := system.FindCollectSourceById(id); fs != nil && fs.State {
			// 先登记再异步执行，响应返回后即可查询或停止任务。
			if err := StartCollectAsync(fs.Id, h); err != nil {
				log.Println(err)
			}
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
	core := collectorFor(s)
	if core == nil || !admitCollect(s.Id, "") {
		log.Println("跳过单片更新：接口格式无效或该站点已有采集任务")
		return
	}
	list, err := core.GetFilmDetail(r)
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
		for i := range list {
			list[i].SourceID = s.Id
		}
		if err = system.BatchUpdateDetails(list); err != nil {
			log.Println("SaveDetails Error: ", err)
			return
		}
		ClearCache()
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
		h := h + int(math.Ceil(time.Since(fr.CreatedAt).Hours()))
		// 重试只针对记录所属站点，并遵守相同的任务互斥与停止生命周期。
		if err := HandleCollectRefine(source.Id, h); err == nil {
			system.ChangeRecord(fr, 0)
		}
	case h < 0, h > 4320:
		// 如果采集的是 最近180天以上更新的内容 或全部内容, 则只对当前一条记录进行二次采集
		s := source
		// 初始化请求参数
		params, err := url.ParseQuery(fr.Params)
		if err != nil {
			log.Println("SingleRecoverSpider Error: ", err)
			return
		}
		r := util.RequestInfo{Uri: s.Uri, Params: params}
		if err := collectFilmRefine(s, r); err == nil {
			system.ChangeRecord(fr, 0)
		}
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
			if err := HandleCollectRefine(source.Id, h); err == nil {
				system.ChangeRecord(&fr, 0)
			}
		case fr.Hour < 0, fr.Hour > 4320:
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
			if h > 0 {
				r.Params.Set("h", strconv.Itoa(h))
			}
			if err := collectFilmRefine(s, r); err == nil {
				system.ChangeRecord(&fr, 0)
			}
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
	return testCollector(s)
}
