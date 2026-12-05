package logic

import (
	"fmt"
	"server/model/system"
	"server/plugin/cache"
	"time"
)

type cachedFilmPage struct {
	List []system.MovieBasicInfo `json:"list"`
	Page system.Page             `json:"page"`
}

type cachedRankPage struct {
	List   []system.MovieBasicInfo `json:"list"`
	Rank   []system.SearchInfo     `json:"rank"`
	Page   system.Page             `json:"page"`
	Period string                  `json:"period"`
}

func cacheablePage(page *system.Page) bool {
	return page.Current >= 1 && page.Current <= 3 && page.PageSize > 0 && page.PageSize <= 30
}

// RankList 只缓存榜单前 3 页，分页元信息随结果一起保存。
func (i *IndexLogic) RankList(period string, page *system.Page) map[string]interface{} {
	if !cacheablePage(page) || (period != "week" && period != "month") {
		return i.loadRankList(period, page)
	}
	key := fmt.Sprintf("rank:%s:%d:%d", period, page.Current, page.PageSize)
	result, _ := cache.Remember(key, 2*time.Minute, func() (cachedRankPage, error) {
		rank := system.GetRankList(period, page)
		ids := make([]int64, 0, len(rank))
		for _, s := range rank {
			ids = append(ids, s.Mid)
		}
		return cachedRankPage{List: system.GetBasicInfoByIds(ids), Rank: rank, Page: *page, Period: period}, nil
	})
	*page = result.Page
	return map[string]interface{}{"list": result.List, "rank": result.Rank, "page": page, "period": result.Period}
}

// GetFilmsByTags 不缓存任意筛选组合，避免冷门参数挤占内存和制造大量键。
func (i *IndexLogic) GetFilmsByTags(st system.SearchTagsVO, page *system.Page) []system.MovieBasicInfo {
	if !cacheablePage(page) || st.Pid <= 0 || st.Cid != 0 || st.Plot != "" || st.Area != "" || st.Language != "" || st.Year != 0 {
		return i.loadFilmsByTags(st, page)
	}
	switch st.Sort {
	case "update_stamp", "hits", "score", "release_stamp":
	default:
		return i.loadFilmsByTags(st, page)
	}
	key := fmt.Sprintf("browse:%d:%s:%d:%d", st.Pid, st.Sort, page.Current, page.PageSize)
	result, _ := cache.Remember(key, 2*time.Minute, func() (cachedFilmPage, error) {
		list := i.loadFilmsByTags(st, page)
		return cachedFilmPage{List: list, Page: *page}, nil
	})
	*page = result.Page
	return result.List
}

func (i *IndexLogic) GetFilmClassify(pid int64, page *system.Page) map[string]interface{} {
	if pid <= 0 || !cacheablePage(page) {
		return i.loadFilmClassify(pid, page)
	}
	key := fmt.Sprintf("classify:%d:%d:%d", pid, page.Current, page.PageSize)
	result, _ := cache.Remember(key, 3*time.Minute, func() (map[string]interface{}, error) {
		return i.loadFilmClassify(pid, page), nil
	})
	return result
}
