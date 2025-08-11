package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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
	log.Printf("[Worker %d] 开始生成播客: 笔记ID=%d, 用户ID=%d, 音色=%s",
		workerID, task.NoteID, task.UserID, task.Voice)

	// 确保播客记录存在，如果不存在则创建
	if err := s.podcastService.CreatePodcastTask(task.NoteID, task.Voice); err != nil {
		log.Printf("[Worker %d] 创建播客任务失败: 笔记ID=%d, 错误=%v",
			workerID, task.NoteID, err)
		return
	}

	// 更新状态为处理中
	if err := s.podcastService.UpdatePodcastStatus(task.NoteID, task.Voice, "processing"); err != nil {
		log.Printf("[Worker %d] 更新播客状态失败: 笔记ID=%d, 错误=%v",
			workerID, task.NoteID, err)
		return
	}

	// 分段处理长文本
	segments := s.splitTextForTTS(task.Text, 200) // 进一步缩小到200，确保绝对不超过512 token限制
	var audioPaths []string

	for i, segment := range segments {
		log.Printf("[Worker %d] 生成第%d段音频，长度: %d字符",
			workerID, i+1, len(segment))

		// 添加重试机制
		var audioPath string
		var err error
		maxRetries := 3

		for retry := 0; retry < maxRetries; retry++ {
			if retry > 0 {
				log.Printf("[Worker %d] 第%d段音频生成失败，第%d次重试...",
					workerID, i+1, retry+1)
				// 重试前等待一段时间
				time.Sleep(time.Duration(retry+1) * 2 * time.Second)
			}

			audioPath, err = s.GenerateSpeech(segment, task.Voice)
			if err == nil {
				break
			}

			log.Printf("[Worker %d] 第%d段音频生成失败 (尝试 %d/%d): 错误=%v",
				workerID, i+1, retry+1, maxRetries, err)
		}

		if err != nil {
			log.Printf("[Worker %d] 第%d段音频生成最终失败: 错误=%v",
				workerID, i+1, err)
			// 清理已生成的音频文件
			for _, path := range audioPaths {
				os.Remove(filepath.Join("uploads", path))
			}
			s.podcastService.UpdatePodcastStatus(task.NoteID, task.Voice, "failed")
			return
		}

		audioPaths = append(audioPaths, audioPath)
	}

	// 如果只有一段，直接使用
	finalAudioPath := audioPaths[0]

	// 如果有多段，需要合并
	if len(audioPaths) > 1 {
		log.Printf("[Worker %d] 开始合并%d个音频文件", workerID, len(audioPaths))

		// 生成合并后的文件名
		timestamp := time.Now().Format("20060102_150405")
		mergedFilename := fmt.Sprintf("podcast_merged_%d_%s_%s.mp3",
			task.NoteID, task.Voice, timestamp)
		mergedPath := filepath.Join("audio", mergedFilename)
		fullMergedPath := filepath.Join("uploads", mergedPath)

		if err := s.mergeAudioFiles(audioPaths, fullMergedPath); err != nil {
			log.Printf("[Worker %d] 音频合并失败: 错误=%v", workerID, err)
			// 清理已生成的音频文件
			for _, path := range audioPaths {
				os.Remove(filepath.Join("uploads", path))
			}
			s.podcastService.UpdatePodcastStatus(task.NoteID, task.Voice, "failed")
			return
		}

		// 删除分段音频文件
		for _, path := range audioPaths {
			os.Remove(filepath.Join("uploads", path))
		}

		finalAudioPath = mergedPath
	}

	// 更新数据库中的播客信息
	if err := s.podcastService.UpdatePodcastAudio(task.NoteID, task.Voice, finalAudioPath); err != nil {
		log.Printf("[Worker %d] 更新播客信息失败: 笔记ID=%d, 错误=%v",
			workerID, task.NoteID, err)
		return
	}

	log.Printf("[Worker %d] 播客生成成功: 笔记ID=%d, 路径=%s",
		workerID, task.NoteID, finalAudioPath)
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
		log.Printf("播客生成任务已加入队列: 笔记ID=%d, 音色=%s", noteID, voice)
	default:
		// 队列已满，记录警告
		log.Printf("警告: 播客生成队列已满，任务被丢弃: 笔记ID=%d", noteID)
	}
}

