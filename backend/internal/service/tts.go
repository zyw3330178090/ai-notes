package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"ainotes/internal/config"
)

type TTSService struct{}

type TTSRequest struct {
	Model string `json:"model"`
	Input struct {
		Text  string `json:"text"`
		Voice string `json:"voice"`
	} `json:"input"`
}

type TTSResponse struct {
	Output struct {
		Audio struct {
			URL string `json:"url"`
		} `json:"audio"`
	} `json:"output"`
	Usage struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
}

type TTSVoice struct {
	Name        string `json:"name"`
	Value       string `json:"value"`
	Description string `json:"description"`
}

// 获取可用的音色列表
func (s *TTSService) GetVoices() ([]TTSVoice, error) {
	voices := []TTSVoice{}

	// 从配置中获取音色列表
	for _, voice := range config.Config.TTS.Aliyun.Voices {
		voices = append(voices, TTSVoice{
			Name:        voice.Name,
			Value:       voice.Value,
			Description: voice.Description,
		})
	}

	return voices, nil
}

// 生成语音文件
func (s *TTSService) GenerateSpeech(text, voice string) (string, error) {
	// 构建请求数据
	requestData := TTSRequest{
		Model: config.Config.TTS.Aliyun.Model,
		Input: struct {
			Text  string `json:"text"`
			Voice string `json:"voice"`
		}{
			Text:  text,
			Voice: voice,
		},
	}

	// 序列化请求数据
	jsonData, err := json.Marshal(requestData)
	if err != nil {
		return "", fmt.Errorf("序列化请求数据失败: %v", err)
	}

	// 创建HTTP请求
	req, err := http.NewRequest("POST", config.Config.TTS.Aliyun.BaseUrl, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("创建HTTP请求失败: %v", err)
	}

	// 设置请求头
	req.Header.Set("Authorization", "Bearer "+config.Config.TTS.Aliyun.APIKey)
	req.Header.Set("Content-Type", "application/json")

	// 发送请求
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("发送TTS请求失败: %v", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %v", err)
	}

	// 检查响应状态码
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("TTS API返回错误状态码: %d, 响应: %s", resp.StatusCode, string(body))
	}

	// 解析响应
	var ttsResp TTSResponse
	if err := json.Unmarshal(body, &ttsResp); err != nil {
		return "", fmt.Errorf("解析TTS响应失败: %v", err)
	}

	// 下载音频文件并保存到本地
	audioURL := ttsResp.Output.Audio.URL
	if audioURL == "" {
		return "", fmt.Errorf("TTS API未返回音频URL")
	}

	// 下载音频文件
	audioData, err := s.downloadAudio(audioURL)
	if err != nil {
		return "", fmt.Errorf("下载音频文件失败: %v", err)
	}

	// 生成文件名
	timestamp := time.Now().Format("20060102_150405")
	filename := fmt.Sprintf("tts_%s_%s.mp3", voice, timestamp)

	// 确保uploads/audio目录存在
	audioDir := filepath.Join(config.Config.Server.UploadDir, "audio")
	if err := os.MkdirAll(audioDir, 0755); err != nil {
		return "", fmt.Errorf("创建音频目录失败: %v", err)
	}

	// 保存音频文件
	filePath := filepath.Join(audioDir, filename)
	if err := os.WriteFile(filePath, audioData, 0644); err != nil {
		return "", fmt.Errorf("保存音频文件失败: %v", err)
	}

	// 返回相对路径
	return filepath.Join("audio", filename), nil
}

// 下载音频文件
func (s *TTSService) downloadAudio(url string) ([]byte, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("下载音频文件失败: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("下载音频文件失败，状态码: %d", resp.StatusCode)
	}

	audioData, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取音频数据失败: %v", err)
	}

	return audioData, nil
}
