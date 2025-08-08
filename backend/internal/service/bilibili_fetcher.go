package service

import (
	"ainotes/internal/config"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
)

// BilibiliFetcher B站内容采集器
type BilibiliFetcher struct {
	*BaseFetcher
	audioProcessor *AudioProcessor
}

// AudioProcessor 音频处理器
type AudioProcessor struct {
	maxSegmentDuration float64 // 最大分段时长(3分钟 = 180秒)
	tempDir            string
	apiKey             string
	maxConcurrency     int
	timeout            int
}

// AudioSegment 音频分段
type AudioSegment struct {
	StartTime  float64 // 开始时间(秒)
	EndTime    float64 // 结束时间(秒)
	Duration   float64 // 时长(秒)
	FilePath   string  // 分段文件路径
	Transcript string  // 转写结果
}

// BilibiliVideoInfo B站视频信息
type BilibiliVideoInfo struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		BVid        string `json:"bvid"`
		Aid         int    `json:"aid"`
		Videos      int    `json:"videos"`
		Tid         int    `json:"tid"`
		Tname       string `json:"tname"`
		Copyright   int    `json:"copyright"`
		Pic         string `json:"pic"`
		Title       string `json:"title"`
		Description string `json:"desc"`
		Owner       struct {
			Mid  int64  `json:"mid"`
			Name string `json:"name"`
			Face string `json:"face"`
		} `json:"owner"`
		Stat struct {
			View     int `json:"view"`
			Danmaku  int `json:"danmaku"`
			Reply    int `json:"reply"`
			Favorite int `json:"favorite"`
			Coin     int `json:"coin"`
			Share    int `json:"share"`
			Like     int `json:"like"`
		} `json:"stat"`
		Dynamic   string `json:"dynamic"`
		Dimension struct {
			Width  int `json:"width"`
			Height int `json:"height"`
			Rotate int `json:"rotate"`
		} `json:"dimension"`
		Duration int `json:"duration"`
		Subtitle struct {
			List []struct {
				ID          int64  `json:"id"`
				Language    string `json:"lan"`
				LanguageDoc string `json:"lan_doc"`
				SubtitleURL string `json:"subtitle_url"`
			} `json:"list"`
		} `json:"subtitle"`
		PublishTime int64 `json:"pubdate"`
		CTime       int64 `json:"ctime"`
		State       int   `json:"state"`
	} `json:"data"`
}

// NewBilibiliFetcher 创建B站内容采集器
func NewBilibiliFetcher() *BilibiliFetcher {
	return &BilibiliFetcher{
		BaseFetcher: NewBaseFetcher(),
		audioProcessor: &AudioProcessor{
			maxSegmentDuration: config.Config.Bilibili.MaxSegmentDuration,
			tempDir:            config.Config.Bilibili.TempDir,
			apiKey:             config.Config.Bilibili.APIKey,
			maxConcurrency:     config.Config.Bilibili.MaxConcurrency,
			timeout:            config.Config.Bilibili.Timeout,
		},
	}
}

// GetPlatform 获取平台名称
func (f *BilibiliFetcher) GetPlatform() string {
	return "bilibili"
}

// Fetch 获取B站视频内容
func (f *BilibiliFetcher) Fetch(url string) (*FetchedContent, error) {
	// 验证URL
	bvid, err := f.extractBVID(url)
	if err != nil {
		return nil, err
	}

	fmt.Printf("提取到的BVID: %s\n", bvid)

	// 获取视频信息
	videoInfo, err := f.getVideoInfo(bvid)
	if err != nil {
		return nil, err
	}

	fmt.Printf("获取到的视频信息: %+v\n", videoInfo)

	// 下载视频并提取音频
	audioResult, err := f.downloadAndExtractAudio(url)
	var transcript string
	var sourceURL string
	if err != nil {
		fmt.Printf("下载音频失败: %v，继续处理其他信息\n", err)
		// 如果下载失败，继续处理其他信息，SourceURL为null
		sourceURL = ""
	} else {
		// 检查返回结果类型
		if strings.HasPrefix(audioResult, "TRANSCRIPT:") {
			// 这是分段处理后的转写结果
			transcript = strings.TrimPrefix(audioResult, "TRANSCRIPT:")
			sourceURL = "" // 分段处理不保存原始音频URL
			fmt.Printf("分段音频转文本成功，长度: %d\n", len(transcript))
		} else {
			// 这是OSS URL，需要进一步转写
			sourceURL = audioResult
			fmt.Printf("音频已上传到OSS: %s\n", audioResult)

			// 直接使用OSS URL进行音频转文本
			transcript, err = f.transcribeWithQwen(audioResult)
			if err != nil {
				fmt.Printf("音频转文本失败: %v\n", err)
			} else {
				fmt.Printf("音频转文本成功: %s\n", transcript)
			}
		}
	}

	// 构建内容
	content := f.buildContent(videoInfo, transcript, sourceURL)
	return content, nil
}

