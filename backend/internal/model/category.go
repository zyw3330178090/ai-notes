package model

import (
	"time"
)

// Category 分类模型
type Category struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	Name      string    `gorm:"type:varchar(50);not null" json:"name"`
	UserID    uint      `gorm:"not null" json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	NoteCount int       `gorm:"-" json:"note_count,omitempty"` // 笔记数量，不存储在数据库中
}

// TableName 指定表名
func (Category) TableName() string {
	return "categories"
}
