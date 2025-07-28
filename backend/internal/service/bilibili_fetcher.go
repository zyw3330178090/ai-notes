package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// BilibiliFetcher B站内容采集器
type BilibiliFetcher struct {
	*BaseFetcher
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

	// 获取字幕内容
	subtitleContent := ""
	if len(videoInfo.Data.Subtitle.List) > 0 {
		fmt.Printf("发现字幕，URL: %s\n", videoInfo.Data.Subtitle.List[0].SubtitleURL)
		subtitleContent, err = f.getSubtitleContent(videoInfo.Data.Subtitle.List[0].SubtitleURL)
		if err != nil {
			// 字幕获取失败不影响整体结果
			fmt.Printf("获取字幕失败: %v\n", err)
		}
	} else {
		fmt.Println("未找到字幕")
	}

	// 构建内容
	publishTime := time.Unix(videoInfo.Data.PublishTime, 0)
	content := &FetchedContent{
		Title:       videoInfo.Data.Title,
		Author:      videoInfo.Data.Owner.Name,
		SourceURL:   url,
		Platform:    f.GetPlatform(),
		PublishTime: &publishTime,
	}

	// 组合内容
	var contentBuilder strings.Builder

	// 添加视频时长
	minutes := videoInfo.Data.Duration / 60
	seconds := videoInfo.Data.Duration % 60
	contentBuilder.WriteString(fmt.Sprintf("视频时长：%d分%d秒\n\n", minutes, seconds))

	// 添加视频描述
	if videoInfo.Data.Description != "" {
		contentBuilder.WriteString("视频描述：\n")
		contentBuilder.WriteString(videoInfo.Data.Description)
		contentBuilder.WriteString("\n\n")
	}

	// 添加动态内容
	if videoInfo.Data.Dynamic != "" {
		contentBuilder.WriteString("视频动态：\n")
		contentBuilder.WriteString(videoInfo.Data.Dynamic)
		contentBuilder.WriteString("\n\n")
	}

	// 添加字幕内容
	if subtitleContent != "" {
		contentBuilder.WriteString("视频字幕：\n")
		contentBuilder.WriteString(subtitleContent)
	}

	content.Content = contentBuilder.String()
	fmt.Printf("生成的内容：\n%s\n", content.Content)

	return content, nil
}

// extractBVID 从URL中提取BVID
func (f *BilibiliFetcher) extractBVID(url string) (string, error) {
	if !f.IsValidURL(url) {
		return "", errors.New("invalid Bilibili video URL")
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

	// 打印响应状态和头部信息（调试用）
	fmt.Printf("Response Status: %s\n", resp.Status)
	fmt.Printf("Response Headers: %v\n", resp.Header)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// 打印响应内容（调试用）
	fmt.Printf("Response Body: %s\n", string(body))

	var videoInfo BilibiliVideoInfo
	if err := json.Unmarshal(body, &videoInfo); err != nil {
		return nil, err
	}

	if videoInfo.Code != 0 {
		return nil, fmt.Errorf("获取视频信息失败: %s", videoInfo.Message)
	}

	return &videoInfo, nil
}

// getSubtitleContent 获取字幕内容
func (f *BilibiliFetcher) getSubtitleContent(url string) (string, error) {
	if !strings.HasPrefix(url, "http") {
		url = "https:" + url
	}

	resp, err := f.client.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	// B站字幕是JSON格式
	var subtitle struct {
		Body []struct {
			Content string  `json:"content"`
			From    float64 `json:"from"`
		} `json:"body"`
	}

	if err := json.Unmarshal(body, &subtitle); err != nil {
		return "", err
	}

	// 提取纯文本
	var textBuilder strings.Builder
	for _, line := range subtitle.Body {
		textBuilder.WriteString(line.Content)
		textBuilder.WriteString("\n")
	}

	return textBuilder.String(), nil
}

// IsValidURL 验证是否为有效的B站视频URL
func (f *BilibiliFetcher) IsValidURL(url string) bool {
	patterns := []string{
		`bilibili\.com/video/(BV[0-9A-Za-z]+)`,
		`b23\.tv/(BV[0-9A-Za-z]+)`,
	}

	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindStringSubmatch(url)
		if len(matches) > 1 {
			return true
		}
	}

	return false
}
