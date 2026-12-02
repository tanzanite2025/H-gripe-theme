# Multi-stage production build.
FROM golang:1.26.11-alpine AS builder

ARG VERSION=dev
ARG BUILD_TIME=unknown

# 安装必要的工具
RUN apk add --no-cache git ca-certificates tzdata

# 设置工作目录
WORKDIR /app

# 复制go mod文件
COPY go.mod go.sum ./

# 下载依赖
RUN go mod download

# 复制源代码
COPY . .

# 构建应用
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s -X main.Version=${VERSION} -X main.BuildTime=${BUILD_TIME}" \
    -o /app/server \
    ./cmd/server

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s -X main.Version=${VERSION} -X main.BuildTime=${BUILD_TIME}" \
    -o /app/adminctl \
    ./cmd/adminctl

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s" -o /app/local-backup-maintenance ./cmd/local-backup-maintenance

# Runtime image is pinned to avoid an unreviewed latest tag.
# The maintenance executor uses a separate image target with PostgreSQL 15
# tools. The ordinary API image receives neither tools nor management sockets.
FROM postgres:15-alpine3.24 AS local-backup-maintenance
ARG VERSION=dev
RUN echo "$VERSION" >/dev/null && apk upgrade --no-cache
RUN apk add --no-cache --upgrade libxml2
RUN rm -f /usr/local/bin/gosu
RUN addgroup -g 1000 app && adduser -D -u 1000 -G app app
RUN mkdir -p /app/product-static-assets/company
WORKDIR /app
COPY --from=builder /app/local-backup-maintenance /app/local-backup-maintenance
USER app
ENTRYPOINT ["/app/local-backup-maintenance"]

FROM alpine:3.22

ARG VERSION=dev

# Refresh Alpine packages on every release so runtime scans see patched OpenSSL libs.
RUN echo "$VERSION" >/dev/null && apk upgrade --no-cache && apk add --no-cache ca-certificates tzdata

# 创建非root用户
RUN addgroup -g 1000 app && \
    adduser -D -u 1000 -G app app

# 设置工作目录
WORKDIR /app

# 从构建阶段复制二进制文件
COPY --from=builder /app/server /app/server
COPY --from=builder /app/adminctl /app/adminctl

# Production configuration and SQL migrations are runtime inputs.
COPY --from=builder /app/config /app/config
COPY --from=builder /app/migrations /app/migrations

# 创建必要的目录
RUN mkdir -p /app/logs /app/uploads /app/site-logo-uploads && \
    chown -R app:app /app

# 切换到非root用户
USER app

# 暴露端口
EXPOSE 9000

# 健康检查
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:9000/health || exit 1

ENTRYPOINT ["/app/server"]
