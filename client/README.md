# Film Client

## 简介

- Client 是项目的前端, 由 Vite 构建, 使用 vue3 + ts
- 前台与管理后台共用一套设计变量(`src/styles/tokens.css`): 暖米色背景、金色强调色、衬线标题, 支持暗色模式
- 不依赖 UI 组件库: 前台为手写 CSS, 管理后台使用 `src/components/ui` 下的自建组件
- 使用 Axios 请求后端, 接口统一在 `/api` 下; 部署时由 Go 后端直接托管构建产物



## 项目结构

- `components/common`、`layout`、`media`: 前台公共组件(头尾、海报卡片、横向滚动、排行卡片、分页等)
- `components/ui`: 管理后台组件, 从 `@/components/ui` 统一引入
  - `UiButton` `UiIcon` `UiTag` `UiSwitch` `UiRadioGroup`
  - `UiInput`(text / password / textarea) `UiNumber` `UiSelect`(单选/多选/筛选/远程搜索) `UiDateRange`
  - `UiField`(表单项) `UiDialog` `UiTable`(插槽 `#cell-<key>`, 本地排序, 窄屏卡片化) `UiPagination` `UiUpload` `UiPageHead`
- `utils`
  - `request.ts`: Axios 封装, 自动携带/刷新登录凭证, 请求时显示顶部进度条
  - `toast.ts`: 消息提示, `toast.success()` / `toast.error()` / `toast.result(resp)`
  - `confirm.ts`: 确认弹窗, `await confirm({ title, message, danger })` 返回 `true/false`
  - `preview.ts`: 图片全屏预览, `Preview(urls, index)`
  - `upload.ts`: 上传图片到 `/manage/file/upload`, 返回图片地址
- `styles`: `tokens.css` 设计变量、`base.css` 重置与通用类、`ui.css` 自建组件全局样式、`admin.css` 后台页面布局
- `views`: 前台页面; `views/manage`: 管理后台页面
- `router/router.ts`: 路由表, 后台页面按需加载; 后台地址 `/admin/*`(旧 `/manage/*` 重定向), 非管理员访问跳转 `/admin/login`; 前台 `/login`、`/register` 为用户登录注册

```text
client
├─ public/favicon.ico
├─ src
│  ├─ components
│  │  ├─ common        EmptyState.vue / Pagination.vue
│  │  ├─ layout        AppHeader.vue / AppFooter.vue / Marquee.vue
│  │  ├─ media         HeroBanner.vue / PosterCard.vue / PosterRail.vue / RankCard.vue / SectionHeader.vue
│  │  └─ ui            Ui*.vue / index.ts / types.ts
│  ├─ router/router.ts
│  ├─ styles           tokens.css / base.css / ui.css / admin.css
│  ├─ utils            confirm / cookie / format / preview / request / theme / toast / token / upload
│  ├─ views
│  │  ├─ Home / Detail / Play / Browse / Search / Rank / Topic / TopicDetail / Login / NotFound
│  │  └─ manage
│  │     ├─ ManageHome.vue   后台框架(侧栏 + 顶栏 + 修改密码)
│  │     ├─ Index.vue        后台概览
│  │     ├─ Roadmap.vue      开发计划(渲染根目录 PLAN.md)
│  │     ├─ collect          CollectManage.vue / FailureRecord.vue
│  │     ├─ cron             CronManage.vue
│  │     ├─ file             FileUpload.vue
│  │     ├─ film             Film.vue / FilmAdd.vue / FilmClass.vue
│  │     └─ system           SiteConfig.vue / Banners.vue / TopicManage.vue
│  ├─ App.vue
│  ├─ main.ts
│  └─ style.css
├─ index.html
├─ package.json
├─ tsconfig.json
└─ vite.config.ts
```

## 启动方式

### 本地开发

1. 先启动后端(默认 sqlite, 端口 3601), 见 [server/README.md](../server/README.md)
2. 进入 client 目录, 执行 `npm install`
3. 执行 `npm run dev`, 浏览器访问 [http://127.0.0.1:3600](http://127.0.0.1:3600)

`vite.config.ts` 会把 `/api` 原样转发到 `http://127.0.0.1:3601`, 后端地址不同时修改 `target`:

```typescript
server: {
    host: '0.0.0.0',
    port: 3600,
    proxy: {
        "/api": {
            target: `http://127.0.0.1:3601`,
            changeOrigin: true,
        }
    },
},
```

### 构建与部署

```bash
npm run build
```

构建产物在 `dist/`. 推荐的部署方式是根目录的 `Dockerfile` / `docker-compose.yml`: 镜像构建时编译前端, 由 Go 后端托管 `dist`(`STATIC_DIR`), 不需要单独的 nginx.

类型检查可单独执行 `npx vue-tsc --noEmit`.
