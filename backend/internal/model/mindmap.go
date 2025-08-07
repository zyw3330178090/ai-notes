package model

import (
	"time"
)

// MindMap 思维导图模型
type MindMap struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	NoteID    uint      `gorm:"not null;index;comment:'关联的笔记ID'" json:"note_id"`
	Data      string    `gorm:"type:longtext;comment:'思维导图JSON数据'" json:"data"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	
	// 关联关系
	Note *Note `gorm:"foreignKey:NoteID" json:"note,omitempty"`
}

// TableName 指定表名
func (MindMap) TableName() string {
	return "mindmaps"
} 