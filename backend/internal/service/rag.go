package service

import (
	"ainotes/internal/model"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"time"

	"gorm.io/gorm"
)

// RAGService RAG检索服务
type RAGService struct {
	db        *gorm.DB
	aiService *AIService
}

// NewRAGService 创建RAG服务实例
func NewRAGService(db *gorm.DB, aiService *AIService) *RAGService {
	return &RAGService{
		db:        db,
		aiService: aiService,
	}
}

// EmbeddingRequest 向量化请求
type EmbeddingRequest struct {
	Model      string                 `json:"model"`
	Input      map[string]interface{} `json:"input"`
	Parameters map[string]string      `json:"parameters"`
}

// EmbeddingResponse 向量化响应
type EmbeddingResponse struct {
	Data []struct {
		Embedding []float64 `json:"embedding"`
		Index     int       `json:"index"`
	} `json:"data"`
}

// 阿里云通义千问的响应格式
type AliyunEmbeddingResponse struct {
	Output struct {
		Embeddings []struct {
			TextIndex int       `json:"text_index"`
			Embedding []float64 `json:"embedding"`
		} `json:"embeddings"`
	} `json:"output"`
}

// RAGSearchResult RAG搜索结果
type RAGSearchResult struct {
	Note   *model.Note `json:"note"`
	Score  float64     `json:"score"`
	Method string      `json:"method"` // "vector" 或 "fulltext"
}

// RAGResponse RAG响应
type RAGResponse struct {
	Answer     string        `json:"answer"`
	Sources    []*model.Note `json:"sources"`
	SearchTime float64       `json:"search_time"`
	AnswerTime float64       `json:"answer_time"`
}

// GenerateEmbedding 生成文本向量
func (s *RAGService) GenerateEmbedding(text string) ([]float64, error) {
	if strings.TrimSpace(text) == "" {
		return nil, errors.New("文本不能为空")
	}

	// 构建请求体
	var embeddingReq EmbeddingRequest
	if strings.Contains(s.aiService.baseURL, "dashscope") {
		// 阿里云通义千问的embedding请求格式
		embeddingReq = EmbeddingRequest{
			Model: "text-embedding-v3",
			Input: map[string]interface{}{
				"texts": []string{text},
			},
			Parameters: map[string]string{
				"text_type": "query",
			},
		}
	} else {
		// OpenAI的embedding请求格式
		embeddingReq = EmbeddingRequest{
			Model: "text-embedding-ada-002",
			Input: map[string]interface{}{
				"texts": []string{text},
			},
		}
	}

	jsonBody, err := json.Marshal(embeddingReq)
	if err != nil {
		return nil, fmt.Errorf("序列化请求失败: %v", err)
	}

	// 构建请求URL（使用与AI服务相同的baseURL）
	baseURL := s.aiService.baseURL
	if strings.Contains(baseURL, "dashscope") {
		// 阿里云通义千问的embedding接口
		// 正确的URL应该是：https://dashscope.aliyuncs.com/api/v1/services/embeddings/text-embedding/text-embedding
		embeddingURL := "https://dashscope.aliyuncs.com/api/v1/services/embeddings/text-embedding/text-embedding"
		return s.callEmbeddingAPI(embeddingURL, jsonBody)
	} else {
		// OpenAI的embedding接口
		embeddingURL := strings.Replace(baseURL, "/v1", "/v1/embeddings", 1)
		return s.callEmbeddingAPI(embeddingURL, jsonBody)
	}
}

