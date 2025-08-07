package service

import (
	"ainotes/internal/model"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

// MindMapNode 思维导图节点
type MindMapNode struct {
	ID       string        `json:"id"`
	Text     string        `json:"text"`
	Level    int           `json:"level"`
	Children []MindMapNode `json:"children"`
}

// MindMapRequest 生成思维导图的请求
type MindMapRequest struct {
	NoteID  uint   `json:"note_id"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

// MindMapResponse 思维导图响应
type MindMapResponse struct {
	MermaidCode string      `json:"mermaid_code"`
	Structure   MindMapNode `json:"structure"`
}

// MindMapService 思维导图服务
type MindMapService struct {
	db        *gorm.DB
	aiService *AIService
}

// NewMindMapService 创建思维导图服务实例
func NewMindMapService(db *gorm.DB, aiService *AIService) *MindMapService {
	return &MindMapService{
		db:        db,
		aiService: aiService,
	}
}

// GenerateMindMap 生成思维导图（带缓存功能）
func (s *MindMapService) GenerateMindMap(req *MindMapRequest) (*MindMapResponse, error) {
	// 首先检查数据库中是否已有缓存
	if req.NoteID > 0 {
		cachedMindMap, err := s.GetMindMapByNoteID(req.NoteID)
		if err == nil && cachedMindMap != nil {
			// 返回缓存的数据
			var structure MindMapNode
			if err := json.Unmarshal([]byte(cachedMindMap.Data), &structure); err == nil {
				mermaidCode := s.generateMermaidCode(&structure)
				return &MindMapResponse{
					MermaidCode: mermaidCode,
					Structure:   structure,
				}, nil
			}
		}
	}

	// 如果没有缓存，生成新的思维导图
	response, err := s.generateMindMapFromContent(req.Title, req.Content)
	if err != nil {
		return nil, err
	}

	// 保存到数据库
	if req.NoteID > 0 {
		if err := s.SaveMindMap(req.NoteID, response.Structure); err != nil {
			fmt.Printf("保存思维导图到数据库失败: %v\n", err)
			// 即使保存失败，也返回生成的结果
		}
	}

	return response, nil
}

// RegenerateMindMap 重新生成思维导图（强制生成新的）
func (s *MindMapService) RegenerateMindMap(req *MindMapRequest) (*MindMapResponse, error) {
	// 强制生成新的思维导图
	response, err := s.generateMindMapFromContent(req.Title, req.Content)
	if err != nil {
		return nil, err
	}

	// 保存到数据库（覆盖现有缓存）
	if req.NoteID > 0 {
		if err := s.SaveMindMap(req.NoteID, response.Structure); err != nil {
			fmt.Printf("保存思维导图到数据库失败: %v\n", err)
			// 即使保存失败，也返回生成的结果
		}
	}

	return response, nil
}

// generateMindMapFromContent 从内容生成思维导图
func (s *MindMapService) generateMindMapFromContent(title, content string) (*MindMapResponse, error) {
	// 构建AI提示
	prompt := fmt.Sprintf(`请分析以下文本，生成思维导图的结构。要求：
1. 提取核心主题和关键概念
2. 建立清晰的层级关系
3. 最多5层层级
4. 每个节点文字简洁，不超过10个字
5. 必须严格按照以下JSON格式输出，不要包含任何其他文字或格式：
{
  "id": "root",
  "text": "主题",
  "level": 0,
  "children": [
    {
      "id": "concept1",
      "text": "概念1",
      "level": 1,
      "children": []
    }
  ]
}

标题：%s

内容：%s`, title, content)

	// 调用AI服务
	messages := []ChatMessage{
		{
			Role:    "system",
			Content: "你是一个专业的文档分析助手，善于提取文档的结构和关键概念。你必须只返回JSON格式的结果，不要包含任何其他文字、代码块标记或格式。永远以{开头，以}结尾。",
		},
		{
			Role:    "user",
			Content: prompt,
		},
	}

	response, err := s.aiService.Chat(messages)
	if err != nil {
		return nil, fmt.Errorf("AI分析失败: %v", err)
	}

	// 清理响应文本，移除可能的代码块标记
	jsonStr := response
	if strings.Contains(jsonStr, "```") {
		// 提取代码块内容
		parts := strings.Split(jsonStr, "```")
		if len(parts) >= 3 {
			// 取第二部分（代码块内容）
			jsonStr = parts[1]
			// 如果包含语言标记（如```json），移除第一行
			lines := strings.Split(jsonStr, "\n")
			if len(lines) > 1 {
				jsonStr = strings.Join(lines[1:], "\n")
			}
		}
	}
	jsonStr = strings.TrimSpace(jsonStr)

	// 尝试修复常见的JSON格式问题
	jsonStr = strings.ReplaceAll(jsonStr, "\n", "")
	jsonStr = strings.ReplaceAll(jsonStr, "\r", "")
	jsonStr = strings.ReplaceAll(jsonStr, "\t", "")

	// 确保JSON不以额外的逗号或方括号结尾
	jsonStr = strings.TrimRight(jsonStr, ",]")
	if !strings.HasSuffix(jsonStr, "}") {
		jsonStr += "}"
	}

	fmt.Printf("清理后的JSON: %s\n", jsonStr)

	// 解析AI返回的JSON
	var mindMap MindMapNode
	decoder := json.NewDecoder(strings.NewReader(jsonStr))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&mindMap); err != nil {
		return nil, fmt.Errorf("解析AI返回的JSON失败: %v, JSON: %s", err, jsonStr)
	}

	// 生成Mermaid代码
	mermaidCode := s.generateMermaidCode(&mindMap)

	return &MindMapResponse{
		MermaidCode: mermaidCode,
		Structure:   mindMap,
	}, nil
}

