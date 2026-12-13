# 部署说明

## 一、构建环境（WSL）

本项目在 WSL 中构建。`scripts/env.sh` 会优先使用 `/data/fnos/toolchains` 下的便携工具链：

| 工具 | 建议版本 | 路径 |
|---|---|---|
| Go | 1.26（go.mod 要求） | `/data/fnos/toolchains/go` |
| Node | 24.x | `/data/fnos/toolchains/node` |
| fnpack | 1.3.4 | `/data/fnos/toolchains/fnpack` |

缓存目录：`/data/fnos/cache`。若未安装便携工具链，脚本会回退到系统 `go` / `node`。

### 构建

```bash
cd /mnt/d/workspace/workspace-fnos/alchemist-arsenal
./scripts/wsl-build.sh
```

该脚本会：

1. 将源码同步到 `/data/fnos/build/alchemist-arsenal`
2. 安装前端依赖并构建
3. 编译嵌入式后端二进制
4. 将前端产物与二进制回写到源码目录

产物：

- `bin/arsenal`
- `internal/webui/dist/`（已嵌入二进制，目录内容不提交）

### 版本校验

```bash
./scripts/check-version.sh
```

校验 `VERSION`、`web/package.json` 与 `deploy/fnos/manifest` 一致。`fnpack` 只接受 `x.y.z[-整数]` 格式，当前版本 `0.2.0-0` 直接兼容。

## 二、标准 B/S 部署

### 1. 构建镜像

```bash
./scripts/build-image.sh
```

默认使用 `docker.m.daocloud.io` 镜像源，可通过 `NODE_IMAGE`、`GO_IMAGE`、`RUNTIME_IMAGE` 覆盖。脚本会导出 `bin/alchemist-arsenal-<version>.tar`。

APK 不打包进镜像。部署时准备宿主机目录：

```bash
mkdir -p downloads
cp dist/alchemist-arsenal-0.2.0-0-debug.apk downloads/alchemist-arsenal.apk
```

Compose 会通过 `ARSENAL_DOWNLOADS_DIR`（默认 `./downloads`）只读挂载到容器的 `/data/downloads`。文件不存在时「下载 APP」入口自动隐藏。

镜像名默认 `ghcr.io/eastsirius/alchemist-arsenal:0.2.0-0`，可用 `ARSENAL_IMAGE` 覆盖。

发布到镜像仓库：

```bash
docker login ghcr.io
docker push ghcr.io/eastsirius/alchemist-arsenal:0.2.0-0
```

### 2. 启动

```bash
cp deploy/bs/.env.example deploy/bs/.env
# 按需修改 .env
docker compose --env-file deploy/bs/.env -f deploy/bs/docker-compose.yaml up -d
```

使用独立版 Compose 时，可将 `docker compose` 替换为 `docker-compose`。必须通过 `--env-file` 显式指定，或先 `cd deploy/bs` 再执行；否则 Compose 默认不会读取 `deploy/bs/.env`。

### 3. 初始化

浏览器访问 `http://<host>:8080`：

1. 首次进入初始化页，创建 `admin` 账号
2. 登录后自动获得“我的军火库”
3. 在“系统设置 → 账号管理”创建其他本地账号

### 4. 存储切换

- PostgreSQL：设置 `DB_DRIVER=postgres` 与 `DB_DSN`
- S3：设置 `OBJECT_STORE=s3` 及 `S3_*` 变量

切换后重启容器生效；数据库迁移在启动时自动执行。

### 5. 独立组件示例：PostgreSQL + RustFS

`deploy/bs/docker-compose.rustfs.yaml` 提供“应用 + PostgreSQL + RustFS”的独立组件部署示例，对象存储通过 S3 协议访问。

```bash
cp deploy/bs/.env.rustfs.example deploy/bs/.env.rustfs
# 修改 POSTGRES_PASSWORD、RUSTFS_SECRET_KEY 等配置
docker compose --env-file deploy/bs/.env.rustfs -f deploy/bs/docker-compose.rustfs.yaml up -d
```

若使用独立版 Compose，可将 `docker compose` 替换为 `docker-compose`。

