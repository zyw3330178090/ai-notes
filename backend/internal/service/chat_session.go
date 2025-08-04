package service

import (
	"fmt"
	"time"

	"ainotes/internal/model"
	"ainotes/pkg/database"

	"gorm.io/gorm"
)

// ChatSessionService 聊天会话服务
type ChatSessionService struct {
	db *gorm.DB
}

// NewChatSessionService 创建聊天会话服务实例
func NewChatSessionService() *ChatSessionService {
	return &ChatSessionService{
		db: database.DB,
	}
}

// CreateSession 创建聊天会话
func (s *ChatSessionService) CreateSession(userID uint, req *model.CreateChatSessionRequest) (*model.ChatSession, error) {
	session := &model.ChatSession{
		UserID: userID,
	}

	// 设置会话标题
	if req.Title != "" {
		session.Title = req.Title
	} else {
		// 初始标题为null，等待用户发送第一条消息后生成
		session.Title = ""
	}

	if err := s.db.Create(session).Error; err != nil {
		return nil, fmt.Errorf("创建会话失败: %v", err)
	}

	return session, nil
}

// GetUserSessions 获取用户的聊天会话列表
func (s *ChatSessionService) GetUserSessions(userID uint, page, pageSize int) ([]model.ChatSessionListResponse, int64, error) {
	var sessions []model.ChatSession
	var total int64

	// 获取总数
	if err := s.db.Model(&model.ChatSession{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("获取会话总数失败: %v", err)
	}

	// 获取会话列表
	offset := (page - 1) * pageSize
	if err := s.db.Where("user_id = ?", userID).
		Order("updated_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&sessions).Error; err != nil {
		return nil, 0, fmt.Errorf("获取会话列表失败: %v", err)
	}

	// 转换为响应格式
	var responses []model.ChatSessionListResponse
	for _, session := range sessions {
		response := model.ChatSessionListResponse{
			ID:        session.ID,
			Title:     session.Title,
			CreatedAt: session.CreatedAt,
			UpdatedAt: session.UpdatedAt,
		}
		responses = append(responses, response)
	}

	return responses, total, nil
}

// GetSession 获取指定会话详情
func (s *ChatSessionService) GetSession(userID, sessionID uint) (*model.ChatSession, error) {
	var session model.ChatSession
	if err := s.db.Where("id = ? AND user_id = ?", sessionID, userID).
		First(&session).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("会话不存在")
		}
		return nil, fmt.Errorf("获取会话失败: %v", err)
	}

	return &session, nil
}

// GetSessionMessages 获取会话消息历史
func (s *ChatSessionService) GetSessionMessages(userID, sessionID uint, page, pageSize int) ([]model.ChatMessageResponse, int64, error) {
	// 先验证会话是否属于该用户
	var session model.ChatSession
	if err := s.db.Where("id = ? AND user_id = ?", sessionID, userID).First(&session).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, 0, fmt.Errorf("会话不存在")
		}
		return nil, 0, fmt.Errorf("验证会话失败: %v", err)
	}

	var messages []model.ChatMessage
	var total int64

	// 获取消息总数
	if err := s.db.Model(&model.ChatMessage{}).Where("session_id = ?", sessionID).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("获取消息总数失败: %v", err)
	}

	// 获取消息列表（按时间正序）
	offset := (page - 1) * pageSize
	if err := s.db.Where("session_id = ?", sessionID).
		Order("created_at ASC").
		Offset(offset).
		Limit(pageSize).
		Find(&messages).Error; err != nil {
		return nil, 0, fmt.Errorf("获取消息列表失败: %v", err)
	}

	// 转换为响应格式
	var responses []model.ChatMessageResponse
	for _, msg := range messages {
		response := model.ChatMessageResponse{
			ID:        msg.ID,
			Role:      msg.Role,
			Content:   msg.Content,
			CreatedAt: msg.CreatedAt,
		}
		responses = append(responses, response)
	}

	return responses, total, nil
}

