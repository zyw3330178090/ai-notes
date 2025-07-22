package model

import "time"

// Note 笔记模型
type Note struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	Title      string    `json:"title" gorm:"size:100;not null"`
	Content    string    `json:"content" gorm:"type:text"`
	CategoryID uint      `json:"category_id" gorm:"not null"`
	Category   Category  `json:"category,omitempty" gorm:"foreignKey:CategoryID"`
	UserID     uint      `json:"user_id" gorm:"not null"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// TableName 指定表名
func (Note) TableName() string {
	return "notes"
}
