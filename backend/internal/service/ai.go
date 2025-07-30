package service

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"ainotes/internal/config"
)

// AIService AI服务
type AIService struct {
	provider    string
	baseURL     string
	apiKey      string
	model       string
	maxTokens   int
	temperature float64
}

// NewAIService 创建AI服务实例
func NewAIService() *AIService {
	cfg := &config.Config.AI
	var service AIService

	fmt.Printf("当前AI提供商: %s\n", cfg.Provider)
	fmt.Printf("API密钥: %s\n", cfg.Aliyun.APIKey)
	fmt.Printf("Base URL: %s\n", cfg.Aliyun.BaseURL)
	fmt.Printf("模型: %s\n", cfg.Aliyun.Model)

	switch cfg.Provider {
	case "aliyun":
		service = AIService{
			provider:    "aliyun",
			baseURL:     cfg.Aliyun.BaseURL,
			apiKey:      cfg.Aliyun.APIKey,
			model:       cfg.Aliyun.Model,
			maxTokens:   cfg.Aliyun.MaxTokens,
			temperature: cfg.Aliyun.Temperature,
		}
	default: // 默认使用OpenAI
		service = AIService{
			provider:    "openai",
			baseURL:     cfg.OpenAI.BaseURL,
			apiKey:      cfg.OpenAI.APIKey,
			model:       cfg.OpenAI.Model,
			maxTokens:   cfg.OpenAI.MaxTokens,
			temperature: cfg.OpenAI.Temperature,
		}
	}

	fmt.Printf("服务配置: provider=%s, baseURL=%s, apiKey=%s, model=%s\n",
		service.provider, service.baseURL, service.apiKey, service.model)

	return &service
}

// ChatMessage 聊天消息
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatRequest 聊天请求
type ChatRequest struct {
	Model       string        `json:"model"`
	Messages    []ChatMessage `json:"messages"`
	Temperature float64       `json:"temperature"`
	MaxTokens   int           `json:"max_tokens"`
}

// ChatResponse 聊天响应
type ChatResponse struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	Choices []struct {
		Index   int `json:"index"`
		Message struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
}

// GenerateSummary 生成笔记摘要
func (s *AIService) GenerateSummary(content string) (string, error) {
	messages := []ChatMessage{
		{
			Role:    "system",
			Content: "你是一个专业的文本摘要助手。请为以下文本生成一个简短的摘要，突出重点内容。摘要应该简洁明了，不超过100个字。",
		},
		{
			Role:    "user",
			Content: content,
		},
	}

	response, err := s.chatCompletion(messages, 0.3, 150)
	if err != nil {
		return "", err
	}

	if len(response.Choices) == 0 {
		return "", errors.New("no summary generated")
	}

	return response.Choices[0].Message.Content, nil
}

// Chat AI聊天
func (s *AIService) Chat(messages []ChatMessage) (string, error) {
	response, err := s.chatCompletion(messages, 0.7, 2000)
	if err != nil {
		return "", err
	}

	if len(response.Choices) == 0 {
		return "", errors.New("no response generated")
	}

	return response.Choices[0].Message.Content, nil
}

// ClassifyIntent 用大模型分类用户意图
func (s *AIService) ClassifyIntent(userMessage string) (string, error) {
	messages := []ChatMessage{
		{
			Role: "system",
			Content: `你是一个分类助手，请判断用户输入属于以下哪一类，并只返回类别名称（软件相关、笔记检索、聊天），不要解释。
					分类说明：
					1. 软件产品相关：包括产品介绍、功能说明、使用方法、操作指引等。由于这是一个AI笔记软件产品，所以用户问的一些问题虽然带了笔记两个字，但有可能问的是软件的功能，例如“如何新建笔记？”、“怎么生成思维导图？”、“软件有什么功能？”、“如何采集公众号内容？”、“如何上传图片？”、“如何注册/登录？”、“如何分享笔记？”、“如何生成标签？”、“如何使用AI对话？”等。
					2. 笔记检索：用户希望基于自己所有笔记内容获取信息或总结。例如“帮我总结一下我的所有笔记”、“查找关于XX的笔记”、“我的笔记里有哪些关于AI的内容？”。
					3. 聊天：与AI进行闲聊、问答、情感交流等，与软件和笔记无关。
					请根据用户输入，严格按照上述分类，只返回类别名称：软件相关、笔记检索、聊天。`,
		},
		{
			Role:    "user",
			Content: userMessage,
		},
	}
	response, err := s.chatCompletion(messages, 0.0, 10)
	if err != nil {
		return "", err
	}
	if len(response.Choices) == 0 {
		return "", errors.New("分类失败")
	}
	return response.Choices[0].Message.Content, nil
}

