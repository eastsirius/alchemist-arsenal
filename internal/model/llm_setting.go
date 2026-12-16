package model

import "time"

// LLMSetting 是全局大模型配置（单行表，固定 id=1）。
type LLMSetting struct {
	ID             int64     `gorm:"primaryKey" json:"-"`
	Enabled        bool      `gorm:"not null;default:false" json:"enabled"`
	BaseURL        string    `gorm:"size:512;not null;default:''" json:"base_url"`
	Model          string    `gorm:"size:128;not null;default:''" json:"model"`
	APIKeyCipher   string    `gorm:"type:text;not null;default:''" json:"-"`
	APIKeyHint     string    `gorm:"size:32;not null;default:''" json:"api_key_hint"`
	VisionEnabled  bool      `gorm:"not null;default:false" json:"vision_enabled"`
	TimeoutSeconds int       `gorm:"not null;default:60" json:"timeout_seconds"`
	UpdatedBy      int64     `gorm:"not null;default:0" json:"updated_by"`
	UpdatedAt      time.Time `json:"updated_at"`
}
