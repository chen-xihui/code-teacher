package service

import (
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"

	"github.com/gomarkdown/markdown"
	"github.com/gomarkdown/markdown/html"
	"github.com/gomarkdown/markdown/parser"
)

// CodeBlock 代码块结构
type CodeBlock struct {
	Language string `json:"language"`
	Content  string `json:"content"`
	Title    string `json:"title,omitempty"`
}

// Exercise 练习结构
type Exercise struct {
	Type        string   `json:"type"`        // 如: "choice", "code", "question"
	Title       string   `json:"title"`       // 练习标题
	Description string   `json:"description"` // 练习描述
	Options     []string `json:"options,omitempty"` // 选择题选项
	CorrectAnswer string `json:"correctAnswer,omitempty"` // 正确答案
}

// ChapterContent 章节内容结构
type ChapterContent struct {
	Title        string      `json:"title"`
	HTMLContent  string      `json:"htmlContent"`
	CodeBlocks   []CodeBlock `json:"codeBlocks"`
	Exercises    []Exercise  `json:"exercises"`
}

// KnowledgeService 知识引擎服务
type KnowledgeService struct {
	knowledgeBasePath string
}

// NewKnowledgeService 创建新的知识引擎服务
func NewKnowledgeService(knowledgeBasePath string) *KnowledgeService {
	return &KnowledgeService{
		knowledgeBasePath: knowledgeBasePath,
	}
}

// InitializeIndex 初始化知识库索引
func (s *KnowledgeService) InitializeIndex() error {
	// TODO: 实现知识库向量化和索引
	// 目前只是简单检查知识库目录是否存在
	if _, err := os.Stat(s.knowledgeBasePath); os.IsNotExist(err) {
		return fmt.Errorf("knowledge base path does not exist: %s", s.knowledgeBasePath)
	}
	return nil
}

// GetChapterContent 获取章节内容
func (s *KnowledgeService) GetChapterContent(topic, module, chapter string) (*ChapterContent, error) {
	// 构建Markdown文件路径
	mdPath := filepath.Join(s.knowledgeBasePath, topic, module, fmt.Sprintf("%s.md", chapter))
	
	// 检查文件是否存在
	if _, err := os.Stat(mdPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("chapter file not found: %s", mdPath)
	}
	
	// 读取Markdown文件内容
	content, err := ioutil.ReadFile(mdPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read chapter file: %v", err)
	}
	
	// 解析Markdown内容
	title := s.extractTitle(string(content))
	codeBlocks := s.extractCodeBlocks(string(content))
	exercises := s.extractExercises(string(content))
	
	// 转换为HTML
	htmlContent := s.convertMarkdownToHTML(string(content))
	
	// 返回章节内容
	return &ChapterContent{
		Title:       title,
		HTMLContent: htmlContent,
		CodeBlocks:  codeBlocks,
		Exercises:   exercises,
	}, nil
}

// QueryKnowledge 查询知识库（RAG）
func (s *KnowledgeService) QueryKnowledge(query, topic, module, chapter string) (string, []string, error) {
	// TODO: 实现基于RAG的知识查询
	// 目前返回一个简单的模拟结果
	answer := fmt.Sprintf("基于您的查询 '%s'，我可以为您提供关于%s%s%s的相关信息。", query, topic, module, chapter)
	
	// 模拟来源
	sources := []string{}
	if topic != "" {
		sources = append(sources, fmt.Sprintf("/knowledge/%s", topic))
	}
	
	return answer, sources, nil
}

// 辅助方法：提取标题
func (s *KnowledgeService) extractTitle(content string) string {
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "# ") {
			return strings.TrimPrefix(line, "# ")
		}
	}
	return "Untitled"
}

// 辅助方法：提取代码块
func (s *KnowledgeService) extractCodeBlocks(content string) []CodeBlock {
	var codeBlocks []CodeBlock
	lines := strings.Split(content, "\n")
	
	var inCodeBlock bool
	var currentCodeBlock CodeBlock
	
	for _, line := range lines {
		if strings.HasPrefix(line, "```") {
			if inCodeBlock {
				// 代码块结束
				codeBlocks = append(codeBlocks, currentCodeBlock)
				currentCodeBlock = CodeBlock{}
			} else {
				// 代码块开始
				inCodeBlock = true
				// 提取语言
				lang := strings.TrimPrefix(line, "```")
				currentCodeBlock.Language = strings.TrimSpace(lang)
			}
			continue
		}
		
		if inCodeBlock {
			currentCodeBlock.Content += line + "\n"
		}
	}
	
	return codeBlocks
}

// 辅助方法：提取练习
func (s *KnowledgeService) extractExercises(content string) []Exercise {
	// TODO: 实现练习提取
	// 目前返回空数组
	return []Exercise{}
}

// 辅助方法：将Markdown转换为HTML
func (s *KnowledgeService) convertMarkdownToHTML(content string) string {
	// 创建Markdown解析器
	extensions := parser.CommonExtensions | parser.AutoHeadingIDs
	parser := parser.NewWithExtensions(extensions)
	
	// 创建HTML渲染器
	htmlFlags := html.CommonFlags | html.HrefTargetBlank
	renderer := html.NewRenderer(html.RendererOptions{
		Flags: htmlFlags,
	})
	
	// 解析和渲染
	markdown := markdown.ToHTML([]byte(content), parser, renderer)
	
	return string(markdown)
}