// ChatWithIntent 根据意图分类分流处理AI聊天
func (s *AIService) ChatWithIntent(userID uint, userMsg string, ragService *RAGService) (string, error) {
	intent, err := s.ClassifyIntent(userMsg)
	if err != nil {
		return "", errors.New("意图分类失败: " + err.Error())
	}
	fmt.Printf("用户意图分类结果: %s\n", intent)
	switch intent {
	case "软件相关":
		sysPrompt := ChatMessage{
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
		messages := []ChatMessage{sysPrompt, {Role: "user", Content: userMsg}}
		return s.Chat(messages)
	case "笔记检索":
		// 使用RAG服务进行笔记检索和回答
		if ragService != nil {
			ragResponse, err := ragService.RAGQuery(userID, userMsg)
			if err != nil {
				return fmt.Sprintf("笔记检索失败：%v", err), nil
			}
			return ragResponse.Answer, nil
		} else {
			return "抱歉，笔记检索功能暂时不可用。", nil
		}
	case "聊天":
		sysPrompt := ChatMessage{
			Role:    "system",
			Content: "你是一个专业的AI助手，可以和用户进行自然聊天，回答各种问题。请用简洁、友好的语言回复。用户问你是谁，你不要回答自己是通义千问，而是用户的AI小助手。",
		}
		messages := []ChatMessage{sysPrompt, {Role: "user", Content: userMsg}}
		return s.Chat(messages)
	default:
		return "很抱歉，未能识别您的问题类型。", nil
	}
}

// Polish 润色文本
func (s *AIService) Polish(content string) (string, error) {
	messages := []ChatMessage{
		{
			Role:    "system",
			Content: "你是一个专业的文字润色助手。请对输入的文本进行优化，遵循以下原则：\n1. 保持原文的核心意思和专业术语不变\n2. 改善语言表达的准确性和专业性\n3. 提高文字的可读性和流畅度\n4. 保持语言风格的一致性\n5. 纠正不恰当的表达\n6. 不要包含任何其他与原文不相关的话。比如‘润色后的内容如下’‘如果有其他需要’等等这些。\n7. 不要删除原文原有的一些信息，比如使用冒号表示的作者、来源、时间等信息，这些信息最好不要修改，用原文显示。",
		},
		{
			Role:    "user",
			Content: content,
		},
	}

	response, err := s.chatCompletion(messages, 0.7, 1000)
	if err != nil {
		return "", err
	}

	if len(response.Choices) == 0 {
		return "", errors.New("no polished text generated")
	}

	return response.Choices[0].Message.Content, nil
}

// chatCompletion 调用AI聊天接口
func (s *AIService) chatCompletion(messages []ChatMessage, temperature float64, maxTokens int) (*ChatResponse, error) {
	startTime := time.Now()
	fmt.Printf("开始调用AI API, 时间: %v\n", startTime.Format("15:04:05.000"))

	// 检查API密钥是否配置
	if s.apiKey == "" {
		return nil, errors.New("API密钥未配置")
	}

	var requestBody interface{}
	if s.provider == "aliyun" {
		// 阿里云DashScope格式
		requestBody = map[string]interface{}{
			"model": s.model,
			"input": map[string]interface{}{
				"messages": messages,
			},
			"parameters": map[string]interface{}{
				"temperature": temperature,
				"max_tokens":  maxTokens,
			},
		}
	} else {
		// OpenAI格式
		requestBody = ChatRequest{
			Model:       s.model,
			Messages:    messages,
			Temperature: temperature,
			MaxTokens:   maxTokens,
		}
	}

	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("序列化请求失败: %v", err)
	}

	// 根据提供商确定API端点
	var apiEndpoint string
	if s.provider == "aliyun" {
		apiEndpoint = "/services/aigc/text-generation/generation"
	} else {
		apiEndpoint = "/chat/completions"
	}

	fmt.Printf("请求URL: %s\n", s.baseURL+apiEndpoint)
	fmt.Printf("请求体: %s\n", string(jsonBody))

	// 创建带有超时的客户端
	client := &http.Client{
		Timeout: 60 * time.Second, // 增加到60秒
		Transport: &http.Transport{
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 100,
			IdleConnTimeout:     90 * time.Second,
			TLSHandshakeTimeout: 10 * time.Second,
		},
	}

	// 最大重试次数
	maxRetries := 3
	var lastErr error

	// 重试循环
	for i := 0; i < maxRetries; i++ {
		if i > 0 {
			fmt.Printf("第%d次重试, 时间: %v\n", i+1, time.Now().Format("15:04:05.000"))
			time.Sleep(time.Duration(i) * 2 * time.Second) // 递增的重试延迟
		}

		req, err := http.NewRequest("POST", s.baseURL+apiEndpoint, bytes.NewBuffer(jsonBody))
		if err != nil {
			lastErr = fmt.Errorf("创建请求失败: %v", err)
			continue
		}

		req.Header.Set("Content-Type", "application/json")
		if s.provider == "aliyun" {
			req.Header.Set("Authorization", "Bearer "+s.apiKey)
			req.Header.Set("X-DashScope-SSE", "disable") // 禁用SSE
		} else {
			req.Header.Set("Authorization", "Bearer "+s.apiKey)
		}

		requestStartTime := time.Now()
		fmt.Printf("发送请求, 时间: %v\n", requestStartTime.Format("15:04:05.000"))

		resp, err := client.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("请求AI API失败: %v", err)
			continue
		}

		requestEndTime := time.Now()
		fmt.Printf("收到响应, 时间: %v, 耗时: %v\n", requestEndTime.Format("15:04:05.000"), requestEndTime.Sub(requestStartTime))

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = fmt.Errorf("读取响应失败: %v", err)
			continue
		}

		if resp.StatusCode != http.StatusOK {
			fmt.Printf("API响应错误, 状态码: %d, 响应体: %s\n", resp.StatusCode, string(body))
			var errorResponse struct {
				Error struct {
					Message string `json:"message"`
					Type    string `json:"type"`
					Code    string `json:"code"`
				} `json:"error"`
			}
			if err := json.Unmarshal(body, &errorResponse); err == nil && errorResponse.Error.Message != "" {
				lastErr = fmt.Errorf("AI API错误: %s", errorResponse.Error.Message)
			} else {
				lastErr = fmt.Errorf("API请求失败，状态码: %d，响应: %s", resp.StatusCode, string(body))
			}
			continue
		}

		var response ChatResponse
		if s.provider == "aliyun" {
			// 解析阿里云DashScope响应格式
			var aliyunResponse struct {
				Output struct {
					Text string `json:"text"`
				} `json:"output"`
			}
			if err := json.Unmarshal(body, &aliyunResponse); err != nil {
				lastErr = fmt.Errorf("解析阿里云响应失败: %v", err)
				continue
			}
			// 转换为通用格式
			response = ChatResponse{
				Choices: []struct {
					Index   int `json:"index"`
					Message struct {
						Role    string `json:"role"`
						Content string `json:"content"`
					} `json:"message"`
					FinishReason string `json:"finish_reason"`
				}{
					{
						Message: struct {
							Role    string `json:"role"`
							Content string `json:"content"`
						}{
							Role:    "assistant",
							Content: aliyunResponse.Output.Text,
						},
					},
				},
			}
		} else {
			// 解析OpenAI响应格式
			if err := json.Unmarshal(body, &response); err != nil {
				lastErr = fmt.Errorf("解析响应失败: %v", err)
				continue
			}
		}

		endTime := time.Now()
		fmt.Printf("AI调用完成, 时间: %v, 总耗时: %v\n", endTime.Format("15:04:05.000"), endTime.Sub(startTime))

		if len(response.Choices) == 0 {
			lastErr = errors.New("API返回的响应为空")
			continue
		}

		return &response, nil
	}

	return nil, fmt.Errorf("在%d次尝试后失败: %v", maxRetries, lastErr)
}

