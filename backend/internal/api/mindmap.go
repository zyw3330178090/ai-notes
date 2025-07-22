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
	var req service.MindMapRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "无效的请求参数",
		})
		return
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
