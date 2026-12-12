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

export type LabelIconKind = 'builtin' | 'upload'

export interface LabelIconRef {
  kind: LabelIconKind
  key?: string
  id?: number
}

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

export interface BuiltinLabelIcon {
  key: string
  label_key: string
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
