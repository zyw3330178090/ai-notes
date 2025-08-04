package service

import (
	"ainotes/internal/model"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"gorm.io/gorm"
)

// NoteService 笔记服务
type NoteService struct {
	db         *gorm.DB
	ragService *RAGService
	aiService  *AIService  // 添加AI服务，用于生成摘要
	ttsService *TTSService // 添加TTS服务，用于生成播客
	// 异步处理相关
	vectorQueue chan vectorTask
	workerWg    sync.WaitGroup
	stopChan    chan struct{}
}

// vectorTask 向量处理任务
type vectorTask struct {
	noteID uint
	userID uint
	action string // "create", "update", "restore"
}

// NewNoteService 创建笔记服务实例
func NewNoteService(db *gorm.DB, ragService *RAGService, aiService *AIService, ttsService *TTSService) *NoteService {
	service := &NoteService{
		db:          db,
		ragService:  ragService,
		aiService:   aiService,
		ttsService:  ttsService,
		vectorQueue: make(chan vectorTask, 100),
		stopChan:    make(chan struct{}),
	}

	// 启动向量处理工作协程
	service.startVectorWorkers(3)

	return service
}

// startVectorWorkers 启动向量处理工作协程
func (s *NoteService) startVectorWorkers(workerCount int) {
	for i := 0; i < workerCount; i++ {
		s.workerWg.Add(1)
		go s.vectorWorker(i)
	}
}

// vectorWorker 向量处理工作协程
func (s *NoteService) vectorWorker(workerID int) {
	defer s.workerWg.Done()

	for {
		select {
		case task := <-s.vectorQueue:
			s.processVectorTask(task, workerID)
		case <-s.stopChan:
			return
		}
	}
}

// processVectorTask 处理向量任务
func (s *NoteService) processVectorTask(task vectorTask, workerID int) {
	fmt.Printf("[Worker %d] 开始处理向量任务: 笔记ID=%d, 用户ID=%d, 操作=%s\n",
		workerID, task.noteID, task.userID, task.action)

	// 更新状态为处理中
	s.updateVectorStatus(task.noteID, "processing")

	// 添加重试机制，减少重试间隔
	maxRetries := 2 // 减少重试次数
	for attempt := 1; attempt <= maxRetries; attempt++ {
		if err := s.ragService.UpdateNoteVectors(task.noteID); err != nil {
			fmt.Printf("[Worker %d] 向量处理失败 (尝试 %d/%d): 笔记ID=%d, 错误=%v\n",
				workerID, attempt, maxRetries, task.noteID, err)

			if attempt < maxRetries {
				// 减少重试等待时间
				time.Sleep(time.Duration(attempt*500) * time.Millisecond)
				continue
			}

			// 最后一次尝试失败，更新状态为失败
			fmt.Printf("[Worker %d] 向量处理最终失败: 笔记ID=%d, 错误=%v\n",
				workerID, task.noteID, err)
			s.updateVectorStatus(task.noteID, "failed")
			return
		}

		// 成功处理，更新状态为完成
		fmt.Printf("[Worker %d] 向量处理成功: 笔记ID=%d, 操作=%s\n",
			workerID, task.noteID, task.action)
		s.updateVectorStatus(task.noteID, "completed")
		return
	}
}

// updateVectorStatus 更新向量状态
func (s *NoteService) updateVectorStatus(noteID uint, status string) {
	if err := s.db.Model(&model.Note{}).Where("id = ?", noteID).Update("vector_status", status).Error; err != nil {
		fmt.Printf("更新向量状态失败: 笔记ID=%d, 状态=%s, 错误=%v\n", noteID, status, err)
	}
}

