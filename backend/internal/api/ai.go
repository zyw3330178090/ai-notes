package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"ainotes/internal/service"
	"ainotes/pkg/middleware"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// AIHandler AI处理器
type AIHandler struct {
	aiService  *service.AIService
	ragService *service.RAGService
	upgrader   websocket.Upgrader
}

// NewAIHandler 创建AI处理器实例
func NewAIHandler(aiService *service.AIService, ragService *service.RAGService) *AIHandler {
	return &AIHandler{
		aiService:  aiService,
		ragService: ragService,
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
		Content string `json:"content" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}

	summary, err := h.aiService.GenerateSummary(req.Content)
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

// Chat AI聊天
func (h *AIHandler) Chat(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未授权"})
		return
	}

	var req struct {
		Messages []service.ChatMessage `json:"messages" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}
	if len(req.Messages) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "消息不能为空"})
		return
	}
	userMsg := req.Messages[len(req.Messages)-1].Content
	// 使用RAG服务进行智能回答
	aiResponse, err := h.aiService.ChatWithIntent(userID, userMsg, h.ragService)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "AI回复成功",
		"data":    gin.H{"content": aiResponse},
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
		Messages []service.ChatMessage `json:"messages" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}
	if len(req.Messages) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "消息不能为空"})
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
		userMsg := req.Messages[len(req.Messages)-1].Content
		// 使用新的专用大模型流式调用方法
		h.aiService.ChatStreamWithIntent(userID, userMsg, h.ragService, responseChan, errorChan)
	}()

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
		Messages []service.ChatMessage `json:"messages"`
	}
	if err := json.Unmarshal(message, &req); err != nil {
		conn.WriteMessage(websocket.TextMessage, []byte("[ERROR]消息格式错误"))
		return
	}

	if len(req.Messages) == 0 {
		conn.WriteMessage(websocket.TextMessage, []byte("[ERROR]消息不能为空"))
		return
	}

	// 创建响应通道
	responseChan := make(chan string)
	errorChan := make(chan error)

	// 在goroutine中处理AI流式响应
	go func() {
		userMsg := req.Messages[len(req.Messages)-1].Content
		// 使用新的专用大模型流式调用方法
		h.aiService.ChatStreamWithIntent(userID, userMsg, h.ragService, responseChan, errorChan)
	}()

	// 发送流式响应
	for {
		select {
		case chunk := <-responseChan:
			// 发送数据块
			err := conn.WriteMessage(websocket.TextMessage, []byte(chunk))
			if err != nil {
				fmt.Printf("发送WebSocket消息失败: %v\n", err)
				return
			}
			// 添加小延迟确保前端能接收到数据
			time.Sleep(10 * time.Millisecond)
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
