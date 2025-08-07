package api

import (
	"ainotes/internal/service"
	"ainotes/pkg/middleware"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// RAGHandler RAG处理器
type RAGHandler struct {
	ragService *service.RAGService
}

// NewRAGHandler 创建RAG处理器实例
func NewRAGHandler(ragService *service.RAGService) *RAGHandler {
	return &RAGHandler{ragService: ragService}
}

// RAGQueryRequest RAG查询请求
type RAGQueryRequest struct {
	Question string `json:"question" binding:"required"`
}

// RAGQuery RAG查询
func (h *RAGHandler) RAGQuery(c *gin.Context) {
	var req RAGQueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数"})
		return
	}

	userID := middleware.GetUserID(c)
	response, err := h.ragService.RAGQuery(userID, req.Question)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "查询成功",
		"data":    response,
	})
}

// UpdateNoteVectors 更新笔记向量
func (h *RAGHandler) UpdateNoteVectors(c *gin.Context) {
	noteIDStr := c.Param("id")
	noteID, err := strconv.ParseUint(noteIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的笔记ID"})
		return
	}

	_ = middleware.GetUserID(c) // 获取用户ID用于日志记录

	// 验证笔记所有权
	// 这里可以添加笔记所有权验证逻辑

	err = h.ragService.UpdateNoteVectors(uint(noteID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "向量更新成功",
	})
}

// BatchUpdateVectors 批量更新向量
func (h *RAGHandler) BatchUpdateVectors(c *gin.Context) {
	userID := middleware.GetUserID(c)

	// 获取批量大小参数
	batchSizeStr := c.DefaultQuery("batch_size", "10")
	batchSize, err := strconv.Atoi(batchSizeStr)
	if err != nil {
		batchSize = 10
	}

	err = h.ragService.BatchUpdateVectors(userID, batchSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "批量向量更新成功",
	})
}

// UpdateMissingVectors 更新缺失向量的笔记
func (h *RAGHandler) UpdateMissingVectors(c *gin.Context) {
	userID := middleware.GetUserID(c)

	err := h.ragService.UpdateMissingVectors(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "缺失向量更新成功",
	})
}

// SearchNotes RAG搜索笔记
func (h *RAGHandler) SearchNotes(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "查询参数不能为空"})
		return
	}

	userID := middleware.GetUserID(c)

	// 获取限制参数
	limitStr := c.DefaultQuery("limit", "5")
	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		limit = 5
	}

	results, err := h.ragService.SearchNotes(userID, query, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "搜索成功",
		"data":    results,
	})
}
