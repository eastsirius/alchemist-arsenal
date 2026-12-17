# 炼金术士的军火库 · 功能设计方案

- 应用中文名：炼金术士的军火库
- 应用英文名：Alchemist's Arsenal
- 代码项目名：alchemist-arsenal
- 应用版本：0.2.2-0
- 文档状态：已确认

## 一、总体方案

同一份代码支持两种运行形态，通过 `APP_MODE` 切换：

| 形态 | 说明 | 用户来源 | 访问方式 |
|---|---|---|---|
| `fnos` | 飞牛应用（`.fpk` + Docker） | 飞牛系统用户 | 飞牛统一网关 `/app/alchemist-arsenal` |
| `standalone` | 标准 B/S 平台（Docker） | 内建账号体系 | 浏览器直连 8080 端口 |

业务模型、权限模型与前端界面完全一致，仅认证与部署适配层不同。

## 二、术语

| 术语 | 说明 |
|---|---|
| 军火库 | 对外展示名，对应代码与接口中的 `workspace` |
| 飞牛用户 | `auth_source=fnos`，按 `X-Trim-Userid` 识别 |
| 本地用户 | `auth_source=local`，用户名 + 密码登录 |
| 全局角色 | 军火库对所有用户的默认角色 |
| 用户角色 | 针对单个用户单独配置的角色 |
| 有效角色 | 全局角色与用户角色取较高者，再叠加所有者/超级管理员身份 |

## 三、认证

### 3.1 飞牛应用模式

- 应用注册统一网关入口：`gatewayPrefix=/app/alchemist-arsenal`、`gatewaySocket=app.sock`
- 后端仅监听 `${TRIM_APPDEST}/app.sock`
- 网关校验 NAS 登录态后转发请求头：
  - `X-Trim-Userid`：用户 UID（稳定标识）
  - `X-Trim-Username`：用户名
  - `X-Trim-Isadmin`：是否飞牛管理员
- 用户首次访问自动建档，后续请求同步用户名与管理员标记
- 缺失身份请求头返回 401
- 无登录页、无密码、无登出

### 3.2 标准 B/S 模式

- 用户名 + 密码登录，Argon2id 哈希
- 服务端会话表 + 不透明令牌 Cookie（HttpOnly、SameSite=Lax）
- 首次启动初始化固定用户名为 `admin` 的管理员账号
- 关闭自助注册，其他账号由 `admin` 在系统设置中创建
- 支持修改本人密码、管理员重置密码、禁用账号
- 状态变更接口校验 CSRF 双提交令牌
- 登录失败限流：同一 IP 15 分钟内最多 5 次失败

## 四、角色与权限

| 角色 | 等级 | 说明 |
|---|---|---|
| 超级管理员 | 100 | 仅由超级管理员模式授予，拥有全部军火库全部权限 |
| 所有者 | 80 | 每个军火库唯一，拥有本军火库全部权限 |
| 管理员 | 60 | 可对军火库数据进行管理操作 |
| 成员 | 40 | 只读访问军火库 |
| 不可见 | 0 | 看不到该军火库 |

有效角色计算：

```text
若处于超级管理员模式且用户为 admin  -> 超级管理员
否则若用户 == 军火库所有者           -> 所有者
否则 max(全局角色, 用户角色)          -> 有效角色
无配置                               -> 不可见
```

- 全局角色与用户角色可配置值：管理员 / 成员 / 不可见
- 有效角色 ≥ 成员才可见；不可见资源统一返回 404
- 全局角色为管理员/成员时，所有用户可见该军火库；为不可见时，仅被单独授权的用户可见

### 权限矩阵（v1）

| 操作 | 不可见 | 成员 | 管理员 | 所有者 | 超级管理员 |
|---|---|---|---|---|---|
| 查看军火库/成员列表 | ✗ | ✓ | ✓ | ✓ | ✓ |
| 修改名称、描述、权限设置 | ✗ | ✗ | ✗ | ✓ | ✓ |
| 邀请/移除成员、修改成员角色 | ✗ | ✗ | ✗ | ✓ | ✓ |
| 转让军火库 | ✗ | ✗ | ✗ | ✓ | ✓ |
| 模块数据读取 | ✗ | ✓ | ✓ | ✓ | ✓ |
| 模块数据管理 | ✗ | ✗ | ✓ | ✓ | ✓ |

## 五、军火库

