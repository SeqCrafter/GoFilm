# Film Server

## 简介

- server 是本项目的后端, 为前台与管理后台提供 `/api` 下的全部接口, 并负责影视资源采集与定时更新
- 实现思路:
  - 使用 gocolly 请求公开的影视资源站, 将数据整理成统一格式后直接写入数据库(主站按 `mid` upsert, 附属站按 `(sid, mid)` upsert)
  - 使用 gorm 访问数据库: 本地默认 `sqlite`(纯 Go 驱动, `CGO_ENABLED=0` 可编译, 文件即用), 部署使用 `postgres`, 同一套模型启动时自动建表
  - 站点配置、采集源、定时任务等持久配置保存在 `sys_config` 表; 可选 Redis 仅用于可重建的公共热点缓存，不保存凭据，不作为启动依赖
  - 使用 gin 提供 web 服务, 部署时同时托管前端构建产物并做 history 路由回退
- 主要依赖(版本以 `go.mod` 为准)

```text
github.com/gin-gonic/gin        web 服务框架
github.com/gocolly/colly/v2     爬虫框架, 采集公共影视资源
github.com/robfig/cron/v3       定时任务
github.com/golang-jwt/jwt/v5    管理后台登录凭证
gorm.io/gorm                    ORM
github.com/glebarez/sqlite      sqlite 驱动(纯 Go, 基于 modernc)
gorm.io/driver/postgres         postgres 驱动(pgx)
```



## 项目结构

- config        配置项: 环境变量读取(`Env()`)、表名与 sys_config key 常量、安全配置
- controller    请求处理控制器(参数解析与响应)
- logic         业务逻辑
- model         数据模型以及与数据库的交互
  - collect     采集站原始数据结构
  - system      本站数据表与响应 VO
- plugin        插件工具集合
  - SystemInit  启动时的建表与默认数据初始化(站点配置、管理员、轮播等)
  - common      公共工具(数据转换、参数、字符串/文件/请求工具)
  - db          数据库连接(sqlite / postgres 双驱动)与可移植的 `TruncateTable`
  - middleware  跨域、JWT 校验、XML 处理中间件
  - spider      采集核心逻辑与定时任务
- router        路由注册与前端静态资源托管

```text
server
├─ config
│  ├─ DataConfig.go          环境变量与常量
│  ├─ PrivideConfig.go
│  └─ SecurityConfig.go
├─ controller                CollectController / CronController / FileController / FilmController
│                            IndexController / ManageController / SpiderController / UserController
├─ logic                     与 controller 一一对应的业务逻辑
├─ model
│  ├─ collect                FilmDetail.go / FilmList.go
│  └─ system                 Categories / CollectRecord / CollectSource / Crontab / FileUpload / Jwt
│                            KV(sys_config) / Manage / Movies / Response / Search / SearchTag
│                            Topic / User / VirtualObject
├─ plugin
│  ├─ SystemInit             DatabaseInIt.go / SpiderInit.go / WebSiteInit.go
│  ├─ common                 conver / param / util
│  ├─ db                     db.go
│  ├─ cache                  可选 Redis 公共热点缓存，支持 TTL、失效及故障回退
│  ├─ middleware             Cors.go / HandleJwt.go / HandleXml.go
│  └─ spider                 Spider.go / SpiderCore.go / SpiderCron.go
├─ router
│  └─ router.go
├─ go.mod
├─ go.sum
├─ main.go
└─ README.md
```



## 启动方式

### 本地运行(零依赖, sqlite)

本地测试默认使用 sqlite, 无需安装任何数据库, 数据库文件即用:

```bash
cd server
# 默认 DB_DRIVER=sqlite, DB_DSN=./data/gofilm.db
go run ./main.go
```

常用环境变量:

