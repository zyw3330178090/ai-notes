package service

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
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

// GenerateTags 生成笔记标签
func (s *AIService) GenerateTags(title string, content string) ([]string, error) {
	prompt := fmt.Sprintf("标题：%s\n\n内容：%s\n\n请为这篇笔记生成3-5个相关标签，每个标签不超过4个字，用逗号分隔。标签应该反映笔记的主题、类型或关键内容。", title, content)

	messages := []ChatMessage{
		{
			Role:    "system",
			Content: "你是一个专业的文本分析助手，擅长为文章生成准确的标签。",
		},
		{
			Role:    "user",
			Content: prompt,
		},
	}

	response, err := s.chatCompletion(messages, 0.3, 50)
	if err != nil {
		return nil, err
	}

	if len(response.Choices) == 0 {
		return nil, errors.New("no tags generated")
	}

	// 解析返回的标签字符串
	tags := response.Choices[0].Message.Content
	return parseTags(tags), nil
}

// Chat AI聊天
func (s *AIService) Chat(messages []ChatMessage) (string, error) {
	response, err := s.chatCompletion(messages, 0.7, 500)
	if err != nil {
		return "", err
	}

	if len(response.Choices) == 0 {
		return "", errors.New("no response generated")
	}

	return response.Choices[0].Message.Content, nil
}

// Polish 润色文本
func (s *AIService) Polish(content string) (string, error) {
	messages := []ChatMessage{
		{
			Role:    "system",
			Content: "你是一个专业的文字润色助手。请对输入的文本进行优化，遵循以下原则：\n1. 保持原文的核心意思和专业术语不变\n2. 改善语言表达的准确性和专业性\n3. 提高文字的可读性和流畅度\n4. 保持语言风格的一致性\n5. 纠正不恰当的表达\n6. 不要包含任何其他与原文不相关的话。比如‘润色后的内容如下’‘如果有其他需要’等等这些。",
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

	requestBody := ChatRequest{
		Model:       s.model,
		Messages:    messages,
		Temperature: temperature,
		MaxTokens:   maxTokens,
	}

	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("序列化请求失败: %v", err)
	}

	fmt.Printf("请求URL: %s\n", s.baseURL+"/chat/completions")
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

		req, err := http.NewRequest("POST", s.baseURL+"/chat/completions", bytes.NewBuffer(jsonBody))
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
		if err := json.Unmarshal(body, &response); err != nil {
			lastErr = fmt.Errorf("解析响应失败: %v", err)
			continue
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

// parseTags 解析标签字符串为标签数组
func parseTags(tagsStr string) []string {
	// TODO: 实现更复杂的标签解析逻辑
	return []string{"标签1", "标签2", "标签3"}
}
