package service

import (
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

// DouyinFetcher 抖音内容采集器
type DouyinFetcher struct {
	*BaseFetcher
}

// NewDouyinFetcher 创建抖音采集器
func NewDouyinFetcher() *DouyinFetcher {
	return &DouyinFetcher{
		BaseFetcher: NewBaseFetcher(),
	}
}

// GetPlatform 获取平台名称
func (f *DouyinFetcher) GetPlatform() string {
	return "douyin"
}

// Fetch 获取抖音内容
func (f *DouyinFetcher) Fetch(url string) (*FetchedContent, error) {
	// 验证URL
	if !f.isValidURL(url) {
		return nil, errors.New("invalid douyin URL")
	}

	// 获取HTML内容
	doc, err := f.FetchHTML(url)
	if err != nil {
		return nil, err
	}

	// 提取内容
	content := &FetchedContent{
		SourceURL: url,
		Platform:  f.GetPlatform(),
	}

	// 提取标题
	content.Title = f.extractTitle(doc)
	if content.Title == "" {
		content.Title = "抖音视频"
	}

	// 提取作者
	content.Author = f.extractAuthor(doc)

	// 提取内容描述
	content.Content = f.extractContent(doc)

	// 提取发布时间
	publishTime := f.extractPublishTime(doc)
	content.PublishTime = &publishTime

	return content, nil
}

// isValidURL 验证抖音URL
func (f *DouyinFetcher) isValidURL(url string) bool {
	patterns := []string{
		`https?://www\.douyin\.com/video/\d+`,
		`https?://v\.douyin\.com/[a-zA-Z0-9]+`,
		`https?://www\.iesdouyin\.com/share/video/\d+`,
	}

	for _, pattern := range patterns {
		if matched, _ := regexp.MatchString(pattern, url); matched {
			return true
		}
	}
	return false
}

// extractTitle 提取标题
func (f *DouyinFetcher) extractTitle(doc *goquery.Document) string {
	// 尝试多种选择器
	selectors := []string{
		"h1.title",
		".video-title",
		".title",
		"h1",
		".desc",
		".video-desc",
	}

	for _, selector := range selectors {
		title := f.ExtractText(doc, selector)
		if title != "" {
			return title
		}
	}

	// 从meta标签提取
	title := doc.Find("meta[property='og:title']").AttrOr("content", "")
	if title == "" {
		title = doc.Find("meta[name='title']").AttrOr("content", "")
	}
	if title == "" {
		title = doc.Find("title").Text()
	}

	return strings.TrimSpace(title)
}

// extractAuthor 提取作者
func (f *DouyinFetcher) extractAuthor(doc *goquery.Document) string {
	selectors := []string{
		".author-name",
		".user-name",
		".nickname",
		".author",
		".user",
	}

	for _, selector := range selectors {
		author := f.ExtractText(doc, selector)
		if author != "" {
			return author
		}
	}

	// 从meta标签提取
	author := doc.Find("meta[property='og:site_name']").AttrOr("content", "")
	if author == "" {
		author = doc.Find("meta[name='author']").AttrOr("content", "")
	}

	return strings.TrimSpace(author)
}

// extractContent 提取内容描述
func (f *DouyinFetcher) extractContent(doc *goquery.Document) string {
	selectors := []string{
		".video-desc",
		".desc",
		".content",
		".description",
		".video-content",
	}

	for _, selector := range selectors {
		content := f.ExtractText(doc, selector)
		if content != "" {
			return content
		}
	}

	// 从meta标签提取
	content := doc.Find("meta[property='og:description']").AttrOr("content", "")
	if content == "" {
		content = doc.Find("meta[name='description']").AttrOr("content", "")
	}

	// 如果还是没有内容，使用标题作为内容
	if content == "" {
		content = f.extractTitle(doc)
	}

	return strings.TrimSpace(content)
}

// extractPublishTime 提取发布时间
func (f *DouyinFetcher) extractPublishTime(doc *goquery.Document) time.Time {
	selectors := []string{
		".publish-time",
		".time",
		".date",
		".publish-date",
	}

	for _, selector := range selectors {
		timeStr := f.ExtractText(doc, selector)
		if timeStr != "" {
			if t, err := f.ParseTime(timeStr); err == nil {
				return t
			}
		}
	}

	// 如果无法解析时间，返回当前时间
	return time.Now()
}