1. **自动创建**：用户认证后若没有自己拥有的军火库，自动创建“我的军火库”，全局角色默认不可见。
2. **进入与切换**：登录后直接进入最后一次访问的军火库；若不存在则进入第一个可见军火库。工作空间切换器展示有效角色 ≥ 成员的军火库。
3. **创建**：任意登录用户可在工作空间切换器中创建，填写名称与描述。
4. **属性**：名称、描述、所有者、全局角色、成员角色；仅所有者及以上可修改。
5. **转让**：目标用户须有效角色 ≥ 成员；转让后原所有者降为管理员。
6. **成员管理**：
   - 飞牛模式：按用户名邀请，用户首次登录后绑定并加入；未登录用户显示为“待加入”
   - B/S 模式：仅可邀请已存在账号
   - 默认可选角色：管理员 / 成员 / 不可见
7. **删除**：仅所有者及以上可删除；级联删除该军火库全部业务数据与对象存储文件，不可恢复。删除后进入剩余的最后访问/第一个军火库；若已无军火库，`/me` 自动重建个人军火库。
8. 不提供主动退出军火库。

## 六、模块

军火库下设容器、标签管理、模版、物品管理四个入口。

- **容器**：已实现。工作空间下可管理容器类型（名称、描述、内置/上传图标），容器为树形结构（名称、描述、类型），支持任意类型嵌套、移动整棵子树、级联删除；删除类型要求其下没有容器。新建工作空间自动创建柜子、箱子、抽屉、架子、收纳盒、其他六个内置类型。
- **标签管理**：已实现。工作空间下可有多个标签类型（名称、描述），每个类型下为树形标签（名称、描述、图标，支持子标签）；图标支持内置图标与用户上传（PNG/JPEG/WebP，≤512KB）。标签与标签类型均按工作空间隔离，成员只读，管理员及以上可管理，删除采用级联策略。
- **物品管理**：已实现。物品类维护型号信息（名称、描述、Markdown 详情、预览图、标签、单价、附件、状态），物品为具体实例（UID、备注、状态、容器、附属关系、出库状态）。支持批量新增、入库/出库、链式附属与取消附属、废弃/恢复，并记录操作日志；物品与物品类不提供删除，只能废弃。物品与容器均支持通过模版打印标签：工作空间级物品/容器模版支持得力 Q1A 纵向/横向画布、文本变量与二维码（内容为 `item:<ID>` / `container:<ID>`），Android APP 支持得力 Q1A 蓝牙打印与扫码查看物品/容器属性，其他客户端仅支持模版管理与预览（详见 `docs/mobile.md`）。

物品模块规则：

- 物品类状态：正常 / 断货 / 废弃；物品自有状态：正常 / 废弃；出库状态：已入库 / 已出库
- 物品类计数为未废弃物品数量；单价以“分”存储
- 新增物品创建即入库，必须选择容器；一次支持创建 1–100 件
- 附属允许链式，有效容器与出库状态继承根物品，禁止成环；取消附属时需重设状态、容器与出库状态
- 物品与物品类均不提供删除，只能废弃；默认隐藏废弃条目，可勾选“查看已废弃”
- 智能添加物品类：平台管理员在系统设置配置 OpenAI 兼容大模型（Base URL、模型、API Key、最大上下文长度、最大输出长度等，API Key 加密存储且接口脱敏）；配置支持 DeepSeek 与自定义模板，DeepSeek 模板预置 Base URL、`deepseek-flash`、图片识别、1,000,000 上下文、384,000 最大输出和 60 秒超时，修改任一模型参数自动切换为自定义；服务端按上下文动态计算输入/输出预算，并在截断或非法响应时自动精简重试一次；有管理权限的用户可上传文本（≤10000 字）与图片（≤4 张、单张 ≤64MB）调用解析接口，结果预填新建物品类表单并二次确认；模型可返回预览图裁切框，后端从对应图片截取主物品作为预览图；创建成功后原始文本保存为文本附件、原始图片逐张保存为图片附件
- 长截图支持：高度 > 2048 且高宽比 ≥ 2.4 视为长截图，支持最高 100000 像素、总像素 ≤ 1.6 亿；前端只读取文件头判断尺寸并提交异步任务，服务端按宽度不变、高度约 1600px、重叠 160px 切片（最多 128 帧，跳过空白帧），按每批最多 4 帧并发 3 路调用大模型提取局部结果，再通过一次纯文本汇总生成最终物品类字段和预览图；长图解码单并发控制，任务完成后清理临时文件并保留状态 30 分钟
- 附件：图片附件 ≤64MB，其他内建附件 ≤10MB，图片/PDF/文本/Markdown 可预览（超长图片禁止内嵌预览）；引用附件仅记录名称与路径/URL；预览图 ≤2MB
- 操作日志为追加式，记录字段级变更、操作者快照，以及出库/废弃备注

