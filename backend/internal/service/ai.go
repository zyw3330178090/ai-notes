package service

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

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

// chatCompletion 调用AI聊天接口
func (s *AIService) chatCompletion(messages []ChatMessage, temperature float64, maxTokens int) (*ChatResponse, error) {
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

	req, err := http.NewRequest("POST", s.baseURL+"/chat/completions", bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if s.provider == "aliyun" {
		req.Header.Set("Authorization", "Bearer "+s.apiKey)
		req.Header.Set("X-DashScope-SSE", "disable") // 禁用SSE
	} else {
		req.Header.Set("Authorization", "Bearer "+s.apiKey)
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求AI API失败: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		// 尝试解析错误响应
		var errorResponse struct {
			Error struct {
				Message string `json:"message"`
				Type    string `json:"type"`
				Code    string `json:"code"`
			} `json:"error"`
		}
		if err := json.Unmarshal(body, &errorResponse); err == nil && errorResponse.Error.Message != "" {
			return nil, fmt.Errorf("AI API错误: %s", errorResponse.Error.Message)
		}
		return nil, fmt.Errorf("API请求失败，状态码: %d，响应: %s", resp.StatusCode, string(body))
	}

	var response ChatResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("解析响应失败: %v", err)
	}

	if len(response.Choices) == 0 {
		return nil, errors.New("API返回的响应为空")
	}

	return &response, nil
}

// parseTags 解析标签字符串为标签数组
func parseTags(tagsStr string) []string {
	// TODO: 实现更复杂的标签解析逻辑
	return []string{"标签1", "标签2", "标签3"}
}
