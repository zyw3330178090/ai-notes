package model

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"
)

// Vector 向量类型，用于存储JSON格式的向量数据
type Vector []float64

// Value 实现driver.Valuer接口
func (v Vector) Value() (driver.Value, error) {
	if v == nil {
		return nil, nil
	}
	return json.Marshal(v)
}

// Scan 实现sql.Scanner接口
func (v *Vector) Scan(value interface{}) error {
	if value == nil {
		*v = nil
		return nil
	}

	switch val := value.(type) {
	case []byte:
		return json.Unmarshal(val, v)
	case string:
		return json.Unmarshal([]byte(val), v)
	default:
		return errors.New("cannot scan non-string value into Vector")
	}
}

// Note 笔记模型
type Note struct {
	ID         uint      `gorm:"primarykey" json:"id"`
	Title      string    `gorm:"type:varchar(255);not null" json:"title"`
	Content    string    `gorm:"type:text" json:"content"`
	Summary    string    `gorm:"type:text;comment:'笔记摘要'" json:"summary,omitempty"`
	UserID     uint      `gorm:"not null" json:"user_id"`
	CategoryID *uint     `gorm:"default:null" json:"category_id"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	IsDeleted  bool      `gorm:"default:false;index" json:"is_deleted,omitempty"`
	Category   *Category `gorm:"foreignKey:CategoryID" json:"category,omitempty"`

	// 内容来源相关字段
	SourceType string `gorm:"type:varchar(20);comment:'来源类型：manual/wechat/bilibili'" json:"source_type"`
	SourceURL  string `gorm:"type:text;comment:'原始链接或OSS地址'" json:"source_url"`

	// 播客相关字段
	PodcastURL         string     `gorm:"type:varchar(500);comment:'播客音频文件URL'" json:"podcast_url,omitempty"`
	PodcastVoice       string     `gorm:"type:varchar(50);comment:'播客使用的音色'" json:"podcast_voice,omitempty"`
	PodcastGeneratedAt *time.Time `gorm:"comment:'播客生成时间'" json:"podcast_generated_at,omitempty"`

	// RAG检索相关字段
	ContentVector   Vector     `gorm:"type:json;comment:'内容向量化字段，用于RAG检索'" json:"content_vector,omitempty"`
	TitleVector     Vector     `gorm:"type:json;comment:'标题向量化字段，用于RAG检索'" json:"title_vector,omitempty"`
	VectorUpdatedAt *time.Time `gorm:"comment:'向量更新时间'" json:"vector_updated_at,omitempty"`
	VectorStatus    string     `gorm:"type:varchar(20);default:'pending';comment:'向量状态：pending/processing/completed/failed'" json:"vector_status,omitempty"`
}

// TableName 指定表名
func (Note) TableName() string {
	return "notes"
}
