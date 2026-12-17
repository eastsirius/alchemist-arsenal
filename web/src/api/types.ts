export type AppMode = 'standalone' | 'fnos'

export interface PublicInfo {
  app: string
  server_name: string
  app_download_url: string
  version: string
  mode: AppMode
  app_auth: boolean
  auth_source: 'local' | 'fnos'
  setup_required: boolean
  smart_add_enabled: boolean
  locales: string[]
  default_locale: string
  storage: {
    database: string
    object_store: string
  }
}

export interface User {
  id: number
  auth_source: 'local' | 'fnos'
  username: string
  display_name: string
  is_platform_admin: boolean
  is_disabled: boolean
  created_at: string
  updated_at: string
  last_login_at: string | null
}

export interface Me {
  user: User
  super_admin_mode: boolean
  can_toggle_super_admin: boolean
}

export interface Workspace {
  id: number
  name: string
  description: string
  owner_id: number
  owner_name: string
  global_role: string
  my_role: string
  can_manage: boolean
  can_manage_data: boolean
  created_at: string
  updated_at: string
}

export interface WorkspaceStats {
  item_total: number
  item_in_use: number
  item_out_stock: number
  item_deprecated: number
  item_classes: number
  containers: number
  labels: number
  members: number
}

export interface WorkspaceMember {
  user_id: number
  username: string
  display_name: string
  role: string
  joined_at: string
}

export interface WorkspaceInvite {
  username: string
  role: string
  created_at: string
}

export interface MembersResponse {
  owner: {
    id: number
    username: string
    display_name: string
  }
  members: WorkspaceMember[]
  invites?: WorkspaceInvite[]
}

export type AssignableRole = 'admin' | 'member' | 'invisible'

export type IconKind = 'builtin' | 'upload'

export interface IconRef {
  kind: IconKind
  key?: string
  id?: number
}

export type LabelIconKind = IconKind
export type LabelIconRef = IconRef

export interface IconAsset {
  id: number
  original_name: string
}

export interface BuiltinIcon {
  key: string
  label_key: string
}

export type BuiltinLabelIcon = BuiltinIcon
export type BuiltinContainerIcon = BuiltinIcon

export interface LabelType {
  id: number
  workspace_id: number
  name: string
  description: string
  sort_order: number
  label_count: number
  created_at: string
  updated_at: string
}

export interface Label {
  id: number
  workspace_id: number
  label_type_id: number
  parent_id: number
  name: string
  description: string
  icon: LabelIconRef
  sort_order: number
  children: Label[]
  created_at: string
  updated_at: string
}

export interface LabelIcon {
  id: number
  mime: string
  size_bytes: number
  original_name: string
  created_at: string
}

export interface ContainerType {
  id: number
  workspace_id: number
  name: string
  description: string
  icon: IconRef
  sort_order: number
  container_count: number
  created_at: string
  updated_at: string
}

export interface ContainerTypeSummary {
  id: number
  name: string
  icon: IconRef
}

export interface Container {
  id: number
  workspace_id: number
  container_type_id: number
  parent_id: number
  name: string
  description: string
  type: ContainerTypeSummary
  sort_order: number
  children: Container[]
  created_at: string
  updated_at: string
}

export interface ContainerIcon {
  id: number
  mime: string
  size_bytes: number
  original_name: string
  created_at: string
}

export interface ContainerTypePayload {
  name: string
  description: string
  icon: IconRef
}

export interface ContainerPayload {
  name: string
  description: string
  container_type_id: number
  parent_id: number
}

export interface PageResult<T> {
  items: T[]
  total: number
  page: number
  page_size: number
}

export interface TagView {
  id: number
  name: string
  type_id: number
  type_name: string
}

export interface Attachment {
  id: number
  kind: 'builtin' | 'reference'
  name: string
  mime: string
  size_bytes: number
  ref_path: string
  previewable: boolean
  created_at: string
}

export interface ItemClass {
  id: number
  workspace_id: number
  name: string
  description: string
  detail_md?: string
  unit_price_cents: number
  status: string
  item_count: number
  has_preview: boolean
  preview_updated_at: string
  tags: TagView[]
  attachment_count: number
  attachments?: Attachment[]
  created_at: string
  updated_at: string
}

export interface ItemClassRef {
  id: number
  name: string
  description?: string
  status: string
  unit_price_cents: number
  has_preview: boolean
}

export interface ItemContainerRef {
  id: number
  name: string
  path: string
}

export interface ItemRef {
  id: number
  uid: string
  remark: string
}

export interface Item {
  id: number
  workspace_id: number
  uid: string
  item_class: ItemClassRef
  remark: string
  status: string
  display_status: string
  root_status: string
  container: ItemContainerRef | null
  outbound_status: string
  attached_to: ItemRef | null
  children_count: number
  created_at: string
  updated_at: string
}