// callEmbeddingAPI 调用向量化API
func (s *RAGService) callEmbeddingAPI(url string, jsonBody []byte) ([]float64, error) {
	fmt.Printf("调用embedding API: %s\n", url)
	fmt.Printf("请求体: %s\n", string(jsonBody))

	// 创建HTTP客户端
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	// 创建请求
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if s.aiService.provider == "aliyun" {
		req.Header.Set("Authorization", "Bearer "+s.aiService.apiKey)
	} else {
		req.Header.Set("Authorization", "Bearer "+s.aiService.apiKey)
	}

	// 发送请求
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("embedding API请求失败: %v\n", err)
		return nil, fmt.Errorf("embedding API请求失败: %v", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("读取embedding响应失败: %v\n", err)
		return nil, fmt.Errorf("读取embedding响应失败: %v", err)
	}

	fmt.Printf("embedding API响应状态码: %d\n", resp.StatusCode)
	fmt.Printf("embedding API响应体: %s\n", string(body))

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("embedding API错误，状态码: %d，响应: %s\n", resp.StatusCode, string(body))
		return nil, fmt.Errorf("embedding API错误，状态码: %d，响应: %s", resp.StatusCode, string(body))
	}

	// 解析响应
	if strings.Contains(s.aiService.baseURL, "dashscope") {
		// 阿里云通义千问的响应格式
		var aliyunResp AliyunEmbeddingResponse
		if err := json.Unmarshal(body, &aliyunResp); err != nil {
			fmt.Printf("解析阿里云embedding响应失败: %v\n", err)
			return nil, fmt.Errorf("解析阿里云embedding响应失败: %v", err)
		}

		if len(aliyunResp.Output.Embeddings) == 0 {
			fmt.Printf("阿里云embedding API返回空数据\n")
			return nil, fmt.Errorf("阿里云embedding API返回空数据")
		}

		fmt.Printf("成功生成阿里云向量，维度: %d\n", len(aliyunResp.Output.Embeddings[0].Embedding))
		return aliyunResp.Output.Embeddings[0].Embedding, nil
	} else {
		// OpenAI的响应格式
		var embeddingResp EmbeddingResponse
		if err := json.Unmarshal(body, &embeddingResp); err != nil {
			fmt.Printf("解析OpenAI embedding响应失败: %v\n", err)
			return nil, fmt.Errorf("解析OpenAI embedding响应失败: %v", err)
		}

		if len(embeddingResp.Data) == 0 {
			fmt.Printf("OpenAI embedding API返回空数据\n")
			return nil, fmt.Errorf("OpenAI embedding API返回空数据")
		}

		fmt.Printf("成功生成OpenAI向量，维度: %d\n", len(embeddingResp.Data[0].Embedding))
		return embeddingResp.Data[0].Embedding, nil
	}
}

// UpdateNoteVectors 更新笔记的向量表示
func (s *RAGService) UpdateNoteVectors(noteID uint) error {
	fmt.Printf("开始更新笔记 %d 的向量\n", noteID)

	var note model.Note
	if err := s.db.Where("id = ? AND is_deleted = 0", noteID).First(&note).Error; err != nil {
		fmt.Printf("获取笔记 %d 失败: %v\n", noteID, err)
		return fmt.Errorf("获取笔记失败: %v", err)
	}

	fmt.Printf("获取到笔记: ID=%d, 标题=%s, 内容长度=%d\n", note.ID, note.Title, len(note.Content))

	// 生成标题向量
	fmt.Printf("开始生成标题向量...\n")
	titleVector, err := s.GenerateEmbedding(note.Title)
	if err != nil {
		fmt.Printf("生成标题向量失败: %v\n", err)
		return fmt.Errorf("生成标题向量失败: %v", err)
	}
	fmt.Printf("标题向量生成成功，维度: %d\n", len(titleVector))

	// 生成内容向量
	fmt.Printf("开始生成内容向量...\n")
	contentVector, err := s.GenerateEmbedding(note.Content)
	if err != nil {
		fmt.Printf("生成内容向量失败: %v\n", err)
		return fmt.Errorf("生成内容向量失败: %v", err)
	}
	fmt.Printf("内容向量生成成功，维度: %d\n", len(contentVector))

	// 更新数据库
	now := time.Now()

	fmt.Printf("准备更新数据库，向量维度: 标题=%d, 内容=%d\n", len(titleVector), len(contentVector))

	// 使用原生SQL更新，避免GORM的复杂类型处理问题
	titleVectorJSON, err := json.Marshal(titleVector)
	if err != nil {
		fmt.Printf("序列化标题向量失败: %v\n", err)
		return fmt.Errorf("序列化标题向量失败: %v", err)
	}

	contentVectorJSON, err := json.Marshal(contentVector)
	if err != nil {
		fmt.Printf("序列化内容向量失败: %v\n", err)
		return fmt.Errorf("序列化内容向量失败: %v", err)
	}

	// 使用原生SQL更新vectors表，使用UPSERT操作
	sql := `INSERT INTO vectors (note_id, title_vector, content_vector, vector_updated_at, vector_status, created_at, updated_at) 
			VALUES (?, ?, ?, ?, ?, ?, ?) 
			ON DUPLICATE KEY UPDATE 
			title_vector = VALUES(title_vector), 
			content_vector = VALUES(content_vector), 
			vector_updated_at = VALUES(vector_updated_at), 
			vector_status = VALUES(vector_status), 
			updated_at = VALUES(updated_at)`

	if err := s.db.Exec(sql, noteID, string(titleVectorJSON), string(contentVectorJSON), now, "completed", now, now).Error; err != nil {
		fmt.Printf("更新向量失败: %v\n", err)
		return fmt.Errorf("更新向量失败: %v", err)
	}

	fmt.Printf("笔记 %d 向量更新成功\n", noteID)
	return nil
}

