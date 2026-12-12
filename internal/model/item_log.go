package model

import "time"

// ItemLog 是物品/物品类的追加式操作日志。
type ItemLog struct {
	ID               int64     `gorm:"primaryKey" json:"id"`
	WorkspaceID      int64     `gorm:"index;not null" json:"workspace_id"`
	EntityType       string    `gorm:"size:16;not null" json:"entity_type"`
	EntityID         int64     `gorm:"index;not null" json:"entity_id"`
	Action           string    `gorm:"size:32;not null" json:"action"`
	ActorUserID      int64     `gorm:"not null" json:"actor_user_id"`
	ActorUsername    string    `gorm:"size:64;not null" json:"actor_username"`
	ActorDisplayName string    `gorm:"size:128;not null" json:"actor_display_name"`
	Remark           string    `gorm:"size:500;not null;default:''" json:"remark"`
	ChangesJSON      string    `gorm:"column:changes_json;not null;default:'[]'" json:"-"`
	CreatedAt        time.Time `json:"created_at"`
}
