package util

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gocolly/colly/v2"
	"github.com/gocolly/colly/v2/extensions"
)

/*
网络请求, 数据爬取
*/

var (
	Client = CreateClient()
)

// RequestInfo 请求参数结构体
type RequestInfo struct {
	Uri    string      `json:"uri"`    // 请求url地址
	Params url.Values  `json:"param"`  // 请求参数
	Header http.Header `json:"header"` // 请求头数据
	Resp   []byte      `json:"resp"`   // 响应结果数据
	Err    string      `json:"err"`    // 错误信息
	// 任务上下文仅控制页准入和等待，不强制中断已开始的请求或写库。
	Context   context.Context `json:"-"`
	TaskToken string          `json:"-"`
}

// CopyRequestInfo 属性复制, 隔离地址引用造成的并发问题
func CopyRequestInfo(r RequestInfo) RequestInfo {
	// 初始化返回值
	newInfo := RequestInfo{Uri: r.Uri, Params: url.Values{}, Context: r.Context, TaskToken: r.TaskToken}

	// 循环拷贝r的每个k,v
	for k, v := range r.Params {
		newInfo.Params[k] = append([]string(nil), v...)
	}
	return newInfo
}

// RefererUrl 记录上次请求的url
var RefererUrl string
var refererMu sync.Mutex

// 请求超时时长
const requestTimeout = 20 * time.Second

// 响应数据存放在每次请求独立的 colly.Context 中, 避免并发采集时共用全局变量导致数据错乱
const respCtxKey = "respBody"

// CreateClient 初始化请求客户端
func CreateClient() *colly.Collector {
	c := colly.NewCollector()
	//c := colly.NewCollector(colly.Debugger(&debug.LogDebugger{}))

	// 设置请求使用clash的socks5代理
	//setProxy(c)
	// 注: 底层 http.Client 使用默认 Transport, 会读取 HTTP_PROXY / HTTPS_PROXY 环境变量作为代理

	// 访问深度
	c.MaxDepth = 1
	//可重复访问
	c.AllowURLRevisit = true
	// 设置超时时间 默认10s
	c.SetRequestTimeout(requestTimeout)
	// 设置随机请求头, 只需注册一次 (每次请求都注册会导致回调无限累积)
	extensions.RandomUserAgent(c)
	// 发起请求之前会调用的方法
	c.OnRequest(func(request *colly.Request) {
		// 设置一些请求头信息
		request.Headers.Set("Content-Type", "application/json;charset=UTF-8")
		// 请求完成后设置请求头Referer
		refererMu.Lock()
		referer := RefererUrl
		refererMu.Unlock()
		if !strings.Contains(referer, request.URL.Host) {
			referer = ""
		}
		request.Headers.Set("Referer", referer)
	})
	// 请求响应成功的回调
	c.OnResponse(func(response *colly.Response) {
		if (response.StatusCode == 200 || (response.StatusCode >= 300 && response.StatusCode <= 399)) && len(response.Body) > 0 {
			// 复制响应内容, 存入本次请求的上下文
			body := make([]byte, len(response.Body))
			copy(body, response.Body)
			response.Ctx.Put(respCtxKey, body)
		}
		// 将请求url保存到RefererUrl 用于 Header Refer属性
		refererMu.Lock()
		RefererUrl = response.Request.URL.String()
		refererMu.Unlock()
	})
	// 请求期间报错的回调
	c.OnError(func(response *colly.Response, err error) {
		log.Printf("请求异常: URL: %s Error: %s\n", response.Request.URL, err)
	})
	return c
}

// doRequest 发起 GET 请求, 返回响应内容
func doRequest(r *RequestInfo) ([]byte, error) {
	ctx := colly.NewContext()
	uri, err := BuildRequestURL(r.Uri, r.Params)
	if err != nil {
		return nil, err
	}
	if err := Client.Request(http.MethodGet, uri, nil, ctx, nil); err != nil {
		return nil, err
	}
	body, _ := ctx.GetAny(respCtxKey).([]byte)
	return body, nil
}

// ApiGet 请求数据的方法
func ApiGet(r *RequestInfo) {
	body, err := doRequest(r)
	if err != nil {
		r.Err = FriendlyRequestError(err)
		log.Println("获取数据失败: ", err)
	}
	r.Resp = body
}

// ApiTest 处理API请求后的数据, 主测试
func ApiTest(r *RequestInfo) error {
	body, err := doRequest(r)
	r.Resp = body
	if err != nil {
		log.Println(err)
		return errors.New(FriendlyRequestError(err))
	}
	return nil
}

// FriendlyRequestError 将常见的网络错误转换为便于排查的提示信息
func FriendlyRequestError(err error) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	switch {
	case strings.Contains(msg, "Client.Timeout") || strings.Contains(msg, "deadline exceeded") || strings.Contains(msg, "i/o timeout"):
		return fmt.Sprintf("请求采集站超时(%s 内无响应), 请确认服务器网络能访问该站点, 必要时通过 HTTPS_PROXY 环境变量配置代理", requestTimeout)
	case strings.Contains(msg, "no such host"):
		return "无法解析采集站域名, 请检查接口地址或服务器 DNS 配置"
	case strings.Contains(msg, "connection refused"):
		return "采集站拒绝连接, 请检查接口地址是否正确"
	case strings.Contains(msg, "certificate"):
		return "采集站 HTTPS 证书校验失败: " + msg
	}
	return msg
}

// 本地代理测试
func setProxy(c *colly.Collector) {
	proxyUrl, _ := url.Parse("socks5://127.0.0.1:7890")
	c.WithTransport(&http.Transport{Proxy: http.ProxyURL(proxyUrl)})
}
