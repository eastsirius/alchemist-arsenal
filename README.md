# 炼金术士的军火库（Alchemist's Arsenal）

一款支持多用户、多军火库（工作空间）分享的物品管理应用。可以作为飞牛 fnOS 应用安装，也可以作为标准 B/S 平台通过 Docker 部署，并提供 Android APP 连接标准部署或飞牛部署服务器。

- 应用版本：`0.2.2-0`
- 代码项目名：`alchemist-arsenal`
- 当前状态：标签、容器、物品管理、权限与军火库管理均已实现；已支持飞牛桌面/飞牛 APP 内嵌/独立 Web/Android APP 四种形态

## 功能特性

- 多用户：飞牛模式下关联飞牛系统用户；B/S 模式下使用内建账号体系
- 多军火库：登录后直接进入最后访问或第一个军火库；在切换器中创建与切换，所有者可在设置中删除军火库
- 标签管理：军火库下可建多个标签类型，类型内维护树形标签；图标支持内置与上传（PNG/JPEG/WebP），标签数据按军火库隔离
- 容器：管理柜子、箱子、抽屉等容器，容器可多层嵌套并支持整棵子树移动；容器类型支持内置与上传图标，新建军火库自动创建常用类型
- 物品管理：物品类维护型号信息（Markdown 详情、预览图、标签、单价、内建/引用附件），物品支持批量新增、入库/出库、链式附属、废弃/恢复，并记录操作日志；物品与物品类不提供删除；支持配置 OpenAI 兼容大模型（内置 DeepSeek 配置模板，可自定义上下文与输出长度）后通过文本/图片智能识别并预填新建物品类，识别资料保存为附件并截取预览图；安卓长截图（最高 100000 像素高）自动异步分段识别与汇总
- 分享与权限：军火库支持全局角色与用户角色，取两者较高者；角色由高到低为超级管理员、所有者、管理员、成员、不可见
- 所有者管理：名称、描述、权限设置仅所有者及以上可修改；支持转让，转让后原所有者降为管理员
- 超级管理员模式：绑定用户名 `admin`，默认关闭，仅内存生效，服务重启后自动关闭
- 国际化：首期仅简体中文，语言包可扩展
- 双存储：SQLite（默认）/ PostgreSQL；本地目录（默认）/ S3 兼容对象存储（已验证 RustFS）
- 多端界面：现代炼金术主题，浅色/深色跟随系统；桌面侧栏、手机底部标签、飞牛 iframe 紧凑顶栏共用同一套页面
- Android APP：支持多服务器管理与切换；标准部署走 Bearer Token，飞牛部署通过飞牛登录页建立网关会话后复用主 WebView 与网关 Cookie 访问，兼容局域网与 fnos.net 远程地址；支持得力 Q1A 蓝牙标签打印；系统设置中可检查版本、查看更新记录并下载安装升级

## 技术栈

| 层 | 技术 |
|---|---|
| 后端 | Go、Gin、GORM、goose、minio-go、go-i18n |
| 前端 | Vue 3、TypeScript、Vite、Element Plus、Pinia、Vue Router、vue-i18n、md-editor-v3、markdown-it、DOMPurify |
| Android | Capacitor 9、内嵌 FnOS WebView 插件、Android 安全存储 |
| 打包 | 前端静态资源 `go:embed` 进后端二进制；Docker 多阶段构建；`fnpack` 生成 `.fpk`；Gradle 生成 APK |

## 目录结构

```text
alchemist-arsenal/
├── cmd/server/              # 后端入口
├── internal/                # 业务、认证、权限、存储、i18n、HTTP 层
├── web/                     # Vue 前端（web / app 两套构建）
│   ├── android/             # Capacitor Android 工程
│   └── resources/           # APP 图标与启动图源文件
├── deploy/
│   ├── fnos/                # 飞牛应用包结构（manifest、config、cmd、ui、docker compose）
│   └── bs/                  # 标准 B/S 部署 compose 与环境变量示例
├── scripts/                 # WSL 构建、开发、打包脚本
├── docs/                    # 设计方案、部署文档、接口文档
├── Dockerfile
└── VERSION                  # 唯一版本源
```

