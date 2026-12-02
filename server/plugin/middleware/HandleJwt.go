package middleware

import (
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"net/http"
	"server/config"
	"server/model/system"
)

/*

 */

// AuthToken 用户登录Token拦截
func AuthToken() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从请求头中获取token
		authToken := c.Request.Header.Get("auth-token")
		// 如果没有登录信息则直接清退
		if authToken == "" {
			system.CustomResult(http.StatusUnauthorized, system.SUCCESS, nil, "用户未授权,请先登录", c)
			c.Abort()
			return
		}
		// 解析token中的信息
		uc, err := system.ParseToken(authToken)
		// 签名错误等无法解析的 token 直接清退(过期 token 仍会带回 claims, 交给后面换发)
		if uc == nil || (err != nil && !errors.Is(err, jwt.ErrTokenExpired)) {
			system.CustomResult(http.StatusUnauthorized, system.SUCCESS, nil, "身份验证信息无效,请重新登录", c)
			c.Abort()
			return
		}
		// 每次请求读取账户状态，禁用/删除后旧凭证不能继续调用任何登录接口。
		user := system.GetUserById(uc.UserID)
		if user.ID == 0 || user.Status != system.UserEnabled {
			system.CustomResult(http.StatusUnauthorized, system.FAILED, nil, "账号不可用，请联系管理员", c)
			c.Abort()
			return
		}
		// 从 user_tokens 表中获取该用户当前有效的 token
		t := system.GetUserTokenById(uc.UserID)
		// 表中没有 token 说明已登出或登录已过期, 需重新登录
		if len(t) <= 0 {
			system.CustomResult(http.StatusUnauthorized, system.SUCCESS, nil, "身份验证信息已失效,请重新登录!!!", c)
			c.Abort()
			return
		}
		// 表中存在 token 时, 校验 authToken 是否与表中记录一致(单点登录)
		if t != authToken {
			// 如果不一致则证明authToken已经失效或在其他地方登录, 则需要重新登录
			system.CustomResult(http.StatusUnauthorized, system.SUCCESS, nil, "账号在其它设备登录,身份验证信息失效,请重新登录!!!", c)
			c.Abort()
			return
		} else if err != nil && errors.Is(err, jwt.ErrTokenExpired) {
			// 如果 token 已经过期, 且与表中记录一致, 则换发新 token
			// 生成新token
			newToken, _ := system.GenToken(uc.UserID, uc.UserName)
			// 将新 token 写回 user_tokens 表
			_ = system.SaveUserToken(newToken, uc.UserID)
			// 解析出新的 UserClaims
			uc, _ = system.ParseToken(newToken)
			c.Header("new-token", newToken)
		}
		// 将UserClaims存放到context中
		c.Set(config.AuthUserClaims, uc)
		c.Next()
	}
}

// AdminOnly 管理员权限校验, 需挂在 AuthToken 之后
func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		v, ok := c.Get(config.AuthUserClaims)
		uc, _ := v.(*system.UserClaims)
		if !ok || uc == nil || !isAdmin(uc.UserID) {
			system.CustomResult(http.StatusForbidden, system.FAILED, nil, "无后台管理权限", c)
			c.Abort()
			return
		}
		c.Next()
	}
}

func isAdmin(id uint) bool {
	u := system.GetUserById(id)
	return u.ID != 0 && u.Status == system.UserEnabled && u.Role == system.RoleAdmin
}
