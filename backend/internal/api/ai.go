package api

import (
	"net/http"

	"ainotes/internal/service"
	"ainotes/pkg/middleware"

	"github.com/gin-gonic/gin"
)

// AIHandler AI处理器
type AIHandler struct {
	aiService *service.AIService
}

// NewAIHandler 创建AI处理器实例
func NewAIHandler(aiService *service.AIService) *AIHandler {
	return &AIHandler{
		aiService: aiService,
	}
}

// GenerateSummary 生成笔记摘要
func (h *AIHandler) GenerateSummary(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未授权"})
		return
	}

	var req struct {
		Content string `json:"content" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}

	summary, err := h.aiService.GenerateSummary(req.Content)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "生成摘要失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "生成摘要成功",
		"data": gin.H{
			"summary": summary,
		},
	})
}

// GenerateTags 生成笔记标签
func (h *AIHandler) GenerateTags(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未授权"})
		return
	}

	var req struct {
		Title   string `json:"title" binding:"required"`
		Content string `json:"content" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}

	tags, err := h.aiService.GenerateTags(req.Title, req.Content)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "生成标签失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "生成标签成功",
		"data": gin.H{
			"tags": tags,
		},
	})
}

// Chat AI聊天
func (h *AIHandler) Chat(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未授权"})
		return
	}

	var req struct {
		Messages []service.ChatMessage `json:"messages" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}

	// 添加系统消息
	messages := []service.ChatMessage{
		{
			Role:    "system",
			Content: "你是一个专业的AI助手，可以帮助用户回答问题、提供建议和解决问题。请用简洁、专业的语言回答。",
		},
	}
	messages = append(messages, req.Messages...)

	response, err := h.aiService.Chat(messages)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "AI聊天失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "AI回复成功",
		"data": gin.H{
			"content": response,
		},
	})
}

// Polish 润色文本
func (h *AIHandler) Polish(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未授权"})
		return
	}

	var req struct {
		Content string `json:"content" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}

	polished, err := h.aiService.Polish(req.Content)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "润色文本失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "润色成功",
		"data": gin.H{
			"content": polished,
		},
	})
}