| 变量      | 说明                           | 默认值            |
| --------- | ------------------------------ | ----------------- |
| DB_DRIVER | 数据库类型, sqlite \| postgres | sqlite            |
| DB_DSN    | sqlite 文件路径或 postgres 连接串, 也可用 DATABASE_URL | ./data/gofilm.db |
| PORT      | 监听端口                       | 3601              |
| STATIC_DIR| 前端构建产物目录(托管时)      | ./static/web      |
| UPLOAD_DIR| 上传与图片同步目录            | ./static/upload/gallery |
| DB_LOG    | 为 1 时打印执行的 SQL          | 0                 |
| REDIS_URL | 可选 Redis 连接地址；不设置时禁用缓存 | 空（仅使用数据库） |
| REDIS_PASSWORD | 可选 Redis 密码覆盖连接地址中的密码 | 空 |
| REDIS_KEY_PREFIX | Redis 键名前缀 | `gofilm:public:v1` |

管理后台默认账号 `admin` / `admin`, 后台登录页 http://127.0.0.1:3600/admin/login,
管理后台 http://127.0.0.1:3600/admin (旧地址 `/manage/*` 自动跳转). 登录后可在后台顶栏「修改密码」中修改.
前台 `/login`、`/register` 是普通用户的登录与注册, 注册用户角色为 `member`, 不能进入后台.

### 部署(使用 postgres)

