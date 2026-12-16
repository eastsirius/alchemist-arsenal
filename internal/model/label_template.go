package model

import "time"

// 标签模版类型。
const (
	LabelTemplateKindItem      = "item"
	LabelTemplateKindContainer = "container"
)

// 标签纸张规格。
const (
	LabelPaperDeliQ1A = "deli_q1a"
)

// 标签模版方向。
const (
	LabelOrientationPortrait  = "portrait"
	LabelOrientationLandscape = "landscape"
)

// 标签背景来源。
const (
	LabelBackgroundNone    = "none"
	LabelBackgroundBuiltin = "builtin"
	LabelBackgroundUpload  = "upload"
)

// LabelTemplate 是工作空间下的打印标签模版。
type LabelTemplate struct {
	ID                int64     `gorm:"primaryKey" json:"id"`
	WorkspaceID       int64     `gorm:"index;not null" json:"workspace_id"`
	Kind              string    `gorm:"size:16;not null" json:"kind"`
	Name              string    `gorm:"size:64;not null" json:"name"`
	PaperSize         string    `gorm:"size:32;not null" json:"paper_size"`
	Orientation       string    `gorm:"size:16;not null" json:"orientation"`
	SchemaVersion     int       `gorm:"not null;default:1" json:"schema_version"`
	Elements          string    `gorm:"type:text;not null" json:"-"`
	BackgroundKind    string    `gorm:"size:16;not null;default:none" json:"-"`
	BackgroundBuiltin string    `gorm:"size:64;not null;default:''" json:"-"`
	BackgroundKey     string    `gorm:"size:255;not null;default:''" json:"-"`
	BackgroundMime    string    `gorm:"size:64;not null;default:''" json:"-"`
	BackgroundSize    int64     `gorm:"not null;default:0" json:"-"`
	CreatedBy         int64     `gorm:"not null;default:0" json:"created_by"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}