// downloadAndExtractAudio 下载视频并提取音频
func (f *BilibiliFetcher) downloadAndExtractAudio(url string) (string, error) {
	// 确保临时目录存在 - 使用绝对路径
	tempDir, err := filepath.Abs(f.audioProcessor.tempDir)
	if err != nil {
		return "", fmt.Errorf("failed to get absolute path: %v", err)
	}

	if err := os.MkdirAll(tempDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create temp directory: %v", err)
	}

	// 生成临时文件名
	tempFile := filepath.Join(tempDir, fmt.Sprintf("bilibili_%d.mp3", time.Now().Unix()))

	// 使用专门的B站下载函数
	err = downloadBilibiliVideo(url, tempFile)
	if err != nil {
		return "", fmt.Errorf("下载B站视频失败: %v", err)
	}

	// 检查文件是否存在
	if _, err := os.Stat(tempFile); os.IsNotExist(err) {
		return "", fmt.Errorf("audio file not found after download")
	}

	// 获取音频时长
	duration, err := f.getAudioDuration(tempFile)
	if err != nil {
		os.Remove(tempFile)
		return "", fmt.Errorf("failed to get audio duration: %v", err)
	}

	fmt.Printf("音频时长: %.2f秒 (%.2f分钟)\n", duration, duration/60)

	// 如果音频时长小于等于3分钟，直接处理
	if duration <= 180.0 {
		// 直接上传到OSS
		objectName, err := f.uploadToOSS(tempFile)
		if err != nil {
			os.Remove(tempFile)
			return "", fmt.Errorf("上传到OSS失败: %v", err)
		}

		// 获取OSS URL
		ossURL, err := f.getOSSURL(objectName)
		if err != nil {
			os.Remove(tempFile)
			return "", fmt.Errorf("获取OSS URL失败: %v", err)
		}

		// 清理临时文件
		os.Remove(tempFile)

		fmt.Printf("音频已上传到OSS: %s\n", ossURL)
		return ossURL, nil
	}

	// 如果音频时长大于3分钟，进行分段处理
	fmt.Printf("音频时长超过3分钟，开始分段处理...\n")

	// 分段处理音频
	transcript, err := f.processLongAudio(tempFile, duration)
	if err != nil {
		os.Remove(tempFile)
		return "", fmt.Errorf("分段处理音频失败: %v", err)
	}

	// 清理临时文件
	os.Remove(tempFile)

	// 返回转写结果（这里返回一个特殊标记，表示这是转写结果而不是URL）
	return "TRANSCRIPT:" + transcript, nil
}

