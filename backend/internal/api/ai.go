package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"ainotes/internal/service"
	"ainotes/pkg/middleware"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// AIHandler AI处理器
type AIHandler struct {
	aiService          *service.AIService
	ragService         *service.RAGService
	chatSessionService *service.ChatSessionService
	noteService        *service.NoteService
	upgrader           websocket.Upgrader
}

// NewAIHandler 创建AI处理器实例
func NewAIHandler(aiService *service.AIService, ragService *service.RAGService, chatSessionService *service.ChatSessionService, noteService *service.NoteService) *AIHandler {
	return &AIHandler{
		aiService:          aiService,
		ragService:         ragService,
		chatSessionService: chatSessionService,
		noteService:        noteService,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // 允许所有来源，生产环境中应该更严格
			},
		},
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
		Content string `json:"content"`
		NoteID  uint   `json:"note_id"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}

	var summary string
	var err error

	// 如果提供了noteId，使用笔记服务生成摘要
	if req.NoteID > 0 {
		summary, err = h.noteService.GetNoteSummary(userID, req.NoteID)
	} else if req.Content != "" {
		// 如果提供了content，使用AI服务直接生成摘要
		summary, err = h.aiService.GenerateSummary(req.Content)
	} else {
		c.JSON(http.StatusBadRequest, gin.H{"error": "必须提供content或note_id"})
		return
	}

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

// GetNoteSummary 获取笔记摘要
func (h *AIHandler) GetNoteSummary(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未授权"})
		return
	}

	noteID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的笔记ID"})
		return
	}

	summary, err := h.noteService.GetNoteSummary(userID, uint(noteID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取摘要失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "获取摘要成功",
		"data": gin.H{
			"summary": summary,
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
		SessionID *uint                 `json:"session_id,omitempty"`
		Messages  []service.ChatMessage `json:"messages" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}
	if len(req.Messages) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "消息不能为空"})
		return
	}

	// 获取或创建会话
	session, err := h.chatSessionService.GetOrCreateSession(userID, req.SessionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取会话失败: " + err.Error()})
		return
	}

	userMsg := req.Messages[len(req.Messages)-1].Content

	// 检查是否需要生成会话标题（当标题为空且这是第一条消息时）
	if session.Title == "" {
		// 检查这是否是会话中的第一条消息
		messageCount, err := h.chatSessionService.GetSessionMessageCount(session.ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "检查消息数量失败: " + err.Error()})
			return
		}

		// 如果这是第一条消息，生成标题
		if messageCount == 0 {
			title, err := h.aiService.GenerateSessionTitle(userMsg)
			if err != nil {
				// 如果生成标题失败，使用默认标题
				title = "新对话"
			}

			// 更新会话标题
			if err := h.chatSessionService.UpdateSessionTitle(userID, session.ID, title); err != nil {
				// 如果更新失败，继续处理，不影响聊天功能
				fmt.Printf("更新会话标题失败: %v\n", err)
			} else {
				// 更新本地session对象的标题
				session.Title = title
			}
		}
	}

	// 保存用户消息
	if err := h.chatSessionService.SaveMessage(session.ID, "user", userMsg); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存消息失败: " + err.Error()})
		return
	}

	// 使用RAG服务进行智能回答
	aiResponse, err := h.aiService.ChatWithIntent(userID, userMsg, h.ragService)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 保存AI回复
	if err := h.chatSessionService.SaveMessage(session.ID, "assistant", aiResponse); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存AI回复失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "AI回复成功",
		"data": gin.H{
			"content":       aiResponse,
			"session_id":    session.ID,
			"session_title": session.Title,
			"title_updated": session.Title != "", // 标记标题是否已更新
		},
	})
}

