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

// GenerateSessionTitle 根据用户第一条消息生成会话标题
func (s *AIService) GenerateSessionTitle(userMessage string) (string, error) {
	messages := []ChatMessage{
		{
			Role:    "system",
			Content: "你是一个专业的会话标题生成助手。请根据用户的第一条消息生成一个简洁、准确的会话标题。标题应该：1. 不超过15个字 2. 准确反映对话主题 3. 简洁明了 4. 不要包含时间、日期等无关信息。直接返回标题，不要包含任何其他文字。",
		},
		{
			Role:    "user",
			Content: userMessage,
		},
	}

	response, err := s.chatCompletion(messages, 0.3, 50)
	if err != nil {
		return "", err
	}

	if len(response.Choices) == 0 {
		return "", errors.New("no title generated")
	}

	title := strings.TrimSpace(response.Choices[0].Message.Content)
	// 移除可能的引号
	title = strings.Trim(title, `"'`)

	return title, nil
}

// ClassifyIntent 用专门的分类模型分类用户意图
func (s *AIService) ClassifyIntent(userMessage string) (string, error) {
	// 直接使用用户问题作为提示词
	prompt := userMessage

	// 定义请求 URL 和 API Key
	apiURL := "https://dashscope.aliyuncs.com/api/v1/apps/3c6706192bb442bcac48a360702340bf/completion"
	apiKey := "sk-28620a94060e447f978ab436bbad899b"

	// 定义请求的 JSON 数据
	requestBody := map[string]interface{}{
		"input": map[string]string{
			"prompt": prompt,
		},
		"parameters": map[string]interface{}{
			"incremental_output": false,
		},
	}

	// 将请求数据序列化为 JSON
	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return "", fmt.Errorf("序列化请求失败: %v", err)
	}

	// 创建 HTTP 请求
	req, err := http.NewRequest("POST", apiURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %v", err)
	}

	// 设置请求头
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	// 创建 HTTP 客户端
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	// 发送请求
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("请求失败: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("API请求失败，状态码: %d，响应: %s", resp.StatusCode, string(body))
	}

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %v", err)
	}

	// 解析JSON响应
	var result struct {
		Output struct {
			Text string `json:"text"`
		} `json:"output"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("解析响应失败: %v", err)
	}

	if result.Output.Text != "" {
		intent := strings.TrimSpace(result.Output.Text)
		return intent, nil
	}

	return "", errors.New("分类失败：无法解析响应")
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
		messages := []ChatMessage{{Role: "user", Content: userMsg}}
		return s.chatWithCustomModel(messages, "https://dashscope.aliyuncs.com/api/v1/apps/98399eb9fec74c31934820cd2b691a10/completion")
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
		messages := []ChatMessage{{Role: "user", Content: userMsg}}
		return s.chatWithCustomModel(messages, "https://dashscope.aliyuncs.com/api/v1/apps/f07e9565990543b1bdcd90e76f8ba7a6/completion")
	default:
		return "很抱歉，未能识别您的问题类型。", nil
	}
}

// 通用：专用大模型API调用
func (s *AIService) chatWithCustomModel(messages []ChatMessage, apiURL string) (string, error) {
	apiKey := "sk-28620a94060e447f978ab436bbad899b"

	requestBody := map[string]interface{}{
		"input": map[string]interface{}{
			"messages": messages,
		},
		"parameters": map[string]interface{}{
			"temperature": 0.7,
			"max_tokens":  1000,
		},
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return "", fmt.Errorf("序列化请求失败: %v", err)
	}

	req, err := http.NewRequest("POST", apiURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %v", err)
	}

	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("请求失败: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("API请求失败，状态码: %d，响应: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %v", err)
	}

	var result struct {
		Output struct {
			Text string `json:"text"`
		} `json:"output"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("解析响应失败: %v", err)
	}

	if result.Output.Text != "" {
		return strings.TrimSpace(result.Output.Text), nil
	}
	return "", fmt.Errorf("未获取到有效回答")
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

	// 处理流式响应 - 使用更大的缓冲区和更可靠的数据处理
	reader := resp.Body
	buf := make([]byte, 4096) // 增大缓冲区到4KB
	var buffer strings.Builder

	for {
		n, err := reader.Read(buf)
		if n > 0 {
			// 将读取的数据添加到缓冲区
			buffer.Write(buf[:n])
			data := buffer.String()

			// 按行分割，但保留最后一行（可能不完整）
			lines := strings.Split(data, "\n")
			// 保留最后一行（可能不完整）用于下次处理
			if len(lines) > 1 {
				// 处理完整的行
				for i := 0; i < len(lines)-1; i++ {
					line := strings.TrimSpace(lines[i])
					if line == "" {
						continue
					}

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
				// 重置缓冲区，只保留最后一行
				buffer.Reset()
				buffer.WriteString(lines[len(lines)-1])
			}
		}
		if err != nil {
			if err == io.EOF {
				// 处理缓冲区中剩余的数据
				remainingData := buffer.String()
				if remainingData != "" {
					line := strings.TrimSpace(remainingData)
					if strings.HasPrefix(line, "data:") {
						jsonData := strings.TrimPrefix(line, "data:")
						if jsonData == "[DONE]" {
							responseChan <- "[DONE]"
							return
						}

						var streamResp ChatStreamResponse
						if err := json.Unmarshal([]byte(jsonData), &streamResp); err == nil {
							if streamResp.Output.Text != "" {
								responseChan <- streamResp.Output.Text
							}
						}
					}
				}
				responseChan <- "[DONE]" // 发送完成信号
				break
			}
			errorChan <- fmt.Errorf("读取响应失败: %v", err)
			return
		}
	}
}