// buildContent 构建完整内容
func (f *BilibiliFetcher) buildContent(videoInfo *BilibiliVideoInfo, transcript string, sourceURL string) *FetchedContent {
	publishTime := time.Unix(videoInfo.Data.PublishTime, 0)
	content := &FetchedContent{
		Title:       videoInfo.Data.Title,
		Author:      videoInfo.Data.Owner.Name,
		SourceURL:   sourceURL, // 这里设置SourceURL，可能是OSS地址或空字符串
		Platform:    f.GetPlatform(),
		PublishTime: &publishTime,
	}

	// 组合内容 - 每行一个信息
	var contentBuilder strings.Builder

	// 添加作者信息
	if videoInfo.Data.Owner.Name != "" {
		contentBuilder.WriteString(fmt.Sprintf("作者: %s\n", videoInfo.Data.Owner.Name))
	}

	// 添加发布时间
	contentBuilder.WriteString(fmt.Sprintf("发布时间: %s\n", publishTime.Format("2006-01-02 15:04:05")))

	// 添加视频时长
	minutes := videoInfo.Data.Duration / 60
	seconds := videoInfo.Data.Duration % 60
	contentBuilder.WriteString(fmt.Sprintf("视频时长: %d分%d秒\n", minutes, seconds))

	// 添加视频ID
	contentBuilder.WriteString(fmt.Sprintf("视频ID: %s\n", videoInfo.Data.BVid))

	// 添加视频描述
	if videoInfo.Data.Description != "" && videoInfo.Data.Description != "-" {
		contentBuilder.WriteString(fmt.Sprintf("描述: %s\n", videoInfo.Data.Description))
	}

	// 添加动态内容
	if videoInfo.Data.Dynamic != "" {
		contentBuilder.WriteString(fmt.Sprintf("动态: %s\n", videoInfo.Data.Dynamic))
	}

	// 添加统计信息
	contentBuilder.WriteString(fmt.Sprintf("播放量: %d\n", videoInfo.Data.Stat.View))
	contentBuilder.WriteString(fmt.Sprintf("弹幕数: %d\n", videoInfo.Data.Stat.Danmaku))
	contentBuilder.WriteString(fmt.Sprintf("评论数: %d\n", videoInfo.Data.Stat.Reply))
	contentBuilder.WriteString(fmt.Sprintf("收藏数: %d\n", videoInfo.Data.Stat.Favorite))
	contentBuilder.WriteString(fmt.Sprintf("投币数: %d\n", videoInfo.Data.Stat.Coin))
	contentBuilder.WriteString(fmt.Sprintf("分享数: %d\n", videoInfo.Data.Stat.Share))
	contentBuilder.WriteString(fmt.Sprintf("点赞数: %d\n", videoInfo.Data.Stat.Like))

	// 添加音频转写内容
	if transcript != "" {
		contentBuilder.WriteString(fmt.Sprintf("\n音频转写:\n%s\n", transcript))
	}

	content.Content = contentBuilder.String()
	return content
}

// processAudio 处理音频（支持分段）
func (p *AudioProcessor) processAudio(audioPath string) (string, error) {
	// 1. 分割音频
	segments, err := p.splitAudio(audioPath)
	if err != nil {
		return "", fmt.Errorf("failed to split audio: %v", err)
	}

	// 2. 并发转写所有分段
	if err := p.transcribeSegments(segments); err != nil {
		return "", fmt.Errorf("failed to transcribe segments: %v", err)
	}

	// 3. 合并转写结果
	transcript := p.mergeTranscripts(segments)

	// 4. 清理临时文件
	p.cleanupSegments(segments)

	return transcript, nil
}

// splitAudio 分割音频
func (p *AudioProcessor) splitAudio(audioPath string) ([]AudioSegment, error) {
	// 1. 获取音频总时长
	duration, err := p.getAudioDuration(audioPath)
	if err != nil {
		return nil, err
	}

	// 2. 如果时长小于3分钟，直接返回
	if duration <= p.maxSegmentDuration {
		return []AudioSegment{{
			StartTime: 0,
			EndTime:   duration,
			Duration:  duration,
			FilePath:  audioPath,
		}}, nil
	}

	// 3. 计算分段数量
	segmentCount := int(math.Ceil(duration / p.maxSegmentDuration))
	segments := make([]AudioSegment, segmentCount)

	// 4. 使用FFmpeg分割音频
	for i := 0; i < segmentCount; i++ {
		startTime := float64(i) * p.maxSegmentDuration
		endTime := math.Min(startTime+p.maxSegmentDuration, duration)

		segmentPath := filepath.Join(p.tempDir, fmt.Sprintf("segment_%d.mp3", i))

		// FFmpeg命令: ffmpeg -i input.mp3 -ss start_time -t duration -c copy output.mp3
		cmd := exec.Command("ffmpeg",
			"-i", audioPath,
			"-ss", fmt.Sprintf("%.2f", startTime),
			"-t", fmt.Sprintf("%.2f", endTime-startTime),
			"-c", "copy",
			"-y", // 覆盖输出文件
			segmentPath)

		if err := cmd.Run(); err != nil {
			return nil, fmt.Errorf("failed to split audio segment %d: %v", i, err)
		}

		segments[i] = AudioSegment{
			StartTime: startTime,
			EndTime:   endTime,
			Duration:  endTime - startTime,
			FilePath:  segmentPath,
		}
	}

	return segments, nil
}