// queueVectorTask 将向量任务加入队列
func (s *NoteService) queueVectorTask(noteID, userID uint, action string) {
	select {
	case s.vectorQueue <- vectorTask{noteID: noteID, userID: userID, action: action}:
		fmt.Printf("向量任务已加入队列: 笔记ID=%d, 操作=%s\n", noteID, action)
	default:
		// 队列已满，记录警告
		fmt.Printf("警告: 向量处理队列已满，任务被丢弃: 笔记ID=%d, 操作=%s\n", noteID, action)
	}
}

// Stop 停止服务
func (s *NoteService) Stop() {
	close(s.stopChan)
	s.workerWg.Wait()
	fmt.Println("笔记服务已停止")
}

// CreateNoteRequest 创建笔记请求
type CreateNoteRequest struct {
	Title      string `json:"title" binding:"required"`
	Content    string `json:"content"`
	CategoryID *uint  `json:"category_id"`
	SourceType string `json:"source_type"` // 来源类型：manual, bilibili, wechat
	SourceURL  string `json:"source_url"`  // 来源URL
}

// UpdateNoteRequest 更新笔记请求
type UpdateNoteRequest struct {
	Title      string `json:"title"`
	Content    string `json:"content"`
	CategoryID *uint  `json:"category_id"`
}

// CreateNote 创建笔记
func (s *NoteService) CreateNote(userID uint, req *CreateNoteRequest) (*model.Note, error) {
	// 设置默认的来源类型
	sourceType := req.SourceType
	if sourceType == "" {
		sourceType = "manual" // 默认为手动创建
	}

	note := &model.Note{
		Title:      req.Title,
		Content:    req.Content,
		CategoryID: req.CategoryID,
		UserID:     userID,
		SourceType: sourceType,
		SourceURL:  req.SourceURL,
	}

	if err := s.db.Create(note).Error; err != nil {
		return nil, err
	}

	// 立即将向量生成任务加入队列，不等待执行
	s.queueVectorTask(note.ID, userID, "create")

	// 自动生成播客（使用默认音色）
	// 构建要转换的文本（标题 + 内容）
	text := note.Title
	if note.Content != "" {
		if text != "" {
			text += "。"
		}
		text += note.Content
	}

	if text != "" {
		// 使用默认音色生成播客
		defaultVoice := "Ethan" // 默认使用男声
		s.ttsService.QueuePodcastGeneration(note.ID, userID, text, defaultVoice)
		fmt.Printf("自动生成播客任务已加入队列: 笔记ID=%d, 音色=%s\n", note.ID, defaultVoice)
	}

	return note, nil
}

// GetNotes 获取笔记列表
func (s *NoteService) GetNotes(userID uint, categoryID *uint, page, pageSize int) ([]model.Note, int64, error) {
	var notes []model.Note
	var total int64

	query := s.db.Model(&model.Note{}).Where("user_id = ? AND is_deleted = 0", userID)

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
	if err := s.db.Where("id = ? AND user_id = ? AND is_deleted = 0", noteID, userID).First(&note).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("笔记不存在")
		}
		return nil, err
	}
	return &note, nil
}

// UpdateNote 更新笔记
func (s *NoteService) UpdateNote(userID, noteID uint, req *UpdateNoteRequest) error {
	// 先获取当前笔记内容，用于检测内容是否发生变化
	var currentNote model.Note
	if err := s.db.Where("id = ? AND user_id = ? AND is_deleted = 0", noteID, userID).First(&currentNote).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("笔记不存在")
		}
		return err
	}

	// 检测内容是否发生变化
	contentChanged := currentNote.Content != req.Content
	titleChanged := currentNote.Title != req.Title

	// 准备更新数据
	updateData := map[string]interface{}{
		"title":       req.Title,
		"content":     req.Content,
		"category_id": req.CategoryID,
	}

	// 如果内容发生变化，清空摘要
	if contentChanged {
		updateData["summary"] = ""
	}

	// 如果标题或内容发生变化，清空播客信息（需要重新生成）
	if titleChanged || contentChanged {
		updateData["podcast_url"] = ""
		updateData["podcast_voice"] = ""
		updateData["podcast_generated_at"] = nil
	}

	result := s.db.Model(&model.Note{}).Where("id = ? AND user_id = ? AND is_deleted = 0", noteID, userID).Updates(updateData)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("笔记不存在")
	}

	// 立即将向量更新任务加入队列，不等待执行
	s.queueVectorTask(noteID, userID, "update")

	// 如果内容发生变化，自动重新生成播客
	if titleChanged || contentChanged {
		// 构建要转换的文本（标题 + 内容）
		text := req.Title
		if req.Content != "" {
			if text != "" {
				text += "。"
			}
			text += req.Content
		}

		if text != "" {
			// 使用默认音色重新生成播客
			defaultVoice := "Ethan" // 默认使用男声
			s.ttsService.QueuePodcastGeneration(noteID, userID, text, defaultVoice)
			fmt.Printf("自动重新生成播客任务已加入队列: 笔记ID=%d, 音色=%s\n", noteID, defaultVoice)
		}
	}

	return nil
}