// ChatStream AI聊天流式输出
func (h *AIHandler) ChatStream(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未授权"})
		return
	}

	var req struct {
		SessionID *uint                 `json:"session_id,omitempty"`
		Messages  []service.ChatMessage `json:"messages" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}
	if len(req.Messages) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "消息不能为空"})
		return
	}

	// 获取或创建会话
	session, err := h.chatSessionService.GetOrCreateSession(userID, req.SessionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取会话失败: " + err.Error()})
		return
	}

	userMsg := req.Messages[len(req.Messages)-1].Content

	// 检查是否需要生成会话标题（当标题为空且这是第一条消息时）
	if session.Title == "" {
		// 检查这是否是会话中的第一条消息
		messageCount, err := h.chatSessionService.GetSessionMessageCount(session.ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "检查消息数量失败: " + err.Error()})
			return
		}

		// 如果这是第一条消息，生成标题
		if messageCount == 0 {
			title, err := h.aiService.GenerateSessionTitle(userMsg)
			if err != nil {
				// 如果生成标题失败，使用默认标题
				title = "新对话"
			}

			// 更新会话标题
			if err := h.chatSessionService.UpdateSessionTitle(userID, session.ID, title); err != nil {
				// 如果更新失败，继续处理，不影响聊天功能
				fmt.Printf("更新会话标题失败: %v\n", err)
			} else {
				// 更新本地session对象的标题
				session.Title = title
			}
		}
	}

	// 保存用户消息
	if err := h.chatSessionService.SaveMessage(session.ID, "user", userMsg); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存消息失败: " + err.Error()})
		return
	}

	// 设置SSE响应头
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Access-Control-Allow-Origin", "*")
	c.Header("Access-Control-Allow-Headers", "Cache-Control")

	// 创建响应通道
	responseChan := make(chan string)
	errorChan := make(chan error)

	// 在goroutine中处理AI流式响应
	go func() {
		// 使用新的专用大模型流式调用方法
		h.aiService.ChatStreamWithIntent(userID, userMsg, h.ragService, responseChan, errorChan)
	}()

	// 用于收集完整的AI回复
	var fullResponse strings.Builder

	// 发送流式响应
	c.Stream(func(w io.Writer) bool {
		select {
		case chunk := <-responseChan:
			// 发送数据块
			data := fmt.Sprintf("data: %s\n\n", jsonEscape(chunk))
			w.Write([]byte(data))
			if flusher, ok := w.(http.Flusher); ok {
				flusher.Flush()
			}
			// 收集完整回复
			fullResponse.WriteString(chunk)
			// 添加小延迟确保前端能接收到数据
			time.Sleep(10 * time.Millisecond)
			return true
		case err := <-errorChan:
			// 发送错误信息
			if err != nil {
				errorData := fmt.Sprintf("data: [ERROR]%s\n\n", jsonEscape(err.Error()))
				w.Write([]byte(errorData))
			} else {
				errorData := "data: [ERROR]未知错误\n\n"
				w.Write([]byte(errorData))
			}
			if flusher, ok := w.(http.Flusher); ok {
				flusher.Flush()
			}
			return false
		case <-time.After(30 * time.Second):
			// 超时处理
			timeoutData := "data: [TIMEOUT]请求超时\n\n"
			w.Write([]byte(timeoutData))
			if flusher, ok := w.(http.Flusher); ok {
				flusher.Flush()
			}
			return false
		}
	})

	// 流式输出完成后，保存AI回复
	if fullResponse.Len() > 0 {
		go func() {
			h.chatSessionService.SaveMessage(session.ID, "assistant", fullResponse.String())
		}()
	}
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

// OCR 图片文字识别
func (h *AIHandler) OCR(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未授权"})
		return
	}

	var req struct {
		ImageBase64 string `json:"image_base64" binding:"required"`
		ImageFormat string `json:"image_format" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}

	// 验证图片格式
	validFormats := map[string]bool{
		"jpeg": true,
		"jpg":  true,
		"png":  true,
		"webp": true,
	}
	if !validFormats[req.ImageFormat] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不支持的图片格式"})
		return
	}

	text, err := h.aiService.OCR(req.ImageBase64, req.ImageFormat)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "文字识别失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "文字识别成功",
		"data": gin.H{
			"text": text,
		},
	})
}

