# 移动端与多端说明

## 一、运行形态

| 形态 | 运行容器 | 认证 | 布局 |
|---|---|---|---|
| 独立 Web | 浏览器访问标准部署 | 本地账号 Cookie + CSRF | 桌面侧栏 / 手机底部标签 |
| 飞牛桌面 Web | fnOS 桌面 iframe | 飞牛网关注入 `X-Trim-*` | 桌面侧栏 |
| 飞牛 APP 内嵌 | 飞牛手机 APP iframe | 飞牛网关注入 `X-Trim-*` | 紧凑顶栏 + 底部标签 |
| Android APP | Capacitor 主 WebView | 标准部署 Bearer Token；飞牛部署网关 Cookie（登录阶段使用内嵌 WebView） | 手机底部标签 |

除 Android APP 外，其余形态使用同一份静态资源，由 Go 二进制通过 `go:embed` 提供。

## 二、Android APP

### 2.1 构建

前置环境：

- JDK 21
- Android SDK，platform/build-tools 版本以 `web/android/variables.gradle` 为准（Capacitor 9 生成）

```bash
brew install openjdk@21
brew install --cask android-commandlinetools
export ANDROID_HOME="$HOME/Library/Android/sdk"
sdkmanager --sdk_root="$ANDROID_HOME" --licenses
sdkmanager --sdk_root="$ANDROID_HOME" "platform-tools" "platforms;android-37.0" "build-tools;37.0.0"
```

构建：

```bash
./scripts/build-android.sh
```

WSL 构建示例（工具链位于 `/data/fnos/toolchains`）：

```bash
export JAVA_HOME=/data/fnos/toolchains/jdk21
export ANDROID_HOME=/data/fnos/toolchains/android-sdk
export ANDROID_SDK_ROOT="$ANDROID_HOME"
export GRADLE_USER_HOME=/data/fnos/cache/gradle
./scripts/build-android.sh
```

安装 Android SDK 组件时可通过 `SDK_TEST_BASE_URL=https://mirrors.cloud.tencent.com/AndroidSDK/` 使用国内镜像；Gradle 依赖可在 `GRADLE_USER_HOME/init.gradle` 中配置国内 Maven 镜像。

脚本依次执行：

1. `npm ci`
2. `npm run build:app` → `web/dist-app`
3. `npx cap sync android`
4. Gradle `assembleDebug` 或 `assembleRelease`
5. 复制到 `dist/alchemist-arsenal-<version>[-debug].apk`

签名通过环境变量提供：

```bash
export ANDROID_KEYSTORE_PATH=/path/to/release.keystore
export ANDROID_KEYSTORE_PASSWORD=...
export ANDROID_KEY_ALIAS=...
export ANDROID_KEY_PASSWORD=...
```

### 2.2 服务器管理

服务器保存在设备本地（Preferences），令牌保存在 Android 安全存储（EncryptedSharedPreferences）。每个服务器独立保存令牌，删除服务器时一并清理。

添加服务器：

1. 输入名称，并手动选择部署类型：「标准部署 / 飞牛部署」。
2. 填写连接参数：
   - 标准部署：填写服务器地址（支持 `http://` 与 `https://`），HTTPS 服务器可按需勾选「允许自签名证书」（仅对当前服务器地址生效）。
   - 飞牛部署：填写直连地址，可选填写 FN ID（如 `abcd1234`，自动生成 `https://abcd1234.fnos.net`），局域网自签名证书可勾选「允许自签名证书」。
3. 点击「测试连接」：
   - 标准部署：请求 `GET /api/v1/system/public-info`，校验 `app == "alchemist-arsenal"`，超时 15 秒。
   - 飞牛部署：并行探测直连地址（5 秒）与 fnos.net（15 秒）；直连可用立即返回，直连不可达时使用 fnos.net。
4. 保存后可连接。飞牛部署进入/切换服务器的端点解析结果缓存 5 分钟。

### 2.3 标准部署登录