| 服务 | 说明 | 默认端口 |
|---|---|---|
| `alchemist-arsenal` | 应用（`DB_DRIVER=postgres`、`OBJECT_STORE=s3`） | `8080` |
| `postgres` | PostgreSQL 17，数据卷 `postgres-data` | 仅容器网络 |
| `rustfs` | RustFS 1.0.7，S3 API / 控制台 | `9000` / `9001` |
| `bucket-init` | 等待 RustFS 就绪并幂等创建 `S3_BUCKET` | — |

启动顺序由 `depends_on` 保证：PostgreSQL/RustFS 健康后执行桶初始化，桶创建成功后再启动应用。

常用操作：

```bash
# 查看状态与日志
docker compose -f deploy/bs/docker-compose.rustfs.yaml ps
docker compose -f deploy/bs/docker-compose.rustfs.yaml logs -f alchemist-arsenal

# 停止（保留数据）
docker compose -f deploy/bs/docker-compose.rustfs.yaml down

# 停止并删除数据卷（不可恢复）
docker compose -f deploy/bs/docker-compose.rustfs.yaml down -v
```

说明：

- 数据持久化在命名卷 `postgres-data`、`rustfs-data` 与 `arsenal-data` 中
- 生产环境必须替换示例凭据；`POSTGRES_PASSWORD` 会拼入 `DB_DSN`，请使用 URL 安全字符或做百分号编码
- 通过 HTTPS 访问时设置 `COOKIE_SECURE=true`
- RustFS 控制台地址为 `http://<host>:9001`，S3 客户端使用 `http://<host>:9000`
- 当前示例基于 `postgres:17-alpine`、`rustfs/rustfs:1.0.7` 验证通过

## 三、飞牛应用部署

### 1. 构建镜像与应用包

```bash
./scripts/build-image.sh
./scripts/build-fpk.sh
```

产物：

- `bin/alchemist-arsenal-0.2.0-0.tar`
- `dist/alchemist-arsenal-0.2.0-0.fpk`

### 2. 在飞牛设备上安装

将两个产物上传到设备可用目录（如 `/vol1/devel`），然后：

```bash
cd /vol1/devel
docker load -i alchemist-arsenal-0.2.0-0.tar
appcenter-cli install-fpk alchemist-arsenal-0.2.0-0.fpk
```

也可以直接通过应用中心界面安装 `.fpk`。

> 默认镜像为 `ghcr.io/eastsirius/alchemist-arsenal:0.2.0-0`。设备可联网拉取时直接安装；离线环境可先 `docker load` 构建脚本导出的 tar 包，或通过 `ARSENAL_IMAGE` 覆盖镜像地址。

### 3. 访问

- 桌面入口：应用中心/桌面“炼金术士的军火库”
- 统一网关路径：`/app/alchemist-arsenal`
- 应用通过 `${TRIM_APPDEST}/app.sock` 接收网关请求
- 数据持久化在 `${TRIM_PKGVAR}`（映射为容器 `/data`）

### 4. 验证清单

- 容器 `alchemist-arsenal` 运行中
- `${TRIM_APPDEST}/app.sock` 存在，权限允许网关访问
- 通过网关打开应用，身份为当前飞牛用户
- 首次访问自动创建“我的军火库”
- `admin` 用户可在系统设置开启/关闭超级管理员模式

### 5. 清理

测试完成后，请卸载应用并清理测试文件：

```bash
appcenter-cli stop alchemist-arsenal
appcenter-cli uninstall alchemist-arsenal   # 以设备实际命令为准
docker rmi ghcr.io/eastsirius/alchemist-arsenal:0.2.0-0
rm -f /vol1/devel/alchemist-arsenal-0.2.0-0.fpk
rm -f /vol1/devel/alchemist-arsenal-0.2.0-0.tar
```

> 请勿在可用目录 `/vol1/devel` 之外留下测试文件。

## 四、Android APP 构建

前置环境：JDK 21、Android SDK（platform/build-tools 版本以 `web/android/variables.gradle` 为准）。

```bash
brew install openjdk@21
brew install --cask android-commandlinetools
export ANDROID_HOME="$HOME/Library/Android/sdk"
sdkmanager --sdk_root="$ANDROID_HOME" --licenses
sdkmanager --sdk_root="$ANDROID_HOME" "platform-tools" "platforms;android-37.0" "build-tools;37.0.0"

./scripts/build-android.sh
```