按 [项目根目录的部署说明](../README.md#项目部署) 配置 `.env`，再运行 `docker compose pull` 和 `docker compose up -d --wait`。

也可以用环境变量指向已有的 postgres:

```bash
DB_DRIVER=postgres \
DB_DSN="postgres://gofilm:gofilm@127.0.0.1:5432/gofilm?sslmode=disable&TimeZone=Asia/Shanghai" \
go run ./main.go
```

Compose 仅启动 app 和 PostgreSQL，Go 服务通过 `STATIC_DIR=/app/static/web` 直接托管前端和 `/api`，默认暴露到宿主机 `127.0.0.1:3601`，供服务器已有的反向代理使用。单独运行 Go 服务时，也可通过 `STATIC_DIR` 指定前端构建目录。



## 数据库信息简介

启动时 `plugin/SystemInit/DatabaseInIt.go` 会按当前驱动自动建表, 可重复执行. 索引通过 gorm 字段标签声明.

| 数据表          | 用途 |
| --------------- | ---- |
| sys_config      | 键值配置表: 分类树、站点配置、轮播、采集站列表、定时任务、首页缓存(30 分钟过期) |
| search          | 影片检索信息, 用于搜索、分类、排序、排行 |
| movie_details   | 主站影片详情(按 `mid` 唯一) |
| slave_infos     | 附属站点的播放列表(按 `(sid, mid)` 唯一) |
| search_tags     | 剧情/地区/语言/年份等筛选标签, `score` 为出现次数 |
| users           | 管理员账户 |
| user_tokens     | 当前有效的登录 token(单点登录校验) |
| files           | 上传与同步的图片信息 |
| picture_queue   | 待同步到本地的图片队列 |
| failure_records | 采集失败记录, 供重试 |
| topics          | 专题合集 |

> search 表主要字段

| 字段名称      | 类型     | 字段释义               |
| ------------- | -------- | ---------------------- |
| id            | bigint   | 自增主键               |
| created_at    | datetime | 记录创建时间           |
| updated_at    | datetime | 记录更新时间           |
| deleted_at    | datetime | 逻辑删除字段           |
| mid           | bigint   | 影片ID                 |
| cid           | bigint   | 二级分类ID             |
| pid           | bigint   | 一级分类ID             |
| name          | text     | 影片名称               |
| sub_title     | text     | 子标题(影片别名)       |
| c_name        | text     | 分类名称               |
| class_tag     | text     | 剧情标签               |
| area          | text     | 地区                   |
| language      | text     | 语言                   |
| year          | bigint   | 上映年份               |
| initial       | text     | 首字母                 |
| score         | double   | 豆瓣评分               |
| update_stamp  | bigint   | 影片更新时间戳         |
| hits          | bigint   | 热度(播放次数)         |
| state         | text     | 状态(正片)             |
| remarks       | text     | 更新状态(完结 \| xx集) |
| release_stamp | bigint   | 上映时间戳             |

全文检索使用 `LIKE` 匹配 `name` / `sub_title`, sqlite 与 postgres 行为一致.



## 服务端API数据示例

### 1. 网站前台API

#### 1. API接口基本信息

- 所有接口都挂在 `/api` 前缀下, 例如 `GET /api/index`
- 响应结构

```text
{
    code: 0|1,		// 成功|失败
	data: {},	// 数据内容
    msg: "",		// 提示信息
}
```



| 名称               | URL                  | 前端页面                          | Method | Params |
| ------------------ | :------------------- | --------------------------------- | ------ | ------ |
| 首页数据           | /index               | client/src/views/Home.vue         | GET    | 无. 返回 banners / trending / newArrivals / rank / topics / content |
| 网站基本配置信息   | /config/basic        | components/layout/AppHeader.vue 等 | GET    | 无 |
| 影片分类导航       | /navCategory         | components/layout/AppHeader.vue   | GET    | 无 |
| 影片详情           | /filmDetail          | client/src/views/Detail.vue       | GET    | id (int, 影片ID) |
| 影片播放页数据     | /filmPlayInfo        | client/src/views/Play.vue         | GET    | id (int, 影片ID)<br>playFrom (string, 播放源ID)<br>episode (int, 集数索引) |
| 影片检索(名称搜索) | /searchFilm          | client/src/views/Search.vue       | GET    | keyword (string, 影片名)<br>current (int, 页码) |
| 影片分类首页       | /filmClassify        | client/src/views/Browse.vue       | GET    | Pid (int, 一级分类ID) |
| 影片分类筛选       | /filmClassifySearch  | client/src/views/Browse.vue       | GET    | Pid (int, 一级分类ID)<br>Category (int, 二级分类ID)<br>Plot / Area / Language / Year (string)<br>Sort (string, 排序方式) |
| 热度排行           | /rank                | client/src/views/Rank.vue         | GET    | period (week \| month)<br>current / pageSize |
| 排行 Top           | /rank/top            | client/src/views/Home.vue         | GET    | period (week \| month)<br>limit |
| 专题列表           | /topic/list          | client/src/views/Topic.vue        | GET    | 无 |
| 专题详情           | /topic/detail        | client/src/views/TopicDetail.vue  | GET    | id (int, 专题ID) |
| 后台登录           | /login               | client/src/views/manage/AdminLogin.vue | POST | userName / password, 仅 `admin` 角色; 成功后响应头 `new-token` 携带凭证 |
| 用户登录           | /user/login          | client/src/views/Login.vue        | POST   | userName(用户名或邮箱) / password |
| 用户注册           | /user/register       | client/src/views/Login.vue        | POST   | userName(3-20 位) / email(选填) / password(6-32 位), 成功后直接登录 |
| 当前用户           | /user/info           | 前台顶栏                          | GET    | 需登录, 返回含 `role` |
| 退出登录           | /logout              | 管理后台顶栏                      | GET    | 需登录 |
| 修改密码           | /changePassword      | 管理后台顶栏                      | POST   | password / newPassword, 需登录 |

### 2. 管理后台API

`/api/manage/*` 全部需要管理员(`role = admin`)登录, 普通用户返回 403; 请求头携带登录凭证, 过期后由响应头 `new-token` 自动换发. 页面位于 `client/src/views/manage/`.

| 分组      | 接口 | 说明 |
| --------- | ---- | ---- |
| 站点配置  | `GET /config/basic` · `POST /config/basic/update` · `GET /config/basic/reset` | 站点名称、域名、Logo、SEO、首页公告(`notice`)、维护开关 |
| 海报      | `GET /banner/list` · `GET /banner/find` · `POST /banner/add` · `POST /banner/update` · `GET /banner/del` | 首页 Hero 轮播 |
| 专题      | `GET /topic/list` · `GET /topic/find` · `POST /topic/add` · `POST /topic/update` · `GET /topic/del` | 专题合集 |
| 用户      | `GET /user/info` | 当前登录用户 |
| 采集站    | `GET /collect/list` · `GET /collect/find` · `POST /collect/test` · `POST /collect/add` · `POST /collect/update` · `POST /collect/change` · `GET /collect/del` · `GET /collect/options` | 资源站管理 |
| 失效记录  | `GET /collect/record/list` · `GET /collect/record/retry` · `GET /collect/record/retry/all` · `GET /collect/record/clear/done` · `GET /collect/record/clear/all` | 采集失败重试 |
| 定时任务  | `GET /cron/list` · `GET /cron/find` · `POST /cron/add` · `POST /cron/update` · `POST /cron/change` · `GET /cron/del` | Cron 任务 |
| 采集执行  | `POST /spider/start` · `GET /spider/zero` · `GET /spider/clear` · `GET /spider/update/single` · `GET /spider/class/cover` | 开始采集、清库重采、单片更新、重置分类 |
| 影片      | `POST /film/add` · `GET /film/search/list` · `GET /film/search/del` | 影片录入、检索、删除 |
| 分类      | `GET /film/class/tree` · `GET /film/class/find` · `POST /film/class/update` · `GET /film/class/del` | 分类树 |
| 文件      | `POST /file/upload` · `GET /file/del` · `GET /file/list` | 图片上传与图片墙 |

#### 3. 接口响应数据示例:

> 以下示例来自改造前的版本, 字段可能已有增减, 以实际接口返回为准.

-  `/index` 首页数据

```text
{
    "code": 0,		// 状态码
    "data": {		// 数据内容
        "category": {				// 分类信息
            "id": 0,				// 分类ID
            "name": "xxx",			// 分类名称
            "pid": 0,				// 上级分类ID
            "show": false,			// 是否展示
            "children": [], 			// 子分类信息
        },
        "content": [				// 内容区数据
            {
                "hot": [			// 热播影片
                    {
                        "CreatedAt": "2024-01-13T19:04:01+08:00",		// 创建时间
                        "DeletedAt": null,				// 删除时间
                        "ID": 100,						// ID
                        "UpdatedAt": "2024-01-13T19:04:01+08:00",	// 更新时间
                        "area": "xxx",					// 地区
                        "cName": "xxx",					// 分类名称
                        "cid": 45,					// 分类ID
                        "classTag": "xxx",				// 剧情标签
                        "hits": 0,					// 热度
                        "initial": "X",					// 首字母
                        "language": "xxx",				// 语言 
                        "mid": 10000,					// 影片ID
                        "name": "xxx",					// 影片名称
                        "pid": 1,					// 上级分类ID
                        "releaseStamp": 1704880403,		// 上映时间戳
                        "remarks": "xxx",			 	// 备注信息 [预告|完结|更新至xx集]
                        "score": 0,						// 评分
                        "state": "xx",					// 状态 正片|预告
                        "subTitle": "xxx",				// 子标题, 别名
                        "updateStamp": 1704880403,		// 更新时间戳
                        "year": 2024,					// 年份
                    }
                ],	
        		"movies": [			// 近期更新影片
                    {
                        "id": 10000,						// 影片ID
                        "cid": 6,					// 分类ID
                        "pid": 1,					// 上级分类ID
                        "name": "xxxx",						// 影片名称
                        "subTitle": "xxxx",					// 子标题, 别名
                        "cName": "xxx",						// 分类名称
                        "state": "正片",						// 影片状态
                        "picture": "http://xxxx.jpg",		// 海报图片url
                        "actor": "xxx,xxx", 				// 演员
                        "director": "xxx,xxx",				// 导演
                        "blurb": "",						// 剧情简介
                        "remarks": "HD", 					// 备注信息 [预告|完结|更新至xx集]
                        "area": "xxx",						// 地区
                        "year": "2024" 						// 年份
                    }
                ],
        		"nav": [						// 导航信息
                    {	
                    	"id": 0,				// 分类ID
       					"name": "xxxx", 		// 分类名称
       					"pid": 0,				//上级分类ID
       					"show": false,			// 是否展示
       					"children": [], 		//子分类信息
                    }
                ]
            },
        ]
    },
    msg: "", 	// 提示信息
}
```

- `/config/basic` 网站基本配置信息

```text
{
    "code": 0,
    "data": {
        "siteName": "GoFilm",					// 网站名称
        "domain": "http://127.0.0.1:3600",			// 域名
        "logo": "https://xxx.jpg",				// 网站logo
        "keyword": "xxxx, xxxx",				// 网站搜索关键字
        "describe": "xxxxxxx",					// 网站描述信息
        "state": true,						//站点状态
        "hint": "网站升级中, 暂时无法访问 !!!" 		// 网站关闭时提示信息
    },
    "msg": ""
}
```

- `/navCategory` 首页头部分类信息

```text
{
    "code": 0,
    "data": [
             {	
                    "id": 0,				// 分类ID
       				"name": "xxxx", 			// 分类名称
       				"pid": 0,					// 上级分类ID
       				"show": false,				// 是否展示
              },
    ],
    "msg": ""
}
```

- `  /filmDetail` 影片详情信息

```text
 {
    "code": 0,
    "data": {
        "detail": {									// 影片详情信息
            "id": 100000,							// 影片ID
            "cid": 30,								// 影片分类ID
            "pid": 4,								// 上级分类ID
            "name": "xxx",							// 影片名称
            "picture": "https://xxx.jpg",			// 海报封面url
            "playFrom": [ "xxx","xxx" ],			// 播放来源
            "DownFrom": "http",						// 下载方式
            "playList": [ 							// 播放地址列表(主站点)
                {
                    "episode": "第xx集",					// 集数
                    "link": "https://xxx/index.m3u8"		// 播放地址url
                },
            ],	
            "downloadList": [ 						// 下载地址列表 
            	 {
                    "episode": "第xx集",					// 集数
                    "link": "https://xxx/index.m3u8"			// 播放地址url
               	 },
            ],	
            "descriptor": { 						// 影片详情
            	"subTitle": "",						// 副标题, 别名
                "cName": "xxxx",					// 分类名称
                "enName": "xxx",					// 影片名称中文拼音
                "initial": "X",						// 影片名称首字母
                "classTag": "xxxx",					// 内容标签
                "actor": "xxx,xxx",					// 演员
                "director": "xxx",					// 导演
                "writer": "xxx",					// 作者
                "blurb": "xxx",						// 简介(缺省)
                "remarks": "更新至第xx集",			// 更新进度
                "releaseDate": "2024-01-06",		// 上映日期
                "area": "xxx",						// 地区
                "language": "xxx",					// 语言
                "year": "2024",						// 年份
                "state": "正片",					// 状态 正片|预告
                "updateTime": "2024-01-13 00:51:21",		// 更新时间
                "addTime": 1704511497,				// 添加时间戳
                "dbId": 26373174,					// 豆瓣ID
                "dbScore": "0.0",					// 豆瓣评分
                "hits": 0,							// 热度
                "content": "xxx"					//影片内容简介(全)
            },	
            "list": [ 								// 播放地址列表(全站点)
            	{
                    "id": "xxxxxxxxxxxx",			// 播放源ID
                    "name": "HD(xxx)",				// 播放源别名
                    "linkList": [					// 播放地址列表
                         {
                            "episode": "第xx集",			// 集数
                            "link": "https://xxx/index.m3u8"		// 播放地址url
                         },
                    ]
                },
            ]	
        },
        "relate": [ 		// 相关影片推荐
        	{
              	"id": 10000,					// 影片ID
                "cid": 6,						// 分类ID
                "pid": 1,						// 上级分类ID
                "name": "xxxx",					// 影片名称
                "subTitle": "xxxx",				// 子标题, 别名
                "cName": "xxx",					// 分类名称
                "state": "xxx",					// 影片状态
                "picture": "http://xxxx.jpg",		// 海报图片url
                "actor": "xxx,xxx", 			// 演员
                "director": "xxx,xxx",			// 导演
                "blurb": "",					// 剧情简介
                "remarks": "HD", 				// 备注信息 [预告|完结|更新至xx集]
                "area": "xxx",					// 地区
                "year": "2024" 					// 年份
            },
        ]
    },
    "msg": "xxx"
}
```

- `  /filmPlayInfo` 影片播放页信息

```text
{
    "code": 0,
    "data": {
        "current": { 	// 当前播放信息
            "episode": "第xx集",					   // 当前播放集数
            "link": "https://xxx/index.m3u8"		// 当前播放地址url
        },
        "currentEpisode": 0,			// 当前播放集数索引
        "currentPlayFrom": "xxx",		// 当前播放源ID
        "detail": { 		// 影片详情
            "id": 100000,							// 影片ID
            "cid": 30,								// 影片分类ID
            "pid": 4,								// 上级分类ID
            "name": "xxx",							// 影片名称
            "picture": "https://xxx.jpg",			// 海报封面url
            "playFrom": [ "xxx","xxx" ],			// 播放来源
            "DownFrom": "http",						// 下载方式
            "playList": [ 	// 播放地址列表(主站点)
                {
                    "episode": "第xx集",							   // 集数
                    "link": "https://xxx/index.m3u8"// 播放地址url
                },
            ],	
            "downloadList": [ 	// 下载地址列表 
                 {
                    "episode": "第xx集",				// 集数
                    "link": "https://xxx/index.m3u8"	// 播放地址url
                 },
            ],	
            "descriptor": { 	// 影片详情
                "subTitle": "",						// 副标题, 别名
                "cName": "xxxx",					// 分类名称
                "enName": "xxx",					// 影片名称中文拼音
                "initial": "X",						// 影片名称首字母
                "classTag": "xxxx",					// 内容标签
                "actor": "xxx,xxx",					// 演员
                "director": "xxx",					// 导演
                "writer": "xxx",					// 作者
                "blurb": "xxx",						// 简介(缺省)
                "remarks": "更新至第xx集",			// 更新进度
                "releaseDate": "2024-01-06",		// 上映日期
                "area": "xxx",						// 地区
                "language": "xxx",					// 语言
                "year": "2024",						// 年份
                "state": "xxx",						// 状态 正片|预告
                "updateTime": "2024-01-13 00:51:21",	// 更新时间
                "addTime": 1704511497,				// 添加时间戳
                "dbId": 26373174,					// 豆瓣ID
                "dbScore": "0.0",					// 豆瓣评分
                "hits": 0,							// 热度
                "content": "xxx"					//影片内容简介(全)
            },	
            "list": [ 		// 播放地址列表(全站点)
                {
                    "id": "xxxxxxxxxxxx",			// 播放源ID
                    "name": "HD(xxx)",				// 播放源别名
                    "linkList": [					// 播放地址列表
                         {
                            "episode": "第xx集",					   // 集数
                            "link": "https://xxx/index.m3u8"		// 播放地址url
                         },
                    ]
                },
            ]	
        },							
        "relate": [ 		// 相关影片推荐
            {
                "id": 10000,						// 影片ID
                "cid": 6,							// 分类ID
                "pid": 1,							// 上级分类ID
                "name": "xxxx",						// 影片名称
                "subTitle": "xxxx",					// 子标题, 别名
                "cName": "xxx",						// 分类名称
                "state": "xxx",						// 影片状态
                "picture": "http://xxxx.jpg",		// 海报图片url
                "actor": "xxx,xxx", 				// 演员
                "director": "xxx,xxx",				// 导演
                "blurb": "",						// 剧情简介
                "remarks": "HD", 					// 备注信息 [预告|完结|更新至xx集]
                "area": "xxx",						// 地区
                "year": "2024" 						// 年份
            },
        ]
    },
    "msg": "影片播放信息获取成功"
}
```

- `/filmClassify` 分类影片首页数据

```text
{
    "code": 0,
    "data": {
        "content": {		// 内容区数据
            "news": [		//最新上映
            	 "id": 10000,						// 影片ID
                "cid": 6,							// 分类ID
                "pid": 1,							// 上级分类ID
                "name": "xxxx",						// 影片名称
                "subTitle": "xxxx",					// 子标题, 别名
                "cName": "xxx",						// 分类名称
                "state": "xxx",						// 影片状态
                "picture": "http://xxxx.jpg",		// 海报图片url
                "actor": "xxx,xxx", 				// 演员
                "director": "xxx,xxx",				// 导演
                "blurb": "",						// 剧情简介
                "remarks": "HD", 					// 备注信息 [预告|完结|更新至xx集]
                "area": "xxx",						// 地区
                "year": "2024" 						// 年份
            ],
            "recent": [ 	// 近期更新
            	 "id": 10000,						// 影片ID
                "cid": 6,							// 分类ID
                "pid": 1,							// 上级分类ID
                "name": "xxxx",						// 影片名称
                "subTitle": "xxxx",					// 子标题, 别名
                "cName": "xxx",						// 分类名称
                "state": "xxx",						// 影片状态
                "picture": "http://xxxx.jpg",		// 海报图片url
                "actor": "xxx,xxx", 				// 演员
                "director": "xxx,xxx",				// 导演
                "blurb": "",						// 剧情简介
                "remarks": "HD", 					// 备注信息 [预告|完结|更新至xx集]
                "area": "xxx",						// 地区
                "year": "2024" 						// 年份
            ],
            "top": [ 		// 热度排行
            	 "id": 10000,						// 影片ID
                "cid": 6,							// 分类ID
                "pid": 1,							// 上级分类ID
                "name": "xxxx",						// 影片名称
                "subTitle": "xxxx",					// 子标题, 别名
                "cName": "xxx",						// 分类名称
                "state": "xxx",						// 影片状态
                "picture": "http://xxxx.jpg",		// 海报图片url
                "actor": "xxx,xxx", 				// 演员
                "director": "xxx,xxx",				// 导演
                "blurb": "",						// 剧情简介
                "remarks": "HD", 					// 备注信息 [预告|完结|更新至xx集]
                "area": "xxx",						// 地区
                "year": "2024" 						// 年份
            ]
        },
        "title": { 			// 头部标题区数据(暂未使用)
        	 "id": 0,						// 分类ID
            "name": "xxx", 					// 分类名称
            "pid": 0,						// 上级分类ID
            "show": false,					// 是否展示
            "children": [], 				// 子分类信息
        }
    },
    "msg": ""
}
```

-  ` /filmClassidySearch` 影片分类检索页数据

```text
{
    "code": 0,
    "data": {
        "list": [ 		// 影片信息集合
        	{
                "id": 10000,						// 影片ID
                "cid": 6,							// 分类ID
                "pid": 1,							// 上级分类ID
                "name": "xxxx",						// 影片名称
                "subTitle": "xxxx",					// 子标题, 别名
                "cName": "xxx",						// 分类名称
                "state": "xxx",						// 影片状态
                "picture": "http://xxxx.jpg",		// 海报图片url
                "actor": "xxx,xxx", 				// 演员
                "director": "xxx,xxx",				// 导演
                "blurb": "",						// 剧情简介
                "remarks": "HD", 					// 备注信息 [预告|完结|更新至xx集]
                "area": "xxx",						// 地区
                "year": "2024" 						// 年份
            }
        ],
        "page": { 		// 分页信息
        	"pageSize": 49,							// 每页页数						
            "current": 1,							// 当前页
            "pageCount": xx,						// 总页数
            "total": xx,							// 总数据量
        },
        "params": { 	// 请求参数
        	"Area": "",								// 地区
            "Category": "",							// 分类ID
            "Language": "",							// 语言
            "Pid": "1",								// 上级分类ID
            "Plot": "",								// 剧情
            "Sort": "xxx",							// 排序方式
            "Year": "",								// 年份
        },
        "search": { 	// 分类标签组信息
        	"sortList": [ "Category","Plot","Area","Language","Year","Sort" ], 		// 标签数据排序, 固定值
            "tags": { 			// 标签组, 用于页面筛选Tag渲染
            	"Area": [ { Name:"", Value:"" } ],								
                "Category": [ { Name:"", Value:"" } ],
                "Initial": [ { Name:"", Value:"" } ],
                "Language": [ { Name:"", Value:"" } ],
                "Plot": [ { Name:"", Value:"" } ],
                "Sort": [ { Name:"", Value:"" } ],
                "Year": [ { Name:"", Value:"" } ]
            },
            "titles": { 		// 标签组标题映射(固定值)
            	"Area": "地区",
                "Category": "类型",
                "Initial": "首字母",
                "Language": "语言",
                "Plot": "剧情",
                "Sort": "排序",
                "Year": "年份"
            }
        },				
        "title": { 		// 当前一级分类信息
        	"id": 1,				// 分类ID
            "pid": 0,				// 上级分类ID
            "name": "xxx",			// 分类名称
            "show": true,			// 是否展示
        }
    },
    "msg": ""
}
```