// SearchNotes 搜索相关笔记（向量检索 + 全文检索）
func (s *RAGService) SearchNotes(userID uint, query string, limit int) ([]*RAGSearchResult, error) {
	if limit != 10 {
		limit = 10
	}

	var results []*RAGSearchResult

	// 1. 向量检索
	vectorResults, err := s.vectorSearch(userID, query, limit)
	if err != nil {
		fmt.Printf("向量检索失败: %v\n", err)
	} else {
		results = append(results, vectorResults...)
	}

	// 2. 全文检索
	fulltextResults, err := s.fulltextSearch(userID, query, limit)
	if err != nil {
		fmt.Printf("全文检索失败: %v\n", err)
	} else {
		results = append(results, fulltextResults...)
	}

	// 3. 去重和排序
	results = s.deduplicateAndSort(results, limit)

	return results, nil
}

// vectorSearch 向量检索
func (s *RAGService) vectorSearch(userID uint, query string, limit int) ([]*RAGSearchResult, error) {
	// 生成查询向量
	queryVector, err := s.GenerateEmbedding(query)
	if err != nil {
		return nil, fmt.Errorf("生成查询向量失败: %v", err)
	}

	var notes []model.Note
	// 查询有向量的未删除笔记，预加载向量数据
	if err := s.db.Preload("Vector").Where("user_id = ? AND is_deleted = 0", userID).Find(&notes).Error; err != nil {
		return nil, fmt.Errorf("查询笔记失败: %v", err)
	}

	var results []*RAGSearchResult
	for _, note := range notes {
		// 检查是否有向量数据
		if note.Vector == nil {
			continue
		}

		// 计算余弦相似度
		contentScore := s.cosineSimilarity(queryVector, []float64(note.Vector.ContentVector))
		titleScore := s.cosineSimilarity(queryVector, []float64(note.Vector.TitleVector))

		// 综合评分
		score := 0.0
		if !strings.Contains(query, "标题") {
			score = titleScore*0.3 + contentScore*0.7
		} else {
			score = titleScore*0.8 + contentScore*0.2
		}

		if score > 0.28 { // 设置相似度阈值
			results = append(results, &RAGSearchResult{
				Note:   &note,
				Score:  score,
				Method: "vector",
			})
		}
	}

	// 按相似度排序
	s.sortByScore(results)

	// 返回前limit个结果
	if len(results) > limit {
		results = results[:limit]
	}

	return results, nil
}

