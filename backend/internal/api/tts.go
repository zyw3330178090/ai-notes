package api

import (
	"net/http"
	"strconv"

	"ainotes/internal/service"
	"ainotes/pkg/middleware"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type TTSHandler struct {
	ttsService     *service.TTSService
	noteService    *service.NoteService
	podcastService *service.PodcastService
}

func NewTTSHandler(ttsService *service.TTSService, noteService *service.NoteService, podcastService *service.PodcastService) *TTSHandler {
	return &TTSHandler{
		ttsService:     ttsService,
		noteService:    noteService,
		podcastService: podcastService,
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

	// 尝试获取已有的播客
	podcast, err := h.podcastService.GetPodcast(uint(noteID), voice)
	if err != nil {
		// 如果播客不存在，先创建播客任务
		if err == gorm.ErrRecordNotFound {
			// 获取笔记信息
			note, err := h.noteService.GetNoteByID(middleware.GetUserID(c), uint(noteID))
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{
					"error": "笔记不存在",
				})
				return
			}

			// 创建播客任务
			if err := h.podcastService.CreatePodcastTask(uint(noteID), voice); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "创建播客任务失败: " + err.Error(),
				})
				return
			}

			// 将播客生成任务加入队列
			text := note.Title
			if note.Content != "" {
				if text != "" {
					text += "。"
				}
				text += note.Content
			}

			// 移除token限制检查，让服务层处理分段
			if text != "" {
				h.ttsService.QueuePodcastGeneration(uint(noteID), middleware.GetUserID(c), text, voice)
			}

			// 获取所有音色的状态
			statuses, err := h.podcastService.GetPodcastStatusesByNoteID(uint(noteID))
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "获取播客状态失败: " + err.Error(),
				})
				return
			}

			// 返回pending状态和所有音色状态
			c.JSON(http.StatusOK, gin.H{
				"data": gin.H{
					"status":   "pending",
					"message":  "播客任务已加入队列，请稍后重试",
					"voice":    voice,
					"statuses": statuses,
				},
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "获取播客失败: " + err.Error(),
		})
		return
	}

	// 获取所有音色的状态
	statuses, err := h.podcastService.GetPodcastStatusesByNoteID(uint(noteID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "获取播客状态失败: " + err.Error(),
		})
		return
	}

	// 根据播客状态返回响应
	switch podcast.Status {
	case "completed":
		c.JSON(http.StatusOK, gin.H{
			"data": gin.H{
				"status":     "ready",
				"audio_path": podcast.AudioPath,
				"voice":      voice,
				"statuses":   statuses,
			},
		})
	case "processing":
		c.JSON(http.StatusOK, gin.H{
			"data": gin.H{
				"status":   "generating",
				"message":  "播客正在生成中，请稍后重试",
				"voice":    voice,
				"statuses": statuses,
			},
		})
	case "failed":
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "播客生成失败",
		})
	default:
		c.JSON(http.StatusOK, gin.H{
			"data": gin.H{
				"status":   "pending",
				"message":  "播客任务已加入队列，请稍后重试",
				"voice":    voice,
				"statuses": statuses,
			},
		})
	}
}

// GetPodcastStatuses 获取笔记的所有音色播客状态
func (h *TTSHandler) GetPodcastStatuses(c *gin.Context) {
	// 获取笔记ID
	noteIDStr := c.Param("noteId")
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

	// 获取所有音色的状态
	statuses, err := h.podcastService.GetPodcastStatusesByNoteID(uint(noteID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "获取播客状态失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"statuses": statuses,
		},
	})
}
