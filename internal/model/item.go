package model

import "time"

// 物品类状态。
const (
	ItemClassStatusNormal     = "normal"
	ItemClassStatusOutOfStock = "out_of_stock"
	ItemClassStatusDeprecated = "deprecated"
)

// 物品自有状态。
const (
	ItemStatusNormal     = "normal"
	ItemStatusDeprecated = "deprecated"
)

// 出库状态。
const (
	OutboundStatusInStock  = "in_stock"
	OutboundStatusOutStock = "out_stock"
)

// 日志实体类型。
const (
	LogEntityItem      = "item"
	LogEntityItemClass = "item_class"
)

// 日志动作。
const (
	LogActionCreate           = "create"
	LogActionUpdate           = "update"
	LogActionStockIn          = "stock_in"
	LogActionStockOut         = "stock_out"
	LogActionAttach           = "attach"
	LogActionDetach           = "detach"
	LogActionDeprecate        = "deprecate"
	LogActionRestore          = "restore"
	LogActionPreviewUpdate    = "preview_update"
	LogActionPreviewDelete    = "preview_delete"
	LogActionAttachmentAdd    = "attachment_add"
	LogActionAttachmentDelete = "attachment_delete"
)

// ItemClass 是物品型号/模板。
type ItemClass struct {
	ID             int64     `gorm:"primaryKey" json:"id"`
	WorkspaceID    int64     `gorm:"index;not null" json:"workspace_id"`
	Name           string    `gorm:"size:128;not null" json:"name"`
	Description    string    `gorm:"size:1024;not null;default:''" json:"description"`
	DetailMD       string    `gorm:"column:detail_md;not null;default:''" json:"detail_md"`
	UnitPriceCents int64     `gorm:"not null;default:0" json:"unit_price_cents"`
	Status         string    `gorm:"size:16;not null;default:'normal'" json:"status"`
	PreviewKey     string    `gorm:"size:255;not null;default:''" json:"-"`
	PreviewMime    string    `gorm:"size:64;not null;default:''" json:"-"`
	PreviewSize    int64     `gorm:"not null;default:0" json:"-"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// ItemClassTag 是物品类与标签的关联。
type ItemClassTag struct {
	ID          int64 `gorm:"primaryKey" json:"id"`
	WorkspaceID int64 `gorm:"index;not null" json:"workspace_id"`
	ItemClassID int64 `gorm:"index;not null" json:"item_class_id"`
	LabelID     int64 `gorm:"index;not null" json:"label_id"`
}

// ItemClassAttachment 是物品类附件（内建或引用）。
type ItemClassAttachment struct {
	ID          int64     `gorm:"primaryKey" json:"id"`
	WorkspaceID int64     `gorm:"index;not null" json:"workspace_id"`
	ItemClassID int64     `gorm:"index;not null" json:"item_class_id"`
	Kind        string    `gorm:"size:16;not null" json:"kind"`
	Name        string    `gorm:"size:255;not null" json:"name"`
	ObjectKey   string    `gorm:"size:255;not null;default:''" json:"-"`
	Mime        string    `gorm:"size:64;not null;default:''" json:"mime"`
	SizeBytes   int64     `gorm:"not null;default:0" json:"size_bytes"`
	RefPath     string    `gorm:"size:1024;not null;default:''" json:"ref_path"`
	CreatedBy   int64     `gorm:"not null" json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
}

// Item 是物品类的一个实例。
type Item struct {
	ID               int64     `gorm:"primaryKey" json:"id"`
	WorkspaceID      int64     `gorm:"index;not null" json:"workspace_id"`
	UID              string    `gorm:"column:uid;size:32;not null" json:"uid"`
	ItemClassID      int64     `gorm:"index;not null" json:"item_class_id"`
	Remark           string    `gorm:"size:1024;not null;default:''" json:"remark"`
	Status           string    `gorm:"size:16;not null;default:'normal'" json:"status"`
	ContainerID      int64     `gorm:"index;not null" json:"container_id"`
	OutboundStatus   string    `gorm:"size:16;not null;default:'in_stock'" json:"outbound_status"`
	AttachedToItemID *int64    `gorm:"column:attached_to_item_id" json:"attached_to_item_id"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}
