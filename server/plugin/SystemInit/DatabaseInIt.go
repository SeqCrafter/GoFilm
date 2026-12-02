package SystemInit

import (
	"log"
	"server/model/system"
	"server/plugin/db"
)

// TableInIt 初始化数据库表结构与基础数据, 可重复执行
func TableInIt() {
	// 系统配置表(分类树/站点配置/轮播/采集站/定时任务/接口缓存)
	system.CreateSysConfigTable()
	// 检索标签表
	system.CreateSearchTagTable()
	// 用户表与登录凭证表
	system.CreateUserTable()
	system.CreateUserTokenTable()
	// 初始化管理员账户
	system.InitAdminAccount()
	// 影片检索表
	system.CreateSearchTable()
	// 影片详情表
	system.CreateMovieDetailTable()
	// 附属站点信息表
	system.CreateSlaveMovieInfoTable()
	// 图片信息管理表
	system.CreateFileTable()
	// 待同步图片队列表
	system.CreatePictureQueueTable()
	// 采集失效记录表
	system.CreateFailureRecordTable()
	// 专题合集表
	system.CreateTopicTable()
	// 用户评论、收藏与观看历史表
	system.CreateActivityTables()
	log.Printf("Database(%s) tables initialized", db.Driver)
}