// getAudioDuration 获取音频时长
func (f *BilibiliFetcher) getAudioDuration(audioPath string) (float64, error) {
	// 使用FFprobe获取音频时长
	cmd := exec.Command("ffprobe",
		"-v", "quiet",
		"-show_entries", "format=duration",
		"-of", "csv=p=0",
		audioPath)

	output, err := cmd.Output()
	if err != nil {
		return 0, fmt.Errorf("failed to get audio duration: %v", err)
	}

	duration, err := strconv.ParseFloat(strings.TrimSpace(string(output)), 64)
	if err != nil {
		return 0, fmt.Errorf("failed to parse duration: %v", err)
	}

	return duration, nil
}

// getAudioDuration 获取音频时长 (AudioProcessor版本)
func (p *AudioProcessor) getAudioDuration(audioPath string) (float64, error) {
	// 使用FFprobe获取音频时长
	cmd := exec.Command("ffprobe",
		"-v", "quiet",
		"-show_entries", "format=duration",
		"-of", "csv=p=0",
		audioPath)

	output, err := cmd.Output()
	if err != nil {
		return 0, fmt.Errorf("failed to get audio duration: %v", err)
	}

	duration, err := strconv.ParseFloat(strings.TrimSpace(string(output)), 64)
	if err != nil {
		return 0, fmt.Errorf("failed to parse duration: %v", err)
	}

	return duration, nil
}

// transcribeSegments 并发转写所有分段
func (p *AudioProcessor) transcribeSegments(segments []AudioSegment) error {
	var wg sync.WaitGroup
	errChan := make(chan error, len(segments))

	// 限制并发数量，避免API限制
	semaphore := make(chan struct{}, p.maxConcurrency) // 使用配置中的并发数

	for i := range segments {
		wg.Add(1)
		go func(segment *AudioSegment) {
			defer wg.Done()

			// 获取信号量
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			// 转写音频分段
			transcript, err := p.transcribeAudio(segment.FilePath)
			if err != nil {
				errChan <- fmt.Errorf("segment %d transcription failed: %v",
					int(segment.StartTime/p.maxSegmentDuration), err)
				return
			}

			segment.Transcript = transcript
		}(&segments[i])
	}

	wg.Wait()
	close(errChan)

	// 检查是否有错误
	for err := range errChan {
		return err
	}

	return nil
}

// transcribeAudio 转写单个音频文件
func (p *AudioProcessor) transcribeAudio(audioPath string) (string, error) {
	// 1. 压缩音频文件以减小大小
	compressedPath, err := p.compressAudio(audioPath)
	if err != nil {
		return "", fmt.Errorf("failed to compress audio: %v", err)
	}
	defer os.Remove(compressedPath) // 清理压缩文件

	// 2. 检查文件大小
	fileInfo, err := os.Stat(compressedPath)
	if err != nil {
		return "", fmt.Errorf("failed to get file info: %v", err)
	}

	if fileInfo.Size() > 5*1024*1024 { // 5MB限制
		return "", fmt.Errorf("audio file too large after compression: %d bytes", fileInfo.Size())
	}

	// 3. 构建请求 - 使用文件URL
	requestBody := map[string]interface{}{
		"model": "qwen-audio-asr-latest",
		"input": map[string]interface{}{
			"audio": "file://" + compressedPath, // 使用文件URL
		},
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %v", err)
	}

	// 4. 发送请求
	req, err := http.NewRequest("POST", "https://dashscope.aliyuncs.com/api/v1/services/aigc/multimodal-generation/generation", strings.NewReader(string(jsonData)))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %v", err)
	}

	req.Header.Set("Authorization", "Bearer "+p.apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: time.Duration(p.timeout) * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %v", err)
	}
	defer resp.Body.Close()

	// 5. 解析响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %v", err)
	}

	var response struct {
		Output struct {
			Text string `json:"text"`
		} `json:"output"`
		Usage struct {
			TotalTokens int `json:"total_tokens"`
		} `json:"usage"`
	}

	if err := json.Unmarshal(body, &response); err != nil {
		return "", fmt.Errorf("failed to parse response: %v, body: %s", err, string(body))
	}

	return response.Output.Text, nil
}

