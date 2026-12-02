# GoFilm

本项目修改自 [ProudMuBai/GoFilm](https://github.com/ProudMuBai/GoFilm)。

## 项目部署

1. 在服务器安装 Docker Engine 和 Docker Compose 插件，将 [docker-compose.yml](./docker-compose.yml) 放到部署目录。
2. 在同一目录创建 `.env`，填入数据库密码。首次部署可用 `openssl rand -hex 32` 生成密码。

   ```dotenv
   POSTGRES_PASSWORD=替换为实际密码
   # SITE_ADDRESS=film.example.com
   # GOFILM_IMAGE=ghcr.io/seqcrafter/gofilm:latest
   ```

3. 镜像发布后，在部署目录执行：

   ```bash
   docker compose pull
   docker compose up -d --wait
   ```

默认通过服务器的 HTTP 80 端口访问。启用 HTTPS 时，将域名解析到服务器，设置 `SITE_ADDRESS` 并开放 80、443 端口，Caddy 会自动申请和续签证书。

首次启动后访问 `/admin/login`，用默认账号 `admin` 和密码 `admin` 登录并修改密码。在「影视采集」配置分类映射、启用采集源并执行采集，即可填充片库。

更新时重复第 3 步。已有部署沿用 Compose 项目名和数据库密码，以继续使用原有的数据卷。

镜像由 [GitHub Actions](./.github/workflows/publish-image.yml) 发布，支持 Linux AMD64 和 ARM64。推送到 `main` 会更新 `latest`，推送 `v*` 标签会发布对应版本。可通过 `GOFILM_IMAGE` 指定版本或其他仓库的镜像。私有镜像需先在服务器用具备 `read:packages` 权限的凭据登录 `ghcr.io`。

## 相较上游的主要改动

- 重做 Vue 前台和管理后台，使用自建组件与主题，重新组织首页精选、排行榜、专题和片库筛选。
- 数据库改为生产使用 PostgreSQL、本地开发使用 SQLite，移除 Redis 依赖。
- 接入巨量资源采集和播放器，加入账号注册、观看记录、收藏和分集评论。
- 使用 Caddy 托管前端并转发 `/api`，通过 GitHub Container Registry 发布镜像，用 Docker Compose 管理站点和 PostgreSQL。