// SaveMessage 保存聊天消息
func (s *ChatSessionService) SaveMessage(sessionID uint, role, content string) error {
	message := &model.ChatMessage{
		SessionID: sessionID,
		Role:      role,
		Content:   content,
	}

	// 开启事务
	return s.db.Transaction(func(tx *gorm.DB) error {
		// 保存消息
		if err := tx.Create(message).Error; err != nil {
			return fmt.Errorf("保存消息失败: %v", err)
		}

		// 更新会话的更新时间
		if err := tx.Model(&model.ChatSession{}).
			Where("id = ?", sessionID).
			Update("updated_at", time.Now()).Error; err != nil {
			return fmt.Errorf("更新会话失败: %v", err)
		}

		return nil
	})
}

// UpdateSessionTitle 更新会话标题
func (s *ChatSessionService) UpdateSessionTitle(userID, sessionID uint, title string) error {
	if err := s.db.Model(&model.ChatSession{}).
		Where("id = ? AND user_id = ?", sessionID, userID).
		Update("title", title).Error; err != nil {
		return fmt.Errorf("更新会话标题失败: %v", err)
	}
	return nil
}

// DeleteSession 删除会话
func (s *ChatSessionService) DeleteSession(userID, sessionID uint) error {
	// 由于设置了外键级联删除，直接删除会话即可
	// 数据库会自动删除相关的消息
	result := s.db.Where("id = ? AND user_id = ?", sessionID, userID).Delete(&model.ChatSession{})
	if result.Error != nil {
		return fmt.Errorf("删除会话失败: %v", result.Error)
	}

	// 检查是否真的删除了记录
	if result.RowsAffected == 0 {
		return fmt.Errorf("会话不存在或无权限删除")
	}

	return nil
}

// GetOrCreateSession 获取或创建会话
func (s *ChatSessionService) GetOrCreateSession(userID uint, sessionID *uint) (*model.ChatSession, error) {
	// 如果指定了会话ID，直接获取
	if sessionID != nil {
		return s.GetSession(userID, *sessionID)
	}

	// 否则获取默认会话（最新的会话）
	return s.GetDefaultSession(userID)
}

// GetDefaultSession 获取用户的默认会话（最新的会话）
func (s *ChatSessionService) GetDefaultSession(userID uint) (*model.ChatSession, error) {
	var session model.ChatSession
	if err := s.db.Where("user_id = ?", userID).
		Order("updated_at DESC").
		First(&session).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			// 如果没有会话，创建一个默认会话
			req := &model.CreateChatSessionRequest{
				Title: "", // 默认会话标题也为空
			}
			return s.CreateSession(userID, req)
		}
		return nil, fmt.Errorf("获取默认会话失败: %v", err)
	}

	return &session, nil
}

// GetSessionMessageCount 获取会话消息数量
func (s *ChatSessionService) GetSessionMessageCount(sessionID uint) (int64, error) {
	var count int64
	if err := s.db.Model(&model.ChatMessage{}).Where("session_id = ?", sessionID).Count(&count).Error; err != nil {
		return 0, fmt.Errorf("获取会话消息数量失败: %v", err)
	}
	return count, nil
}

// GetSessionContext 获取会话上下文（用于AI聊天）
func (s *ChatSessionService) GetSessionContext(sessionID uint, limit int) ([]ChatMessage, error) {
	var messages []model.ChatMessage
	if err := s.db.Where("session_id = ?", sessionID).
		Order("created_at DESC").
		Limit(limit).
		Find(&messages).Error; err != nil {
		return nil, fmt.Errorf("获取会话上下文失败: %v", err)
	}

	// 转换为服务层消息格式
	var chatMessages []ChatMessage
	for i := len(messages) - 1; i >= 0; i-- { // 反转顺序，保持时间正序
		msg := messages[i]
		chatMessages = append(chatMessages, ChatMessage{
			Role:    msg.Role,
			Content: msg.Content,
		})
	}

	return chatMessages, nil
}
