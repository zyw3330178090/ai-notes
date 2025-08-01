package api

import (
	"ainotes/internal/service"
	"ainotes/pkg/middleware"
	"net/http"
	"strconv"

	"ainotes/internal/model"

	"errors"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// NoteHandler 笔记处理器
type NoteHandler struct {
	noteService *service.NoteService
}

// NewNoteHandler 创建笔记处理器实例
func NewNoteHandler(noteService *service.NoteService) *NoteHandler {
	return &NoteHandler{noteService: noteService}
}

// CreateNote 创建笔记
func (h *NoteHandler) CreateNote(c *gin.Context) {
	var req service.CreateNoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数"})
		return
	}

	userID := middleware.GetUserID(c)
	note, err := h.noteService.CreateNote(userID, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "创建成功",
		"data":    note,
	})
}

// CreateNoteFromURL 从URL创建笔记
func (h *NoteHandler) CreateNoteFromURL(c *gin.Context) {
	var req service.CreateNoteFromURLRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数"})
		return
	}

	userID := middleware.GetUserID(c)
	note, err := h.noteService.CreateNoteFromURL(userID, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "创建成功",
		"data":    note,
	})
}

// FetchContentFromURL 从URL获取内容（不保存到数据库）
func (h *NoteHandler) FetchContentFromURL(c *gin.Context) {
	var req service.CreateNoteFromURLRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数"})
		return
	}

	content, err := h.noteService.FetchContentFromURL(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "获取成功",
		"data":    content,
	})
}

// GetNotes 获取笔记列表
func (h *NoteHandler) GetNotes(c *gin.Context) {
	userID := middleware.GetUserID(c)

	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	// 获取分类ID
	var categoryID *uint
	if categoryIDStr := c.Query("category_id"); categoryIDStr != "" {
		if id, err := strconv.ParseUint(categoryIDStr, 10, 32); err == nil {
			temp := uint(id)
			categoryID = &temp
		}
	}

	// 获取搜索关键词
	keyword := c.Query("keyword")

	var notes []model.Note
	var total int64
	var err error

	// 如果有搜索关键词，使用新的搜索方法（支持分类+全文搜索）
	if keyword != "" {
		notes, total, err = h.noteService.SearchNotes(userID, keyword, categoryID, page, pageSize)
	} else {
		// 没有搜索关键词，使用原有的分类筛选方法
		notes, total, err = h.noteService.GetNotes(userID, categoryID, page, pageSize)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取笔记列表失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"notes": notes,
			"total": total,
			"page":  page,
		},
	})
}

// GetNoteByID 获取笔记详情
func (h *NoteHandler) GetNoteByID(c *gin.Context) {
	userID := middleware.GetUserID(c)
	noteID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的笔记ID"})
		return
	}

	note, err := h.noteService.GetNoteByID(userID, uint(noteID))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": note})
}

// UpdateNote 更新笔记
func (h *NoteHandler) UpdateNote(c *gin.Context) {
	userID := middleware.GetUserID(c)
	noteID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的笔记ID"})
		return
	}

	var req service.UpdateNoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数"})
		return
	}

	if err := h.noteService.UpdateNote(userID, uint(noteID), &req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "更新成功"})
}

// DeleteNote 删除笔记
func (h *NoteHandler) DeleteNote(c *gin.Context) {
	userID := middleware.GetUserID(c)
	noteID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的笔记ID"})
		return
	}

	if err := h.noteService.DeleteNote(userID, uint(noteID)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

// GetDeletedNotes 获取已删除的笔记列表
func (h *NoteHandler) GetDeletedNotes(c *gin.Context) {
	userID := middleware.GetUserID(c)

	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	notes, total, err := h.noteService.GetDeletedNotes(userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取已删除笔记列表失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"notes": notes,
			"total": total,
			"page":  page,
		},
	})
}

// RestoreNote 恢复笔记
func (h *NoteHandler) RestoreNote(c *gin.Context) {
	userID := middleware.GetUserID(c)
	noteID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的笔记ID"})
		return
	}

	if err := h.noteService.RestoreNote(userID, uint(noteID)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "恢复成功"})
}

// PermanentlyDeleteNote 彻底删除笔记
func (h *NoteHandler) PermanentlyDeleteNote(c *gin.Context) {
	userID := middleware.GetUserID(c)
	noteID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的笔记ID"})
		return
	}

	if err := h.noteService.PermanentlyDeleteNote(userID, uint(noteID)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "彻底删除成功"})
}

// BatchRestoreNotes 批量恢复笔记
func (h *NoteHandler) BatchRestoreNotes(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req struct {
		NoteIDs []uint `json:"note_ids" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数"})
		return
	}

	if err := h.noteService.BatchRestoreNotes(userID, req.NoteIDs); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "批量恢复成功"})
}

// BatchPermanentlyDeleteNotes 批量彻底删除笔记
func (h *NoteHandler) BatchPermanentlyDeleteNotes(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req struct {
		NoteIDs []uint `json:"note_ids" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数"})
		return
	}

	if err := h.noteService.BatchPermanentlyDeleteNotes(userID, req.NoteIDs); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "批量彻底删除成功"})
}

// GetNoteVectorStatus 获取笔记向量状态
func (h *NoteHandler) GetNoteVectorStatus(c *gin.Context) {
	noteIDStr := c.Param("id")
	noteID, err := strconv.ParseUint(noteIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的笔记ID"})
		return
	}

	userID := middleware.GetUserID(c)

	// 获取笔记向量状态
	status, err := h.noteService.GetNoteVectorStatus(userID, uint(noteID))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "笔记不存在"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "查询成功",
		"data":    status,
	})
}

// GetVectorQueueStatus 获取向量处理队列状态
func (h *NoteHandler) GetVectorQueueStatus(c *gin.Context) {
	status := h.noteService.GetVectorQueueStatus()

	c.JSON(http.StatusOK, gin.H{
		"message": "查询成功",
		"data":    status,
	})
}