// ChatStreamWithIntent 根据意图分类进行流式聊天
func (s *AIService) ChatStreamWithIntent(userID uint, userMsg string, ragService *RAGService, responseChan chan<- string, errorChan chan<- error) {

	// 先进行意图分类
	intent, err := s.ClassifyIntent(userMsg)
	if err != nil {
		errorChan <- errors.New("意图分类失败: " + err.Error())
		return
	}
	fmt.Printf("用户意图分类结果: %s\n", intent)

	switch intent {
	case "软件相关":
		messages := []ChatMessage{{Role: "user", Content: userMsg}}
		s.chatStreamWithCustomModel(messages, "https://dashscope.aliyuncs.com/api/v1/apps/98399eb9fec74c31934820cd2b691a10/completion", responseChan, errorChan)
	case "聊天":
		messages := []ChatMessage{{Role: "user", Content: userMsg}}
		s.chatStreamWithCustomModel(messages, "https://dashscope.aliyuncs.com/api/v1/apps/f07e9565990543b1bdcd90e76f8ba7a6/completion", responseChan, errorChan)
	case "笔记检索":
		// 使用RAG服务的流式查询
		if ragService != nil {
			ragService.RAGQueryStream(userID, userMsg, responseChan, errorChan)
		} else {
			errorChan <- errors.New("笔记检索功能暂时不可用")
		}
	default:
		errorChan <- errors.New("很抱歉，未能识别您的问题类型")
	}
}

