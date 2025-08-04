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

func NewTTSHandler(noteService *service.NoteService) *TTSHandler {
	return &TTSHandler{
		ttsService:  &service.TTSService{},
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
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "音色不能为空",
		})
		return
	}

	// 获取当前用户ID
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "用户未登录",
		})
		return
	}

	// 获取笔记内容
	note, err := h.noteService.GetNoteByID(userID.(uint), uint(noteID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "笔记不存在",
		})
		return
	}

	// 构建要转换的文本（标题 + 内容）
	text := note.Title
	if note.Content != "" {
		if text != "" {
			text += "。"
		}
		text += note.Content
	}

	if text == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "笔记内容为空，无法生成语音",
		})
		return
	}

	// 生成语音文件
	audioPath, err := h.ttsService.GenerateSpeech(text, voice)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "生成语音失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"audio_path": audioPath,
			"text":       text,
			"voice":      voice,
		},
	})
}
