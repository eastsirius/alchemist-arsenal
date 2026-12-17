# 业务错误码

接口错误统一返回：

```json
{
  "error": {
    "code": "ITEM_CLASS_DEPRECATED",
    "message": "物品类已废弃",
    "message_key": "errors.item_class_deprecated"
  }
}
```

- `code`：稳定错误码，供客户端分支处理
- `message`：按 `Accept-Language` 本地化后的提示
- `message_key`：i18n 文案键

## 通用

| HTTP | Code | 说明 |
|---|---|---|
| 401 | `UNAUTHORIZED` | 未认证或会话失效 |
| 403 | `FORBIDDEN` | 无权限执行该操作 |
| 404 | `NOT_FOUND` | 资源不存在或不可见 |
| 400 | `INVALID_REQUEST` | 请求参数不正确 |
| 500 | `INTERNAL` | 服务器内部错误 |

## 认证与账号

| HTTP | Code | 说明 |
|---|---|---|
| 401 | `INVALID_CREDENTIALS` | 用户名或密码错误 |
| 403 | `DISABLED` | 账号已禁用 |
| 409 | `SETUP_REQUIRED` | 应用尚未初始化 |
| 409 | `SETUP_COMPLETED` | 应用已完成初始化 |
| 403 | `NOT_ADMIN` | 需要管理员权限 |
| 403 | `SUPER_ADMIN_FORBIDDEN` | 仅 admin 用户可切换超级管理员模式 |
| 409 | `USERNAME_EXISTS` | 用户名已存在 |
| 404 | `USER_NOT_FOUND` | 用户不存在 |

APP Bearer 认证复用 `INVALID_CREDENTIALS`、`UNAUTHORIZED` 与 `RATE_LIMITED`。`/auth/app/*` 仅在标准部署注册，飞牛模式下返回 404。
| 400 | `USERNAME_INVALID` | 用户名格式不合法 |
| 400 | `USERNAME_REQUIRED` | 用户名为空 |
| 400 | `PASSWORD_TOO_SHORT` | 密码长度不足 |
| 400 | `OLD_PASSWORD_INCORRECT` | 原密码不正确 |
| 400 | `INVALID_ROLE` | 角色无效 |
| 429 | `RATE_LIMITED` | 尝试次数过多 |
| 403 | `CSRF` | CSRF 校验失败 |
| 400 | `ADMIN_CANNOT_DISABLE` | 不能禁用 admin 账号 |
| 400 | `ADMIN_CANNOT_RENAME` | 不能修改 admin 用户名 |

## 工作空间与成员

| HTTP | Code | 说明 |
|---|---|---|
| 400 | `OWNER_CANNOT_BE_REMOVED` | 不能移除工作空间所有者 |
| 400 | `OWNER_CANNOT_CHANGE_ROLE` | 不能修改所有者角色 |
| 400 | `CANNOT_TRANSFER_TO_SELF` | 不能转让给自己 |
| 400 | `TARGET_NOT_MEMBER` | 目标用户不是成员 |
| 409 | `MEMBER_EXISTS` | 用户已是成员 |
| 409 | `INVITE_EXISTS` | 已存在邀请 |
| 403 | `OWNER_REQUIRED` | 仅所有者可执行 |
| 400 | `STANDALONE_ONLY` | 仅适用于标准 B/S 模式 |
| 400 | `FNOS_ONLY` | 仅适用于飞牛模式 |
| 400 | `NAME_REQUIRED` | 名称为空 |
| 400 | `NAME_TOO_LONG` | 名称超长 |
| 400 | `DESCRIPTION_TOO_LONG` | 描述超长 |
| 404 | `INVITE_NOT_FOUND` | 邀请不存在 |

## 标签