// chatStreamWithCustomModel 专用大模型的流式调用
func (s *AIService) chatStreamWithCustomModel(messages []ChatMessage, apiURL string, responseChan chan<- string, errorChan chan<- error) {
	defer close(responseChan)
	defer close(errorChan)

	apiKey := "sk-28620a94060e447f978ab436bbad899b"

	requestBody := map[string]interface{}{
		"input": map[string]interface{}{
			"messages": messages,
		},
		"parameters": map[string]interface{}{
			"incremental_output": true,
		},
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		errorChan <- fmt.Errorf("序列化请求失败: %v", err)
		return
	}

	req, err := http.NewRequest("POST", apiURL, bytes.NewBuffer(jsonData))
	if err != nil {
		errorChan <- fmt.Errorf("创建请求失败: %v", err)
		return
	}

	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-DashScope-SSE", "enable") // 开启流式响应

	client := &http.Client{Timeout: 60 * time.Second}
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

	// 处理流式响应 - 使用更大的缓冲区和更可靠的数据处理
	reader := resp.Body
	buf := make([]byte, 4096) // 增大缓冲区到4KB
	var buffer strings.Builder

	for {
		n, err := reader.Read(buf)
		if n > 0 {
			// 将读取的数据添加到缓冲区
			buffer.Write(buf[:n])
			data := buffer.String()

			// 按行分割，但保留最后一行（可能不完整）
			lines := strings.Split(data, "\n")
			// 保留最后一行（可能不完整）用于下次处理
			if len(lines) > 1 {
				// 处理完整的行
				for i := 0; i < len(lines)-1; i++ {
					line := strings.TrimSpace(lines[i])
					if line == "" {
						continue
					}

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
				// 重置缓冲区，只保留最后一行
				buffer.Reset()
				buffer.WriteString(lines[len(lines)-1])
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

// OCR 图片文字识别
func (s *AIService) OCR(imageBase64, imageFormat string) (string, error) {
	// 构建图片URL格式：data:image/{format};base64,{base64_image}
	imageURL := fmt.Sprintf("data:image/%s;base64,%s", imageFormat, imageBase64)

	// 构造请求体
	requestBody := map[string]interface{}{
		"model": "qwen-vl-ocr-latest",
		"input": map[string]interface{}{
			"messages": []map[string]interface{}{
				{
					"role": "user",
					"content": []map[string]interface{}{
						{
							"image":         imageURL,
							"min_pixels":    3136,
							"max_pixels":    6422528,
							"enable_rotate": true,
						},
						{
							"text": "请提取图片中的所有文字",
						},
					},
				},
			},
		},
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return "", fmt.Errorf("序列化请求失败: %v", err)
	}

	// 创建HTTP请求
	req, err := http.NewRequest("POST", "https://dashscope.aliyuncs.com/api/v1/services/aigc/multimodal-generation/generation", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %v", err)
	}

	// 设置请求头
	req.Header.Set("Authorization", "Bearer sk-28620a94060e447f978ab436bbad899b")
	req.Header.Set("Content-Type", "application/json")

	// 创建HTTP客户端
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	// 发送请求
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("请求失败: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("API请求失败，状态码: %d，响应: %s", resp.StatusCode, string(body))
	}

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %v", err)
	}

	// 解析JSON响应
	var result struct {
		Output struct {
			Choices []struct {
				Message struct {
					Content []struct {
						Text string `json:"text"`
					} `json:"content"`
				} `json:"message"`
			} `json:"choices"`
		} `json:"output"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("解析响应失败: %v", err)
	}

	// 提取识别的文字
	if len(result.Output.Choices) > 0 && len(result.Output.Choices[0].Message.Content) > 0 {
		text := result.Output.Choices[0].Message.Content[0].Text
		return strings.TrimSpace(text), nil
	}

	return "", errors.New("未能识别到文字")
}

// SpeechToText 语音转文字
func (s *AIService) SpeechToText(audioURL string) (string, error) {
	// 根据不同的AI提供商调用相应的语音转文字服务
	switch s.provider {
	case "aliyun":
		return s.aliyunSpeechToText(audioURL)
	case "openai":
		return s.openaiSpeechToText(audioURL)
	default:
		return "", fmt.Errorf("不支持的AI提供商: %s", s.provider)
	}
}

// aliyunSpeechToText 阿里云语音转文字（使用通义千问ASR）
func (s *AIService) aliyunSpeechToText(audioURL string) (string, error) {
	// 使用通义千问ASR API
	apiKey := "sk-28620a94060e447f978ab436bbad899b"
	url := "https://dashscope.aliyuncs.com/api/v1/services/aigc/multimodal-generation/generation"

	// 构建请求体
	requestBody := map[string]interface{}{
		"model": "qwen-audio-asr",
		"input": map[string]interface{}{
			"messages": []map[string]interface{}{
				{
					"role": "user",
					"content": []map[string]interface{}{
						{
							"audio": audioURL,
						},
					},
				},
			},
		},
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return "", fmt.Errorf("序列化请求失败: %v", err)
	}

	// 创建请求
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %v", err)
	}

	// 设置请求头
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	// 发送请求
	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("发送请求失败: %v", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %v", err)
	}

	fmt.Printf("ASR响应状态: %s\n", resp.Status)
	fmt.Printf("ASR响应体: %s\n", string(body))

	// 检查HTTP状态码
	if resp.StatusCode == 429 {
		return "", fmt.Errorf("API配额已用完，请稍后重试或升级套餐")
	}

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("API请求失败，状态码: %d, 响应: %s", resp.StatusCode, string(body))
	}

	// 解析响应 - 适配实际格式
	var response struct {
		Output struct {
			Choices []struct {
				Message struct {
					Content []struct {
						Text string `json:"text"`
					} `json:"content"`
				} `json:"message"`
			} `json:"choices"`
		} `json:"output"`
		Usage struct {
			AudioTokens  int `json:"audio_tokens"`
			OutputTokens int `json:"output_tokens"`
			InputTokens  int `json:"input_tokens"`
		} `json:"usage"`
	}

	if err := json.Unmarshal(body, &response); err != nil {
		return "", fmt.Errorf("解析响应失败: %v, body: %s", err, string(body))
	}

	// 提取转写文本
	if len(response.Output.Choices) > 0 && len(response.Output.Choices[0].Message.Content) > 0 {
		return response.Output.Choices[0].Message.Content[0].Text, nil
	}

	return "", fmt.Errorf("响应中没有找到转写文本")
}

// openaiSpeechToText OpenAI语音转文字
func (s *AIService) openaiSpeechToText(audioURL string) (string, error) {
	// 对于OpenAI，我们也使用通义千问ASR，因为OpenAI的Whisper需要本地文件
	// 而我们现在使用的是OSS URL
	return s.aliyunSpeechToText(audioURL)
}
