package service

import (
	"errors"
	"time"

	"ainotes/internal/model"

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
	Title    string `json:"title" binding:"required"`
	Content  string `json:"content"`
	Category string `json:"category"`
	Tags     string `json:"tags"`
}

// UpdateNoteRequest 更新笔记请求
type UpdateNoteRequest struct {
	Title    string `json:"title"`
	Content  string `json:"content"`
	Category string `json:"category"`
	Tags     string `json:"tags"`
}

// CreateNote 创建笔记
func (s *NoteService) CreateNote(userID uint, req *CreateNoteRequest) (*model.Note, error) {
	note := &model.Note{
		UserID:   userID,
		Title:    req.Title,
		Content:  req.Content,
		Category: req.Category,
		Tags:     req.Tags,
	}

	if err := s.db.Create(note).Error; err != nil {
		return nil, err
	}

	return note, nil
}

// GetNoteByID 根据ID获取笔记
func (s *NoteService) GetNoteByID(userID uint, noteID uint) (*model.Note, error) {
	var note model.Note
	err := s.db.Where("id = ? AND user_id = ? AND is_deleted = ?", noteID, userID, false).First(&note).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("笔记不存在")
		}
		return nil, err
	}
	return &note, nil
}

// GetNotesByUserID 获取用户的所有笔记
func (s *NoteService) GetNotesByUserID(userID uint, page, pageSize int) ([]model.Note, int64, error) {
	var notes []model.Note
	var total int64

	// 获取总数
	if err := s.db.Model(&model.Note{}).Where("user_id = ? AND is_deleted = ?", userID, false).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取分页数据
	offset := (page - 1) * pageSize
	err := s.db.Where("user_id = ? AND is_deleted = ?", userID, false).
		Order("updated_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&notes).Error

	if err != nil {
		return nil, 0, err
	}

	return notes, total, nil
}

// UpdateNote 更新笔记
func (s *NoteService) UpdateNote(userID uint, noteID uint, req *UpdateNoteRequest) (*model.Note, error) {
	note, err := s.GetNoteByID(userID, noteID)
	if err != nil {
		return nil, err
	}

	// 更新字段
	if req.Title != "" {
		note.Title = req.Title
	}
	if req.Content != "" {
		note.Content = req.Content
	}
	note.Category = req.Category
	note.Tags = req.Tags
	note.UpdatedAt = time.Now()

	if err := s.db.Save(note).Error; err != nil {
		return nil, err
	}

	return note, nil
}

// DeleteNote 删除笔记（软删除）
func (s *NoteService) DeleteNote(userID uint, noteID uint) error {
	note, err := s.GetNoteByID(userID, noteID)
	if err != nil {
		return err
	}

	note.IsDeleted = true
	note.UpdatedAt = time.Now()

	return s.db.Save(note).Error
}

// SearchNotes 搜索笔记
func (s *NoteService) SearchNotes(userID uint, keyword string, page, pageSize int) ([]model.Note, int64, error) {
	var notes []model.Note
	var total int64

	query := s.db.Where("user_id = ? AND is_deleted = ?", userID, false)
	if keyword != "" {
		query = query.Where("title LIKE ? OR content LIKE ? OR tags LIKE ?",
			"%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%")
	}

	// 获取总数
	if err := query.Model(&model.Note{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取分页数据
	offset := (page - 1) * pageSize
	err := query.Order("updated_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&notes).Error

	if err != nil {
		return nil, 0, err
	}

	return notes, total, nil
}

// GetNotesByCategory 根据分类获取笔记
func (s *NoteService) GetNotesByCategory(userID uint, category string, page, pageSize int) ([]model.Note, int64, error) {
	var notes []model.Note
	var total int64

	query := s.db.Where("user_id = ? AND category = ? AND is_deleted = ?", userID, category, false)

	// 获取总数
	if err := query.Model(&model.Note{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取分页数据
	offset := (page - 1) * pageSize
	err := query.Order("updated_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&notes).Error

	if err != nil {
		return nil, 0, err
	}

	return notes, total, nil
}