- `POST /api/v1/auth/app/login` 换取 Bearer 令牌。
- 令牌有效期沿用 `SESSION_TTL`（默认 7 天）。
- APP 启动或回到前台时，若剩余不足 72 小时自动刷新。
- 密码修改会注销其他会话，APP 令牌随之失效；收到 401 后返回该服务器登录页。

### 2.4 飞牛部署与 fnos.net

Android APP 中飞牛部署与标准部署一样，使用 Capacitor 主 WebView 加载 APP 内置前端；仅登录阶段使用 `FnOSBrowserPlugin` 覆盖 WebView 完成飞牛登录：

1. 解析局域网/远程飞牛网关地址，API 基址为 `<网关>/app/alchemist-arsenal/api/v1`。
2. 主 WebView 以 Cookie 模式调用业务 API，不注册也不使用 APP Bearer 令牌。
3. 会话无效时进入「登录飞牛」页，通过内嵌 WebView 打开飞牛登录页：

   ```
   https://<主机>/login?redirect_uri=%2Fapp%2Falchemist-arsenal%2F
   ```

4. 登录成功跳转到 `/app/alchemist-arsenal/` 后，检测 `/api/v1/me` 可用即自动关闭登录 WebView，回到主 WebView 进入工作空间。

主 WebView 配置了 `CapacitorHttp`，API 请求由原生 HTTP 发出，并通过 `CapacitorCookieManager` 自动携带登录 WebView 建立的飞牛 Cookie；网关注入 `X-Trim-*` 身份完成认证。飞牛登录态依赖网关 Cookie 有效期：持久 Cookie 可在 APP 冷启动后自动恢复，会话 Cookie 失效后需重新登录。直接打开 `/app/alchemist-arsenal/` 时，未建立 NAS 会话会被网关返回 `invalid token`。服务器可同时保存：

- 局域网地址：`http://192.168.1.10:5666`
- 远程地址（FN ID）：输入 `abcd1234` 对应 `https://abcd1234.fnos.net`

连接时优先直连，直连不可达再使用 fnos.net。FN ID 输入兼容粘贴完整 `*.fnos.net` 地址。

FN Connect 说明：

- 官方为设备分配唯一子域名和 SSL 证书，浏览器可访问飞牛 Web 界面。
- 中继模式有限速；P2P 直连仅官方飞牛 APP 客户端可用，本 APP 的 WebView 走网页中继/直连路径。
- 大附件建议在局域网内上传，或使用 DDNS/公网直连地址。
- 若网关未注册应用路径，会返回 404/502，APP 会提示并可改用系统浏览器或飞牛 APP 打开。

### 2.5 内嵌 WebView 能力

`web/android/app/src/main/java/com/eastsirius/arsenal/FnOSBrowserPlugin.java` 仅用于飞牛登录阶段，提供：

- JavaScript、DOM Storage、Cookie、第三方 Cookie（与主 WebView、原生 HTTP 共享）
- 文件选择器（图标、预览图、附件上传）
- `window.open` 在当前 WebView 打开
- 返回键先走 WebView 历史
- 外链交给系统浏览器
- SSL 默认严格；仅当服务器开启「允许自签名证书」且使用局域网地址时放行
- 清除指定服务器的 Cookie

`FnOSSessionPlugin.java` 负责：

- 按服务器白名单在原生 HTTP 层放行自签名证书（仅「允许自签名证书」且为局域网地址）
- 刷新 WebView Cookie 存储，确保登录 Cookie 可被原生 HTTP 读取

业务界面在主 WebView 中运行，因此飞牛部署同样支持物品/附件上传、图片预览、蓝牙标签打印机与 APP 版本更新。

### 2.6 版本更新

系统设置页（APP 构建）提供“版本更新”卡片：

1. 打开系统设置时自动检查，也可手动点击“检查更新”。
2. 从 GitHub Releases 获取最新版本：
   `https://api.github.com/repos/eastsirius/alchemist-arsenal/releases/latest`
3. 展示当前版本、最新版本、发布时间与 Markdown 更新记录。
4. 最新版本高于当前版本且存在 APK 资产时显示“立即升级”：
   - 检查“安装未知应用”权限，未授权时引导到系统设置。
   - 应用内下载 APK，显示下载进度。
   - 下载完成后通过 FileProvider 调起系统安装器。
