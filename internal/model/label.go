package model

import "time"

// LabelType 是工作空间下的标签类型。
type LabelType struct {
	ID          int64     `gorm:"primaryKey" json:"id"`
	WorkspaceID int64     `gorm:"index;not null" json:"workspace_id"`
	Name        string    `gorm:"size:64;not null" json:"name"`
	Description string    `gorm:"size:1024;not null;default:''" json:"description"`
	SortOrder   int       `gorm:"not null;default:0" json:"sort_order"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Label 是标签类型下的树形标签。ParentID 为 0 表示类型下的根标签。
type Label struct {
	ID          int64     `gorm:"primaryKey" json:"id"`
	WorkspaceID int64     `gorm:"index;not null" json:"workspace_id"`
	LabelTypeID int64     `gorm:"index;not null" json:"label_type_id"`
	ParentID    int64     `gorm:"index;not null;default:0" json:"parent_id"`
	Name        string    `gorm:"size:64;not null" json:"name"`
	Description string    `gorm:"size:1024;not null;default:''" json:"description"`
	IconKind    string    `gorm:"size:16;not null;default:'builtin'" json:"icon_kind"`
	IconBuiltin string    `gorm:"size:64;not null;default:''" json:"icon_builtin"`
	IconID      *int64    `gorm:"column:icon_id" json:"icon_id"`
	SortOrder   int       `gorm:"not null;default:0" json:"sort_order"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// LabelIcon 是用户上传的标签图标。
type LabelIcon struct {
	ID           int64     `gorm:"primaryKey" json:"id"`
	WorkspaceID  int64     `gorm:"index;not null" json:"workspace_id"`
	ObjectKey    string    `gorm:"size:255;not null" json:"-"`
	Mime         string    `gorm:"size:64;not null" json:"mime"`
	SizeBytes    int64     `gorm:"not null" json:"size_bytes"`
	OriginalName string    `gorm:"size:255;not null;default:''" json:"original_name"`
	CreatedBy    int64     `gorm:"not null" json:"created_by"`
	CreatedAt    time.Time `json:"created_at"`
}
