package api

import (
	"ainotes/internal/service"
	"ainotes/pkg/middleware"
	"net/http"

	"github.com/gin-gonic/gin"
)

// UploadHandler 文件上传处理器
type UploadHandler struct {
	uploadService *service.UploadService
}

// NewUploadHandler 创建文件上传处理器实例
func NewUploadHandler(uploadService *service.UploadService) *UploadHandler {
	return &UploadHandler{
		uploadService: uploadService,
	}
}

// UploadImage 上传图片
func (h *UploadHandler) UploadImage(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未授权"})
		return
	}

	// 获取上传的文件
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "获取文件失败"})
		return
	}

	// 上传文件
	filepath, err := h.uploadService.UploadImage(file, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 构建文件URL
	fileURL := "/uploads/" + filepath[len("uploads/"):]

	c.JSON(http.StatusOK, gin.H{
		"message": "上传成功",
		"data": gin.H{
			"url": fileURL,
		},
	})
}

// UploadAudio 上传音频文件
func (h *UploadHandler) UploadAudio(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未授权"})
		return
	}

	// 获取上传的文件
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "获取文件失败"})
		return
	}

	// 上传音频文件
	filepath, err := h.uploadService.UploadAudio(file, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 构建文件URL
	fileURL := filepath

	c.JSON(http.StatusOK, gin.H{
		"message": "上传成功",
		"data": gin.H{
			"url": fileURL,
		},
	})
}