## 七、超级管理员模式

- 绑定用户名 `admin`：飞牛模式需同时满足 `X-Trim-Username=admin` 且 `X-Trim-Isadmin=true`；B/S 模式为本地 `admin` 账号
- 默认关闭，仅存进程内存，不做持久化
- 服务/容器重启后自动关闭
- 关闭后 `admin` 与其他用户完全一致

## 八、国际化

- 前端 `vue-i18n`，Element Plus 使用简体中文语言包
- 后端 `go-i18n/v2`，错误响应包含 `code`、`message_key` 与本地化 `message`
- 按 `Accept-Language` 协商，默认 `zh-CN`
- 首期仅提供简体中文；新增语言只需增加语言文件

## 九、数据模型

| 表 | 关键字段 |
|---|---|
| `users` | id、auth_source、external_uid、username、display_name、password_hash、is_platform_admin、is_disabled、时间戳 |
| `sessions` | id、user_id、token_hash、expires_at、last_seen_at、ip、user_agent |
| `workspaces` | id、name、description、owner_id、global_role、时间戳 |
| `workspace_members` | id、workspace_id、user_id、role，`(workspace_id,user_id)` 唯一 |
| `workspace_invites` | id、workspace_id、username、role、invited_by_user |
| `label_types` | id、workspace_id、name、description、sort_order、时间戳 |
| `labels` | id、workspace_id、label_type_id、parent_id、name、description、icon_kind、icon_builtin、icon_id、sort_order、时间戳 |
| `label_icons` | id、workspace_id、object_key、mime、size_bytes、original_name、created_by、created_at |
| `label_templates` | id、workspace_id、kind、name、paper_size、orientation、schema_version、elements、background_kind、background_builtin、background_key、background_mime、background_size、created_by、时间戳 |
| `container_types` | id、workspace_id、name、description、icon_kind、icon_builtin、icon_id、sort_order、时间戳 |
| `containers` | id、workspace_id、container_type_id、parent_id、name、description、sort_order、时间戳 |
| `container_icons` | id、workspace_id、object_key、mime、size_bytes、original_name、created_by、created_at |
| `item_classes` | id、workspace_id、name、description、detail_md、unit_price_cents、status、preview_key、preview_mime、preview_size、时间戳 |
| `item_class_tags` | id、workspace_id、item_class_id、label_id |
| `item_class_attachments` | id、workspace_id、item_class_id、kind、name、object_key、mime、size_bytes、ref_path、created_by、created_at |
| `items` | id、workspace_id、uid、item_class_id、remark、status、container_id、outbound_status、attached_to_item_id、时间戳 |
| `item_logs` | id、workspace_id、entity_type、entity_id、action、actor_user_id、actor_username、actor_display_name、remark、changes_json、created_at |
| `llm_settings` | id（固定 1）、enabled、base_url、model、api_key_cipher、api_key_hint、vision_enabled、timeout_seconds、updated_by、updated_at |

- `users` 上 `(auth_source, username)` 与 `(auth_source, external_uid)` 唯一
- `label_types` 上 `(workspace_id, name)` 唯一
- `label_templates` 上 `(workspace_id, kind, name)` 唯一；新建/迁移军火库自动初始化物品、容器各 4 个内置模版（3 个横版内置背景 + 1 个竖版简约）；标签背景支持无背景、3 套内置背景（横/竖变体）与上传图片（PNG/JPEG/WebP，≤2MB，宽高须严格等于当前画布 240×96 或 96×240）
- `labels` 上 `(label_type_id, parent_id, name)` 唯一，`parent_id=0` 表示类型下的根标签
- `container_types` 上 `(workspace_id, name)` 唯一
- `containers` 上 `(workspace_id, parent_id, name)` 唯一，`parent_id=0` 表示根容器
- `item_classes` 上 `(workspace_id, name)` 唯一
- `items.uid` 全局唯一，为 32 位无连字符 UUID
- `item_class_tags` 上 `(item_class_id, label_id)` 唯一，标签删除时自动清理
- `item_logs` 为追加式日志，记录操作者快照与字段变更
- 上传图标/预览图/附件的对象存于对象存储，对应表仅保存元数据与对象 key
- `llm_settings.api_key_cipher` 使用 AES-256-GCM 加密，密钥文件位于 `$DATA_DIR/secret.key`（权限 0600），接口仅返回脱敏提示
- 超级管理员模式无数据库表

