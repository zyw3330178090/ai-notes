package service

import (
	"errors"
	"fmt"
	"math/rand"
	"net/http"
	"net/http/cookiejar"
	"regexp"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

// WeChatFetcher 微信公众号内容采集器
type WeChatFetcher struct {
	*BaseFetcher
	userAgents []string
}

// NewWeChatFetcher 创建微信公众号内容采集器
func NewWeChatFetcher() *WeChatFetcher {
	// 创建 cookie jar
	jar, _ := cookiejar.New(nil)

	// 初始化带 cookie 的客户端
	client := &http.Client{
		Timeout: time.Second * 30,
		Jar:     jar,
	}

	return &WeChatFetcher{
		BaseFetcher: &BaseFetcher{client: client},
		userAgents: []string{
			"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36",
			"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36",
			"Mozilla/5.0 (iPhone; CPU iPhone OS 14_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/14.1.1 Mobile/15E148 Safari/604.1",
			"Mozilla/5.0 (iPad; CPU OS 14_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/14.1.1 Mobile/15E148 Safari/604.1",
		},
	}
}

// GetPlatform 获取平台名称
func (f *WeChatFetcher) GetPlatform() string {
	return "wechat"
}

// Fetch 获取微信公众号文章内容
func (f *WeChatFetcher) Fetch(url string) (*FetchedContent, error) {
	// 验证URL
	if !f.IsValidURL(url) {
		return nil, errors.New("invalid WeChat article URL")
	}

	// 获取页面内容
	doc, err := f.fetchWithRetry(url, 3)
	if err != nil {
		return nil, err
	}

	// 检查是否遇到验证页面
	if f.isVerificationPage(doc) {
		return nil, errors.New("encountered verification page, please try again later")
	}

	// 提取内容
	content := &FetchedContent{
		SourceURL: url,
		Platform:  f.GetPlatform(),
	}

	// 提取标题
	content.Title = f.ExtractText(doc, "#activity-name, .rich_media_title")
	if content.Title == "" {
		return nil, errors.New("failed to extract title")
	}

	// 提取作者
	content.Author = f.ExtractText(doc, "#js_name, .rich_media_meta_text")
	if content.Author == "" {
		// 尝试其他选择器
		content.Author = f.ExtractText(doc, ".profile_nickname")
	}

	// 提取发布时间
	timeStr := f.ExtractText(doc, "#publish_time, .rich_media_meta_text")
	if timeStr != "" {
		if t, err := f.ParseTime(timeStr); err == nil {
			content.PublishTime = &t
		}
	}

	// 如果没有找到发布时间，使用当前时间
	if content.PublishTime == nil {
		now := time.Now()
		content.PublishTime = &now
	}

	// 提取正文内容
	articleContent, err := doc.Find("#js_content, .rich_media_content").Html()
	if err != nil {
		return nil, errors.New("failed to extract content")
	}

	// 清理内容
	content.Content = f.cleanContent(articleContent)
	if content.Content == "" {
		return nil, errors.New("empty content after cleaning")
	}

	return content, nil
}

// fetchWithRetry 带重试的页面获取
func (f *WeChatFetcher) fetchWithRetry(url string, maxRetries int) (*goquery.Document, error) {
	var lastErr error
	for i := 0; i < maxRetries; i++ {
		// 随机延迟
		time.Sleep(time.Duration(rand.Intn(2000)) * time.Millisecond)

		// 创建请求
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			lastErr = err
			continue
		}

		// 设置随机User-Agent
		req.Header.Set("User-Agent", f.userAgents[rand.Intn(len(f.userAgents))])
		req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8")
		req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")
		req.Header.Set("Connection", "keep-alive")
		req.Header.Set("Upgrade-Insecure-Requests", "1")

		// 发送请求
		resp, err := f.client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		defer resp.Body.Close()

		// 检查响应状态
		if resp.StatusCode != http.StatusOK {
			lastErr = errors.New("failed to fetch content, status code: " + resp.Status)
			continue
		}

		// 创建goquery文档
		doc, err := goquery.NewDocumentFromReader(resp.Body)
		if err != nil {
			lastErr = err
			continue
		}

		return doc, nil
	}

	return nil, fmt.Errorf("failed after %d retries: %v", maxRetries, lastErr)
}

