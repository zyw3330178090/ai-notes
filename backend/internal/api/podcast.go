package api

import (
	"net/http"
	"strconv"

	"ainotes/internal/service"
	"ainotes/pkg/middleware"

	"github.com/gin-gonic/gin"
)

type PodcastHandler struct {
	podcastService *service.PodcastService
	noteService    *service.NoteService
}

func NewPodcastHandler(podcastService *service.PodcastService, noteService *service.NoteService) *PodcastHandler {
	return &PodcastHandler{
		podcastService: podcastService,
		noteService:    noteService,
	}
}

// GetPodcast 获取播客
func (h *PodcastHandler) GetPodcast(c *gin.Context) {
	noteIDStr := c.Param("noteId")
	voice := c.Query("voice")

	if voice == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "音色参数不能为空"})
		return
	}

	noteID, err := strconv.ParseUint(noteIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的笔记ID"})
		return
	}

	userID := middleware.GetUserID(c)

	// 验证笔记所有权
	_, err = h.noteService.GetNoteByID(userID, uint(noteID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "笔记不存在"})
		return
	}

	// 获取播客信息
	podcast, err := h.podcastService.GetPodcast(uint(noteID), voice)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "播客不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": podcast,
	})
}

// GetPodcasts 获取笔记的所有播客
func (h *PodcastHandler) GetPodcasts(c *gin.Context) {
	noteIDStr := c.Param("noteId")
	noteID, err := strconv.ParseUint(noteIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的笔记ID"})
		return
	}

	userID := middleware.GetUserID(c)

	// 验证笔记所有权
	_, err = h.noteService.GetNoteByID(userID, uint(noteID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "笔记不存在"})
		return
	}

	// 获取所有播客
	podcasts, err := h.podcastService.GetPodcastsByNoteID(uint(noteID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取播客失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": podcasts,
	})
}
