package model

import "time"

// 会话客户端类型。
const (
	SessionClientWeb = "web"
	SessionClientApp = "app"
)

// Session 是本地账号登录会话。
type Session struct {
	ID         int64     `gorm:"primaryKey"`
	UserID     int64     `gorm:"index;not null"`
	TokenHash  string    `gorm:"size:64;not null;uniqueIndex"`
	ExpiresAt  time.Time `gorm:"index;not null"`
	CreatedAt  time.Time
	LastSeenAt time.Time
	IP         string `gorm:"size:64"`
	UserAgent  string `gorm:"size:255"`
	Client     string `gorm:"size:16;not null;default:web"`
	DeviceName string `gorm:"size:128"`
}