// fulltextSearch 全文检索
func (s *RAGService) fulltextSearch(userID uint, query string, limit int) ([]*RAGSearchResult, error) {
	var notes []model.Note

	// 使用MySQL全文检索
	searchQuery := "MATCH(title, content) AGAINST(? IN NATURAL LANGUAGE MODE)"
	if err := s.db.Where("user_id = ? AND is_deleted = 0 AND "+searchQuery, userID, query).Find(&notes).Error; err != nil {
		// 如果全文检索失败，使用LIKE查询作为备选
		likeQuery := fmt.Sprintf("%%%s%%", query)
		if err := s.db.Where("user_id = ? AND is_deleted = 0 AND (title LIKE ? OR content LIKE ?)", userID, likeQuery, likeQuery).Find(&notes).Error; err != nil {
			return nil, fmt.Errorf("全文检索失败: %v", err)
		}
	}

	var results []*RAGSearchResult
	for _, note := range notes {
		// 计算简单的文本匹配分数
		score := s.calculateTextMatchScore(query, note.Title, note.Content)

		results = append(results, &RAGSearchResult{
			Note:   &note,
			Score:  score,
			Method: "fulltext",
		})
	}

	// 按分数排序
	s.sortByScore(results)

	// 返回前limit个结果
	if len(results) > limit {
		results = results[:limit]
	}

	return results, nil
}

// cosineSimilarity 计算余弦相似度
func (s *RAGService) cosineSimilarity(vec1, vec2 []float64) float64 {
	if len(vec1) != len(vec2) || len(vec1) == 0 {
		return 0.0
	}

	var dotProduct, norm1, norm2 float64
	for i := 0; i < len(vec1); i++ {
		dotProduct += vec1[i] * vec2[i]
		norm1 += vec1[i] * vec1[i]
		norm2 += vec2[i] * vec2[i]
	}

	if norm1 == 0 || norm2 == 0 {
		return 0.0
	}

	return dotProduct / (math.Sqrt(norm1) * math.Sqrt(norm2))
}

// calculateTextMatchScore 计算文本匹配分数
func (s *RAGService) calculateTextMatchScore(query, title, content string) float64 {
	query = strings.ToLower(query)
	title = strings.ToLower(title)
	content = strings.ToLower(content)

	// 简单的关键词匹配评分
	titleScore := 0.0
	contentScore := 0.0

	queryWords := strings.Fields(query)
	for _, word := range queryWords {
		if strings.Contains(title, word) {
			titleScore += 1.0
		}
		if strings.Contains(content, word) {
			contentScore += 0.5
		}
	}

	// 归一化分数
	if len(queryWords) > 0 {
		titleScore /= float64(len(queryWords))
		contentScore /= float64(len(queryWords))
	}

	// 综合评分（标题权重0.4，内容权重0.6）
	return titleScore*0.4 + contentScore*0.6
}

// sortByScore 按分数排序
func (s *RAGService) sortByScore(results []*RAGSearchResult) {
	// 简单的冒泡排序
	for i := 0; i < len(results)-1; i++ {
		for j := 0; j < len(results)-i-1; j++ {
			if results[j].Score < results[j+1].Score {
				results[j], results[j+1] = results[j+1], results[j]
			}
		}
	}
}

// deduplicateAndSort 去重和排序
func (s *RAGService) deduplicateAndSort(results []*RAGSearchResult, limit int) []*RAGSearchResult {
	seen := make(map[uint]bool)
	var uniqueResults []*RAGSearchResult

	for _, result := range results {
		if !seen[result.Note.ID] {
			seen[result.Note.ID] = true
			uniqueResults = append(uniqueResults, result)
		}
	}

	// 按分数排序
	s.sortByScore(uniqueResults)

	// 返回前limit个结果
	if len(uniqueResults) > limit {
		uniqueResults = uniqueResults[:limit]
	}

	return uniqueResults
}