// DeleteNote 删除笔记（逻辑删除）
func (s *NoteService) DeleteNote(userID, noteID uint) error {
	result := s.db.Model(&model.Note{}).Where("id = ? AND user_id = ? AND is_deleted = 0", noteID, userID).Update("is_deleted", 1)
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("笔记不存在")
	}

	return nil
}

// GetDeletedNotes 获取已删除的笔记列表
func (s *NoteService) GetDeletedNotes(userID uint, page, pageSize int) ([]model.Note, int64, error) {
	var notes []model.Note
	var total int64

	query := s.db.Model(&model.Note{}).Where("user_id = ? AND is_deleted = 1", userID)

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

// RestoreNote 恢复笔记
func (s *NoteService) RestoreNote(userID, noteID uint) error {
	result := s.db.Model(&model.Note{}).Where("id = ? AND user_id = ? AND is_deleted = 1", noteID, userID).Update("is_deleted", 0)
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("笔记不存在或未被删除")
	}

	// 检查并重新生成向量（如果向量为空）
	var note model.Note
	if err := s.db.Where("id = ? AND user_id = ? AND is_deleted = 0", noteID, userID).First(&note).Error; err == nil {
		// 如果向量为空，重新生成
		if len(note.ContentVector) == 0 || len(note.TitleVector) == 0 {
			s.queueVectorTask(noteID, userID, "restore")
		}
	}

	return nil
}

// PermanentlyDeleteNote 彻底删除笔记（物理删除）
func (s *NoteService) PermanentlyDeleteNote(userID, noteID uint) error {
	result := s.db.Where("id = ? AND user_id = ? AND is_deleted = 1", noteID, userID).Delete(&model.Note{})
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("笔记不存在或未被删除")
	}

	return nil
}

// BatchRestoreNotes 批量恢复笔记
func (s *NoteService) BatchRestoreNotes(userID uint, noteIDs []uint) error {
	result := s.db.Model(&model.Note{}).Where("id IN ? AND user_id = ? AND is_deleted = 1", noteIDs, userID).Update("is_deleted", 0)
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("没有找到可恢复的笔记")
	}

	// 批量检查并重新生成向量（如果向量为空）
	for _, noteID := range noteIDs {
		// 检查笔记的向量是否为空
		var note model.Note
		if err := s.db.Where("id = ? AND user_id = ? AND is_deleted = 0", noteID, userID).First(&note).Error; err == nil {
			// 如果向量为空，重新生成
			if len(note.ContentVector) == 0 || len(note.TitleVector) == 0 {
				s.queueVectorTask(noteID, userID, "restore")
			}
		}
	}

	return nil
}

// BatchPermanentlyDeleteNotes 批量彻底删除笔记
func (s *NoteService) BatchPermanentlyDeleteNotes(userID uint, noteIDs []uint) error {
	result := s.db.Where("id IN ? AND user_id = ? AND is_deleted = 1", noteIDs, userID).Delete(&model.Note{})
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("没有找到可删除的笔记")
	}

	return nil
}

