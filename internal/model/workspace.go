package model

import "time"

// Workspace 即对外展示的“军火库”。
type Workspace struct {
	ID          int64     `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"size:128;not null" json:"name"`
	Description string    `gorm:"size:1024;not null;default:''" json:"description"`
	OwnerID     int64     `gorm:"index;not null" json:"owner_id"`
	GlobalRole  string    `gorm:"size:16;not null;default:'invisible'" json:"global_role"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// WorkspaceMember 是军火库成员的单独角色配置。
type WorkspaceMember struct {
	ID          int64     `gorm:"primaryKey"`
	WorkspaceID int64     `gorm:"uniqueIndex:idx_member_ws_user;not null"`
	UserID      int64     `gorm:"uniqueIndex:idx_member_ws_user;not null"`
	Role        string    `gorm:"size:16;not null"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// WorkspaceInvite 是按用户名创建的待加入邀请（主要用于飞牛模式）。
type WorkspaceInvite struct {
	ID            int64     `gorm:"primaryKey"`
	WorkspaceID   int64     `gorm:"uniqueIndex:idx_invite_ws_username;not null"`
	Username      string    `gorm:"uniqueIndex:idx_invite_ws_username;size:64;not null"`
	Role          string    `gorm:"size:16;not null"`
	InvitedByUser int64     `gorm:"not null"`
	CreatedAt     time.Time
}