export interface FieldChange {
  field: string
  old?: unknown
  new?: unknown
  changed?: boolean
  truncated?: boolean
}

export interface ItemLog {
  id: number
  action: string
  actor: {
    id: number
    username: string
    display_name: string
  }
  remark: string
  changes: FieldChange[]
  created_at: string
}

export interface ItemClassPayload {
  name: string
  description: string
  detail_md: string
  unit_price_cents: number
  status: string
  tag_ids: number[]
}

export interface ItemCreatePayload {
  item_class_id: number
  container_id: number
  quantity: number
  remark: string
}

export interface ItemWithClassPayload {
  class: ItemClassPayload
  container_id: number
  quantity: number
  remark: string
}

export interface ItemWithClassResult {
  class: ItemClass
  items: Item[]
}

export interface LabelGroup {
  typeId: number
  typeName: string
  labels: { id: number; name: string }[]
}

export interface LabelTypePayload {
  name: string
  description: string
}

export interface LabelPayload {
  name: string
  description: string
  parent_id: number
  icon: LabelIconRef
}

export type LabelTemplateKind = 'item' | 'container'
export type LabelTemplatePaperSize = 'deli_q1a'
export type LabelTemplateOrientation = 'portrait' | 'landscape'
export type LabelTemplateTextAlign = 'left' | 'center' | 'right'

export interface LabelTemplateTextElement {
  id: string
  type: 'text'
  variable: string
  x: number
  y: number
  width: number
  height: number
  align: LabelTemplateTextAlign
  font_size: number
  bold?: boolean
}

export interface LabelTemplateQrElement {
  id: string
  type: 'qrcode'
  x: number
  y: number
  size: number
}

export type LabelTemplateElement = LabelTemplateTextElement | LabelTemplateQrElement

export type LabelTemplateBackgroundKind = 'none' | 'builtin' | 'upload'

export interface LabelTemplateBackground {
  kind: LabelTemplateBackgroundKind
  builtin?: string
}

export interface LabelTemplateBackgroundPayload {
  kind: 'none' | 'builtin'
  builtin?: string
}

export interface LabelTemplate {
  id: number
  workspace_id: number
  kind: LabelTemplateKind
  name: string
  paper_size: LabelTemplatePaperSize
  orientation: LabelTemplateOrientation
  schema_version: number
  elements: LabelTemplateElement[]
  background: LabelTemplateBackground
  created_by: number
  created_at: string
  updated_at: string
}

export interface LabelTemplateCreatePayload {
  kind: LabelTemplateKind
  name: string
  paper_size: LabelTemplatePaperSize
  orientation: LabelTemplateOrientation
  elements: LabelTemplateElement[]
  background?: LabelTemplateBackgroundPayload
}

export interface LabelTemplateUpdatePayload {
  name?: string
  paper_size?: LabelTemplatePaperSize
  orientation?: LabelTemplateOrientation
  elements?: LabelTemplateElement[]
  background?: LabelTemplateBackgroundPayload
}


export type LLMConfigTemplate = 'deepseek' | 'custom'

export interface LLMSettings {
  enabled: boolean
  base_url: string
  model: string
  vision_enabled: boolean
  timeout_seconds: number
  max_context_tokens: number
  max_output_tokens: number
  config_template: LLMConfigTemplate
  has_api_key: boolean
  api_key_hint: string
}

export interface LLMSettingsUpdatePayload {
  enabled: boolean
  base_url: string
  model: string
  vision_enabled: boolean
  timeout_seconds: number
  max_context_tokens: number
  max_output_tokens: number
  config_template: LLMConfigTemplate
  api_key?: string
  clear_api_key?: boolean
}

export interface LLMTestResult {
  ok: boolean
  latency_ms: number
  model: string
}

export interface SmartItemClassFields {
  name: string
  description: string
  detail_md: string
  unit_price_cents: number
  status: string
  tag_ids: number[]
}

export interface SmartItemClassPreview {
  available: boolean
  mime?: string
  data_base64?: string
}

export interface SmartItemClassParseResult {
  class: SmartItemClassFields
  preview: SmartItemClassPreview
  warnings: string[]
}

export type SmartItemClassTaskStatus = 'pending' | 'running' | 'succeeded' | 'failed' | 'cancelled'

export type SmartItemClassTaskStage = 'preparing' | 'slicing' | 'extracting' | 'merging' | 'done'

export interface SmartItemClassTaskProgress {
  total_frames: number
  processed_frames: number
  total_batches: number
  processed_batches: number
}

export interface SmartItemClassTaskError {
  code: string
  message: string
  message_key?: string
}

export interface SmartItemClassTask {
  task_id: string
  status: SmartItemClassTaskStatus
  stage: SmartItemClassTaskStage
  progress: SmartItemClassTaskProgress
  result?: SmartItemClassParseResult
  error?: SmartItemClassTaskError
  created_at: string
  updated_at: string
}