## 十、接口概览

前缀：`/api/v1`（飞牛模式同时支持 `/app/alchemist-arsenal/api/v1`）

- 身份：`GET /me`、`POST /auth/login`、`POST /auth/logout`、`POST /auth/password`
- APP 身份（仅 B/S）：`POST /auth/app/login`、`POST /auth/app/refresh`、`POST /auth/app/logout`
- 初始化：`GET /system/public-info`、`POST /setup/admin`
- 系统：`POST /system/super-admin-mode`
- 大模型设置（仅平台管理员）：`GET/PUT /admin/llm-settings`、`POST /admin/llm-settings/test`
- 军火库：`GET/POST /workspaces`、`GET/PATCH /workspaces/{id}`、`POST /workspaces/{id}/transfer`
- 成员：`GET/POST /workspaces/{id}/members`、`PATCH/DELETE /workspaces/{id}/members/{userId}`
- 标签类型：`GET/POST /workspaces/{id}/label-types`、`PATCH/DELETE /workspaces/{id}/label-types/{typeId}`
- 标签：`GET/POST /workspaces/{id}/label-types/{typeId}/labels`、`PATCH/DELETE /workspaces/{id}/label-types/{typeId}/labels/{labelId}`
- 标签图标：`GET/POST /workspaces/{id}/label-icons`、`GET/DELETE /workspaces/{id}/label-icons/{iconId}`、`GET /system/label-icons`
- 模版：`GET/POST /workspaces/{id}/label-templates`、`GET/PATCH/DELETE /workspaces/{id}/label-templates/{templateId}`、`POST/GET /workspaces/{id}/label-templates/{templateId}/background`
- 容器类型：`GET/POST /workspaces/{id}/container-types`、`PATCH/DELETE /workspaces/{id}/container-types/{typeId}`
- 容器：`GET/POST /workspaces/{id}/containers`、`PATCH/DELETE /workspaces/{id}/containers/{containerId}`、`POST /workspaces/{id}/containers/{containerId}/move`
- 容器类型图标：`GET/POST /workspaces/{id}/container-icons`、`GET/DELETE /workspaces/{id}/container-icons/{iconId}`、`GET /system/container-icons`
- 物品类：`GET/POST /workspaces/{id}/item-classes`、`GET/PATCH /workspaces/{id}/item-classes/{classId}`、`POST .../deprecate|restore`
- 智能添加物品类：`POST /workspaces/{id}/smart-item-classes/parse`（普通图片同步解析）、`POST /workspaces/{id}/smart-item-classes/parse-tasks`、`GET/DELETE /workspaces/{id}/smart-item-classes/parse-tasks/{taskId}`（长截图异步任务）
- 物品类附件与预览图：`GET/POST /workspaces/{id}/item-classes/{classId}/attachments`、`POST .../attachments/reference`、`GET/DELETE .../attachments/{attachmentId}`、`POST/GET/DELETE .../preview`
- 物品：`GET/POST /workspaces/{id}/items`、`POST /workspaces/{id}/items/with-class`、`GET/PATCH /workspaces/{id}/items/{itemId}`、`POST .../stock-in|stock-out|attach|detach|deprecate|restore`
- 操作日志：`GET /workspaces/{id}/items/{itemId}/logs`、`GET /workspaces/{id}/item-classes/{classId}/logs`
- 账号管理（仅 B/S）：`GET/POST /admin/users`、`PATCH /admin/users/{id}`
- 健康检查：`GET /healthz`

完整定义见 [openapi.yaml](openapi.yaml)，业务错误码见 [api-errors.md](api-errors.md)。

## 十一、部署

### 标准 B/S

- 单容器镜像，暴露 8080，挂载 `/data`
- 默认 SQLite + 本地对象目录
- 可通过环境变量切换 PostgreSQL 与 S3
- 提供“应用 + PostgreSQL 17 + RustFS”独立组件 Compose 示例：`deploy/bs/docker-compose.rustfs.yaml`

