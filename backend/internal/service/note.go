package service

import (
	"ainotes/internal/model"
	"errors"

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
	CategoryID uint   `json:"category_id" binding:"required"`
}

// UpdateNoteRequest 更新笔记请求
type UpdateNoteRequest struct {
	Title      string `json:"title"`
	Content    string `json:"content"`
	CategoryID uint   `json:"category_id"`
}

// CreateNote 创建笔记
func (s *NoteService) CreateNote(userID uint, req *CreateNoteRequest) (*model.Note, error) {
	// 检查分类是否存在且属于该用户
	var category model.Category
	if err := s.db.Where("id = ? AND user_id = ?", req.CategoryID, userID).First(&category).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("分类不存在或无权限")
		}
		return nil, err
	}

	note := &model.Note{
		UserID:     userID,
		Title:      req.Title,
		Content:    req.Content,
		CategoryID: req.CategoryID,
	}

	if err := s.db.Create(note).Error; err != nil {
		return nil, err
	}

	// 加载分类信息
	s.db.Model(note).Association("Category").Find(&note.Category)
	return note, nil
}

// GetNotes 获取笔记列表
func (s *NoteService) GetNotes(userID uint, categoryID *uint, page, pageSize int) ([]model.Note, int64, error) {
	var notes []model.Note
	var total int64

	query := s.db.Model(&model.Note{}).Where("user_id = ?", userID)

	// 如果指定了分类，添加分类过滤
	if categoryID != nil {
		query = query.Where("category_id = ?", *categoryID)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	if err := query.Preload("Category").Offset(offset).Limit(pageSize).Find(&notes).Error; err != nil {
		return nil, 0, err
	}

	return notes, total, nil
}

// GetNoteByID 根据ID获取笔记
func (s *NoteService) GetNoteByID(userID uint, noteID uint) (*model.Note, error) {
	var note model.Note
	if err := s.db.Preload("Category").Where("id = ? AND user_id = ?", noteID, userID).First(&note).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("笔记不存在")
		}
		return nil, err
	}
	return &note, nil
}

// UpdateNote 更新笔记
func (s *NoteService) UpdateNote(userID uint, noteID uint, req *UpdateNoteRequest) error {
	// 如果要更新分类，先检查分类是否存在且属于该用户
	if req.CategoryID != 0 {
		var category model.Category
		if err := s.db.Where("id = ? AND user_id = ?", req.CategoryID, userID).First(&category).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("分类不存在或无权限")
			}
			return err
		}
	}

	updates := map[string]interface{}{}
	if req.Title != "" {
		updates["title"] = req.Title
	}
	if req.Content != "" {
		updates["content"] = req.Content
	}
	if req.CategoryID != 0 {
		updates["category_id"] = req.CategoryID
	}

	result := s.db.Model(&model.Note{}).Where("id = ? AND user_id = ?", noteID, userID).Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("笔记不存在或无权限修改")
	}
	return nil
}

// DeleteNote 删除笔记
func (s *NoteService) DeleteNote(userID uint, noteID uint) error {
	result := s.db.Where("id = ? AND user_id = ?", noteID, userID).Delete(&model.Note{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("笔记不存在或无权限删除")
	}
	return nil
}

// SearchNotes 搜索笔记
func (s *NoteService) SearchNotes(userID uint, keyword string, page, pageSize int) ([]model.Note, int64, error) {
	var notes []model.Note
	var total int64

	query := s.db.Model(&model.Note{}).Where("user_id = ?", userID)

	// 添加搜索条件
	if keyword != "" {
		query = query.Where("title LIKE ? OR content LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	if err := query.Preload("Category").Offset(offset).Limit(pageSize).Find(&notes).Error; err != nil {
		return nil, 0, err
	}

	return notes, total, nil
}
