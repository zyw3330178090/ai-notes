package model

import (
	"time"
)

// ChatSession 聊天会话模型
type ChatSession struct {
	ID        uint          `gorm:"primarykey" json:"id"`
	UserID    uint          `json:"user_id"`
	Title     string        `json:"title"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
	Messages  []ChatMessage `gorm:"foreignKey:SessionID" json:"messages,omitempty"`
}

// ChatMessage 聊天消息模型
type ChatMessage struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	SessionID uint      `json:"session_id"`
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateChatSessionRequest 创建聊天会话请求
type CreateChatSessionRequest struct {
	Title string `json:"title,omitempty"`
}

// UpdateChatSessionRequest 更新聊天会话请求
type UpdateChatSessionRequest struct {
	Title string `json:"title" binding:"required"`
}

// ChatSessionListResponse 聊天会话列表响应
type ChatSessionListResponse struct {
	ID        uint      `json:"id"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ChatMessageResponse 聊天消息响应
type ChatMessageResponse struct {
	ID        uint      `json:"id"`
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}