### 飞牛应用

- 应用包包含 `manifest`、`config/privilege`、`config/resource`、`cmd/*`、`app/ui`、`app/docker/docker-compose.yaml`
- `config/resource` 声明 `docker-project`
- 容器挂载 `${TRIM_APPDEST}`（Socket 目录）与 `${TRIM_PKGVAR}`（数据目录）
- 使用 `fnpack build --nosign` 本地打包

## 十二、版本与镜像

- 应用版本 `0.2.2-0`
- `fnpack` 仅支持 `x.y.z[-整数]`，当前版本 `0.2.2-0` 直接兼容
- 镜像地址：`ghcr.io/eastsirius/alchemist-arsenal`，版本标签 `0.2.2-0`

## 十三、多端前端与 Android APP

### 13.1 运行形态

| 形态 | 构建 | 认证 | 导航 |
|---|---|---|---|
| 独立 Web | `build:web`，内嵌 Go 二进制 | 本地账号 Cookie + CSRF | 桌面侧栏 / 手机底部标签 |
| 飞牛桌面 Web | 同上，iframe `/app/alchemist-arsenal` | 飞牛网关 `X-Trim-*` | 桌面侧栏 |
| 飞牛 APP 内嵌 | 同上 | 飞牛网关 `X-Trim-*` | 紧凑顶栏 + 底部标签 |
| Android APP | `build:app` → `dist-app` → Capacitor | 标准部署 Bearer Token；飞牛部署网关 Cookie（登录页内嵌 WebView，业务主 WebView） | 手机底部标签 |

前端使用 Vite 构建目标区分 Web 与 APP：

- `@native` 在 Web 构建中解析为空实现，APP 构建中解析为 Capacitor 实现，保证 Web 产物不包含 Capacitor 代码。
- 桌面与手机共用同一套页面与设计令牌，通过 `useLayout()` 切换壳层。
- 飞牛 iframe 通过 `window.self !== window.top` 识别，按移动视口使用紧凑顶栏。

### 13.2 认证

- Web 保持 Cookie + CSRF 双提交。
- Android APP 标准部署使用 `POST /auth/app/login` 换取不透明令牌，服务端仅存 SHA-256 哈希。
- `sessions` 表增加 `client` 与 `device_name`；Cookie 只接受 `client=web`，Bearer 只接受 `client=app`。
- Bearer 请求跳过 CSRF；401 时 APP 清除该服务器令牌并回到登录页。
- 密码修改注销其他会话，APP 令牌随之失效。
- 飞牛模式不注册 APP 令牌接口，`public-info.app_auth=false`。

### 13.3 服务器管理

- 服务器列表保存在设备本地，令牌保存在 Android 安全存储。
- 每个服务器独立令牌与登录态；切换服务器时重置业务 store 与资源缓存。
- 部署类型手动选择：标准部署测试请求 `public-info`，飞牛部署优先探测直连地址，不可达时回退 fnos.net。
- 飞牛服务器支持局域网地址与 `https://<FNID>.fnos.net` 远程地址，优先局域网。
- 飞牛服务器在应用内 WebView 中打开，支持文件选择、Cookie、返回键与 SSL 策略。

### 13.4 CORS 与配置

- 新增 `SERVER_NAME` 与 `CORS_ALLOWED_ORIGINS`。
- 默认允许 `https://localhost`、`http://localhost`、`capacitor://localhost`；本地开发通过 `CORS_ALLOWED_ORIGINS` 追加。
- 仅回显匹配来源，不使用 `*`；`OPTIONS` 预检返回 204。

### 13.5 视觉与响应式

- 现代炼金术主题：羊皮纸底、深棕文字、黄铜强调；标题衬线、正文无衬线。
- 浅色/深色双令牌，默认跟随系统，可手动切换。
- 桌面使用左侧栏与高密度列表；手机将列表降级为卡片，底部标签栏承载主要模块。
- 移动端弹窗与抽屉全屏，适配安全区。

## 十四、后续扩展

- 容器/标签/物品类手动排序、拖拽排序（数据表已预留 `sort_order`）
- 物品直接关联标签（当前通过物品类标签间接标注）
- 出入库流水报表、条码/二维码生成、批量导入导出
- 军火库删除与退出
- 分享链接/二维码
- 全局审计日志（当前已有物品/物品类操作日志）
- PostgreSQL 多实例部署下的内存态超管模式改造