5. 无 APK 资产或检查失败时，提供“打开发布页”入口，可在系统浏览器中手动下载。

版本号规则：

- 发布标签与 APP `versionName` 使用完整版本，如 `0.2.1-1`。
- `versionCode = major*1000000 + minor*10000 + patch*100 + 修订号`，例如 `0.2.1-1 → 20101`，确保同基线版本的升级可被 Android 接受。
- 更新检查按 `x.y.z[-r]` 比较；`0.2.1-1` 高于 `0.2.0` 与 `0.2.0-0`。

### 2.7 图标与启动页

Android 启动器图标与启动页资源如下：

- 图标母版（`web/resources/`）：`icon.png`（圆角方形完整图标）、`icon-background.png`（自适应背景层）、`icon-foreground.png`（自适应前景层），均为 1024×1024 RGBA
- Android 各密度图标（`web/android/app/src/main/res/mipmap-*/`）：
  - `ic_launcher.png`、`ic_launcher_round.png`：传统与圆形图标
  - `ic_launcher_background.png`、`ic_launcher_foreground.png`、`ic_launcher_monochrome.png`：Android 8+ 自适应图层与 Android 13+ 单色主题图标
- `mipmap-anydpi-v26/` 与 `mipmap-anydpi-v33/`：自适应图标声明，v33 额外声明 `monochrome`
- `drawable*/splash.png`：各方向与明暗主题启动图
- Web 页面图标（`web/src/assets/icons/`）：favicon 16/32/48/64、`apple-touch-icon.png`、`app-icon-128.png`（页面内品牌标识）；`web/public/favicon.ico` 作为根路径兜底

`npx cap sync android` 不会根据 `web/resources` 重建启动器图标。修改图标母版后执行：

```bash
pip install pillow
python scripts/gen-app-icons.py
python scripts/gen-web-icons.py
```

`gen-app-icons.py` 生成各密度启动器图标、单色图标、启动图并更新 `web/resources` 下的深色变体与启动图母版；`gen-web-icons.py` 根据 `web/resources/icon.png` 生成 Web favicon 与页面内图标。

### 2.8 模版、蓝牙标签打印机（得力 Q1A）与 APP 扫码

Android APP（标准部署与飞牛部署模式）支持模版、连接得力 Q1A 蓝牙标签打印机打印标签，以及扫描标签二维码查看属性。Web、手机浏览器、飞牛内嵌与 Android APP 均可管理模版和查看打印预览；仅 Android APP 支持实际打印和扫码。

#### 模版

- **模版类型**：物品模版、容器模版，工作空间级数据。
- **纸张规格**：当前仅得力 Q1A（15×30mm 间隙标签纸，203 DPI，打印头宽 96 点（12 字节/行），走纸 240 行，位图总量 2880 字节），支持纵向 `96×240` 与横向 `240×96` 两种逻辑画布。
- **横向打印**：横向模版按 `240×96` 编辑和预览，发送打印机前顺时针旋转 90° 为 `96×240` 1-bit 位图。
- **内置模版**：每个军火库为物品、容器各预置 4 个可编辑内置模版：3 个横版（羊皮卷框、星盘印记、档案索引，分别使用同名内置背景）+ 1 个竖版简约模板；元素仅包含二维码、名称、简介。数据库迁移会替换旧的「默认物品标签 / 默认容器标签」并为已有军火库补齐内置模版；新建军火库自动创建。
- **画布元素**：
  - 文本变量：物品支持 UID、UID 后 8 位、物品类名称、物品类简介、备注、容器路径、状态、出库状态、创建时间；容器支持名称、类型、路径、描述、创建时间。支持拖拽移动/缩放、左/中/右对齐、字号与加粗。
  - 二维码：每份模版最多一个，内容自动生成为 `item:<物品数字ID>` 或 `container:<容器数字ID>`。
  - 字体：内置模版适当放大字号（横版名称 22 点加粗、简介 13 点；竖版名称 18 点加粗、简介 12 点）；编辑器新建文本默认字号为 14 点，字号范围保持 6–32 点兼容旧模版。