未提供签名环境变量时产出 debug APK；提供 `ANDROID_KEYSTORE_PATH` 等变量后产出 release APK。产物：

- `dist/alchemist-arsenal-0.2.0-0-debug.apk`
- 或 `dist/alchemist-arsenal-0.2.0-0.apk`

移动端服务器管理与 fnos.net 说明见 [移动端说明](mobile.md)。

## 五、环境变量参考

| 变量 | 默认值 | 说明 |
|---|---|---|
| `APP_MODE` | `standalone` | `standalone` / `fnos` |
| `HTTP_ADDR` | `:8080` | B/S 监听地址 |
| `APP_SOCKET` | `/run/arsenal/app.sock` | 飞牛模式 Socket |
| `DATA_DIR` | `/data` | 数据根目录 |
| `DB_DRIVER` | `sqlite` | `sqlite` / `postgres` |
| `DB_PATH` | `$DATA_DIR/db/arsenal.db` | SQLite 路径 |
| `DB_DSN` | 空 | PostgreSQL DSN |
| `OBJECT_STORE` | `local` | `local` / `s3` |
| `OBJECT_LOCAL_DIR` | `$DATA_DIR/objects` | 本地对象目录 |
| `S3_ENDPOINT` | 空 | S3 地址（可含协议前缀） |
| `S3_REGION` | 空 | S3 区域 |
| `S3_BUCKET` | 空 | S3 Bucket |
| `S3_ACCESS_KEY` | 空 | S3 Access Key |
| `S3_SECRET_KEY` | 空 | S3 Secret Key |
| `S3_USE_SSL` | `false` | 是否使用 HTTPS |
| `SESSION_TTL` | `168h` | 本地会话有效期 |
| `COOKIE_SECURE` | `false` | Cookie Secure 标记 |
| `LOG_LEVEL` | `info` | `debug` / `info` / `warn` / `error` |
| `LOG_FORMAT` | `json` | `json` / `text` |
| `I18N_DEFAULT` | `zh-CN` | 默认语言 |
| `SERVER_NAME` | `炼金术士的军火库` | 服务器显示名称 |
| `APP_APK_PATH` | `/data/downloads/alchemist-arsenal.apk` | 内建 APK 路径；Web 端「下载 APP」由该文件提供 |
| `CORS_ALLOWED_ORIGINS` | Capacitor 默认来源 + 本地开发来源 | APP 访问标准部署时允许的来源，逗号分隔 |
| `ARSENAL_CONFIG` | 空 | 可选 YAML 配置文件 |
| `DEV_FNOS_HTTP_ADDR` | 空 | 仅开发用：飞牛模式下额外监听 TCP，便于本地调试 |

## 六、故障排查

业务错误码与含义见 [业务错误码](api-errors.md)。

| 现象 | 排查方向 |
|---|---|
| 飞牛应用显示服务不可用 | 容器状态、`docker logs alchemist-arsenal`、`app.sock` 是否存在 |
| 网关访问 502 | Socket 路径是否与 `gatewaySocket` 一致；网关进程是否有访问权限 |
| 页面 401 | 飞牛模式下请求是否经过统一网关；B/S 模式会话是否过期 |
| 启动失败：S3 初始化 | 检查 `S3_*` 配置与 Bucket 是否存在 |
| 启动失败：数据库连接 | 检查 `DB_DSN` 与网络连通性 |
| 版本不一致 | 运行 `./scripts/check-version.sh` |
| RustFS 桶初始化失败 | 查看 `arsenal-bucket-init` 日志；确认 `RUSTFS_ACCESS_KEY`、`RUSTFS_SECRET_KEY` 与应用配置一致；确认 RustFS 健康状态 |
| RustFS 附件上传/读取失败 | 检查 `S3_ENDPOINT`、`S3_BUCKET`、凭据；确认 RustFS 容器与数据卷正常 |
| RustFS 启动即退出 | 检查数据卷权限（容器以 uid 10001 运行）与 `RUSTFS_VOLUMES` 配置 |