// compressAudio 压缩音频文件
func (p *AudioProcessor) compressAudio(audioPath string) (string, error) {
	// 生成压缩后的文件路径
	compressedPath := strings.TrimSuffix(audioPath, filepath.Ext(audioPath)) + "_compressed.mp3"

	// 使用FFmpeg压缩音频
	cmd := exec.Command("ffmpeg",
		"-i", audioPath,
		"-acodec", "mp3",
		"-ab", "64k", // 比特率64kbps
		"-ar", "22050", // 采样率22.05kHz
		"-ac", "1", // 单声道
		"-y", // 覆盖输出文件
		compressedPath)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("ffmpeg compression failed: %v, output: %s", err, string(output))
	}

	// 检查压缩后的文件大小
	fileInfo, err := os.Stat(compressedPath)
	if err != nil {
		return "", fmt.Errorf("failed to get compressed file info: %v", err)
	}

	fmt.Printf("原始文件大小: %d bytes, 压缩后大小: %d bytes\n",
		func() int64 {
			if info, err := os.Stat(audioPath); err == nil {
				return info.Size()
			}
			return 0
		}(), fileInfo.Size())

	return compressedPath, nil
}

// mergeTranscripts 合并转写结果
func (p *AudioProcessor) mergeTranscripts(segments []AudioSegment) string {
	var builder strings.Builder

	for i, segment := range segments {
		if i > 0 {
			// 在分段之间添加时间标记
			builder.WriteString(fmt.Sprintf("\n\n[%s] ", p.formatTime(segment.StartTime)))
		}

		// 清理转写结果
		transcript := strings.TrimSpace(segment.Transcript)
		if transcript != "" {
			builder.WriteString(transcript)
		}
	}

	return builder.String()
}

// formatTime 格式化时间
func (p *AudioProcessor) formatTime(seconds float64) string {
	minutes := int(seconds) / 60
	secs := int(seconds) % 60
	return fmt.Sprintf("%02d:%02d", minutes, secs)
}

// cleanupSegments 清理临时文件
func (p *AudioProcessor) cleanupSegments(segments []AudioSegment) {
	for _, segment := range segments {
		if segment.FilePath != "" {
			os.Remove(segment.FilePath)
		}
	}
}

// extractBVID 从URL中提取BVID
func (f *BilibiliFetcher) extractBVID(url string) (string, error) {
	if !f.IsValidURL(url) {
		return "", errors.New("invalid Bilibili video URL")
	}

	// 检查是否是短链接
	if strings.Contains(url, "b23.tv/") && !strings.Contains(url, "BV") {
		fmt.Printf("DEBUG: 检测到短链接，尝试解析: %s\n", url)
		return f.resolveShortURL(url)
	}

	patterns := []string{
		`bilibili\.com/video/(BV[0-9A-Za-z]+)`,
		`b23\.tv/(BV[0-9A-Za-z]+)`,
	}

	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindStringSubmatch(url)
		if len(matches) > 1 {
			return matches[1], nil
		}
	}

	return "", errors.New("failed to extract BVID from URL")
}

// resolveShortURL 解析短链接获取真实URL
func (f *BilibiliFetcher) resolveShortURL(shortURL string) (string, error) {
	fmt.Printf("DEBUG: 开始解析短链接: %s\n", shortURL)

	// 创建HTTP请求
	req, err := http.NewRequest("GET", shortURL, nil)
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %v", err)
	}

	// 设置请求头
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")

	// 发送请求，不跟随重定向
	client := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
		Timeout: time.Second * 10,
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("请求失败: %v", err)
	}
	defer resp.Body.Close()

	// 检查重定向
	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		location := resp.Header.Get("Location")
		if location != "" {
			fmt.Printf("DEBUG: 重定向到: %s\n", location)
			// 从重定向URL中提取BV号
			if strings.Contains(location, "bilibili.com/video/") {
				re := regexp.MustCompile(`bilibili\.com/video/(BV[0-9A-Za-z]+)`)
				matches := re.FindStringSubmatch(location)
				if len(matches) > 1 {
					fmt.Printf("DEBUG: 从重定向URL提取到BV号: %s\n", matches[1])
					return matches[1], nil
				}
			}
		}
	}

	return "", errors.New("无法解析短链接")
}