- **标签背景**：
  - 支持无背景、内置背景、上传图片。
  - 内置背景 3 套（`parchment-scroll`、`astrolabe-seal`、`archive-index`），每套均提供横版 `240×96` 与竖版 `96×240` 资源，位于 `web/src/assets/label-backgrounds/`，由 `scripts/gen-label-backgrounds.py` 生成。
  - 上传背景支持 PNG / JPEG / WebP，大小 ≤2MB，宽高必须严格等于当前方向画布尺寸（横版 240×96，竖版 96×240）；服务端解码校验，不满足返回尺寸错误；预览与打印时会统一转换为纯黑白点阵。
  - 打印机仅支持黑白无灰度输出：内置背景直接为 1-bit 纯黑白 PNG，模版预览与打印位图均按同一阈值二值化为纯黑白点阵（无灰度、无彩色），二维码保留白色静区。
  - 切换方向时：内置背景自动切换对应方向变体；上传背景会被清除并提示按新尺寸重新上传，后端也拒绝保留不匹配尺寸的上传背景。
  - 上传背景存于对象存储 `label-backgrounds/{workspaceId}/...`，模板只保存元数据与 key；替换背景、清除背景、删除模版或删除军火库时自动清理旧对象。
- **入口**：工作空间导航「模版」；页面分物品/容器两类，管理员及以上可新建、编辑、删除，普通成员只读。
- **字体渲染**：文本使用内置矢量字体阿里巴巴普惠体 3.0 Heavy（`web/src/assets/fonts/AlibabaPuHuiTi-Heavy.ttf`，懒加载 `FontFace`），在 4 倍逻辑分辨率画布上绘制后输出纯黑白预览；打印位图由高分辨率画布降采样到逻辑分辨率再二值化，避免低分辨率直接栅格化导致的模糊与笔画破碎。
- **模板持久化**：元素以 JSON 保存于 `label_templates` 表，背景列保存类型、内置 key 或上传对象信息；后端校验变量白名单、画布边界、元素类型、字号、二维码数量、背景 key 与上传图片尺寸。

#### 打印

- **入口**：物品列表卡片、物品详情抽屉、容器树节点操作中的「打印标签」按钮，所有可见成员可用。
- **打印弹窗**：选择当前类型的模版并显示真实数据预览；默认选中当前设备、当前军火库、当前类型下最后一次成功打印的模版（本地偏好保存），不存在时选中第一个模版。
- **客户端差异**：
  - Android APP：显示打印机选择、打印浓度（浅/标准/深）、份数（1–5）和可点击的打印按钮。
  - 其他客户端：显示「仅安卓APP支持打印」提示，打印按钮置灰，仍可切换模版和查看预览。
