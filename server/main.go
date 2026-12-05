package main

import (
	"fmt"
	"log"
	"server/config"
	"server/model/system"
	"server/plugin/SystemInit"
	"server/plugin/cache"
	"server/plugin/db"
	"server/router"
)

func init() {
	// 初始化数据库连接, sqlite 与 postgres 由 DB_DRIVER 决定
	if err := db.Init(); err != nil {
		panic(err)
	}
}

func main() {
	start()
}

func start() {
	// 启动前先执行数据库内容的初始化工作
	DefaultDataInit()
	cache.InitFromEnv()
	defer cache.Default.Close()
	// 开启路由监听
	r := router.SetupRouter()
	log.Printf("GoFilm(%s) listening on :%s", db.Driver, config.ListenerPort)
	_ = r.Run(fmt.Sprintf(":%s", config.ListenerPort))
}

func DefaultDataInit() {
	// 数据表结构与基础数据初始化, 可重复执行
	SystemInit.TableInIt()
	// 网站基本配置缺失时补全
	if len(system.GetSiteBasic().SiteName) <= 0 {
		SystemInit.BasicConfigInit()
	}
	// 轮播数据缺失时补全
	if len(system.GetBanners()) <= 0 {
		SystemInit.BannersInit()
	}
	// 初始化影视来源列表信息, 并恢复定时任务
	if err := SystemInit.SpiderInit(); err != nil {
		panic(fmt.Errorf("采集源配置迁移失败, 未启动定时任务: %w", err))
	}
}
