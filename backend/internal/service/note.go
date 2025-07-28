package service

import (
	"ainotes/internal/model"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

// NoteService 笔记服务
type NoteService struct {
	db *gorm.DB
}

// NewNoteService 创建笔记服务实例
func NewNoteService(db *gorm.DB) *NoteService {
	return &NoteService{db: db}
}

// CreateNoteRequest 创建笔记请求
type CreateNoteRequest struct {
	Title      string `json:"title" binding:"required"`
	Content    string `json:"content"`
	CategoryID *uint  `json:"category_id"`
}

// UpdateNoteRequest 更新笔记请求
type UpdateNoteRequest struct {
	Title      string `json:"title"`
	Content    string `json:"content"`
	CategoryID *uint  `json:"category_id"`
}

// CreateNote 创建笔记
func (s *NoteService) CreateNote(userID uint, req *CreateNoteRequest) (*model.Note, error) {
	note := &model.Note{
		Title:      req.Title,
		Content:    req.Content,
		CategoryID: req.CategoryID,
		UserID:     userID,
		// 明确设置来源相关字段的默认值
		SourceType:     "manual", // 手动创建的笔记
		SourceURL:      "",
		SourceAuthor:   "",
		SourcePlatform: "",
		// PublishTime 保持为零值，数据库会处理为NULL
		// 音频相关字段使用默认值
		AudioURL:      "",
		AudioDuration: 0,
		AudioStatus:   "pending",
		AudioError:    "",
	}

	if err := s.db.Create(note).Error; err != nil {
		return nil, err
	}

	return note, nil
}

// GetNotes 获取笔记列表
func (s *NoteService) GetNotes(userID uint, categoryID *uint, page, pageSize int) ([]model.Note, int64, error) {
	var notes []model.Note
	var total int64

	query := s.db.Model(&model.Note{}).Where("user_id = ?", userID)

	if categoryID != nil {
		query = query.Where("category_id = ?", *categoryID)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取分页数据
	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("updated_at DESC").Find(&notes).Error; err != nil {
		return nil, 0, err
	}

	return notes, total, nil
}

// GetNoteByID 根据ID获取笔记
func (s *NoteService) GetNoteByID(userID, noteID uint) (*model.Note, error) {
	var note model.Note
	if err := s.db.Where("id = ? AND user_id = ?", noteID, userID).First(&note).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("笔记不存在")
		}
		return nil, err
	}
	return &note, nil
}

// UpdateNote 更新笔记
func (s *NoteService) UpdateNote(userID, noteID uint, req *UpdateNoteRequest) error {
	result := s.db.Model(&model.Note{}).Where("id = ? AND user_id = ?", noteID, userID).Updates(map[string]interface{}{
		"title":       req.Title,
		"content":     req.Content,
		"category_id": req.CategoryID,
	})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("笔记不存在")
	}

	return nil
}

// DeleteNote 删除笔记
func (s *NoteService) DeleteNote(userID, noteID uint) error {
	result := s.db.Where("id = ? AND user_id = ?", noteID, userID).Delete(&model.Note{})
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("笔记不存在")
	}

	return nil
}

// SearchNotes 搜索笔记（支持分类筛选和全文搜索）
func (s *NoteService) SearchNotes(userID uint, keyword string, categoryID *uint, page, pageSize int) ([]model.Note, int64, error) {
	var notes []model.Note
	var total int64

	// 构建基础查询
	query := s.db.Model(&model.Note{}).Where("user_id = ?", userID)

	// 添加分类筛选
	if categoryID != nil {
		query = query.Where("category_id = ?", *categoryID)
	}

	// 添加全文搜索
	if keyword != "" {
		// 使用ngram全文搜索，支持中文分词
		query = query.Where("MATCH(title, content) AGAINST(? IN NATURAL LANGUAGE MODE)", keyword)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取分页数据
	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("updated_at DESC").Find(&notes).Error; err != nil {
		return nil, 0, err
	}

	return notes, total, nil
}

// SearchNotesLegacy 保留原有的搜索方法作为备用（使用LIKE搜索）
func (s *NoteService) SearchNotesLegacy(userID uint, keyword string, categoryID *uint, page, pageSize int) ([]model.Note, int64, error) {
	var notes []model.Note
	var total int64

	query := s.db.Model(&model.Note{}).Where("user_id = ? AND (title LIKE ? OR content LIKE ?)",
		userID, "%"+keyword+"%", "%"+keyword+"%")

	// 添加分类筛选
	if categoryID != nil {
		query = query.Where("category_id = ?", *categoryID)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取分页数据
	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("updated_at DESC").Find(&notes).Error; err != nil {
		return nil, 0, err
	}

	return notes, total, nil
}

// CreateNoteFromURLRequest 从URL创建笔记的请求
type CreateNoteFromURLRequest struct {
	URL        string `json:"url" binding:"required"`
	CategoryID *uint  `json:"category_id"`
}

// 注册内容采集器
var contentFetchers = map[string]ContentFetcher{
	"wechat":   NewWeChatFetcher(),
	"bilibili": NewBilibiliFetcher(),
	"douyin":   NewDouyinFetcher(),
}

// CreateNoteFromURL 从URL创建笔记
func (s *NoteService) CreateNoteFromURL(userID uint, req *CreateNoteFromURLRequest) (*model.Note, error) {
	// 根据URL识别平台
	var fetcher ContentFetcher
	for _, f := range contentFetchers {
		switch f.(type) {
		case *WeChatFetcher:
			if f.(*WeChatFetcher).IsValidURL(req.URL) {
				fetcher = f
				break
			}
		case *BilibiliFetcher:
			if f.(*BilibiliFetcher).IsValidURL(req.URL) {
				fetcher = f
				break
			}
		case *DouyinFetcher:
			if f.(*DouyinFetcher).isValidURL(req.URL) {
				fetcher = f
				break
			}
		}
	}

	if fetcher == nil {
		return nil, errors.New("不支持的链接类型")
	}

	// 获取内容
	content, err := fetcher.Fetch(req.URL)
	if err != nil {
		return nil, fmt.Errorf("获取内容失败: %v", err)
	}

	// 创建笔记
	note := &model.Note{
		Title:          content.Title,
		Content:        content.Content,
		UserID:         userID,
		CategoryID:     req.CategoryID,
		SourceType:     content.Platform,
		SourceURL:      content.SourceURL,
		SourceAuthor:   content.Author,
		SourcePlatform: content.Platform,
		PublishTime:    content.PublishTime, // 现在是指针类型，可以直接赋值
	}

	if err := s.db.Create(note).Error; err != nil {
		return nil, err
	}

	return note, nil
}

// FetchContentFromURL 从URL获取内容（不保存到数据库）
func (s *NoteService) FetchContentFromURL(req *CreateNoteFromURLRequest) (*FetchedContent, error) {
	// 根据URL识别平台
	var fetcher ContentFetcher
	for _, f := range contentFetchers {
		switch f.(type) {
		case *WeChatFetcher:
			if f.(*WeChatFetcher).IsValidURL(req.URL) {
				fetcher = f
				break
			}
		case *BilibiliFetcher:
			if f.(*BilibiliFetcher).IsValidURL(req.URL) {
				fetcher = f
				break
			}
		case *DouyinFetcher:
			if f.(*DouyinFetcher).isValidURL(req.URL) {
				fetcher = f
				break
			}
		}
	}

	if fetcher == nil {
		return nil, errors.New("不支持的链接类型")
	}

	// 获取内容
	content, err := fetcher.Fetch(req.URL)
	if err != nil {
		return nil, fmt.Errorf("获取内容失败: %v", err)
	}

	return content, nil
}
