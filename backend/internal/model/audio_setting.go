package model

import (
	"time"
)

// AudioSetting 音频设置模型
type AudioSetting struct {
	ID              uint      `gorm:"primarykey" json:"id"`
	NoteID          uint      `gorm:"not null;index" json:"note_id"`
	VoiceType       string    `gorm:"type:varchar(50);not null;comment:'语音类型'" json:"voice_type"`
	Speed           float64   `gorm:"type:float;default:1.0;comment:'语速'" json:"speed"`
	Volume          float64   `gorm:"type:float;default:1.0;comment:'音量'" json:"volume"`
	BackgroundMusic string    `gorm:"type:text;comment:'背景音乐URL'" json:"background_music"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
	Note            *Note     `gorm:"foreignKey:NoteID" json:"note,omitempty"`
}

// TableName 指定表名
func (AudioSetting) TableName() string {
	return "audio_settings"
}