| HTTP | Code | 说明 |
|---|---|---|
| 404 | `LABEL_TYPE_NOT_FOUND` | 标签类型不存在 |
| 404 | `LABEL_NOT_FOUND` | 标签不存在 |
| 404 | `LABEL_ICON_NOT_FOUND` | 标签图标不存在 |
| 409 | `LABEL_TYPE_NAME_EXISTS` | 标签类型名称已存在 |
| 409 | `LABEL_NAME_EXISTS` | 同级标签名称已存在 |
| 400 | `LABEL_NAME_TOO_LONG` | 标签名称超长 |
| 400 | `LABEL_PARENT_INVALID` | 父标签无效 |
| 400 | `LABEL_CYCLE` | 标签移动成环 |
| 400 | `LABEL_ICON_TOO_LARGE` | 图标超过 512KB |
| 400 | `LABEL_ICON_TYPE_UNSUPPORTED` | 图标类型不支持 |
| 400 | `LABEL_ICON_INVALID` | 图标文件无效 |
| 409 | `LABEL_ICON_IN_USE` | 图标正在被标签使用 |

## 容器

| HTTP | Code | 说明 |
|---|---|---|
| 404 | `CONTAINER_TYPE_NOT_FOUND` | 容器类型不存在 |
| 404 | `CONTAINER_NOT_FOUND` | 容器不存在 |
| 404 | `CONTAINER_ICON_NOT_FOUND` | 容器类型图标不存在 |
| 409 | `CONTAINER_TYPE_NAME_EXISTS` | 容器类型名称已存在 |
| 409 | `CONTAINER_NAME_EXISTS` | 同级容器名称已存在 |
| 409 | `CONTAINER_TYPE_IN_USE` | 类型下仍有容器，无法删除 |
| 409 | `CONTAINER_IN_USE` | 容器内仍有物品，无法删除 |
| 400 | `CONTAINER_NAME_TOO_LONG` | 容器名称超长 |
| 400 | `CONTAINER_PARENT_INVALID` | 父容器无效 |
| 400 | `CONTAINER_CYCLE` | 容器移动成环 |
| 400 | `CONTAINER_ICON_TOO_LARGE` | 图标超过 512KB |
| 400 | `CONTAINER_ICON_TYPE_UNSUPPORTED` | 图标类型不支持 |
| 400 | `CONTAINER_ICON_INVALID` | 图标文件无效 |
| 409 | `CONTAINER_ICON_IN_USE` | 图标正在被容器类型使用 |

## 物品与物品类