// SpeechToText 语音转文字
func (h *AIHandler) SpeechToText(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未授权"})
		return
	}

	var req struct {
		AudioURL string `json:"audio_url"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}

	if req.AudioURL == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "音频文件URL不能为空"})
		return
	}

	// 调用AI服务进行语音转文字
	text, err := h.aiService.SpeechToText(req.AudioURL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "语音转文字失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "语音转文字成功",
		"data": gin.H{
			"text": text,
		},
	})
}

// jsonEscape 转义JSON字符串
func jsonEscape(s string) string {
	escaped, _ := json.Marshal(s)
	return string(escaped[1 : len(escaped)-1]) // 移除首尾的引号
}

// ChatStreamWebSocket WebSocket聊天流式输出
func (h *AIHandler) ChatStreamWebSocket(c *gin.Context) {
	// 从查询参数获取token
	token := c.Query("token")
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未提供token"})
		return
	}

	// 验证token
	userID, err := middleware.ValidateToken(token)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "token无效"})
		return
	}

	// 升级HTTP连接为WebSocket
	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		fmt.Printf("WebSocket升级失败: %v\n", err)
		return
	}
	defer conn.Close()

	// 读取客户端消息
	_, message, err := conn.ReadMessage()
	if err != nil {
		fmt.Printf("读取WebSocket消息失败: %v\n", err)
		return
	}

	// 解析消息
	var req struct {
		SessionID *uint                 `json:"session_id,omitempty"`
		Messages  []service.ChatMessage `json:"messages"`
	}
	if err := json.Unmarshal(message, &req); err != nil {
		conn.WriteMessage(websocket.TextMessage, []byte("[ERROR]消息格式错误"))
		return
	}

	if len(req.Messages) == 0 {
		conn.WriteMessage(websocket.TextMessage, []byte("[ERROR]消息不能为空"))
		return
	}

	// 获取或创建会话
	session, err := h.chatSessionService.GetOrCreateSession(userID, req.SessionID)
	if err != nil {
		conn.WriteMessage(websocket.TextMessage, []byte("[ERROR]获取会话失败"))
		return
	}

	userMsg := req.Messages[len(req.Messages)-1].Content

	// 检查是否需要生成会话标题（当标题为空且这是第一条消息时）
	if session.Title == "" {
		// 检查这是否是会话中的第一条消息
		messageCount, err := h.chatSessionService.GetSessionMessageCount(session.ID)
		if err != nil {
			conn.WriteMessage(websocket.TextMessage, []byte("[ERROR]检查消息数量失败"))
			return
		}

		// 如果这是第一条消息，生成标题
		if messageCount == 0 {
			title, err := h.aiService.GenerateSessionTitle(userMsg)
			if err != nil {
				// 如果生成标题失败，使用默认标题
				title = "新对话"
			}

			// 更新会话标题
			if err := h.chatSessionService.UpdateSessionTitle(userID, session.ID, title); err != nil {
				// 如果更新失败，继续处理，不影响聊天功能
				fmt.Printf("更新会话标题失败: %v\n", err)
			} else {
				// 更新本地session对象的标题
				session.Title = title
			}
		}
	}

	// 保存用户消息
	if err := h.chatSessionService.SaveMessage(session.ID, "user", userMsg); err != nil {
		conn.WriteMessage(websocket.TextMessage, []byte("[ERROR]保存消息失败"))
		return
	}

	// 创建响应通道
	responseChan := make(chan string)
	errorChan := make(chan error)

	// 在goroutine中处理AI流式响应
	go func() {
		// 使用新的专用大模型流式调用方法
		h.aiService.ChatStreamWithIntent(userID, userMsg, h.ragService, responseChan, errorChan)
	}()

	// 用于收集完整的AI回复
	var fullResponse strings.Builder

	// 发送流式响应
	for {
		select {
		case chunk := <-responseChan:
			// 检查是否是完成信号
			if chunk == "[DONE]" {
				// 流式输出完成，保存AI回复
				if fullResponse.Len() > 0 {
					go func() {
						h.chatSessionService.SaveMessage(session.ID, "assistant", fullResponse.String())
					}()
				}
				// 向客户端发送完成信号
				conn.WriteMessage(websocket.TextMessage, []byte("[DONE]"))
				return
			}

			// 发送数据块，添加重试机制
			var sendErr error
			for retry := 0; retry < 3; retry++ {
				sendErr = conn.WriteMessage(websocket.TextMessage, []byte(chunk))
				if sendErr == nil {
					break
				}
				// 重试前等待一小段时间
				time.Sleep(50 * time.Millisecond)
			}
			if sendErr != nil {
				fmt.Printf("发送WebSocket消息失败，已重试3次: %v\n", sendErr)
				return
			}

			// 收集完整回复
			fullResponse.WriteString(chunk)
			// 增加延迟确保前端能接收到数据
			time.Sleep(20 * time.Millisecond)
		case err := <-errorChan:
			// 发送错误信息
			if err != nil {
				errorMsg := fmt.Sprintf("[ERROR]%s", err.Error())
				conn.WriteMessage(websocket.TextMessage, []byte(errorMsg))
			} else {
				conn.WriteMessage(websocket.TextMessage, []byte("[ERROR]未知错误"))
			}
			return
		case <-time.After(30 * time.Second):
			// 超时处理
			conn.WriteMessage(websocket.TextMessage, []byte("[TIMEOUT]请求超时"))
			return
		}
	}
}
