package router

import (
	"net/http"
	"os"
	"path/filepath"
	"server/config"
	"server/controller"
	"server/plugin/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {

	r := gin.Default()
	// 开启跨域
	r.Use(middleware.Cors())

	// 所有接口统一挂载在 /api 下, 避免与前端页面路由(如 /index, /rank)冲突
	api := r.Group(`/api`)

	// 静态资源配置
	api.Static(config.FilmPictureUrlPath, config.FilmPictureUploadDir)

	api.GET(`/index`, controller.Index)
	// 保留后台原调用路径，但清理公共缓存必须具备管理员权限。
	api.GET(`/cache/del`, middleware.AuthToken(), middleware.AdminOnly(), controller.IndexCacheDel)
	api.GET(`/config/basic`, controller.SiteBasicConfig)
	api.GET(`/navCategory`, controller.CategoriesInfo)
	api.GET(`/filmDetail`, controller.FilmDetail)
	api.GET(`/filmPlayInfo`, controller.FilmPlayInfo)
	api.GET("/jlplayer/:site/preview/:id", controller.JuliangPlayer)
	api.POST("/jlplayer/:site/:action", controller.JuliangPlayer)
	api.GET(`/searchFilm`, controller.SearchFilm)
	api.GET(`/filmClassify`, controller.FilmClassify)
	api.GET(`/filmClassifySearch`, controller.FilmTagSearch)
	// 热度榜单与专题合集
	api.GET(`/rank`, controller.RankList)
	api.GET(`/rank/top`, controller.RankTop)
	api.GET(`/topic/list`, controller.TopicList)
	api.GET(`/topic/detail`, controller.TopicDetail)
	// 公开评论
	api.GET(`/comments`, controller.Comments)
	// 后台管理员登录(仅 admin 角色)
	api.POST(`/login`, controller.Login)
	// 前台用户注册与登录
	api.POST(`/user/login`, controller.MemberLogin)
	api.POST(`/user/register`, controller.MemberRegister)
	api.GET(`/user/info`, middleware.AuthToken(), controller.UserInfo)
	api.POST(`/user/profile`, middleware.AuthToken(), controller.UserProfileUpdate)
	api.GET(`/logout`, middleware.AuthToken(), controller.Logout)
	api.POST(`/changePassword`, middleware.AuthToken(), controller.UserPasswordChange)
	// 前台用户评论、收藏与观看历史
	api.POST(`/user/comments`, middleware.AuthToken(), controller.UserCommentCreate)
	api.POST(`/user/comments/delete`, middleware.AuthToken(), controller.UserCommentDelete)
	api.GET(`/user/favorites/check`, middleware.AuthToken(), controller.UserFavoriteCheck)
	api.POST(`/user/favorites`, middleware.AuthToken(), controller.UserFavoriteSet)
	api.GET(`/user/favorites`, middleware.AuthToken(), controller.UserFavorites)
	api.POST(`/user/history`, middleware.AuthToken(), controller.UserHistoryUpsert)
	api.GET(`/user/history`, middleware.AuthToken(), controller.UserHistories)
	api.GET(`/user/history/find`, middleware.AuthToken(), controller.UserHistoryFind)
	api.POST(`/user/history/delete`, middleware.AuthToken(), controller.UserHistoryDelete)
	api.POST(`/user/history/clear`, middleware.AuthToken(), controller.UserHistoryClear)

	// 管理员API路由组
	manageRoute := api.Group(`/manage`)
	manageRoute.Use(middleware.AuthToken(), middleware.AdminOnly())
	{
		manageRoute.GET(`/index`, controller.ManageIndex)

		// 系统相关
		sysConfig := manageRoute.Group(`/config`)
		{
			sysConfig.GET(`/basic`, controller.ManageSiteBasicConfig)
			sysConfig.POST(`/basic/update`, controller.UpdateSiteBasic)
			sysConfig.GET(`/basic/reset`, controller.ResetSiteBasic)
		}

		// 轮播相关
		banner := manageRoute.Group(`banner`)
		{
			banner.GET(`/list`, controller.BannerList)
			banner.GET(`/find`, controller.BannerFind)
			banner.POST(`/add`, controller.BannerAdd)
			banner.POST(`/update`, controller.BannerUpdate)
			banner.GET(`/del`, controller.BannerDel)
		}

		// 专题合集相关
		topic := manageRoute.Group(`/topic`)
		{
			topic.GET(`/list`, controller.TopicManageList)
			topic.GET(`/find`, controller.TopicFind)
			topic.POST(`/add`, controller.TopicAdd)
			topic.POST(`/update`, controller.TopicUpdate)
			topic.GET(`/del`, controller.TopicDel)
		}

		// 用户相关
		userRoute := manageRoute.Group(`/user`)
		{
			userRoute.GET(`/info`, controller.UserInfo)
			userRoute.GET(`/list`, controller.ManageUsers)
			userRoute.POST(`/status`, controller.ManageUserStatus)
			userRoute.POST(`/update`, controller.ManageUserUpdate)
			userRoute.POST(`/delete`, controller.ManageUserDelete)
		}

		// 后台工具: 目前为批量热度
		toolRoute := manageRoute.Group(`/tool`)
		{
			toolRoute.POST(`/hits`, controller.BatchFilmHits)
		}

		// 评论管理：现有模型无审核状态，支持检索和管理员删除。
		comments := manageRoute.Group(`/comments`)
		{
			comments.GET(`/list`, controller.ManageComments)
			comments.POST(`/delete`, controller.ManageCommentDelete)
		}

		// 采集路相关
		collect := manageRoute.Group(`/collect`)
		{
			collect.GET(`/list`, controller.FilmSourceList)
			collect.GET(`/find`, controller.FindFilmSource)
			collect.POST(`/test`, controller.FilmSourceTest)
			collect.POST(`/add`, controller.FilmSourceAdd)
			collect.POST(`/update`, controller.FilmSourceUpdate)
			collect.POST(`/change`, controller.FilmSourceChange)
			collect.GET(`/del`, controller.FilmSourceDel)
			collect.GET(`/options`, controller.GetNormalFilmSource)
			collect.GET(`/category`, controller.CategoryMapping)
			collect.POST(`/category/save`, controller.CategoryMappingSave)
			collect.GET(`/category/init`, controller.CategoryLocalInit)

			collect.GET(`/record/list`, controller.FailureRecordList)
			collect.GET(`/record/retry`, controller.CollectRecover)
			collect.GET(`/record/retry/all`, controller.CollectRecoverAll)
			collect.GET(`/record/clear/done`, controller.ClearDoneRecord)
			collect.GET(`/record/clear/all`, controller.ClearAllRecord)

		}

		// 定时任务相关
		collectCron := manageRoute.Group(`/cron`)
		{
			collectCron.GET(`/list`, controller.FilmCronTaskList)
			collectCron.GET(`/find`, controller.GetFilmCronTask)
			collectCron.POST(`/add`, controller.FilmCronAdd)
			collectCron.POST(`/update`, controller.FilmCronUpdate)
			collectCron.POST(`/change`, controller.ChangeTaskState)
			collectCron.GET(`/del`, controller.DelFilmCron)
		}
		// spider 数据采集
		spiderRoute := manageRoute.Group(`/spider`)
		{
			spiderRoute.POST(`/start`, controller.StarSpider)
			spiderRoute.POST(`/stop`, controller.SpiderStop)
			spiderRoute.GET(`/progress`, controller.SpiderProgress)
			spiderRoute.GET(`/progress/del`, controller.SpiderProgressDel)
			spiderRoute.GET(`/zero`, controller.SpiderReset)
			spiderRoute.GET(`/clear`, controller.ClearAllFilm)
			spiderRoute.GET(`/update/single`, controller.SingleUpdateSpider)
			spiderRoute.GET(`/class/cover`, controller.CoverFilmClass)
		}
		// filmManage 影视管理
		filmRoute := manageRoute.Group(`/film`)
		{
			filmRoute.POST(`/add`, controller.FilmAdd)
			filmRoute.GET(`/detail`, controller.ManagedFilmDetail)
			filmRoute.POST(`/update`, controller.ManagedFilmUpdate)
			filmRoute.POST(`/batch`, controller.ManagedFilmBatch)
			filmRoute.GET(`/search/list`, controller.FilmSearchPage)
			filmRoute.GET(`/search/del`, controller.FilmDelete)

			filmRoute.GET(`/class/tree`, controller.FilmClassTree)
			filmRoute.GET(`/class/find`, controller.FindFilmClass)
			filmRoute.POST(`/class/update`, controller.UpdateFilmClass)
			filmRoute.GET(`/class/del`, controller.DelFilmClass)
		}

		// 文件管理
		fileRoute := manageRoute.Group(`/file`)
		{
			fileRoute.POST(`/upload`, controller.SingleUpload)
			fileRoute.GET(`/upload/multiple`, controller.MultipleUpload)
			fileRoute.GET(`/del`, controller.DelFile)
			fileRoute.GET(`/list`, controller.PhotoWall)
		}

	}

	// 托管前端构建产物(存在时), 并支持 history 路由回退
	setupWebStatic(r)

	return r
}

// setupWebStatic 托管前端静态资源
func setupWebStatic(r *gin.Engine) {
	dir := config.StaticDir
	index := filepath.Join(dir, "index.html")
	if _, err := os.Stat(index); err != nil {
		// 未构建前端时仅提供接口服务
		return
	}
	r.Static(`/assets`, filepath.Join(dir, "assets"))
	if _, err := os.Stat(filepath.Join(dir, "favicon.ico")); err == nil {
		r.StaticFile(`/favicon.ico`, filepath.Join(dir, "favicon.ico"))
	}
	r.NoRoute(func(c *gin.Context) {
		// 接口路径不做前端路由回退
		if c.Request.Method != http.MethodGet || len(c.Request.URL.Path) >= 5 && c.Request.URL.Path[:5] == "/api/" {
			c.JSON(http.StatusNotFound, gin.H{"code": -1, "msg": "接口不存在"})
			return
		}
		// 命中静态文件则直接返回文件
		if c.Request.URL.Path != "/" {
			file := filepath.Join(dir, filepath.Clean(c.Request.URL.Path))
			if info, err := os.Stat(file); err == nil && !info.IsDir() {
				c.File(file)
				return
			}
		}
		// 其余路径交由前端路由处理
		c.File(index)
	})
}
