package logic

import (
	"errors"
	"fmt"
	"server/model/system"
	"strings"
	"time"
	"unicode/utf8"
)

/*
	后台工具: 目前只有批量热度, 用于让首页「正在热播」显示期望的影片
*/

// 批量热度的入参限制
const (
	// HitsToolMaxNames 单次最多处理的影片名称数量
	HitsToolMaxNames = 200
	// HitsToolMaxValue 单个影片的热度上限
	HitsToolMaxValue = 1000000000
	// hitsToolMaxNameLen 单个影片名称的最大长度
	hitsToolMaxNameLen = 100
)

// HitsToolRequest 批量热度请求
type HitsToolRequest struct {
	Names   []string `json:"names"`   // 影片名称列表, 一行一个
	Value   int64    `json:"value"`   // 热度数值
	Mode    string   `json:"mode"`    // set 直接设为 | add 在原有热度上累加
	Refresh bool     `json:"refresh"` // 是否同时把更新时间刷新为当前时间
}

type ToolLogic struct {
}

var TL = &ToolLogic{}

// BatchFilmHits 校验参数后批量调整影片热度, 返回每个名称的处理结果
func (tl *ToolLogic) BatchFilmHits(req HitsToolRequest) ([]system.FilmHitsResult, error) {
	names, err := normalizeHitsNames(req.Names)
	if err != nil {
		return nil, err
	}
	if req.Value < 0 || req.Value > HitsToolMaxValue {
		return nil, fmt.Errorf("热度值需为 0 - %d 之间的整数", HitsToolMaxValue)
	}
	if req.Mode != "set" && req.Mode != "add" {
		return nil, errors.New("操作方式参数异常")
	}
	return system.BatchUpdateFilmHits(names, req.Value, req.Mode == "add", req.Refresh, time.Now().Unix())
}

// normalizeHitsNames 去除首尾空白与空行, 按顺序去重并限制数量
func normalizeHitsNames(names []string) ([]string, error) {
	list := make([]string, 0, len(names))
	seen := make(map[string]bool, len(names))
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" || seen[name] {
			continue
		}
		if utf8.RuneCountInString(name) > hitsToolMaxNameLen {
			return nil, fmt.Errorf("影片名称不能超过 %d 个字符: %s", hitsToolMaxNameLen, name)
		}
		seen[name] = true
		list = append(list, name)
	}
	if len(list) == 0 {
		return nil, errors.New("请至少填写一个影片名称")
	}
	if len(list) > HitsToolMaxNames {
		return nil, fmt.Errorf("一次最多处理 %d 个影片名称", HitsToolMaxNames)
	}
	return list, nil
}
