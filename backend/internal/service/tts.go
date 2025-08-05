package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"ainotes/internal/config"

	"gorm.io/gorm"
)

type TTSService struct {
	// 播客生成队列
	podcastQueue   chan PodcastTask
	workerWg       sync.WaitGroup
	stopChan       chan struct{}
	db             *gorm.DB // 直接使用数据库连接
	podcastService *PodcastService
}

// PodcastTask 播客生成任务
type PodcastTask struct {
	NoteID uint
	UserID uint
	Voice  string
	Text   string
}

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

// NewTTSService 创建TTS服务实例
func NewTTSService(db *gorm.DB, podcastService *PodcastService) *TTSService {
	service := &TTSService{
		podcastQueue:   make(chan PodcastTask, 50),
		stopChan:       make(chan struct{}),
		db:             db,
		podcastService: podcastService,
	}

	// 启动播客生成工作协程
	service.startPodcastWorkers(2)

	return service
}

// startPodcastWorkers 启动播客生成工作协程
func (s *TTSService) startPodcastWorkers(workerCount int) {
	for i := 0; i < workerCount; i++ {
		s.workerWg.Add(1)
		go s.podcastWorker(i)
	}
}

// podcastWorker 播客生成工作协程
func (s *TTSService) podcastWorker(workerID int) {
	defer s.workerWg.Done()

	for {
		select {
		case task := <-s.podcastQueue:
			s.processPodcastTask(task, workerID)
		case <-s.stopChan:
			return
		}
	}
}

// processPodcastTask 处理播客生成任务
func (s *TTSService) processPodcastTask(task PodcastTask, workerID int) {
	fmt.Printf("[Worker %d] 开始生成播客: 笔记ID=%d, 用户ID=%d, 音色=%s\n",
		workerID, task.NoteID, task.UserID, task.Voice)

	// 确保播客记录存在，如果不存在则创建
	if err := s.podcastService.CreatePodcastTask(task.NoteID, task.Voice); err != nil {
		fmt.Printf("[Worker %d] 创建播客任务失败: 笔记ID=%d, 错误=%v\n",
			workerID, task.NoteID, err)
		return
	}

	// 更新状态为处理中
	if err := s.podcastService.UpdatePodcastStatus(task.NoteID, task.Voice, "processing"); err != nil {
		fmt.Printf("[Worker %d] 更新播客状态失败: 笔记ID=%d, 错误=%v\n",
			workerID, task.NoteID, err)
		return
	}

	// 生成语音文件
	audioPath, err := s.GenerateSpeech(task.Text, task.Voice)
	if err != nil {
		fmt.Printf("[Worker %d] 播客生成失败: 笔记ID=%d, 错误=%v\n",
			workerID, task.NoteID, err)
		// 更新状态为失败
		s.podcastService.UpdatePodcastStatus(task.NoteID, task.Voice, "failed")
		return
	}

	// 更新数据库中的播客信息
	if err := s.podcastService.UpdatePodcastAudio(task.NoteID, task.Voice, audioPath); err != nil {
		fmt.Printf("[Worker %d] 更新播客信息失败: 笔记ID=%d, 错误=%v\n",
			workerID, task.NoteID, err)
		return
	}

	fmt.Printf("[Worker %d] 播客生成成功: 笔记ID=%d, 路径=%s\n",
		workerID, task.NoteID, audioPath)
}

// QueuePodcastGeneration 将播客生成任务加入队列
func (s *TTSService) QueuePodcastGeneration(noteID, userID uint, text, voice string) {
	select {
	case s.podcastQueue <- PodcastTask{
		NoteID: noteID,
		UserID: userID,
		Voice:  voice,
		Text:   text,
	}:
		fmt.Printf("播客生成任务已加入队列: 笔记ID=%d, 音色=%s\n", noteID, voice)
	default:
		// 队列已满，记录警告
		fmt.Printf("警告: 播客生成队列已满，任务被丢弃: 笔记ID=%d\n", noteID)
	}
}

// Stop 停止服务
func (s *TTSService) Stop() {
	close(s.stopChan)
	s.workerWg.Wait()
	fmt.Println("TTS服务已停止")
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
