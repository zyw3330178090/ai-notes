package api

import (
	"net/http"
	"strconv"

	"ainotes/internal/model"
	"ainotes/internal/service"
	"ainotes/pkg/middleware"

	"github.com/gin-gonic/gin"
)

// ChatSessionHandler 聊天会话处理器
type ChatSessionHandler struct {
	chatSessionService *service.ChatSessionService
}

// NewChatSessionHandler 创建聊天会话处理器实例
func NewChatSessionHandler(chatSessionService *service.ChatSessionService) *ChatSessionHandler {
	return &ChatSessionHandler{
		chatSessionService: chatSessionService,
	}
}

// GetUserSessions 获取用户的聊天会话列表
func (h *ChatSessionHandler) GetUserSessions(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未授权"})
		return
	}

	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	sessions, total, err := h.chatSessionService.GetUserSessions(userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取会话列表失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "获取会话列表成功",
		"data": gin.H{
			"sessions":  sessions,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		},
	})
}

// CreateSession 创建聊天会话
func (h *ChatSessionHandler) CreateSession(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未授权"})
		return
	}

	var req model.CreateChatSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}

	session, err := h.chatSessionService.CreateSession(userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建会话失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "创建会话成功",
		"data":    session,
	})
}

// GetSession 获取指定会话详情
func (h *ChatSessionHandler) GetSession(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未授权"})
		return
	}

	sessionID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "会话ID格式错误"})
		return
	}

	session, err := h.chatSessionService.GetSession(userID, uint(sessionID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "会话不存在: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "获取会话成功",
		"data":    session,
	})
}

// GetSessionMessages 获取会话消息历史
func (h *ChatSessionHandler) GetSessionMessages(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未授权"})
		return
	}

	sessionID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "会话ID格式错误"})
		return
	}

	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 50
	}

	messages, total, err := h.chatSessionService.GetSessionMessages(userID, uint(sessionID), page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取消息历史失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "获取消息历史成功",
		"data": gin.H{
			"messages":  messages,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		},
	})
}

// UpdateSessionTitle 更新会话标题
func (h *ChatSessionHandler) UpdateSessionTitle(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未授权"})
		return
	}

	sessionID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "会话ID格式错误"})
		return
	}

	var req model.UpdateChatSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}

	if err := h.chatSessionService.UpdateSessionTitle(userID, uint(sessionID), req.Title); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新会话标题失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "更新会话标题成功",
	})
}

// GetDefaultSession 获取默认会话
func (h *ChatSessionHandler) GetDefaultSession(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未授权"})
		return
	}

	session, err := h.chatSessionService.GetDefaultSession(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取默认会话失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "获取默认会话成功",
		"data":    session,
	})
}

// DeleteSession 删除会话
func (h *ChatSessionHandler) DeleteSession(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未授权"})
		return
	}

	sessionID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "会话ID格式错误"})
		return
	}

	if err := h.chatSessionService.DeleteSession(userID, uint(sessionID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除会话失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "删除会话成功",
	})
}
