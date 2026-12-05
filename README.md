# GoFilm

本项目修改自 [ProudMuBai/GoFilm](https://github.com/ProudMuBai/GoFilm)。

## 项目部署

1. 在服务器安装 Docker Engine 和 Docker Compose 插件，将 [docker-compose.yml](./docker-compose.yml) 放到部署目录。
2. 在同一目录创建 `.env`，填入数据库密码及独立的 Redis 密码。首次部署可用 `openssl rand -hex 32` 分别生成密码。

   ```dotenv
   POSTGRES_PASSWORD=替换为实际数据库密码
   REDIS_PASSWORD=替换为独立且足够长的密码
   # REDIS_MAXMEMORY=64mb
   # REDIS_MEMORY_LIMIT=128m
   # APP_PORT=3601
   # GOFILM_IMAGE=ghcr.io/seqcrafter/gofilm:latest
   ```

3. 镜像发布后，在部署目录执行：

   ```bash
   docker compose pull
   docker compose up -d --wait
   ```

Compose 启动 `app`、PostgreSQL 和仅供内部访问的 Redis。Redis 只用于可重建的公共热点缓存，数据上限默认 `64mb`、进程内存上限默认 `128m`，不挂载持久化卷并采用 LRU 淘汰；应用不依赖 Redis 健康状态启动，连接中断时自动回退数据库。Redis 与 PostgreSQL 均不暴露宿主机端口。Go 服务直接托管前端和 `/api`，应用端口默认只绑定到宿主机 `127.0.0.1:3601`；可通过 `APP_PORT` 调整应用端口。

在服务器已有的 Caddy 配置中添加站点，将所有请求代理到 app，无需单独配置前端资源或 `/api`：

```caddyfile
film.example.com {
    encode zstd gzip
    reverse_proxy 127.0.0.1:3601
}
```

将域名解析到服务器并开放宿主机 Caddy 使用的 80、443 端口；HTTPS 证书由宿主机 Caddy 管理。[Caddyfile](./Caddyfile) 仅为宿主机配置示例，不会打包进应用镜像。若修改 `APP_PORT`，需同步修改代理端口。如果 Caddy 本身在另一个容器里运行，不能使用其容器内的 `127.0.0.1` 访问 app，需要将其接入 app 的 Docker 网络并代理 `app:3601`。

首次启动后访问 `/admin/login`，用默认账号 `admin` 和密码 `admin` 登录并修改密码。在「影视采集」配置分类映射、启用采集源并执行采集，即可填充片库。

如需给前台注册加人机校验，在 [Cloudflare Turnstile](https://dash.cloudflare.com/?to=/:account/turnstile) 添加站点后，把站点密钥与私有密钥填到后台「站点配置」；两项同时留空即关闭，未配置时注册接口不做校验。

更新时重复第 3 步。已有部署沿用 Compose 项目名和数据库密码，以继续使用原有的数据卷。从旧版迁移时，必须先使用本次修改后重新构建、发布的应用镜像（旧镜像不支持这个布局），配置好宿主机 Caddy，再执行 `docker compose up -d --wait --remove-orphans` 清理旧的 Compose Caddy 容器；不要使用 `docker compose down -v`，否则会删除数据库和上传数据。宿主机 Caddy 启动前需确保旧 Caddy 容器已释放 80、443 端口。

镜像由 [GitHub Actions](./.github/workflows/publish-image.yml) 发布，支持 Linux AMD64 和 ARM64。推送到 `main` 会更新 `latest`，推送 `v*` 标签会发布对应版本。可通过 `GOFILM_IMAGE` 指定版本或其他仓库的镜像。私有镜像需先在服务器用具备 `read:packages` 权限的凭据登录 `ghcr.io`。

## 相较上游的主要改动

- 重做 Vue 前台和管理后台，使用自建组件与主题，重新组织首页精选、排行榜、专题和片库筛选。
- 数据库改为生产使用 PostgreSQL、本地开发使用 SQLite；可选 Redis 仅缓存有内存上限的公共热点数据，不替代数据库。
- 接入巨量资源采集和播放器，加入账号注册、观看记录、收藏和分集评论。
- Go 服务直接托管前端和 `/api`，通过 GitHub Container Registry 发布镜像；Docker Compose 仅管理 app 和 PostgreSQL，反向代理由服务器自行配置。
