package system

import (
	"encoding/json"
	"log"
	"server/config"
	"sort"
)

// BasicConfig 网站基本信息
type BasicConfig struct {
	SiteName string `json:"siteName"` // 网站名称
	Domain   string `json:"domain"`   // 网站域名
	Logo     string `json:"logo"`     // 网站logo
	Keyword  string `json:"keyword"`  // seo关键字
	Describe string `json:"describe"` // 网站描述信息
	Notice   string `json:"notice"`   // 首页滚动公告, 为空时前台显示默认欢迎语
	State    bool   `json:"state"`    // 网站状态 开启 || 关闭
	Hint     string `json:"hint"`     // 网站关闭提示
	// PlayerURL 前台 iframe 播放器地址, 支持 {url} 占位; 为空时使用内置的巨量解析入口
	PlayerURL string `json:"playerUrl"`
	// TurnstileSiteKey Cloudflare Turnstile 站点密钥, 公开下发前台渲染注册人机校验
	TurnstileSiteKey string `json:"turnstileSiteKey"`
	// TurnstileSecretKey Cloudflare Turnstile 私有密钥, 只用于服务端校验, 前台接口不返回
	TurnstileSecretKey string `json:"turnstileSecretKey"`
}

// CaptchaEnabled 是否已接入注册人机校验, 两个密钥齐全时才生效
func (c BasicConfig) CaptchaEnabled() bool {
	return c.TurnstileSiteKey != "" && c.TurnstileSecretKey != ""
}

// Banner 首页横幅信息
type Banner struct {
	Id      string `json:"id"`         // 唯一标识
	Mid     int64  `json:"mid,string"` // 绑定所属影片Id
	Name    string `json:"name"`       // 影片名称
	Year    int64  `json:"year"`       // 上映年份
	CName   string `json:"cName"`      // 分类名称
	Poster  string `json:"poster"`     // 海报图片链接
	Picture string `json:"picture"`    // 横幅大图链接
	Remark  string `json:"remark"`     // 更新状态描述信息
	Sort    int64  `json:"sort"`       // 排序分值
}

type Banners []Banner

func (bl Banners) Len() int {
	return len(bl)
}
func (bl Banners) Less(i, j int) bool {
	return bl[i].Sort < bl[j].Sort
}
func (bl Banners) Swap(i, j int) {
	bl[i], bl[j] = bl[j], bl[i]
}

// ------------------------------------------------------ 系统配置 ------------------------------------------------------

// SaveSiteBasic 保存网站基本配置信息
func SaveSiteBasic(c BasicConfig) error {
	data, _ := json.Marshal(c)
	return KVSet(config.SiteConfigBasic, string(data), config.ManageConfigExpired)
}

// GetSiteBasic 获取网站基本配置信息
func GetSiteBasic() BasicConfig {
	c := BasicConfig{}
	data := KVGet(config.SiteConfigBasic)
	if len(data) <= 0 {
		return c
	}
	if err := json.Unmarshal([]byte(data), &c); err != nil {
		log.Println("GetSiteBasic Err", err)
	}
	return c
}

// GetBanners 获取轮播配置信息
func GetBanners() Banners {
	var bl Banners
	data := KVGet(config.BannersKey)
	if len(data) <= 0 {
		return bl
	}
	if err := json.Unmarshal([]byte(data), &bl); err != nil {
		log.Println("Get Banners Error", err)
	}
	// 通过 sort 对banners进行排序
	sort.Sort(bl)
	return bl
}

// SaveBanners 保存轮播配置信息
func SaveBanners(bl Banners) error {
	data, err := marshalStoredBanners(bl)
	if err != nil {
		return err
	}
	return KVSet(config.BannersKey, string(data), config.ManageConfigExpired)
}
