export type AppMode = 'standalone' | 'fnos'

export interface PublicInfo {
  version: string
  mode: AppMode
  auth_source: 'local' | 'fnos'
  setup_required: boolean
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
