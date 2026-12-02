package config

import (
	"os"
	"strings"
	"time"
)

/*
  定义一些数据库存放的key值, 以及程序运行时的相关参数配置
  数据库连接信息全部通过环境变量提供, 本地默认使用 sqlite, 部署时切换为 postgres
*/

// Env 获取环境变量, 不存在时返回默认值
func Env(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

// -------------------------System Config-----------------------------------
var (
	// ListenerPort web服务监听的端口
	ListenerPort = Env("PORT", "3601")

	// DBDriver 数据库类型, 支持 sqlite | postgres
	DBDriver = strings.ToLower(Env("DB_DRIVER", "sqlite"))

	// DBDsn 数据库连接信息, sqlite 为文件路径, postgres 为连接串
	DBDsn = Env("DB_DSN", Env("DATABASE_URL", "./data/gofilm.db"))

	// DBLog 是否输出数据库执行的 SQL
	DBLog = Env("DB_LOG", "0") == "1"

	// StaticDir 前端构建产物目录, 存在时由后端直接托管
	StaticDir = Env("STATIC_DIR", "./static/web")

	// FilmPictureUploadDir 图片上传/同步的保存目录
	FilmPictureUploadDir = Env("UPLOAD_DIR", "./static/upload/gallery")
)

const (
	// MAXGoroutine max goroutine, 执行spider中对协程的数量限制
	MAXGoroutine = 10

	// FilmScanSize 同步影片数据时每次处理的数据量
	FilmScanSize = 50

	FilmPictureUrlPath = "/upload/pic/poster/"
	FilmPictureAccess  = "/api/upload/pic/poster/"
)

// -------------------------系统配置 key-----------------------------------
const (
	// CategoryTreeKey 分类树 key
	CategoryTreeKey = "category.tree"

	// FilmExpired 长期有效数据(分类树)的有效期, 暂定10年
	FilmExpired = time.Hour * 24 * 365 * 10

	// IndexCacheExpired 首页数据缓存有效期
	IndexCacheExpired = time.Minute * 30
)

const (
	AuthUserClaims = "UserClaims"
)

// -------------------------manage 管理后台相关key----------------------------------
const (
	// FilmSourceListKey 采集 API 信息列表key
	FilmSourceListKey = "collect.source.list"
	// ManageConfigExpired 管理配置key 长期有效, 暂定10年
	ManageConfigExpired = time.Hour * 24 * 365 * 10
	// SiteConfigBasic 网站参数配置
	SiteConfigBasic = "site.config.basic"
	// BannersKey 轮播组件key
	BannersKey = "site.banners"

	// FilmCrontabKey 定时任务列表信息
	FilmCrontabKey = "collect.cron.tasks"
	// DefaultUpdateSpec 每20分钟执行一次
	DefaultUpdateSpec = "0 */20 * * * ?"
	// EveryWeekSpec 每周凌晨3点执行一次
	EveryWeekSpec = "0 0 3 * * 0"
	// DefaultUpdateTime 每次采集最近 3 小时内更新的影片
	DefaultUpdateTime = 3
	// DefaultRankSize 首页榜单条数
	DefaultRankSize = 10
)

// -------------------------Web API相关缓存 key-----------------------------------
const (
	// IndexCacheKey 首页数据缓存。版本化以避开旧版数字影片ID缓存。
	IndexCacheKey = "cache.index.movie-id-string.v1"
	// FilmClassKey 采集站原始分类列表缓存
	FilmClassKey = "collect.class"
)

// -------------------------Database Connection Params-----------------------------------
const (
	// SearchTableName 存放检索信息的数据表名
	SearchTableName        = "search"
	UserTableName          = "users"
	MovieDetailName        = "movie_details"
	SlaveMovieInfo         = "slave_infos"
	UserIdInitialVal       = 10000
	FileTableName          = "files"
	FailureRecordTableName = "failure_records"
	TopicTableName         = "topics"
	SysConfigTableName     = "sys_config"
	SearchTagTableName     = "search_tags"
	UserTokenTableName     = "user_tokens"
	PictureQueueTableName  = "picture_queue"
)