// getVideoInfo 获取视频信息
func (f *BilibiliFetcher) getVideoInfo(bvid string) (*BilibiliVideoInfo, error) {
	url := fmt.Sprintf("https://api.bilibili.com/x/web-interface/view?bvid=%s", bvid)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	// 设置必要的请求头
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36")
	req.Header.Set("Referer", "https://www.bilibili.com")
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")
	req.Header.Set("Origin", "https://www.bilibili.com")
	req.Header.Set("Sec-Fetch-Site", "same-site")
	req.Header.Set("Sec-Fetch-Mode", "cors")
	req.Header.Set("Sec-Fetch-Dest", "empty")

	// 添加Cookie（可选，但可能会提高成功率）
	req.Header.Set("Cookie", "buvid3=8D7F5104-E1F7-4D21-8F7B-4E7ACFD9C84F18530infoc")

	resp, err := f.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var videoInfo BilibiliVideoInfo
	if err := json.Unmarshal(body, &videoInfo); err != nil {
		return nil, err
	}

	if videoInfo.Code != 0 {
		return nil, fmt.Errorf("获取视频信息失败: %s", videoInfo.Message)
	}

	return &videoInfo, nil
}

// IsValidURL 验证是否为有效的B站视频URL
func (f *BilibiliFetcher) IsValidURL(url string) bool {
	fmt.Printf("DEBUG: 验证B站URL: %s\n", url)

	patterns := []string{
		`bilibili\.com/video/(BV[0-9A-Za-z]+)`,
		`b23\.tv/(BV[0-9A-Za-z]+)`,
		`b23\.tv/([0-9A-Za-z]+)`, // 支持短链接格式
	}

	for i, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindStringSubmatch(url)
		if len(matches) > 1 {
			fmt.Printf("DEBUG: 匹配模式 %d，提取到ID: %s\n", i+1, matches[1])
			return true
		}
	}

	fmt.Printf("DEBUG: 所有模式都不匹配\n")
	return false
}

// uploadToOSS 上传文件到OSS
func (f *BilibiliFetcher) uploadToOSS(localFilePath string) (string, error) {
	// OSS配置
	endpoint := "oss-cn-beijing.aliyuncs.com"
	accessKeyId := "LTAI5t9QbtVpoye6CnqVdX53"
	accessKeySecret := "dgK9U533c2V4S0f5raG433J4NRp9zU"
	bucketName := "wuya2"

	// 生成唯一的文件名
	fileName := filepath.Base(localFilePath)
	objectName := fmt.Sprintf("bilibili/%d_%s", time.Now().Unix(), fileName)

	// 创建OSSClient实例
	client, err := oss.New(endpoint, accessKeyId, accessKeySecret)
	if err != nil {
		return "", fmt.Errorf("创建OSS客户端失败: %v", err)
	}

	// 获取存储空间
	bucket, err := client.Bucket(bucketName)
	if err != nil {
		return "", fmt.Errorf("获取存储空间失败: %v", err)
	}

	// 上传文件
	err = bucket.PutObjectFromFile(objectName, localFilePath)
	if err != nil {
		return "", fmt.Errorf("上传文件失败: %v", err)
	}

	fmt.Printf("文件上传成功: %s\n", objectName)
	return objectName, nil
}

// getOSSURL 获取OSS文件URL
func (f *BilibiliFetcher) getOSSURL(objectName string) (string, error) {
	// OSS配置
	endpoint := "oss-cn-beijing.aliyuncs.com"
	accessKeyId := "LTAI5t9QbtVpoye6CnqVdX53"
	accessKeySecret := "dgK9U533c2V4S0f5raG433J4NRp9zU"
	bucketName := "wuya2"

	// 创建OSSClient实例
	client, err := oss.New(endpoint, accessKeyId, accessKeySecret)
	if err != nil {
		return "", fmt.Errorf("创建OSS客户端失败: %v", err)
	}

	// 获取存储空间
	bucket, err := client.Bucket(bucketName)
	if err != nil {
		return "", fmt.Errorf("获取存储空间失败: %v", err)
	}

	// 获取文件的签名URL，有效期为1小时
	signedURL, err := bucket.SignURL(objectName, oss.HTTPGet, 3600)
	if err != nil {
		return "", fmt.Errorf("获取签名URL失败: %v", err)
	}

	fmt.Printf("获取到OSS URL: %s\n", signedURL)
	return signedURL, nil
}

