package service

import (
	"encoding/json"
	"fmt"
	"strings"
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
	aiService *AIService
}

// NewMindMapService 创建思维导图服务实例
func NewMindMapService(aiService *AIService) *MindMapService {
	return &MindMapService{
		aiService: aiService,
	}
}

// GenerateMindMap 生成思维导图
func (s *MindMapService) GenerateMindMap(req *MindMapRequest) (*MindMapResponse, error) {
	// 构建AI提示
	prompt := fmt.Sprintf(`请分析以下文本，生成思维导图的结构。要求：
1. 提取核心主题和关键概念
2. 建立清晰的层级关系
3. 最多4层层级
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

内容：%s`, req.Title, req.Content)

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
		// 尝试使用更宽松的解析
		if err2 := json.Unmarshal([]byte(jsonStr), &mindMap); err2 != nil {
			return nil, fmt.Errorf("解析思维导图结构失败: %v\n第一次错误: %v\n第二次错误: %v\n响应内容: %s", err, err2, response)
		}
	}

	// 生成Mermaid代码
	mermaidCode := s.generateMermaidCode(&mindMap)

	return &MindMapResponse{
		MermaidCode: mermaidCode,
		Structure:   mindMap,
	}, nil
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
