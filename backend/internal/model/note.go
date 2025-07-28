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
	SourceType     string     `gorm:"type:varchar(20);comment:'来源类型：manual/wechat/bilibili/douyin'" json:"source_type"`
	SourceURL      string     `gorm:"type:text;comment:'原始链接'" json:"source_url"`
	SourceAuthor   string     `gorm:"type:varchar(100);comment:'原作者'" json:"source_author"`
	SourcePlatform string     `gorm:"type:varchar(50);comment:'来源平台'" json:"source_platform"`
	PublishTime    *time.Time `gorm:"comment:'原内容发布时间'" json:"publish_time"`

	// 音频相关字段
	AudioURL      string `gorm:"type:text;comment:'播客音频URL'" json:"audio_url"`
	AudioDuration int    `gorm:"comment:'音频时长(秒)'" json:"audio_duration"`
	AudioStatus   string `gorm:"type:varchar(20);default:'pending';comment:'音频状态：pending/processing/completed/failed'" json:"audio_status"`
	AudioError    string `gorm:"type:text;comment:'音频生成错误信息'" json:"audio_error"`
}

// TableName 指定表名
func (Note) TableName() string {
	return "notes"
}
