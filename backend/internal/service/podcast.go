package service

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"ainotes/internal/model"

	"gorm.io/gorm"
)

type PodcastService struct {
	db         *gorm.DB
	ttsService *TTSService
}

func NewPodcastService(db *gorm.DB, ttsService *TTSService) *PodcastService {
	return &PodcastService{
		db:         db,
		ttsService: ttsService,
	}
}

// SetTTSService 设置TTS服务引用（用于解决循环依赖）
func (s *PodcastService) SetTTSService(ttsService *TTSService) {
	s.ttsService = ttsService
}

// CreatePodcastTask 创建播客生成任务
func (s *PodcastService) CreatePodcastTask(noteID uint, voice string) error {
	// 检查是否已存在该音色的播客
	var existingPodcast model.Podcast
	err := s.db.Where("note_id = ? AND voice = ?", noteID, voice).First(&existingPodcast).Error
	if err == nil {
		// 已存在，更新状态为pending
		return s.db.Model(&existingPodcast).Updates(map[string]interface{}{
			"status":       "pending",
			"generated_at": nil,
		}).Error
	} else if err != gorm.ErrRecordNotFound {
		return err
	}

	// 创建新的播客记录
	podcast := model.Podcast{
		NoteID: noteID,
		Voice:  voice,
		Status: "pending",
	}

	return s.db.Create(&podcast).Error
}

// GetPodcast 获取播客信息
func (s *PodcastService) GetPodcast(noteID uint, voice string) (*model.Podcast, error) {
	var podcast model.Podcast
	err := s.db.Where("note_id = ? AND voice = ?", noteID, voice).First(&podcast).Error
	if err != nil {
		return nil, err
	}
	return &podcast, nil
}

// UpdatePodcastStatus 更新播客状态
func (s *PodcastService) UpdatePodcastStatus(noteID uint, voice, status string) error {
	return s.db.Model(&model.Podcast{}).
		Where("note_id = ? AND voice = ?", noteID, voice).
		Update("status", status).Error
}

// UpdatePodcastAudio 更新播客音频信息
func (s *PodcastService) UpdatePodcastAudio(noteID uint, voice, audioPath string) error {
	now := time.Now()
	return s.db.Model(&model.Podcast{}).
		Where("note_id = ? AND voice = ?", noteID, voice).
		Updates(map[string]interface{}{
			"audio_path":   audioPath,
			"status":       "completed",
			"generated_at": &now,
		}).Error
}

// DeletePodcastFiles 删除播客音频文件
func (s *PodcastService) DeletePodcastFiles(noteID uint) error {
	var podcasts []model.Podcast
	if err := s.db.Where("note_id = ?", noteID).Find(&podcasts).Error; err != nil {
		return err
	}

	for _, podcast := range podcasts {
		if podcast.AudioPath != "" {
			// 删除音频文件
			audioPath := filepath.Join("uploads", podcast.AudioPath)
			if err := os.Remove(audioPath); err != nil && !os.IsNotExist(err) {
				fmt.Printf("删除音频文件失败: %s, 错误: %v\n", audioPath, err)
			}
		}
	}

	// 删除数据库记录
	return s.db.Where("note_id = ?", noteID).Delete(&model.Podcast{}).Error
}

// GetPodcastsByNoteID 获取笔记的所有播客
func (s *PodcastService) GetPodcastsByNoteID(noteID uint) ([]model.Podcast, error) {
	var podcasts []model.Podcast
	err := s.db.Where("note_id = ?", noteID).Find(&podcasts).Error
	return podcasts, err
}

// GetPodcastStatusesByNoteID 获取笔记的所有音色播客状态
func (s *PodcastService) GetPodcastStatusesByNoteID(noteID uint) (map[string]string, error) {
	var podcasts []model.Podcast
	err := s.db.Where("note_id = ?", noteID).Find(&podcasts).Error
	if err != nil {
		return nil, err
	}

	statuses := make(map[string]string)
	for _, podcast := range podcasts {
		statuses[podcast.Voice] = podcast.Status
	}

	return statuses, nil
}
