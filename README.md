# GoFilm

一个基于 vue 和 gin 实现的在线观影网站

效果展示: <a href="https://m.mubai.link/" target="_blank">点击访问演示站点</a>  

新版本测试访问站点: [新版本站点](https://www.mubai.cn.mt/)  [备用域名](https://m2.mubai.link/)

## 简介

**GoFilm** 

项目采用 vite + vue3 作为前端技术栈, 前台与管理后台统一使用暖米色 + 金色强调的视觉体系, 全部为手写 CSS 与自建组件, 不依赖 UI 组件库

后端程序使用 Gin + gorm 提供接口服务, 使用 gocolly 和 robfig/cron 进行公共影视资源采集和定时更新功能

**数据库**: 本地测试使用 `sqlite`(纯 go 驱动, 零依赖), 部署使用 `postgres`, 同一套 gorm 模型自动建表; 不再依赖 Redis



## 项目部署

**部署方式**

- Docker Compose 一键部署(应用 + postgres): 根目录 `docker-compose.yml`
- [1Panel部署(可视化面板操作)](https://blog.mubai.link/procedure/application/github/GoFilm/)

**本地开发**

```bash
# 后端: 默认 sqlite, 数据库文件 ./server/data/gofilm.db
cd server && go run ./main.go

# 前端: http://127.0.0.1:3600, /api 代理到后端 3601
cd client && npm install && npm run dev
```

部署时后端会直接托管 `client/dist` 产物, 接口统一挂在 `/api` 下.

**用户评论、观看记录与收藏**

- 每集播放页提供独立评论区：访客可阅读，登录用户可发布、删除自己的评论；同一影片的不同集数互不混淆。
- 登录用户的观看记录与收藏存储在数据库，顶部用户菜单提供「观看记录」(`/me/history`) 和「我的收藏」(`/me/favorites`) 入口；观看记录支持继续播放、删除及清空。
- 播放页和详情页支持收藏与分享；分享链接包含影片、播放源和集数，浏览器不支持系统分享或剪贴板时可手动复制。
- 重启后端会自动创建 `comments`、`favorites`、`watch_histories` 表，兼容 SQLite / PostgreSQL；匿名本地历史不会自动导入登录账户。
- 验证命令：在 `server` 目录运行 `go test ./...`，在 `client` 目录运行 `npm run _build`。

**巨量资源与播放器**

- 后端首次启动会一次性将采集源列表替换为唯一的「巨量资源」主站：`https://api.juliang.live/api/provide/vod/from/jlm3u8/at/json/`。迁移保留已有影片、本站分类及定时任务，删除旧采集源对应的分类映射；已有巨量站点优先保留原 ID。后续重启不会重复覆盖管理员设置。
- 为避免切换主站时旧定时任务自动覆盖片库，迁移后的巨量源默认禁用。先备份并确认旧片库处理方式，再进入后台「影视采集」(`/admin/collect/index`) 配置分类映射、启用巨量源。巨量和旧站的上游影片 ID 不共用命名空间，不要未经确认直接执行全量清空重建。
- 增量采集范围为 1～168 小时，建议最近 24 小时；默认请求间隔 2000 ms，每页最多 100 部，指定影片 ID 每批最多 50 个。分类请求使用 `ac=list`，影片请求使用 `ac=detail`。
- 前台使用巨量 iframe 播放器。`jlm3u8` 地址完整保留并只编码一次交给 `/parse?url=`；`jlplayer` 已是完整播放页，直接嵌入，不二次解析。播放页支持主入口、两个备用入口及独立窗口播放。
- 智能线路、广告处理、播放器内部选集与连播、P2P 由巨量提供，效果取决于资源、设备与网络；P2P 没有在线节点时回退 CDN。iPhone 的 iframe 系统全屏不能显示画面遮挡，必要时使用独立窗口播放。
- 官方未公开 iframe 跨域进度/结束事件协议：本站观看记录仅记录站内选择的集数，不承诺精确秒级续播，也不跟踪播放器内部切集；原站自动连播开关已移除，连播由巨量播放器控制。
- 巨量影片 ID 可能超过 JavaScript 安全整数，本站接口将影片 ID 输出为十进制字符串，写入接口仍兼容旧 JSON 整数；数据库与外部 CMS 采集字段继续使用 `int64`。
- 官方文档：[采集接入](https://juliang.app/docs/applecms)、[播放器接入](https://juliang.app/docs/player)。前端地址转换测试使用 Node.js 22.18+ 或 24+ 运行 `node --test client/src/utils/juliangPlayer.test.mjs`。

**使用指南**

- 程序使用文档:  提供项目安装部署以及相应的初始化使用步骤说明  [GoFilm 部署文档](https://blog.mubai.link/procedure/application/github/GoFilm/)

- 后端项目路径 `GoFilm/server`, 包含 项目结构说明,  后端程序源码, API接口说明, 本地启动注意事项 [查看](https://github.com/ProudMuBai/GoFilm/tree/main/server)
- 前端项目路径 `GoFilm/client`,  包含 项目结构说明,  前端项目源码,  配置文件说明, 本地启动方式  [查看](https://github.com/ProudMuBai/GoFilm/tree/main/client)
- 改造计划(双数据库 + tvfans 风格前端): [PLAN.md](./PLAN.md), 登录后也可在管理后台「开发文档 → 开发计划」(前端地址 `/admin/plan`) 直接查看



## 新版本说明

**网站前台**

- 对新功能和目前功能有需要改善和补充的可以去issue #71下方留言, 一月中旬休假可以集中处理

- 前台部分对网站名称以及播放源等部分信息与后台数据进行关联, 可通过后台进行修改
- 影片详情部分以及首页导航数据结构发生变化, 样式保持一致
- 默认访问地址: `服务器IP:默认端口 [http://127.0.0.1/index]`

**管理后台**

- 新增管理后台功能组, 主要用于对 `采集站点`, `定时更新`, `网站基本信息`, `图片同步`, `影片分类`, `影片信息` 等进行管理 (部分功能正在完善中, 不影响已有功能使用)
- 管理后台使用独立登录页 `/admin/login`, 默认账号/密码: `admin admin` (登录后通过顶栏「修改密码」修改); 前台「登录」按钮进入的是普通用户的登录 / 注册页
- 具体情况请自行搭建访问
- 默认访问地址: `服务器IP:默认端口/admin [http://127.0.0.1:3600/admin]`

**更新说明**

- 更换主体数据存储方式, 精简部分无意义字段, 节省服务器内存
- 更换视频播放器, 优化部分功能键,新增播放列表和下一集控键
- 安装与启动方式见上方「项目部署」以及 [server/README.md](./server/README.md)

>更新内容(历史记录, 其中 MySQL/Redis 相关内容已被 sqlite/postgres 双驱动取代):
>
>- 采集优化, 采集逻辑大幅度改动, 主站点采集前进行分类设置(将不需要的分类设置为不展示), 可精简采集内容
>- 数据存储方式变更, 主附站点数据存储转为MySQL存储, 减少Redis内存消耗
>- 更新采集内容缓存, 通过定时任务(每周日凌晨四点)统一同步到MySQL, 降低MySQL数据更新频率
>- 资源匹配逻辑修改, 变更对不同站点的影片匹配逻辑
>- DockerFile 更新, 由于golang版本以及相关依赖升级导致旧文件无法正常构建镜像. 
>- UI 不分列表展示区域数据重复问题
>- 播放页逻辑变更, 更换播放器为 `xgplayer`
>
>后续计划:
>
>- 有无前端UI大佬救一救啊, 界面改的没思绪了.
>- 新增功能测试 && buf修复
>- 优化UI组件
>- 针对播放器进行BUG测试优化以及功能完善
>- 采集方式细节化, 实现采集数据的精简
>- 聚合采集, 实现通过影片名称搜索动态添加数据到站点中

## 目录结构

- client 前端项目(前台 + 管理后台) [Client简介](./client/README.md)
- server 后端接口与采集服务 [Server简介](./server/README.md)
- `Dockerfile` / `docker-compose.yml` 部署配置(应用 + postgres)
- 详细说明请查看具体目录中的README文件

```text
GoFilm
├─ client
│  ├─ public/favicon.ico
│  ├─ src
│  │  ├─ components
│  │  │  ├─ common        EmptyState / Pagination
│  │  │  ├─ layout        AppHeader / AppFooter / Marquee
│  │  │  ├─ media         HeroBanner / PosterCard / PosterRail / RankCard / SectionHeader
│  │  │  └─ ui            管理后台组件: UiButton / UiInput / UiSelect / UiTable / UiDialog ...
│  │  ├─ router/router.ts
│  │  ├─ styles           tokens.css / base.css / ui.css / admin.css
│  │  ├─ utils            request / toast / confirm / preview / upload / token ...
│  │  ├─ views            Home / Detail / Play / Browse / Search / Rank / Topic / TopicDetail / Login / NotFound
│  │  │  └─ manage        后台: Index / ManageHome / Roadmap / collect / cron / file / film / system
│  │  ├─ App.vue
│  │  └─ main.ts
│  ├─ index.html
│  ├─ package.json
│  └─ vite.config.ts
├─ server
│  ├─ config / controller / logic / router
│  ├─ model              collect / system
│  ├─ plugin             SystemInit / common / db / middleware / spider
│  ├─ go.mod
│  └─ main.go
├─ Dockerfile
├─ docker-compose.yml
├─ PLAN.md
├─ LICENSE
└─ README.md
```



## 起源

从正式接触编程语言到第一次动手敲代码, , 当时有动手做一些东西的想法,也正是在那时喜欢追番迷二次元, 曾想过做一个自己的动漫站,

但因为知识面匮乏, 总是在进行到某一步时就会遇到一些盲区, 从最开始的静态页面到后面的伪数据, 也实现过一些当时能做到的部分, 

后面慢慢学习的过程中也渐渐遗忘了这个想法, 但因为一些偶然的因素, 想要做一个自己的开源项目, 于是就从零开始慢慢实现并完善了这个

影视站的各个部分, 期间也一点点修改颠覆了一些最开始的思路, 但目前主体功能基本完善, 后续也会定期进行一些bug修复和新功能的更新

如有发现Bug, 或者有好的建议, 可以进行反馈, 欢迎各位大佬来指点一二



## 更新迭代计划

- 目前用户界面的一些功能有待开发和完善, 大家也可以继续提供一些好的建议
- 目前pc端的历史记录写了一个简单的测试版, 后面有时间会同步完善pc和wrap端的历史记录和收藏功能
- 前台功能目前基本满足观看的需求, 后续考虑切入一些登录和账户以及管理后台的功能,慢慢完善这个项目.



