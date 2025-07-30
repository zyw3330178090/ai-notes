package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"ainotes/internal/service"
	"ainotes/pkg/middleware"

	"github.com/gin-gonic/gin"
)

// AIHandler AI处理器
type AIHandler struct {
	aiService  *service.AIService
	ragService *service.RAGService
}

// NewAIHandler 创建AI处理器实例
func NewAIHandler(aiService *service.AIService, ragService *service.RAGService) *AIHandler {
	return &AIHandler{
		aiService:  aiService,
		ragService: ragService,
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
		// 根据意图分类处理
		userMsg := req.Messages[len(req.Messages)-1].Content
		intent, err := h.aiService.ClassifyIntent(userMsg)
		if err != nil {
			errorChan <- fmt.Errorf("意图分类失败: %v", err)
			return
		}

		var messages []service.ChatMessage
		switch intent {
		case "软件相关":
			sysPrompt := service.ChatMessage{
				Role: "system",
				Content: `你是一个专业的AI助手，专注于解答本软件的功能、使用方法、常见问题等。请用简洁、专业的语言回答用户关于软件的问题。
						本软件是一款AI智能笔记本，具备以下功能：
						1. 基本笔记管理：支持创建、编辑、删除、分类、检索笔记。
						2. AI摘要生成：可自动为笔记内容生成简明摘要。
						3. 思维导图：支持将笔记内容自动生成思维导图，帮助梳理知识结构。
						4. 内容采集：可采集微信公众号、哔哩哔哩、抖音等平台的链接内容，自动生成笔记。
						5. AI对话：可与AI助手进行自然语言交流，获取建议、知识问答等。
						6. 标签管理：自动为笔记生成标签，便于分类和检索。
						7. 用户管理：支持用户注册、登录、个人信息维护。
						8. 文件上传：支持图片、音频等文件上传和管理。
						9. 多端支持：前端为微信小程序，界面美观，操作便捷。
						10. 数据安全：后端采用MySQL数据库，保障数据安全和稳定。
						11. 权限管理：支持用户鉴权和数据隔离。
						12. 其他扩展功能：如音频笔记、内容润色、笔记分享等。
						前端有三大板块：笔记、AI助手、个人中心。
						笔记板块中有笔记分类（在页面上方有笔记分类栏，最右边加号可以新建分类，长按某个分类可以编辑或删除该分类，删除该分类时，可以选择删除该分类下的所有笔记或者把所有笔记移到其他分类，单机某个分类即可显示该分类的笔记）、
						笔记列表（每个笔记框有标题、内容前几行、右下角的最后修改时间、右上角垃圾箱图标删除笔记、点击笔记框即可进入笔记编辑页面）、
						笔记搜索框（在页面的上方，自动根据笔记标题或内容检索笔记）、
						笔记编辑（点击笔记页面的笔记列表的某个笔记即可进入编辑页面，编辑页面从上到下依次是笔记标题、笔记分类、笔记内容编辑界面、笔记标签、左下角取消按钮、右下角保存按钮，笔记编辑页面右下角还有+号，里面有生成摘要、思维导图、AI润色、拍照、图片、生成标签这些按钮）、
						新建笔记（右下角的+号，点击即可新建笔记）等功能。
						AI助手板块就是与AI对话，用户可以询问该产品的功能、使用方法等信息，可以检索笔记并生成内容，也可以和用户闲聊。
						个人中心板块中有用户信息、设置等功能。
						请根据用户问题，结合以上功能进行回答。要求：在需要的地方换行，保证格式清晰。`,
			}
			messages = []service.ChatMessage{sysPrompt, {Role: "user", Content: userMsg}}
		case "笔记检索":
			// 使用RAG服务进行笔记检索和回答
			if h.ragService != nil {
				ragResponse, err := h.ragService.RAGQuery(userID, userMsg)
				if err != nil {
					errorChan <- fmt.Errorf("笔记检索失败：%v", err)
					return
				}
				// 将RAG结果作为流式输出
				responseChan <- ragResponse.Answer
				// 发送完成信号
				responseChan <- "[DONE]"
				return
			} else {
				errorChan <- errors.New("笔记检索功能暂时不可用")
				return
			}
		case "聊天":
			sysPrompt := service.ChatMessage{
				Role:    "system",
				Content: "你是一个专业的AI助手，可以和用户进行自然聊天，回答各种问题。请用简洁、友好的语言回复。",
			}
			messages = []service.ChatMessage{sysPrompt, {Role: "user", Content: userMsg}}
		default:
			errorChan <- errors.New("很抱歉，未能识别您的问题类型")
			return
		}

		// 调用真正的流式聊天
		h.aiService.ChatStream(messages, responseChan, errorChan)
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

// jsonEscape 转义JSON字符串
func jsonEscape(s string) string {
	escaped, _ := json.Marshal(s)
	return string(escaped[1 : len(escaped)-1]) // 移除首尾的引号
}
