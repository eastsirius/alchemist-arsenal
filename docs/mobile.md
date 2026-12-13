# 移动端与多端说明

## 一、运行形态

| 形态 | 运行容器 | 认证 | 布局 |
|---|---|---|---|
| 独立 Web | 浏览器访问标准部署 | 本地账号 Cookie + CSRF | 桌面侧栏 / 手机底部标签 |
| 飞牛桌面 Web | fnOS 桌面 iframe | 飞牛网关注入 `X-Trim-*` | 桌面侧栏 |
| 飞牛 APP 内嵌 | 飞牛手机 APP iframe | 飞牛网关注入 `X-Trim-*` | 紧凑顶栏 + 底部标签 |
| Android APP | Capacitor WebView | 标准部署 Bearer Token；飞牛部署走内嵌 WebView | 手机底部标签 |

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

1. 输入名称与地址。
2. 类型可选「自动识别 / 标准部署 / 飞牛部署」。
3. 点击「测试连接」：
   - 标准部署：请求 `GET /api/v1/system/public-info`，校验 `app == "alchemist-arsenal"`。
   - 飞牛部署：请求 `/app/alchemist-arsenal/`，接受登录跳转与 401/403。
4. 保存后可连接。

### 2.3 标准部署登录

- `POST /api/v1/auth/app/login` 换取 Bearer 令牌。
- 令牌有效期沿用 `SESSION_TTL`（默认 7 天）。
- APP 启动或回到前台时，若剩余不足 72 小时自动刷新。
- 密码修改会注销其他会话，APP 令牌随之失效；收到 401 后返回该服务器登录页。

### 2.4 飞牛部署与 fnos.net

飞牛部署不在 APP 内直接调用业务 API，而是在应用内 WebView 中打开：

```
https://<主机>/app/alchemist-arsenal/
```

登录、网关注入身份与 Cookie 全部由飞牛完成。服务器可同时保存：

- 局域网地址：`http://192.168.1.10:5666`
- 远程地址：`https://<FNID>.fnos.net`

连接时优先探测局域网，不可达再使用远程地址。远程地址也支持直接填写完整应用地址。

FN Connect 说明：

- 官方为设备分配唯一子域名和 SSL 证书，浏览器可访问飞牛 Web 界面。
- 中继模式有限速；P2P 直连仅官方飞牛 APP 客户端可用，本 APP 的 WebView 走网页中继/直连路径。
- 大附件建议在局域网内上传，或使用 DDNS/公网直连地址。
- 若网关未注册应用路径，会返回 404/502，APP 会提示并可改用系统浏览器或飞牛 APP 打开。

### 2.5 内嵌 WebView 能力

`web/android/app/src/main/java/com/eastsirius/arsenal/FnOSBrowserPlugin.java` 提供：

- JavaScript、DOM Storage、Cookie、第三方 Cookie
- 文件选择器（图标、预览图、附件上传）
- `window.open` 在当前 WebView 打开
- 返回键先走 WebView 历史
- 外链交给系统浏览器
- SSL 默认严格；仅当服务器开启「允许自签名证书」且使用局域网地址时放行
- 清除指定服务器的 Cookie

## 三、安全说明

- APP 令牌只存安全存储，不写入日志与 URL。
- 标准部署仅接受 `client=app` 的 Bearer 令牌；Web Cookie 会话不能当 Bearer 使用。
- Bearer 请求跳过 CSRF，但受服务端权限校验约束。
- 飞牛模式不注册 APP 令牌接口。
- CORS 仅回显 `CORS_ALLOWED_ORIGINS` 中的来源。
- Web 端「下载 APP」由服务端内建 APK 提供（`/downloads/alchemist-arsenal.apk`），Android APP 内不显示该入口。部署时把 `alchemist-arsenal.apk` 放入 `ARSENAL_DOWNLOADS_DIR` 映射目录即可。
- 允许 HTTP 明文访问以支持局域网 NAS；公网访问建议使用 HTTPS 与有效证书。
- 标准部署使用 HTTPS 时需要有效证书；自签名证书放行仅用于飞牛部署的内嵌 WebView。

## 四、验收清单

- [ ] 添加标准部署服务器，测试连接并自动识别类型
- [ ] 初始化 admin 后自动登录并进入工作空间
- [ ] 关闭 APP 后重新打开，自动恢复登录
- [ ] 添加飞牛部署服务器（局域网 + fnos.net），内嵌 WebView 可登录
- [ ] WebView 内上传标签图标、物品预览图与附件
- [ ] 切换服务器后业务数据与登录态互不串扰
- [ ] 删除服务器后令牌与 Cookie 清理
- [ ] 令牌失效后回到对应服务器登录页
- [ ] 浅色/深色、手机安全区与底部标签栏显示正常