## 快速开始（WSL）

构建与打包在 WSL 中执行。`scripts/env.sh` 会优先使用 `/data/fnos/toolchains` 下的便携工具链，否则使用系统已安装的 Go/Node。

```bash
# 在 WSL 中执行
cd /mnt/d/workspace/workspace-fnos/alchemist-arsenal
./scripts/build-wsl.sh
```

产物：

- 后端二进制：`bin/arsenal`
- 前端静态资源：`internal/webui/dist/`（已嵌入二进制）

本地开发：

```bash
./scripts/dev.sh
# 前端 http://127.0.0.1:5173
# 后端 http://127.0.0.1:8080
```

## 运行方式

### 1. 标准 B/S 模式

首次启动后访问应用，进入初始化页创建 `admin` 账号，随后可在“系统设置 → 账号管理”中创建其他本地账号。

```bash
cp deploy/bs/.env.example deploy/bs/.env
# 按需修改 .env
docker compose --env-file deploy/bs/.env -f deploy/bs/docker-compose.yaml up -d
```

使用独立版 Compose 时，可将 `docker compose` 替换为 `docker-compose`。

镜像名称通过 `ARSENAL_IMAGE` 指定，默认 `ghcr.io/eastsirius/alchemist-arsenal:0.2.2-0`；配置项见 `deploy/bs/.env.example`。

需要 PostgreSQL + RustFS 独立组件部署时，使用 `deploy/bs/docker-compose.rustfs.yaml`，配套配置见 `deploy/bs/.env.rustfs.example`。

### 2. 飞牛应用模式

1. 构建镜像并导出 tar：

```bash
./scripts/build-image.sh
```

2. 构建应用包：

```bash
./scripts/build-fpk.sh
```

3. 在飞牛设备上加载镜像并安装：

```bash
docker load -i alchemist-arsenal-0.2.2-0.tar
appcenter-cli install-fpk alchemist-arsenal-0.2.2-0.fpk
```

应用通过飞牛统一网关访问，入口为 `/app/alchemist-arsenal`。网关会透传 `X-Trim-Userid`、`X-Trim-Username`、`X-Trim-Isadmin` 请求头，应用据此关联飞牛用户。

> 镜像地址为 `ghcr.io/eastsirius/alchemist-arsenal`，版本标签 `0.2.2-0`。构建后可执行 `docker push ghcr.io/eastsirius/alchemist-arsenal:0.2.2-0` 发布（需先 `docker login ghcr.io`）。

### 3. Android APP

前置环境：JDK 21 与 Android SDK（platform/build-tools 版本以 `web/android/variables.gradle` 为准）。

```bash
# 首次安装工具链（macOS，Homebrew）
brew install openjdk@21
brew install --cask android-commandlinetools
export ANDROID_HOME="$HOME/Library/Android/sdk"
sdkmanager --sdk_root="$ANDROID_HOME" --licenses
sdkmanager --sdk_root="$ANDROID_HOME" "platform-tools" "platforms;android-37.0" "build-tools;37.0.0"

# 构建 debug APK（默认）
./scripts/build-android.sh

# 提供签名环境变量后构建 release APK
export ANDROID_KEYSTORE_PATH=/path/to/release.keystore
export ANDROID_KEYSTORE_PASSWORD=...
export ANDROID_KEY_ALIAS=...
export ANDROID_KEY_PASSWORD=...
./scripts/build-android.sh
```

产物位于 `dist/alchemist-arsenal-0.2.2-0-debug.apk`（release 无 `-debug` 后缀）。

APP 内可添加多个服务器：

- **标准部署**：手动选择部署类型并填写服务器地址（支持 HTTP/HTTPS 与按服务器开启自签名证书），使用账号密码换取 Bearer 令牌
- **飞牛部署**：手动选择部署类型，填写直连地址与可选 FN ID（自动生成 `https://<FNID>.fnos.net`），优先直连，登录飞牛后在 APP 主 WebView 中打开