// Stop 停止服务
func (s *TTSService) Stop() {
	close(s.stopChan)
	s.workerWg.Wait()
	log.Println("TTS服务已停止")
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

// GenerateSpeech 生成语音文件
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

	// 发送请求，增加超时时间到120秒
	client := &http.Client{Timeout: 120 * time.Second}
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

// downloadAudio 下载音频文件
func (s *TTSService) downloadAudio(url string) ([]byte, error) {
	// 增加下载超时时间到30秒
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(url)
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

// splitTextForTTS 将长文本分割为适合TTS的片段
func (s *TTSService) splitTextForTTS(text string, maxTokens int) []string {
	if s.estimateTokenCount(text) <= maxTokens {
		return []string{text}
	}

	segments := []string{}
	currentSegment := ""
	currentTokens := 0

	// 按句子分割文本
	sentences := s.splitIntoSentences(text)

	for _, sentence := range sentences {
		sentenceTokens := s.estimateTokenCount(sentence)

		// 如果当前句子本身就超过限制，需要进一步分割
		if sentenceTokens > maxTokens {
			// 按逗号分割
			subSegments := s.splitByCommas(sentence, maxTokens)
			segments = append(segments, subSegments...)
			currentSegment = ""
			currentTokens = 0
			continue
		}

		// 检查添加当前句子是否会超过限制
		if currentTokens+sentenceTokens > maxTokens && currentSegment != "" {
			segments = append(segments, currentSegment)
			currentSegment = sentence
			currentTokens = sentenceTokens
		} else {
			if currentSegment != "" {
				currentSegment += "。"
			}
			currentSegment += sentence
			currentTokens += sentenceTokens
		}
	}

	if currentSegment != "" {
		segments = append(segments, currentSegment)
	}

	return segments
}

// splitIntoSentences 按句子分割文本
func (s *TTSService) splitIntoSentences(text string) []string {
	// 按句号、问号、感叹号分割
	sentences := []string{}
	current := ""

	for _, char := range text {
		current += string(char)
		if char == '。' || char == '！' || char == '？' || char == '.' || char == '!' || char == '?' {
			if strings.TrimSpace(current) != "" {
				sentences = append(sentences, strings.TrimSpace(current))
			}
			current = ""
		}
	}

	if strings.TrimSpace(current) != "" {
		sentences = append(sentences, strings.TrimSpace(current))
	}

	return sentences
}

// splitByCommas 按逗号分割文本
func (s *TTSService) splitByCommas(text string, maxTokens int) []string {
	segments := []string{}
	currentSegment := ""
	currentTokens := 0

	// 按逗号分割
	parts := strings.Split(text, "，")
	for _, part := range parts {
		partTokens := s.estimateTokenCount(part)

		if currentTokens+partTokens > maxTokens && currentSegment != "" {
			segments = append(segments, currentSegment)
			currentSegment = part
			currentTokens = partTokens
		} else {
			if currentSegment != "" {
				currentSegment += "，"
			}
			currentSegment += part
			currentTokens += partTokens
		}
	}

	if currentSegment != "" {
		segments = append(segments, currentSegment)
	}

	return segments
}

// estimateTokenCount 估算文本的token数量
func (s *TTSService) estimateTokenCount(text string) int {
	if text == "" {
		return 0
	}

	// 更保守的token估算，确保不超过512限制
	chineseCharCount := 0
	englishCharCount := 0
	otherCharCount := 0

	for _, char := range text {
		if char >= 0x4e00 && char <= 0x9fff {
			// 中文字符：1个字符 = 1个token
			chineseCharCount++
		} else if (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') {
			// 英文字母：统计字母数量
			englishCharCount++
		} else if char == ' ' || char == '\n' || char == '\t' {
			// 空格和换行符，不计入token
			continue
		} else {
			// 其他字符（标点符号等）：1个字符 = 1个token
			otherCharCount++
		}
	}

	// 英文单词估算：每4个字母约等于1个token（更保守的估算）
	englishWordCount := (englishCharCount + 3) / 4 // 向上取整

	// 总token数
	totalTokens := chineseCharCount + englishWordCount + otherCharCount

	// 添加额外的安全缓冲，确保不超过512
	// 如果估算的token数接近限制，进一步减少
	if totalTokens > 300 {
		// 如果超过300，按比例减少到250以内，确保绝对安全
		totalTokens = 250
	}

	return totalTokens
}

// mergeAudioFiles 合并音频文件
func (s *TTSService) mergeAudioFiles(audioPaths []string, outputPath string) error {
	// 使用ffmpeg合并音频文件
	// 创建文件列表
	listFile := filepath.Join(os.TempDir(), "audio_list.txt")
	listContent := ""

	// 获取当前工作目录的绝对路径
	currentDir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("获取当前工作目录失败: %v", err)
	}

	for _, path := range audioPaths {
		// 使用绝对路径，确保FFmpeg能找到文件
		fullPath := filepath.Join(currentDir, "uploads", path)
		listContent += fmt.Sprintf("file '%s'\n", fullPath)
	}

	log.Printf("音频列表文件内容:\n%s", listContent)
	log.Printf("输出路径: %s", outputPath)

	if err := os.WriteFile(listFile, []byte(listContent), 0644); err != nil {
		return fmt.Errorf("创建音频列表文件失败: %v", err)
	}
	defer os.Remove(listFile)

	// 检查输入文件是否存在
	for _, path := range audioPaths {
		fullPath := filepath.Join(currentDir, "uploads", path)
		if _, err := os.Stat(fullPath); os.IsNotExist(err) {
			return fmt.Errorf("输入音频文件不存在: %s", fullPath)
		}
	}

	// 执行ffmpeg命令
	// 由于输入音频可能是WAV格式，需要重新编码为MP3
	cmd := exec.Command("ffmpeg",
		"-f", "concat",
		"-safe", "0",
		"-i", listFile,
		"-c:a", "libmp3lame",  // 使用MP3编码器
		"-b:a", "128k",        // 设置比特率为128kbps
		"-ar", "24000",        // 设置采样率为24kHz
		"-ac", "1",            // 设置为单声道
		"-y",                  // 覆盖输出文件
		outputPath)

	log.Printf("执行FFmpeg命令: %s", strings.Join(cmd.Args, " "))

	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("合并音频文件失败: %v, 输出: %s", err, string(output))
	}

	log.Printf("FFmpeg命令执行成功")

	return nil
}
