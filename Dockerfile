# syntax=docker/dockerfile:1

FROM --platform=$BUILDPLATFORM node:22-bookworm-slim AS web
WORKDIR /build
COPY client/package.json client/package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci --no-audit --no-fund
COPY client/ ./
RUN npm run build

FROM --platform=$BUILDPLATFORM golang:1.25-alpine AS backend
WORKDIR /build
COPY server/go.mod server/go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY server/ ./
ARG TARGETOS
ARG TARGETARCH
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -tags timetzdata -ldflags="-s -w" -o /out/gofilm .

FROM alpine:3.22
RUN apk add --no-cache ca-certificates curl tzdata
WORKDIR /app
COPY --from=web /build/dist/ /app/static/web/
COPY --from=backend /out/gofilm /usr/local/bin/gofilm
ENV TZ=Asia/Shanghai \
    STATIC_DIR=/app/static/web
EXPOSE 3601
CMD ["/usr/local/bin/gofilm"]
