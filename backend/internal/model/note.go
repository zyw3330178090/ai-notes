package model

import (
	"time"
)

// Note 笔记模型
type Note struct {
	ID         uint      `gorm:"primarykey" json:"id"`
	Title      string    `gorm:"type:varchar(255);not null" json:"title"`
	Content    string    `gorm:"type:text" json:"content"`
	UserID     uint      `gorm:"not null" json:"user_id"`
	CategoryID *uint     `gorm:"default:null" json:"category_id"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	Category   *Category `gorm:"foreignKey:CategoryID" json:"category,omitempty"`

	// 内容来源相关字段
	SourceType string `gorm:"type:varchar(20);comment:'来源类型：manual/wechat/bilibili'" json:"source_type"`
	SourceURL  string `gorm:"type:text;comment:'原始链接或OSS地址'" json:"source_url"`
}

// TableName 指定表名
func (Note) TableName() string {
	return "notes"
}