| HTTP | Code | 说明 |
|---|---|---|
| 404 | `ITEM_CLASS_NOT_FOUND` | 物品类不存在 |
| 404 | `ITEM_NOT_FOUND` | 物品不存在 |
| 404 | `ITEM_ATTACHMENT_NOT_FOUND` | 物品类附件不存在 |
| 404 | `ITEM_PREVIEW_NOT_FOUND` | 物品类预览图不存在 |
| 409 | `ITEM_CLASS_NAME_EXISTS` | 物品类名称已存在 |
| 409 | `ITEM_CLASS_DEPRECATED` | 物品类已废弃，禁止该操作 |
| 409 | `ITEM_DEPRECATED` | 物品已废弃，禁止该操作 |
| 409 | `ITEM_ATTACHED` | 附属物品不能单独执行该操作 |
| 400 | `ITEM_NOT_ATTACHED` | 物品未处于附属状态 |
| 409 | `ITEM_HAS_CHILDREN` | 仍有附属子物品，无法废弃 |
| 400 | `ITEM_CYCLE` | 附属关系成环 |
| 400 | `ITEM_PARENT_INVALID` | 附属目标无效 |
| 400 | `ITEM_CONTAINER_REQUIRED` | 必须选择容器 |
| 400 | `ITEM_QUANTITY_INVALID` | 数量不在 1–100 |
| 400 | `ITEM_STATUS_INVALID` | 状态无效 |
| 400 | `ITEM_OUTBOUND_INVALID` | 出库状态不允许该操作 |
| 400 | `ITEM_PREVIEW_TOO_LARGE` | 预览图超过 2MB |
| 400 | `ITEM_PREVIEW_INVALID` | 预览图无效 |
| 400 | `ITEM_ATTACHMENT_TOO_LARGE` | 附件超过 10MB |
| 400 | `ITEM_ATTACHMENT_INVALID` | 附件无效 |
| 400 | `ITEM_DETAIL_TOO_LONG` | Markdown 详情超长 |
| 400 | `ITEM_REMARK_TOO_LONG` | 备注超长 |
| 400 | `ITEM_TAG_INVALID` | 标签无效或不属于当前工作空间 |
| 404 | `LABEL_TEMPLATE_NOT_FOUND` | 标签模版不存在 |
| 409 | `LABEL_TEMPLATE_NAME_EXISTS` | 同类型标签模版名称已存在 |
| 400 | `LABEL_TEMPLATE_NAME_TOO_LONG` | 模版名称超过 64 个字符 |
| 400 | `LABEL_TEMPLATE_INVALID` | 标签模版类型、规格、方向或元素内容无效 |
| 400 | `LABEL_TEMPLATE_BACKGROUND_INVALID` | 标签背景格式无效或内置背景 key 无效 |
| 400 | `LABEL_TEMPLATE_BACKGROUND_DIMENSIONS` | 标签背景图片宽高与当前画布尺寸不一致 |
| 400 | `LABEL_TEMPLATE_BACKGROUND_TOO_LARGE` | 标签背景图片超过 2MB |
| 404 | `LABEL_TEMPLATE_BACKGROUND_NOT_FOUND` | 标签模版未设置上传背景或背景不存在 |
| 400 | `LLM_SETTINGS_INVALID` | 大模型配置无效（含上下文长度、输出长度校验） |
| 400 | `LLM_NOT_CONFIGURED` | 尚未配置或启用智能添加所需大模型 |
| 400 | `LLM_VISION_NOT_SUPPORTED` | 当前大模型未开启图片识别 |
| 502 | `LLM_REQUEST_FAILED` | 调用大模型失败 |
| 504 | `LLM_TIMEOUT` | 调用大模型超时 |
| 502 | `LLM_RESPONSE_INVALID` | 大模型返回内容无法解析 |
| 400 | `SMART_ITEM_CLASS_INPUT_INVALID` | 智能解析输入无效（需至少文本或图片） |
| 400 | `SMART_ITEM_CLASS_IMAGE_TOO_LARGE` | 智能解析图片超过 64MB |
| 400 | `SMART_ITEM_CLASS_IMAGE_TYPE_UNSUPPORTED` | 智能解析图片格式不支持 |
| 400 | `SMART_ITEM_CLASS_IMAGE_DIMENSIONS` | 图片高度超过 100000 像素或总像素超过 1.6 亿，普通图片宽高不可超过 12000 像素 |
| 400 | `SMART_ITEM_CLASS_IMAGE_TOO_MANY` | 智能解析图片超过 4 张 |
| 400 | `SMART_ITEM_CLASS_IMAGE_TOO_MANY_FRAMES` | 长截图切片超过 128 帧 |
| 400 | `SMART_ITEM_CLASS_LONG_IMAGE_REQUIRES_TASK` | 长截图需使用异步任务解析接口 |
| 404 | `SMART_ITEM_CLASS_TASK_NOT_FOUND` | 解析任务不存在、已过期或不属于当前用户 |
| 429 | `SMART_ITEM_CLASS_TASK_TOO_MANY` | 当前用户进行中的解析任务过多 |
| 400 | `SMART_ITEM_CLASS_CONTEXT_TOO_SMALL` | 当前模型上下文配置过小，无法容纳本次输入 |
| 400 | `SMART_ITEM_CLASS_TEXT_TOO_LONG` | 智能解析文本超过 10000 字符 |

## HTTP 状态码约定

| 状态码 | 使用场景 |
|---|---|
| 200 | 查询、更新成功 |
| 201 | 创建成功 |
| 204 | 删除成功或无响应体操作 |
| 304 | 图标/预览图未修改 |
| 400 | 参数或状态不合法 |
| 401 | 未认证 |
| 403 | 已认证但无权限，或 CSRF 失败 |
| 404 | 资源不存在或对当前用户不可见 |
| 409 | 名称冲突、状态冲突、引用中不可删除 |
| 429 | 登录限流 |
| 500 | 内部错误 |

完整接口定义见 [openapi.yaml](openapi.yaml)。
