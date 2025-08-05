package model

import (
	"time"
)

// Podcast 播客模型
type Podcast struct {
	ID          uint       `gorm:"primarykey" json:"id"`
	NoteID      uint       `gorm:"not null;index" json:"note_id"`
	Voice       string     `gorm:"type:varchar(50);not null;index" json:"voice"`
	AudioPath   string     `gorm:"type:varchar(500);not null" json:"audio_path"`
	Status      string     `gorm:"type:enum('pending','processing','completed','failed');default:'pending';index" json:"status"`
	GeneratedAt *time.Time `gorm:"comment:'生成时间'" json:"generated_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	// 关联关系
	Note *Note `gorm:"foreignKey:NoteID" json:"note,omitempty"`
}

// TableName 指定表名
func (Podcast) TableName() string {
	return "podcasts"
}