// processLongAudio 处理长音频（大于3分钟）
func (f *BilibiliFetcher) processLongAudio(audioPath string, duration float64) (string, error) {
	// 分段时长设置为2分钟（120秒）
	segmentDuration := 120.0

	// 计算分段数量
	segmentCount := int(math.Ceil(duration / segmentDuration))
	fmt.Printf("音频将分为 %d 段，每段 %.1f 秒\n", segmentCount, segmentDuration)

	// 创建分段
	segments := make([]AudioSegment, segmentCount)

	// 使用FFmpeg分割音频
	for i := 0; i < segmentCount; i++ {
		startTime := float64(i) * segmentDuration
		endTime := math.Min(startTime+segmentDuration, duration)

		// 生成分段文件路径
		segmentPath := filepath.Join(filepath.Dir(audioPath), fmt.Sprintf("segment_%d.mp3", i))

		// FFmpeg命令分割音频
		cmd := exec.Command("ffmpeg",
			"-i", audioPath,
			"-ss", fmt.Sprintf("%.2f", startTime),
			"-t", fmt.Sprintf("%.2f", endTime-startTime),
			"-c", "copy",
			"-y", // 覆盖输出文件
			segmentPath)

		if err := cmd.Run(); err != nil {
			return "", fmt.Errorf("failed to split audio segment %d: %v", i, err)
		}

		segments[i] = AudioSegment{
			StartTime: startTime,
			EndTime:   endTime,
			Duration:  endTime - startTime,
			FilePath:  segmentPath,
		}

		fmt.Printf("分段 %d: %.1f - %.1f 秒\n", i+1, startTime, endTime)
	}

	// 并发处理所有分段
	var wg sync.WaitGroup
	errChan := make(chan error, segmentCount)

	// 限制并发数量
	semaphore := make(chan struct{}, 3) // 最多3个并发

	for i := range segments {
		wg.Add(1)
		go func(segment *AudioSegment, segmentIndex int) {
			defer wg.Done()

			// 获取信号量
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			fmt.Printf("开始处理分段 %d...\n", segmentIndex+1)

			// 上传分段到OSS
			objectName, err := f.uploadToOSS(segment.FilePath)
			if err != nil {
				errChan <- fmt.Errorf("分段 %d 上传失败: %v", segmentIndex+1, err)
				return
			}

			// 获取OSS URL
			ossURL, err := f.getOSSURL(objectName)
			if err != nil {
				errChan <- fmt.Errorf("分段 %d 获取OSS URL失败: %v", segmentIndex+1, err)
				return
			}

			// 调用qwenasr转写
			transcript, err := f.transcribeWithQwen(ossURL)
			if err != nil {
				errChan <- fmt.Errorf("分段 %d 转写失败: %v", segmentIndex+1, err)
				return
			}

			segment.Transcript = transcript
			fmt.Printf("分段 %d 处理完成\n", segmentIndex+1)

			// 清理分段文件
			os.Remove(segment.FilePath)

		}(&segments[i], i)
	}

	wg.Wait()
	close(errChan)

	// 检查是否有错误
	for err := range errChan {
		return "", err
	}

	// 合并转写结果
	transcript := f.mergeTranscripts(segments)

	return transcript, nil
}

// mergeTranscripts 合并转写结果
func (f *BilibiliFetcher) mergeTranscripts(segments []AudioSegment) string {
	var builder strings.Builder

	for i, segment := range segments {
		if i > 0 {
			// 在分段之间添加时间标记
			builder.WriteString(fmt.Sprintf("\n\n[%s] ", f.formatTime(segment.StartTime)))
		}

		// 清理转写结果
		transcript := strings.TrimSpace(segment.Transcript)
		if transcript != "" {
			builder.WriteString(transcript)
		}
	}

	return builder.String()
}

// formatTime 格式化时间
func (f *BilibiliFetcher) formatTime(seconds float64) string {
	minutes := int(seconds) / 60
	secs := int(seconds) % 60
	return fmt.Sprintf("%02d:%02d", minutes, secs)
}

