package util

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"
)

/*
	Cloudflare Turnstile 人机校验
	前台上报组件生成的令牌, 服务端用私有密钥向官方接口确认令牌是否有效
*/

// turnstileVerifyURL 单独定义成变量, 测试时指向本地服务
var turnstileVerifyURL = "https://challenges.cloudflare.com/turnstile/v0/siteverify"

var turnstileHTTPClient = &http.Client{Timeout: 8 * time.Second}

// turnstileResponse siteverify 响应结构, error-codes 只用于服务端排查
type turnstileResponse struct {
	Success    bool     `json:"success"`
	ErrorCodes []string `json:"error-codes"`
}

// VerifyTurnstile 校验 Turnstile 令牌, remoteIP 可为空, 仅用于官方接口的风险判断
func VerifyTurnstile(secret, token, remoteIP string) error {
	if strings.TrimSpace(secret) == "" {
		return errors.New("注册人机校验未配置, 暂时无法注册")
	}
	if strings.TrimSpace(token) == "" {
		return errors.New("请先完成人机验证")
	}
	form := url.Values{"secret": {secret}, "response": {token}}
	if remoteIP != "" {
		form.Set("remoteip", remoteIP)
	}
	resp, err := turnstileHTTPClient.PostForm(turnstileVerifyURL, form)
	if err != nil {
		log.Println("Turnstile 校验请求失败: ", err)
		return errors.New("人机验证服务暂时不可用, 请稍后重试")
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		log.Println("Turnstile 校验返回异常状态: ", resp.StatusCode)
		return errors.New("人机验证服务暂时不可用, 请稍后重试")
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 16<<10))
	if err != nil {
		log.Println("Turnstile 校验结果读取失败: ", err)
		return errors.New("人机验证失败, 请重新验证")
	}
	var result turnstileResponse
	if err = json.Unmarshal(body, &result); err != nil {
		log.Println("Turnstile 校验结果解析失败: ", err)
		return errors.New("人机验证失败, 请重新验证")
	}
	if !result.Success {
		log.Println("Turnstile 校验未通过, error-codes: ", result.ErrorCodes)
		return errors.New("人机验证未通过, 请重新验证")
	}
	return nil
}
