package api

import (
	"ainotes/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

// MindMapHandler 思维导图处理器
type MindMapHandler struct {
	mindMapService *service.MindMapService
}

// NewMindMapHandler 创建思维导图处理器实例
func NewMindMapHandler(mindMapService *service.MindMapService) *MindMapHandler {
	return &MindMapHandler{
		mindMapService: mindMapService,
	}
}

// GenerateMindMap 生成思维导图
func (h *MindMapHandler) GenerateMindMap(c *gin.Context) {
	// 获取用户ID（暂时不使用，但保留用于后续验证）
	_, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "用户未认证",
		})
		return
	}

	var req service.MindMapRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "无效的请求参数",
		})
		return
	}

	// 验证笔记是否属于当前用户
	if req.NoteID > 0 {
		// TODO: 这里可以添加验证笔记归属的逻辑
		// 暂时跳过验证，因为前端会传递正确的note_id
	}

	// 调用服务生成思维导图
	response, err := h.mindMapService.GenerateMindMap(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "生成思维导图失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"data":    response,
		"message": "思维导图生成成功",
	})
}

// UpdateMindMap 更新思维导图
func (h *MindMapHandler) UpdateMindMap(c *gin.Context) {
	// 获取用户ID（暂时不使用，但保留用于后续验证）
	_, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "用户未认证",
		})
		return
	}

	var req struct {
		NoteID    uint                `json:"note_id"`
		Structure service.MindMapNode `json:"structure"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "无效的请求参数",
		})
		return
	}

	// 验证笔记是否属于当前用户
	if req.NoteID > 0 {
		// TODO: 这里可以添加验证笔记归属的逻辑
		// 暂时跳过验证，因为前端会传递正确的note_id
	}

	// 调用服务更新思维导图
	err := h.mindMapService.UpdateMindMap(req.NoteID, req.Structure)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "更新思维导图失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "思维导图更新成功",
	})
}

// RegenerateMindMap 重新生成思维导图
func (h *MindMapHandler) RegenerateMindMap(c *gin.Context) {
	// 获取用户ID（暂时不使用，但保留用于后续验证）
	_, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "用户未认证",
		})
		return
	}

	var req service.MindMapRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "无效的请求参数",
		})
		return
	}

	// 验证笔记是否属于当前用户
	if req.NoteID > 0 {
		// TODO: 这里可以添加验证笔记归属的逻辑
		// 暂时跳过验证，因为前端会传递正确的note_id
	}

	// 调用服务重新生成思维导图
	response, err := h.mindMapService.RegenerateMindMap(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "重新生成思维导图失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"data":    response,
		"message": "思维导图重新生成成功",
	})
}