// GetMindMapByNoteID 根据笔记ID获取思维导图
func (s *MindMapService) GetMindMapByNoteID(noteID uint) (*model.MindMap, error) {
	var mindMap model.MindMap
	err := s.db.Where("note_id = ?", noteID).First(&mindMap).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &mindMap, nil
}

// SaveMindMap 保存思维导图到数据库
func (s *MindMapService) SaveMindMap(noteID uint, structure MindMapNode) error {
	// 序列化思维导图数据
	data, err := json.Marshal(structure)
	if err != nil {
		return fmt.Errorf("序列化思维导图数据失败: %v", err)
	}

	// 检查是否已存在
	var existingMindMap model.MindMap
	err = s.db.Where("note_id = ?", noteID).First(&existingMindMap).Error

	if err == gorm.ErrRecordNotFound {
		// 创建新的思维导图记录
		mindMap := model.MindMap{
			NoteID: noteID,
			Data:   string(data),
		}
		return s.db.Create(&mindMap).Error
	} else if err != nil {
		return err
	} else {
		// 更新现有记录
		existingMindMap.Data = string(data)
		existingMindMap.UpdatedAt = time.Now()
		return s.db.Save(&existingMindMap).Error
	}
}

// UpdateMindMap 更新思维导图
func (s *MindMapService) UpdateMindMap(noteID uint, structure MindMapNode) error {
	// 序列化思维导图数据
	data, err := json.Marshal(structure)
	if err != nil {
		return fmt.Errorf("序列化思维导图数据失败: %v", err)
	}

	// 检查是否已存在
	var existingMindMap model.MindMap
	err = s.db.Where("note_id = ?", noteID).First(&existingMindMap).Error

	if err == gorm.ErrRecordNotFound {
		// 创建新的思维导图记录
		mindMap := model.MindMap{
			NoteID: noteID,
			Data:   string(data),
		}
		return s.db.Create(&mindMap).Error
	} else if err != nil {
		return err
	} else {
		// 更新现有记录
		existingMindMap.Data = string(data)
		existingMindMap.UpdatedAt = time.Now()
		return s.db.Save(&existingMindMap).Error
	}
}

// DeleteMindMapByNoteID 根据笔记ID删除思维导图
func (s *MindMapService) DeleteMindMapByNoteID(noteID uint) error {
	return s.db.Where("note_id = ?", noteID).Delete(&model.MindMap{}).Error
}

// generateMermaidCode 生成Mermaid格式的思维导图代码
func (s *MindMapService) generateMermaidCode(node *MindMapNode) string {
	// 生成mindmap类型的Mermaid图
	mermaidCode := "mindmap\n"
	s.buildMermaidCode(node, "", &mermaidCode)
	return mermaidCode
}

// buildMermaidCode 递归构建Mermaid代码
func (s *MindMapService) buildMermaidCode(node *MindMapNode, indent string, code *string) {
	// 根据层级添加缩进
	nodeIndent := indent
	if node.Level > 0 {
		nodeIndent = indent + "  "
	}

	// 添加当前节点
	*code += fmt.Sprintf("%s%s %s\n", nodeIndent, s.getLevelMarker(node.Level), node.Text)

	// 递归处理子节点
	for _, child := range node.Children {
		s.buildMermaidCode(&child, nodeIndent, code)
	}
}

// getLevelMarker 获取不同层级的标记符号
func (s *MindMapService) getLevelMarker(level int) string {
	switch level {
	case 0:
		return "root"
	case 1:
		return "+"
	case 2:
		return "*"
	default:
		return "-"
	}
}
