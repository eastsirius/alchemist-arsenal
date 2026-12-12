package model

import "time"

// ContainerType 是工作空间下的收纳容器类型。
type ContainerType struct {
	ID          int64     `gorm:"primaryKey" json:"id"`
	WorkspaceID int64     `gorm:"index;not null" json:"workspace_id"`
	Name        string    `gorm:"size:64;not null" json:"name"`
	Description string    `gorm:"size:1024;not null;default:''" json:"description"`
	IconKind    string    `gorm:"size:16;not null;default:'builtin'" json:"icon_kind"`
	IconBuiltin string    `gorm:"size:64;not null;default:''" json:"icon_builtin"`
	IconID      *int64    `gorm:"column:icon_id" json:"icon_id"`
	SortOrder   int       `gorm:"not null;default:0" json:"sort_order"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Container 是树形结构的收纳容器。ParentID 为 0 表示根容器。
type Container struct {
	ID              int64     `gorm:"primaryKey" json:"id"`
	WorkspaceID     int64     `gorm:"index;not null" json:"workspace_id"`
	ContainerTypeID int64     `gorm:"index;not null" json:"container_type_id"`
	ParentID        int64     `gorm:"index;not null;default:0" json:"parent_id"`
	Name            string    `gorm:"size:64;not null" json:"name"`
	Description     string    `gorm:"size:1024;not null;default:''" json:"description"`
	SortOrder       int       `gorm:"not null;default:0" json:"sort_order"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// ContainerIcon 是用户上传的货柜类型图标。
type ContainerIcon struct {
	ID           int64     `gorm:"primaryKey" json:"id"`
	WorkspaceID  int64     `gorm:"index;not null" json:"workspace_id"`
	ObjectKey    string    `gorm:"size:255;not null" json:"-"`
	Mime         string    `gorm:"size:64;not null" json:"mime"`
	SizeBytes    int64     `gorm:"not null" json:"size_bytes"`
	OriginalName string    `gorm:"size:255;not null;default:''" json:"original_name"`
	CreatedBy    int64     `gorm:"not null" json:"created_by"`
	CreatedAt    time.Time `json:"created_at"`
}
