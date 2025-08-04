package api

import (
	"net/http"
	"strconv"

	"ainotes/internal/service"

	"github.com/gin-gonic/gin"
)

type TTSHandler struct {
	ttsService  *service.TTSService
	noteService *service.NoteService
}

func NewTTSHandler(ttsService *service.TTSService, noteService *service.NoteService) *TTSHandler {
	return &TTSHandler{
		ttsService:  ttsService,
		noteService: noteService,
	}
}

// GetVoices 获取可用的音色列表
func (h *TTSHandler) GetVoices(c *gin.Context) {
	voices, err := h.ttsService.GetVoices()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "获取音色列表失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": voices,
	})
}

// GenerateSpeech 生成语音文件
func (h *TTSHandler) GenerateSpeech(c *gin.Context) {
	// 获取笔记ID
	noteIDStr := c.PostForm("note_id")
	if noteIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "笔记ID不能为空",
		})
		return
	}

	noteID, err := strconv.ParseUint(noteIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "无效的笔记ID",
		})
		return
	}

	// 获取音色
	voice := c.PostForm("voice")
	if voice == "" {
		voice = "zh-CN-XiaoxiaoNeural" // 默认音色
	}

	// 获取当前用户ID
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "用户未登录",
		})
		return
	}

	// 尝试获取已有的播客
	podcastURL, err := h.noteService.GetPodcast(userID.(uint), uint(noteID), voice)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "获取播客失败: " + err.Error(),
		})
		return
	}

	// 如果播客URL为空，说明正在生成中
	if podcastURL == "" {
		c.JSON(http.StatusOK, gin.H{
			"data": gin.H{
				"status":  "generating",
				"message": "播客正在生成中，请稍后重试",
				"voice":   voice,
			},
		})
		return
	}

	// 返回已有的播客
	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"status":     "ready",
			"audio_path": podcastURL,
			"voice":      voice,
		},
	})
}
