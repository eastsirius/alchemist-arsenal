# 基础镜像可通过 --build-arg 替换为镜像加速地址。
ARG NODE_IMAGE=node:24-alpine
ARG GO_IMAGE=golang:1.26-alpine
ARG RUNTIME_IMAGE=alpine:3.22

FROM ${NODE_IMAGE} AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY web/ ./
RUN npm run build

FROM ${GO_IMAGE} AS build
ARG VERSION=dev
ARG GOPROXY=https://goproxy.cn,direct
ENV GOPROXY=${GOPROXY}
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/internal/webui/dist ./internal/webui/dist
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath \
    -ldflags "-s -w -X main.version=${VERSION}" \
    -o /out/arsenal ./cmd/server

FROM ${RUNTIME_IMAGE}
RUN apk add --no-cache ca-certificates tzdata su-exec \
    && adduser -D -H -u 10001 -s /sbin/nologin arsenal
COPY --from=build /out/arsenal /usr/local/bin/arsenal
COPY deploy/docker-entrypoint.sh /usr/local/bin/docker-entrypoint.sh
RUN chmod +x /usr/local/bin/docker-entrypoint.sh

ENV DATA_DIR=/data \
    APP_MODE=standalone \
    HTTP_ADDR=:8080 \
    APP_APK_PATH=/data/downloads/alchemist-arsenal.apk
EXPOSE 8080
VOLUME ["/data"]

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD sh -c 'if [ "$APP_MODE" = "fnos" ]; then test -S "$APP_SOCKET"; else wget -qO- "http://127.0.0.1${HTTP_ADDR}/healthz" >/dev/null; fi'

ENTRYPOINT ["/usr/local/bin/docker-entrypoint.sh"]
CMD ["/usr/local/bin/arsenal"]