// SearchNotes 搜索笔记（支持分类筛选和全文搜索）
func (s *NoteService) SearchNotes(userID uint, keyword string, categoryID *uint, page, pageSize int) ([]model.Note, int64, error) {
	var notes []model.Note
	var total int64

	// 构建基础查询
	query := s.db.Model(&model.Note{}).Where("user_id = ? AND is_deleted = 0", userID)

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

	// 如果全文搜索没有结果，回退到模糊搜索
	if total == 0 && keyword != "" {
		// 重新构建查询，使用LIKE模糊搜索
		query = s.db.Model(&model.Note{}).Where("user_id = ? AND is_deleted = 0 AND (title LIKE ? OR content LIKE ?)",
			userID, "%"+keyword+"%", "%"+keyword+"%")

		// 添加分类筛选
		if categoryID != nil {
			query = query.Where("category_id = ?", *categoryID)
		}

		// 重新获取总数
		if err := query.Count(&total).Error; err != nil {
			return nil, 0, err
		}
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

	query := s.db.Model(&model.Note{}).Where("user_id = ? AND is_deleted = 0 AND (title LIKE ? OR content LIKE ?)",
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

	// 添加调试日志
	fmt.Printf("DEBUG: content.Platform = %s\n", content.Platform)
	fmt.Printf("DEBUG: content.SourceURL = %s\n", content.SourceURL)

	// 创建笔记
	note := &model.Note{
		Title:      content.Title,
		Content:    content.Content,
		UserID:     userID,
		CategoryID: req.CategoryID,
		SourceType: content.Platform,
		SourceURL:  content.SourceURL,
	}

	// 添加调试日志
	fmt.Printf("DEBUG: note.SourceType = %s\n", note.SourceType)
	fmt.Printf("DEBUG: note.SourceURL = %s\n", note.SourceURL)

	if err := s.db.Create(note).Error; err != nil {
		return nil, err
	}

	// 异步生成向量
	s.queueVectorTask(note.ID, userID, "create")

	// 自动生成播客（使用默认音色）
	// 构建要转换的文本（标题 + 内容）
	text := note.Title
	if note.Content != "" {
		if text != "" {
			text += "。"
		}
		text += note.Content
	}

	if text != "" {
		// 使用默认音色生成播客
		defaultVoice := "Ethan" // 默认使用男声
		s.ttsService.QueuePodcastGeneration(note.ID, userID, text, defaultVoice)
		fmt.Printf("从链接导入自动生成播客任务已加入队列: 笔记ID=%d, 音色=%s\n", note.ID, defaultVoice)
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

// GetNoteVectorStatus 获取笔记向量状态
func (s *NoteService) GetNoteVectorStatus(userID, noteID uint) (map[string]interface{}, error) {
	var note model.Note
	if err := s.db.Select("id, title, vector_status, vector_updated_at, content_vector, title_vector").Where("id = ? AND user_id = ? AND is_deleted = 0", noteID, userID).First(&note).Error; err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"note_id":            note.ID,
		"title":              note.Title,
		"vector_status":      note.VectorStatus,
		"vector_updated_at":  note.VectorUpdatedAt,
		"has_content_vector": len(note.ContentVector) > 0,
		"has_title_vector":   len(note.TitleVector) > 0,
	}, nil
}

// GetVectorQueueStatus 获取向量处理队列状态
func (s *NoteService) GetVectorQueueStatus() map[string]interface{} {
	return map[string]interface{}{
		"queue_length":      len(s.vectorQueue),
		"queue_capacity":    cap(s.vectorQueue),
		"active_workers":    3, // 固定为3个工作协程
		"queue_utilization": float64(len(s.vectorQueue)) / float64(cap(s.vectorQueue)) * 100,
	}
}

// GenerateNoteSummary 生成笔记摘要
func (s *NoteService) GenerateNoteSummary(userID, noteID uint) (string, error) {
	// 获取笔记内容
	note, err := s.GetNoteByID(userID, noteID)
	if err != nil {
		return "", err
	}

	// 检查笔记内容是否为空
	if note.Content == "" {
		return "", errors.New("笔记内容为空，无法生成摘要")
	}

	// 使用AI服务生成摘要
	summary, err := s.aiService.GenerateSummary(note.Content)
	if err != nil {
		return "", fmt.Errorf("生成摘要失败: %w", err)
	}

	// 将摘要保存到数据库
	if err := s.db.Model(&model.Note{}).Where("id = ? AND user_id = ?", noteID, userID).Update("summary", summary).Error; err != nil {
		return "", fmt.Errorf("保存摘要失败: %w", err)
	}

	return summary, nil
}

// GetNoteSummary 获取笔记摘要（如果不存在则生成）
func (s *NoteService) GetNoteSummary(userID, noteID uint) (string, error) {
	// 获取笔记信息
	note, err := s.GetNoteByID(userID, noteID)
	if err != nil {
		return "", err
	}

	// 如果已有摘要，直接返回
	if note.Summary != "" {
		return note.Summary, nil
	}

	// 如果没有摘要，生成并返回
	return s.GenerateNoteSummary(userID, noteID)
}

// GeneratePodcast 生成笔记播客
func (s *NoteService) GeneratePodcast(userID, noteID uint, voice string) (string, error) {
	// 获取笔记信息
	note, err := s.GetNoteByID(userID, noteID)
	if err != nil {
		return "", err
	}

	// 检查是否已有播客且音色相同
	if note.PodcastURL != "" && note.PodcastVoice == voice {
		return note.PodcastURL, nil
	}

	// 构建要转换的文本（标题 + 内容）
	text := note.Title
	if note.Content != "" {
		if text != "" {
			text += "。"
		}
		text += note.Content
	}

	if text == "" {
		return "", errors.New("笔记内容为空，无法生成播客")
	}

	// 如果音色不同，需要重新生成
	if note.PodcastURL != "" && note.PodcastVoice != voice {
		// 删除旧的播客文件
		if err := s.deletePodcastFile(note.PodcastURL); err != nil {
			fmt.Printf("删除旧播客文件失败: %v\n", err)
		}
	}

	// 异步生成播客
	s.ttsService.QueuePodcastGeneration(noteID, userID, text, voice)

	// 返回临时响应，表示正在生成
	return "", nil
}

// GetPodcast 获取笔记播客（如果不存在则生成）
func (s *NoteService) GetPodcast(userID, noteID uint, voice string) (string, error) {
	// 获取笔记信息
	note, err := s.GetNoteByID(userID, noteID)
	if err != nil {
		return "", err
	}

	// 如果已有播客且音色相同，直接返回
	if note.PodcastURL != "" && note.PodcastVoice == voice {
		return note.PodcastURL, nil
	}

	// 如果没有播客或音色不同，生成新的播客
	return s.GeneratePodcast(userID, noteID, voice)
}

// UpdatePodcastInfo 更新播客信息（由TTS服务调用）
func (s *NoteService) UpdatePodcastInfo(noteID uint, audioPath, voice string) error {
	now := time.Now()
	updateData := map[string]interface{}{
		"podcast_url":          audioPath,
		"podcast_voice":        voice,
		"podcast_generated_at": &now,
	}

	return s.db.Model(&model.Note{}).Where("id = ?", noteID).Updates(updateData).Error
}

// deletePodcastFile 删除播客文件
func (s *NoteService) deletePodcastFile(podcastURL string) error {
	if podcastURL == "" {
		return nil
	}

	// 构建完整的文件路径
	filePath := filepath.Join("uploads", podcastURL)

	// 检查文件是否存在
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil // 文件不存在，不需要删除
	}

	// 删除文件
	return os.Remove(filePath)
}
