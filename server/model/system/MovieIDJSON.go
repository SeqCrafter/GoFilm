package system

import (
	"encoding/json"
	"strconv"
	"strings"
)

// UnmarshalMovieIDs 兼容影片ID的十进制字符串与旧版JSON整数。
// target 使用去除 UnmarshalJSON 方法的别名，影片ID字段保留 json:",string"。
// 全程处理原始JSON，不经过float64，避免超过JS安全整数的ID丢失精度。
func UnmarshalMovieIDs(data []byte, target any, names ...string) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	for key, raw := range fields {
		for _, name := range names {
			if !strings.EqualFold(key, name) || len(raw) == 0 {
				continue
			}
			if raw[0] == '-' || (raw[0] >= '0' && raw[0] <= '9') {
				// 原样引用数字文本，由标准int64解码器校验整数格式与范围。
				fields[key], _ = json.Marshal(string(raw))
			}
			break
		}
	}
	// 保留null、缺失字段与普通字段的标准encoding/json行为。
	normalized, err := json.Marshal(fields)
	if err != nil {
		return err
	}
	return json.Unmarshal(normalized, target)
}

func (v *FilmDetailVo) UnmarshalJSON(data []byte) error {
	type plain FilmDetailVo
	return UnmarshalMovieIDs(data, (*plain)(v), "id")
}

func (v *Banner) UnmarshalJSON(data []byte) error {
	type plain Banner
	return UnmarshalMovieIDs(data, (*plain)(v), "mid")
}

// MarshalJSON 专题的影片ID数组同样输出字符串，专题自身ID仍为数字。
func (v TopicVo) MarshalJSON() ([]byte, error) {
	type plain TopicVo
	var mids []string
	if v.Mids != nil {
		mids = make([]string, len(v.Mids))
		for i, mid := range v.Mids {
			mids[i] = strconv.FormatInt(mid, 10)
		}
	}
	return json.Marshal(struct {
		*plain
		Mids []string `json:"mids"`
	}{plain: (*plain)(&v), Mids: mids})
}

// marshalStoredBanners 保留已有配置存储中的整数ID，只改变HTTP中的表示。
func marshalStoredBanners(bl Banners) ([]byte, error) {
	type plain Banner
	type storedBanner struct {
		*plain
		Mid int64 `json:"mid"`
	}
	var stored []storedBanner
	if bl != nil {
		stored = make([]storedBanner, len(bl))
		for i := range bl {
			stored[i] = storedBanner{plain: (*plain)(&bl[i]), Mid: bl[i].Mid}
		}
	}
	return json.Marshal(stored)
}