// isVerificationPage 检查是否是验证页面
func (f *WeChatFetcher) isVerificationPage(doc *goquery.Document) bool {
	// 检查特定的验证页面元素
	verifyText := doc.Find("body").Text()
	return strings.Contains(verifyText, "环境异常") ||
		strings.Contains(verifyText, "验证") ||
		strings.Contains(verifyText, "请输入验证码")
}

// IsValidURL 验证是否为有效的微信文章URL
func (f *WeChatFetcher) IsValidURL(url string) bool {
	patterns := []string{
		`^https?://mp\.weixin\.qq\.com/s\?`,
		`^https?://mp\.weixin\.qq\.com/s/`,
	}

	for _, pattern := range patterns {
		if matched, _ := regexp.MatchString(pattern, url); matched {
			return true
		}
	}

	return false
}

// cleanContent 清理文章内容
func (f *WeChatFetcher) cleanContent(html string) string {
	// 创建文档
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return html
	}

	var result strings.Builder

	// 提取并处理文本内容
	doc.Find("body").Children().Each(func(i int, s *goquery.Selection) {
		// 处理标题
		if goquery.NodeName(s) == "h1" || goquery.NodeName(s) == "h2" || goquery.NodeName(s) == "h3" ||
			goquery.NodeName(s) == "h4" || goquery.NodeName(s) == "h5" || goquery.NodeName(s) == "h6" {
			text := strings.TrimSpace(s.Text())
			if text != "" {
				result.WriteString("\n\n" + text + "\n")
			}
			return
		}

		// 处理段落
		if goquery.NodeName(s) == "p" {
			text := strings.TrimSpace(s.Text())
			if text != "" {
				// 移除段落中的多余数字（通常是页面渲染产生的）
				text = regexp.MustCompile(`\s+\d+\s*$`).ReplaceAllString(text, "")
				result.WriteString(text + "\n\n")
			}
			return
		}

		// 处理列表
		if goquery.NodeName(s) == "ul" || goquery.NodeName(s) == "ol" {
			s.Find("li").Each(func(j int, li *goquery.Selection) {
				text := strings.TrimSpace(li.Text())
				if text != "" {
					// 移除列表项中的多余数字
					text = regexp.MustCompile(`\s+\d+\s*$`).ReplaceAllString(text, "")
					result.WriteString("  • " + text + "\n")
				}
			})
			result.WriteString("\n")
			return
		}

		// 处理分隔线
		if goquery.NodeName(s) == "hr" {
			result.WriteString("\n----------------------------------------\n\n")
			return
		}

		// 处理其他块级元素
		if s.Is("section, div, article") {
			text := strings.TrimSpace(s.Text())
			if text != "" {
				// 移除块级元素中的多余数字
				text = regexp.MustCompile(`\s+\d+\s*$`).ReplaceAllString(text, "")
				result.WriteString(text + "\n\n")
			}
			return
		}
	})

	// 处理图片
	doc.Find("img").Each(func(i int, s *goquery.Selection) {
		if src, exists := s.Attr("src"); exists {
			if !strings.HasPrefix(src, "http") {
				src = "https:" + src
			}
			result.WriteString("\n[图片] " + src + "\n\n")
		}
	})

	// 清理连续的空行、空格和特殊字符
	content := result.String()
	content = regexp.MustCompile(`\n{3,}`).ReplaceAllString(content, "\n\n")
	content = regexp.MustCompile(`[ \t]+`).ReplaceAllString(content, " ")
	content = strings.TrimSpace(content)

	// 修复：去除连续标点，只保留一个（Go 不支持反向引用，需用 ReplaceAllStringFunc）
	content = regexp.MustCompile(`[，。！？；：、]{2,}`).ReplaceAllStringFunc(content, func(s string) string {
		return string([]rune(s)[0])
	})

	// 清理特殊字符和多余的标点
	content = regexp.MustCompile(`([，。！？；：、])`).ReplaceAllString(content, "$1")
	content = regexp.MustCompile(`\s*([，。！？；：、])\s*`).ReplaceAllString(content, "$1")

	// 格式化最终内容
	var finalResult strings.Builder
	sections := strings.Split(content, "\n\n")
	for i, section := range sections {
		section = strings.TrimSpace(section)
		if section != "" {
			finalResult.WriteString(section)
			// 如果不是最后一个段落，添加两个换行
			if i < len(sections)-1 {
				finalResult.WriteString("\n\n")
			}
		}
	}

	return finalResult.String()
}
