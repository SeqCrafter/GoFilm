package controller

import (
	"net/http"
	"server/logic"
	"server/model/system"

	"github.com/gin-gonic/gin"
)

// 以下接口统一挂载到 AuthToken + AdminOnly 的 /manage 路由组。
func ManageUsers(c *gin.Context) {
	page, ok := activityPage(c)
	if !ok {
		return
	}
	var filter logic.UserManageFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		system.Failed("用户筛选参数异常", c)
		return
	}
	list, paging, err := logic.ListManagedUsers(filter, page.Current, page.PageSize)
	if err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.Success(gin.H{"list": list, "paging": paging}, "用户列表获取成功", c)
}

func ManageUserStatus(c *gin.Context) {
	actorID, ok := activityUserID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, logic.ActivityMaxBodyBytes)
	var req struct {
		ID     uint `json:"id"`
		Status *int `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.Status == nil {
		system.Failed("用户状态参数异常", c)
		return
	}
	if err := logic.ChangeManagedUserStatus(actorID, req.ID, *req.Status); err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.SuccessOnlyMsg("用户状态已更新", c)
}

// ManageUserUpdate 修改用户昵称、邮箱与角色
func ManageUserUpdate(c *gin.Context) {
	actorID, ok := activityUserID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, logic.ActivityMaxBodyBytes)
	var req logic.ManagedUserUpdate
	if err := c.ShouldBindJSON(&req); err != nil {
		system.Failed("用户信息参数异常", c)
		return
	}
	if err := logic.UpdateManagedUser(actorID, req); err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.SuccessOnlyMsg("用户信息已更新", c)
}

func ManageUserDelete(c *gin.Context) {
	actorID, ok := activityUserID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, logic.ActivityMaxBodyBytes)
	var req struct {
		ID uint `json:"id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		system.Failed("用户参数异常", c)
		return
	}
	if err := logic.DeleteManagedUser(actorID, req.ID); err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.SuccessOnlyMsg("用户已删除", c)
}

func ManageComments(c *gin.Context) {
	page, ok := activityPage(c)
	if !ok {
		return
	}
	var filter logic.CommentManageFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		system.Failed("评论筛选参数异常", c)
		return
	}
	list, paging, err := logic.ListManagedComments(filter, page.Current, page.PageSize)
	if err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.Success(gin.H{"list": list, "paging": paging}, "评论列表获取成功", c)
}

func ManageCommentDelete(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, logic.ActivityMaxBodyBytes)
	var req commentDeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		system.Failed("评论参数异常", c)
		return
	}
	if err := logic.DeleteManagedComment(req.ID); err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.SuccessOnlyMsg("评论已删除", c)
}
