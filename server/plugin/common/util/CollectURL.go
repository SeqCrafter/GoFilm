package util

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

const JuliangAPIURL = "https://api.juliang.live/api/provide/vod/from/jlplayer/at/json/"

// IsJuliangAPI 按域名识别巨量接口, 不按可任意修改的采集站备注识别。
func IsJuliangAPI(uri string) bool {
	u, err := url.Parse(uri)
	return err == nil && strings.EqualFold(u.Hostname(), "api.juliang.live")
}

// BuildRequestURL 保留完整接口 URL 中的查询参数，本次参数覆盖同名参数，nil 值明确删除该参数。
func BuildRequestURL(uri string, params url.Values) (string, error) {
	u, err := url.Parse(uri)
	if err != nil {
		return "", err
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", fmt.Errorf("采集接口必须是完整的 HTTP(S) URL")
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return "", fmt.Errorf("采集接口查询参数无效: %w", err)
	}
	for k, v := range params {
		if v == nil {
			q.Del(k)
		} else {
			q[k] = append([]string(nil), v...)
		}
	}
	if IsJuliangAPI(uri) {
		if h := q.Get("h"); h != "" {
			n, err := strconv.Atoi(h)
			if err != nil || n < 1 || n > 168 {
				return "", fmt.Errorf("巨量采集时长 h 必须为 1..168 小时")
			}
		}
		if ids := q.Get("ids"); ids != "" && len(strings.Split(ids, ",")) > 50 {
			return "", fmt.Errorf("巨量每次请求 ids 最多 50 个")
		}
		if limit := q.Get("limit"); limit != "" {
			n, err := strconv.Atoi(limit)
			if err != nil || n < 1 || n > 100 {
				return "", fmt.Errorf("巨量分页 limit 必须为 1..100")
			}
		} else {
			q.Set("limit", "100")
		}
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}
