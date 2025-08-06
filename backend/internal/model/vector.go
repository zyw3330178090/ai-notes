package model

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"
)

// VectorModel 向量模型
type VectorModel struct {
	ID              uint       `gorm:"primarykey" json:"id"`
	NoteID          uint       `gorm:"not null;uniqueIndex" json:"note_id"`
	ContentVector   VectorData `gorm:"type:json;comment:'内容向量化字段，用于RAG检索'" json:"content_vector,omitempty"`
	TitleVector     VectorData `gorm:"type:json;comment:'标题向量化字段，用于RAG检索'" json:"title_vector,omitempty"`
	VectorUpdatedAt *time.Time `gorm:"comment:'向量更新时间'" json:"vector_updated_at,omitempty"`
	VectorStatus    string     `gorm:"type:varchar(20);default:'pending';comment:'向量状态：pending/processing/completed/failed'" json:"vector_status,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	// 关联关系
	Note *Note `gorm:"foreignKey:NoteID" json:"note,omitempty"`
}

// TableName 指定表名
func (VectorModel) TableName() string {
	return "vectors"
}

// VectorData 向量数据类型，用于存储JSON格式的向量数据
type VectorData []float64

// Value 实现driver.Valuer接口
func (v VectorData) Value() (driver.Value, error) {
	if v == nil {
		return nil, nil
	}
	return json.Marshal(v)
}

// Scan 实现sql.Scanner接口
func (v *VectorData) Scan(value interface{}) error {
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
		return errors.New("cannot scan non-string value into VectorData")
	}
}
