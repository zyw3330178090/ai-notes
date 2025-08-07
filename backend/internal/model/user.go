package model

import (
	"time"
)

// User 用户模型
type User struct {
	ID            uint      `gorm:"primarykey" json:"id"`
	OpenID        string    `gorm:"column:openid;type:varchar(50);unique;not null" json:"openid"`
	Username      string    `gorm:"type:varchar(50)" json:"username"`
	Avatar        string    `gorm:"type:varchar(255)" json:"avatar"`
	AIBackground  string    `gorm:"column:ai_background;type:varchar(20);default:'white'" json:"ai_background"`
	Token         string    `gorm:"-" json:"token,omitempty"` // 不存储在数据库中
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