// RAGQuery 执行RAG查询
func (s *RAGService) RAGQuery(userID uint, question string) (*RAGResponse, error) {
	startTime := time.Now()

	// 1. 搜索相关笔记
	searchResults, err := s.SearchNotes(userID, question, 10)
	if err != nil {
		return nil, fmt.Errorf("搜索笔记失败: %v", err)
	}

	searchTime := time.Since(startTime).Seconds()

	if len(searchResults) == 0 {
		return &RAGResponse{
			Answer:     "抱歉，我没有找到与您问题相关的笔记内容。",
			Sources:    []*model.Note{},
			SearchTime: searchTime,
			AnswerTime: 0,
		}, nil
	}

	// 2. 构建上下文
	context := s.buildContext(searchResults)

	// 3. 生成回答
	answerStartTime := time.Now()
	answer, err := s.generateAnswer(question, context)
	if err != nil {
		return nil, fmt.Errorf("生成回答失败: %v", err)
	}

	answerTime := time.Since(answerStartTime).Seconds()

	// 4. 提取源笔记
	sources := make([]*model.Note, len(searchResults))
	for i, result := range searchResults {
		sources[i] = result.Note
	}

	return &RAGResponse{
		Answer:     answer,
		Sources:    sources,
		SearchTime: searchTime,
		AnswerTime: answerTime,
	}, nil
}

// buildContext 构建上下文
func (s *RAGService) buildContext(results []*RAGSearchResult) string {
	var contextBuilder strings.Builder
	contextBuilder.WriteString("全部笔记内容如下：\n\n")

	for _, result := range results {
		contextBuilder.WriteString(fmt.Sprintf("标题：%s\n", result.Note.Title))
		contextBuilder.WriteString(fmt.Sprintf("内容：%s\n", result.Note.Content))
		contextBuilder.WriteString("\n")
	}

	return contextBuilder.String()
}

// generateAnswer 生成回答
func (s *RAGService) generateAnswer(question, context string) (string, error) {
	messages := []ChatMessage{
		{
			Role: "system",
			Content: `你是一个专业的AI助手，基于用户提供的笔记内容来回答问题。
请遵循以下原则：
1. 只基于提供的笔记内容回答问题，不要添加笔记中没有的信息
2. 如果笔记内容不足以回答问题，请明确说明
3. 回答要准确、简洁、有条理
4. 如果涉及多个笔记，请综合整理信息
5. 保持客观中立的语气
6. 直接回答问题，不要添加任何与回答不相关的说明文字
7. 你不一定要使用到所有的笔记，而是需要根据用户的问题来筛选笔记
8. 返回格式使用纯文本，千万不要有#、*、**、***、****、*****等md格式的符号`,
		},
		{
			Role:    "user",
			Content: fmt.Sprintf("问题：%s\n\n%s", question, context),
		},
	}

	return s.aiService.Chat(messages)
}

// RAGQueryStream 流式RAG查询
func (s *RAGService) RAGQueryStream(userID uint, question string, responseChan chan<- string, errorChan chan<- error) {
	// 1. 搜索相关笔记
	searchResults, err := s.SearchNotes(userID, question, 10)
	if err != nil {
		errorChan <- fmt.Errorf("搜索笔记失败: %v", err)
		return
	}

	if len(searchResults) == 0 {
		responseChan <- "抱歉，我没有找到与您问题相关的笔记内容。"
		responseChan <- "[DONE]"
		return
	}

	// 2. 构建上下文
	context := s.buildContext(searchResults)

	// 3. 使用流式方式生成回答
	messages := []ChatMessage{
		{
			Role: "system",
			Content: `你是一个专业的AI助手，基于用户提供的笔记内容来回答问题。
请遵循以下原则：
1. 只基于提供的笔记内容回答问题，不要添加笔记中没有的信息
2. 如果涉及多个笔记，请综合整理信息，可能需要分析笔记内容作出回答，你的回答必须严格符合用户的问题
3. 保持客观中立的语气
4. 直接回答问题，不要添加任何与回答不相关的说明文字
5. 你不一定要使用到所有的笔记，而是需要根据用户的问题来筛选笔记
6. 返回格式使用普通文字，不要使用md格式，不要包含#、*、**、***、****、*****等md格式的符号
7. 在需要换行的地方换行，还可以使用数字加点（比如1. 2. 3.）来区分要点，使结构更加清晰`,
		},
		{
			Role:    "user",
			Content: fmt.Sprintf("问题：%s\n\n%s", question, context),
		},
	}

	// 调用流式聊天 - 注意：ChatStream会负责关闭channels
	s.aiService.ChatStream(messages, responseChan, errorChan)
}