// ChatStreamResponse 流式聊天响应
type ChatStreamResponse struct {
	Output struct {
		Text         string `json:"text"`
		FinishReason string `json:"finish_reason"`
	} `json:"output"`
	Usage struct {
		TotalTokens int `json:"total_tokens"`
	} `json:"usage"`
}

// ChatStream 真正的流式聊天
func (s *AIService) ChatStream(messages []ChatMessage, responseChan chan<- string, errorChan chan<- error) {
	defer close(responseChan)
	defer close(errorChan)

	// 检查API密钥是否配置
	if s.apiKey == "" {
		errorChan <- errors.New("API密钥未配置")
		return
	}

	// 构建提示词
	var prompt strings.Builder
	for _, msg := range messages {
		if msg.Role == "system" {
			prompt.WriteString("系统: " + msg.Content + "\n")
		} else if msg.Role == "user" {
			prompt.WriteString("用户: " + msg.Content + "\n")
		} else if msg.Role == "assistant" {
			prompt.WriteString("助手: " + msg.Content + "\n")
		}
	}
	prompt.WriteString("助手: ")

	// 构造请求体
	requestBody := map[string]interface{}{
		"model": s.model,
		"input": map[string]interface{}{
			"messages": []map[string]string{
				{
					"role":    "user",
					"content": prompt.String(),
				},
			},
		},
		"parameters": map[string]interface{}{
			"incremental_output": true, // 开启增量输出
			"temperature":        s.temperature,
			"max_tokens":         s.maxTokens,
		},
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		errorChan <- fmt.Errorf("序列化请求失败: %v", err)
		return
	}

	// 创建HTTP POST请求
	req, err := http.NewRequest("POST", s.baseURL+"/services/aigc/text-generation/generation", bytes.NewBuffer(jsonData))
	if err != nil {
		errorChan <- fmt.Errorf("创建请求失败: %v", err)
		return
	}

	req.Header.Set("Authorization", "Bearer "+s.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-DashScope-SSE", "enable") // 开启流式响应

	// 发送请求
	client := &http.Client{
		Timeout: 60 * time.Second,
	}
	resp, err := client.Do(req)
	if err != nil {
		errorChan <- fmt.Errorf("请求失败: %v", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		errorChan <- fmt.Errorf("API请求失败，状态码: %d，响应: %s", resp.StatusCode, string(body))
		return
	}

	// 处理流式响应
	reader := resp.Body
	buf := make([]byte, 1024)
	for {
		n, err := reader.Read(buf)
		if n > 0 {
			data := string(buf[:n])
			lines := strings.Split(data, "\n")
			for _, line := range lines {
				line = strings.TrimSpace(line)
				if strings.HasPrefix(line, "data:") {
					jsonData := strings.TrimPrefix(line, "data:")
					if jsonData == "[DONE]" {
						responseChan <- "[DONE]" // 发送完成信号
						return                   // 流式输出结束
					}

					// 解析JSON响应
					var streamResp ChatStreamResponse
					if err := json.Unmarshal([]byte(jsonData), &streamResp); err == nil {
						if streamResp.Output.Text != "" {
							responseChan <- streamResp.Output.Text
						}
						// 检查是否完成
						if streamResp.Output.FinishReason == "stop" {
							responseChan <- "[DONE]" // 发送完成信号
							return
						}
					}
				}
			}
		}
		if err != nil {
			if err == io.EOF {
				responseChan <- "[DONE]" // 发送完成信号
				break
			}
			errorChan <- fmt.Errorf("读取响应失败: %v", err)
			return
		}
	}
}
