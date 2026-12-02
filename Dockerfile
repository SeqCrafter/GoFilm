# ---------- 前端构建 ----------
FROM node:22-alpine AS web

# 保持与仓库一致的目录层次: 后台"开发计划"页面会以相对路径读取仓库根目录的 PLAN.md
WORKDIR /app

COPY ./client/package.json ./client/package-lock.json ./client/
RUN cd client && npm ci --no-audit --no-fund

COPY ./client ./client
COPY ./PLAN.md ./PLAN.md
RUN cd client && npm run build


# ---------- 后端构建 ----------
FROM golang:1.25-alpine AS builder

RUN apk add --no-cache ca-certificates git build-base tzdata

WORKDIR /build

COPY ./server/go.mod ./server/go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY ./server .

# 使用纯 go 的 sqlite 驱动, 关闭 CGO 也能正常构建
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o /build/gofilm ./main.go


# ---------- 运行镜像 ----------
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /build/gofilm /app/gofilm
COPY --from=web /app/client/dist /app/static/web

ENV PORT=3601 \
    TZ=Asia/Shanghai \
    DB_DRIVER=postgres \
    STATIC_DIR=/app/static/web \
    UPLOAD_DIR=/app/static/upload/gallery

EXPOSE 3601

ENTRYPOINT ["/app/gofilm"]