// transcribeWithQwen 使用通义千问ASR进行音频转文本
func (f *BilibiliFetcher) transcribeWithQwen(audioURL string) (string, error) {
	apiKey := "sk-a764ba77b71a47c88378d445fb375152"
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
	body, err := ioutil.ReadAll(resp.Body)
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

// downloadBilibiliVideo 专门的B站视频下载函数，提供多种策略
func downloadBilibiliVideo(url string, outputPath string) error {
	// 首先获取B站安全令牌
	secToken, err := getBilibiliSecToken(url)
	if err != nil {
		fmt.Printf("获取安全令牌失败: %v，尝试不使用令牌下载\n", err)
	} else {
		fmt.Printf("获取到安全令牌: %s\n", secToken[:50]+"...")
	}

	// 策略1: 标准下载
	strategies := []struct {
		name string
		args []string
	}{
		{
			name: "标准下载",
			args: []string{
				"-x", "--audio-format", "mp3", "--audio-quality", "0",
				"--user-agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
				"--referer", "https://www.bilibili.com",
				"--cookies-from-browser", "chrome",
				"--retries", "3", "--fragment-retries", "3",
				"--sleep-interval", "2", "--max-sleep-interval", "5",
				"-o", outputPath, url,
			},
		},
		{
			name: "备用策略1",
			args: []string{
				"-x", "--audio-format", "mp3", "--audio-quality", "0",
				"--user-agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
				"--referer", "https://www.bilibili.com",
				"--no-check-certificates", "--ignore-errors",
				"--retries", "5", "--fragment-retries", "5",
				"--sleep-interval", "3", "--max-sleep-interval", "8",
				"-o", outputPath, url,
			},
		},
		{
			name: "备用策略2",
			args: []string{
				"-x", "--audio-format", "mp3", "--audio-quality", "0",
				"--user-agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
				"--referer", "https://www.bilibili.com",
				"--extractor-args", "bilibili:username=;password=",
				"--retries", "10", "--fragment-retries", "10",
				"--sleep-interval", "5", "--max-sleep-interval", "10",
				"--force-generic-extractor",
				"-o", outputPath, url,
			},
		},
	}

	// 如果有安全令牌，添加到所有策略中
	if secToken != "" {
		for i := range strategies {
			strategies[i].args = append(strategies[i].args, "--add-header", "X-BILI-SEC-TOKEN: "+secToken)
		}
	}

	for i, strategy := range strategies {
		fmt.Printf("尝试策略 %d: %s\n", i+1, strategy.name)

		cmd := exec.Command("yt-dlp", strategy.args...)
		output, err := cmd.CombinedOutput()

		if err == nil {
			// 检查文件是否存在
			if _, statErr := os.Stat(outputPath); statErr == nil {
				fmt.Printf("策略 %d 成功: %s\n", i+1, strategy.name)
				return nil
			}
		}

		fmt.Printf("策略 %d 失败: %v, 输出: %s\n", i+1, err, string(output))

		// 如果不是最后一个策略，等待一下再尝试下一个
		if i < len(strategies)-1 {
			time.Sleep(2 * time.Second)
		}
	}

	return fmt.Errorf("所有下载策略都失败了")
}

// getBilibiliSecToken 获取B站安全令牌
func getBilibiliSecToken(url string) (string, error) {
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	req, err := http.NewRequest("HEAD", url, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	req.Header.Set("Referer", "https://www.bilibili.com")

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	// 从响应头中获取安全令牌
	for _, cookie := range resp.Cookies() {
		if cookie.Name == "X-BILI-SEC-TOKEN" {
			return cookie.Value, nil
		}
	}

	// 如果没有找到Cookie，尝试从Set-Cookie头中解析
	setCookie := resp.Header.Get("Set-Cookie")
	if setCookie != "" {
		// 简单的Cookie解析
		if strings.Contains(setCookie, "X-BILI-SEC-TOKEN=") {
			start := strings.Index(setCookie, "X-BILI-SEC-TOKEN=")
			if start != -1 {
				start += len("X-BILI-SEC-TOKEN=")
				end := strings.Index(setCookie[start:], ";")
				if end == -1 {
					end = len(setCookie)
				} else {
					end += start
				}
				return setCookie[start:end], nil
			}
		}
	}

	return "", fmt.Errorf("未找到安全令牌")
}
