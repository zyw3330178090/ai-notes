package service

import (
	"ainotes/internal/model"
	"errors"

	"gorm.io/gorm"
)

// CategoryService 分类服务
type CategoryService struct {
	db *gorm.DB
}

// NewCategoryService 创建分类服务实例
func NewCategoryService(db *gorm.DB) *CategoryService {
	return &CategoryService{db: db}
}

// CreateCategory 创建分类
func (s *CategoryService) CreateCategory(userID uint, name string) (*model.Category, error) {
	// 检查分类名是否已存在
	var count int64
	s.db.Model(&model.Category{}).Where("user_id = ? AND name = ?", userID, name).Count(&count)
	if count > 0 {
		return nil, errors.New("分类名已存在")
	}

	category := &model.Category{
		Name:   name,
		UserID: userID,
	}

	if err := s.db.Create(category).Error; err != nil {
		return nil, err
	}

	return category, nil
}

// GetCategories 获取用户的所有分类
func (s *CategoryService) GetCategories(userID uint) ([]model.Category, error) {
	var categories []model.Category
	if err := s.db.Where("user_id = ?", userID).Find(&categories).Error; err != nil {
		return nil, err
	}
	return categories, nil
}

// UpdateCategory 更新分类
func (s *CategoryService) UpdateCategory(userID uint, categoryID uint, name string) error {
	// 检查分类是否存在且属于该用户
	var category model.Category
	if err := s.db.Where("id = ? AND user_id = ?", categoryID, userID).First(&category).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("分类不存在")
		}
		return err
	}

	// 检查新名称是否与其他分类重复
	var count int64
	s.db.Model(&model.Category{}).Where("user_id = ? AND name = ? AND id != ?", userID, name, categoryID).Count(&count)
	if count > 0 {
		return errors.New("分类名已存在")
	}

	return s.db.Model(&category).Update("name", name).Error
}

// DeleteCategory 删除分类
func (s *CategoryService) DeleteCategory(userID uint, categoryID uint, moveToID *uint) error {
	// 开启事务
	return s.db.Transaction(func(tx *gorm.DB) error {
		// 检查分类是否存在且属于该用户
		var category model.Category
		if err := tx.Where("id = ? AND user_id = ?", categoryID, userID).First(&category).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("分类不存在")
			}
			return err
		}

		// 如果指定了moveToID，将笔记移动到新分类
		if moveToID != nil {
			// 检查目标分类是否存在且属于该用户
			var targetCategory model.Category
			if err := tx.Where("id = ? AND user_id = ?", moveToID, userID).First(&targetCategory).Error; err != nil {
				return errors.New("目标分类不存在")
			}

			// 更新笔记的分类ID
			if err := tx.Model(&model.Note{}).Where("category_id = ?", categoryID).Update("category_id", moveToID).Error; err != nil {
				return err
			}
		} else {
			// 如果没有指定moveToID，删除该分类下的所有笔记
			if err := tx.Where("category_id = ?", categoryID).Delete(&model.Note{}).Error; err != nil {
				return err
			}
		}

		// 删除分类
		if err := tx.Delete(&category).Error; err != nil {
			return err
		}

		return nil
	})
}

// GetCategoryWithNoteCount 获取分类及其笔记数量
func (s *CategoryService) GetCategoryWithNoteCount(userID uint) ([]map[string]interface{}, error) {
	var result []map[string]interface{}
	err := s.db.Table("categories").
		Select("categories.*, COUNT(notes.id) as note_count").
		Joins("LEFT JOIN notes ON notes.category_id = categories.id AND notes.is_deleted = 0").
		Where("categories.user_id = ?", userID).
		Group("categories.id").
		Scan(&result).Error
	return result, err
}