服务器管理、远程访问与内置浏览器说明见 [移动端说明](docs/mobile.md)。

## 配置项

| 环境变量 | 默认值 | 说明 |
|---|---|---|
| `APP_MODE` | `standalone` | `standalone` 或 `fnos` |
| `HTTP_ADDR` | `:8080` | B/S 模式监听地址 |
| `APP_SOCKET` | `/run/arsenal/app.sock` | 飞牛模式 Unix Socket |
| `DATA_DIR` | `/data` | 数据根目录 |
| `DB_DRIVER` | `sqlite` | `sqlite` / `postgres` |
| `DB_PATH` | `$DATA_DIR/db/arsenal.db` | SQLite 路径 |
| `DB_DSN` | 空 | PostgreSQL 连接串 |
| `OBJECT_STORE` | `local` | `local` / `s3` |
| `OBJECT_LOCAL_DIR` | `$DATA_DIR/objects` | 本地对象目录 |
| `S3_ENDPOINT` / `S3_REGION` / `S3_BUCKET` / `S3_ACCESS_KEY` / `S3_SECRET_KEY` / `S3_USE_SSL` | — | S3 配置 |
| `SESSION_TTL` | `168h` | 本地会话有效期 |
| `COOKIE_SECURE` | `false` | HTTPS 部署时建议开启 |
| `LOG_LEVEL` / `LOG_FORMAT` | `info` / `json` | 日志配置 |
| `I18N_DEFAULT` | `zh-CN` | 默认语言 |
| `SERVER_NAME` | `炼金术士的军火库` | 服务器显示名称，APP 添加服务器时展示 |
| `APP_RELEASE_URL` | `https://github.com/eastsirius/alchemist-arsenal/releases/latest` | Web 端「下载 APP」入口地址 |
| `CORS_ALLOWED_ORIGINS` | `https://localhost,http://localhost,capacitor://localhost` | APP 访问标准部署时允许的来源，逗号分隔；本地开发可追加 `http://localhost:5173` |
| `ARSENAL_CONFIG` | 空 | 可选 YAML 配置文件路径 |
| `DEV_FNOS_HTTP_ADDR` | 空 | 仅开发用：飞牛模式下额外监听 TCP，便于本地调试 |

## 版本说明

应用版本为 `0.2.2-0`，符合飞牛 `fnpack` 的 `x.y.z[-整数]` 格式。`VERSION`、`web/package.json` 与 `deploy/fnos/manifest` 保持一致，可用 `scripts/check-version.sh` 校验。

## 测试

```bash
# WSL 中
source scripts/env.sh
go vet ./...
go test ./...
```

测试覆盖权限计算、密码哈希、对象存储、图标校验，以及 B/S / 飞牛两种模式的接口集成流程（初始化、自动创建军火库、邀请、角色、转让、超管模式、CSRF、APP Bearer 令牌与 CORS、标签树、容器树、物品与物品类、附属、出入库、操作日志、附件与图标上传）。

前端构建：

```bash
cd web
npm ci
npm run typecheck
npm run build:web
npm run build:app
```

## 安全说明

- 飞牛模式下仅信任统一网关透传的 `X-Trim-*` 请求头，且服务只监听 Unix Socket
- B/S 模式使用 Argon2id 密码哈希、HttpOnly 会话 Cookie 与 CSRF 双提交校验
- 所有军火库接口均执行服务端权限校验；不可见资源统一返回 404
- 上传文件按类型与大小校验；Markdown 渲染禁用原生 HTML 并经 DOMPurify 清洗
- 日志不输出密码、令牌与密钥

## 文档

- [功能设计方案](docs/design.md)
- [部署说明](docs/deployment.md)
- [接口文档](docs/openapi.yaml)
- [移动端说明](docs/mobile.md)
- [业务错误码](docs/api-errors.md)

## 开源协议

本项目采用 [Apache License 2.0](LICENSE) 开源，版权归属见 [NOTICE](NOTICE)。
