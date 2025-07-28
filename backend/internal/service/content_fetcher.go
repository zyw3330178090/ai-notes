package service

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

// FetchedContent 采集到的内容
type FetchedContent struct {
	Title       string     `json:"title"`
	Content     string     `json:"content"`
	Author      string     `json:"author"`
	PublishTime *time.Time `json:"publish_time"`
	SourceURL   string     `json:"source_url"`
	Platform    string     `json:"platform"`
}

// ContentFetcher 内容采集接口
type ContentFetcher interface {
	// Fetch 获取内容
	Fetch(url string) (*FetchedContent, error)
	// GetPlatform 获取平台名称
	GetPlatform() string
}

// BaseFetcher 基础采集器
type BaseFetcher struct {
	client *http.Client
}

// NewBaseFetcher 创建基础采集器
func NewBaseFetcher() *BaseFetcher {
	return &BaseFetcher{
		client: &http.Client{
			Timeout: time.Second * 30,
		},
	}
}

// FetchHTML 获取HTML内容
func (f *BaseFetcher) FetchHTML(url string) (*goquery.Document, error) {
	// 创建请求
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	// 设置请求头
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36")

	// 发送请求
	resp, err := f.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// 检查响应状态
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("failed to fetch content, status code: " + resp.Status)
	}

	// 读取响应内容
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// 创建goquery文档
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(body)))
	if err != nil {
		return nil, err
	}

	return doc, nil
}

// CleanHTML 清理HTML内容
func (f *BaseFetcher) CleanHTML(html string) string {
	// 移除script标签
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return html
	}

	// 移除不需要的标签
	doc.Find("script, style, iframe, link").Remove()

	// 获取清理后的HTML
	cleanHTML, err := doc.Find("body").Html()
	if err != nil {
		return html
	}

	return cleanHTML
}

// ExtractText 提取纯文本
func (f *BaseFetcher) ExtractText(doc *goquery.Document, selector string) string {
	return strings.TrimSpace(doc.Find(selector).Text())
}

// ParseTime 解析时间
func (f *BaseFetcher) ParseTime(timeStr string) (time.Time, error) {
	layouts := []string{
		"2006-01-02 15:04:05",
		"2006-01-02",
		"2006年01月02日 15:04:05",
		"2006年01月02日",
		time.RFC3339,
	}

	for _, layout := range layouts {
		if t, err := time.Parse(layout, timeStr); err == nil {
			return t, nil
		}
	}

	return time.Time{}, errors.New("unsupported time format")
}