- **系统设置**中的「标签打印机」卡片保持可用：扫描、连接、断开、忘记已保存打印机。
- **原生实现**：`DeliPrinterPlugin.java`、`DeliProtocol.java`（控制指令、ESC/POS `GS v 0` 光栅帧、连续流打包、200 字节分片，附 JUnit 测试）；BLE 数据通过 `ff02` 特征以 Write Without Response 发送，200 字节分片间隔 12ms；光栅与走纸指令 `1D 0C` 作为连续流发送。
- **协议来源**：基于公开逆向资料 [cuicui-V5/deli-q1a-printer](https://github.com/cuicui-V5/deli-q1a-printer)（MIT），非官方 SDK；不同固件可能存在差异，需以真机测试为准。

#### APP 扫码

- **入口**：Android APP 军火库页面顶部扫码按钮。
- **内容格式**：`item:<正整数>`、`container:<正整数>`，其他内容提示无法识别。
- **跳转**：
  - 物品：校验存在于当前军火库后进入物品页并打开物品详情抽屉。
  - 容器：校验存在于当前军火库后进入容器页并打开容器属性弹窗。
  - 不存在时提示未找到，不切换页面。
- **原生实现**：`QrScannerPlugin.java` + `QrScannerActivity.java`，使用 CameraX 与 ML Kit 离线二维码识别；申请 `CAMERA` 权限，`QrScannerActivity` 为原生相机界面。
- **权限**：`CAMERA`；蓝牙打印权限：Android 12+ 使用 `BLUETOOTH_SCAN`（`neverForLocation`）、`BLUETOOTH_CONNECT`，Android 11 及以下使用 `BLUETOOTH`、`BLUETOOTH_ADMIN`、`ACCESS_FINE_LOCATION`。

## 三、安全说明

- APP 令牌只存安全存储，不写入日志与 URL。
- 标准部署仅接受 `client=app` 的 Bearer 令牌；Web Cookie 会话不能当 Bearer 使用。
- Bearer 请求跳过 CSRF，但受服务端权限校验约束。
- 飞牛模式不注册 APP 令牌接口。
- CORS 仅回显 `CORS_ALLOWED_ORIGINS` 中的来源。
- Web 端「下载 APP」指向 GitHub 最新 Release 页面（可通过 `APP_RELEASE_URL` 覆盖），不再由服务端保存或提供 APK；Android APP 内不显示该入口。
- 允许 HTTP 明文访问以支持局域网 NAS；公网访问建议使用 HTTPS 与有效证书。
- 标准部署使用 HTTPS 时默认需要有效证书；勾选「允许自签名证书」后仅对当前服务器地址按主机白名单放行，其他主机仍严格校验。
- 飞牛部署的自签名证书放行仅对开启「允许自签名证书」的局域网服务器按主机白名单生效（登录 WebView 与原生 HTTP 均受控）。
- 飞牛部署复用飞牛网关 Cookie 认证，不签发 APP 令牌；删除服务器或退出登录时清理对应 Cookie。

## 四、验收清单

- [ ] 手动选择标准部署/飞牛部署，测试连接与 FN ID 输入正常
- [ ] 飞牛部署优先直连，直连不可达时回退 fnos.net
- [ ] 初始化 admin 后自动登录并进入工作空间
- [ ] 关闭 APP 后重新打开，自动恢复登录
- [ ] 添加飞牛部署服务器（局域网 + fnos.net），内嵌 WebView 可登录
- [ ] WebView 内上传标签图标、物品预览图与附件
- [ ] 切换服务器后业务数据与登录态互不串扰
- [ ] 删除服务器后令牌与 Cookie 清理
- [ ] 令牌失效后回到对应服务器登录页
- [ ] 系统设置可检查最新版本并展示更新记录
- [ ] 存在新版本时可下载 APK 并调起系统安装器
- [ ] 未授权“安装未知应用”时能跳转系统设置
- [ ] 蓝牙权限申请流程在 Android 12+ 与 Android 11 及以下均正常
- [ ] 系统设置可扫描、连接、断开、忘记得力 Q1A 打印机
- [ ] 已有与新军火库均存在默认物品、容器模版
- [ ] 模版可创建纵向/横向布局，文本变量、对齐、拖拽缩放与二维码编辑正常
- [ ] 物品列表/详情与容器树可打开打印弹窗；非 APP 显示提示与置灰打印按钮
- [ ] APP 打印弹窗显示打印机选择，横向模版顺时针旋转为 96×240 位图
- [ ] 真实 Q1A 设备可打印单张与多份标签，二维码内容为 item:<ID> / container:<ID>
- [ ] 打印成功后重新打开默认选中最后使用模版
- [ ] APP 扫码可展示对应物品详情或容器属性，非法/不存在二维码有提示
- [ ] 打印浓度切换、连接断开提示与打印失败提示正常
- [ ] 模版可选择无背景、内置背景或上传符合尺寸要求的图片背景
- [ ] 上传不符合宽高或格式要求的背景图片被拒绝并给出提示
- [ ] 切换模版方向时内置背景自动切换变体、上传背景清除并提示
- [ ] 内置横版模版（二维码、名称、简介）预览与打印清晰可读
- [ ] 浅色/深色、手机安全区与底部标签栏显示正常