// BatchUpdateVectors 批量更新向量（用于初始化或重新生成向量）
func (s *RAGService) BatchUpdateVectors(userID uint, batchSize int) error {
	if batchSize <= 0 {
		batchSize = 10
	}

	fmt.Printf("开始批量更新向量，用户ID: %d, 批量大小: %d\n", userID, batchSize)

	// 先查询所有未删除的笔记
	var allNotes []model.Note
	if err := s.db.Where("user_id = ? AND is_deleted = 0", userID).Find(&allNotes).Error; err != nil {
		return fmt.Errorf("查询笔记失败: %v", err)
	}

	fmt.Printf("找到 %d 条笔记\n", len(allNotes))

	// 处理所有笔记
	for i, note := range allNotes {
		fmt.Printf("处理笔记 %d/%d: ID=%d, 标题=%s\n", i+1, len(allNotes), note.ID, note.Title)

		if err := s.UpdateNoteVectors(note.ID); err != nil {
			fmt.Printf("更新笔记%d向量失败: %v\n", note.ID, err)
			continue
		}

		fmt.Printf("笔记 %d 向量更新成功\n", note.ID)
	}

	fmt.Printf("批量向量更新完成\n")
	return nil
}

// UpdateMissingVectors 更新缺失向量的笔记（只处理向量为空的笔记）
func (s *RAGService) UpdateMissingVectors(userID uint) error {
	fmt.Printf("开始更新缺失向量的笔记，用户ID: %d\n", userID)

	// 查询所有未删除的笔记
	var notes []model.Note
	if err := s.db.Where("user_id = ? AND is_deleted = 0", userID).Find(&notes).Error; err != nil {
		return fmt.Errorf("查询笔记失败: %v", err)
	}

	fmt.Printf("找到 %d 条笔记，开始检查向量状态\n", len(notes))

	var missingVectorNotes []model.Note

	// 检查每个笔记的向量状态
	for _, note := range notes {
		var vector model.VectorModel
		if err := s.db.Where("note_id = ?", note.ID).First(&vector).Error; err != nil {
			// 向量记录不存在
			missingVectorNotes = append(missingVectorNotes, note)
			continue
		}

		// 检查向量是否为空
		if len(vector.ContentVector) == 0 || len(vector.TitleVector) == 0 {
			missingVectorNotes = append(missingVectorNotes, note)
		}
	}

	fmt.Printf("找到 %d 条缺失向量的笔记\n", len(missingVectorNotes))

	if len(missingVectorNotes) == 0 {
		fmt.Printf("没有找到缺失向量的笔记\n")
		return nil
	}

	// 处理缺失向量的笔记
	for i, note := range missingVectorNotes {
		fmt.Printf("处理笔记 %d/%d: ID=%d, 标题=%s\n", i+1, len(missingVectorNotes), note.ID, note.Title)

		if err := s.UpdateNoteVectors(note.ID); err != nil {
			fmt.Printf("更新笔记%d向量失败: %v\n", note.ID, err)
			continue
		}

		fmt.Printf("笔记 %d 向量更新成功\n", note.ID)
	}

	fmt.Printf("缺失向量更新完成\n")
	return nil
}
