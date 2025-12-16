package controller

import (
	"code-teacher/backend/knowledge-engine-service/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

// KnowledgeController 知识引擎控制器
type KnowledgeController struct {
	knowledgeService *service.KnowledgeService
}

// NewKnowledgeController 创建新的知识引擎控制器
func NewKnowledgeController(knowledgeService *service.KnowledgeService) *KnowledgeController {
	return &KnowledgeController{
		knowledgeService: knowledgeService,
	}
}

// ChapterContentResponse 章节内容响应
type ChapterContentResponse struct {
	Topic     string                 `json:"topic"`
	Module    string                 `json:"module"`
	Chapter   string                 `json:"chapter"`
	Title     string                 `json:"title"`
	Content   string                 `json:"content"` // HTML格式的内容
	CodeBlocks []service.CodeBlock   `json:"codeBlocks"`
	Exercises []service.Exercise     `json:"exercises"`
}

// QueryRequest 查询请求
type QueryRequest struct {
	Query     string   `json:"query" binding:"required"`
	Topic     string   `json:"topic"`
	Module    string   `json:"module"`
	Chapter   string   `json:"chapter"`
}

// QueryResponse 查询响应
type QueryResponse struct {
	Answer    string                 `json:"answer"`
	Sources   []string               `json:"sources"`
}

// GetChapterContent 获取章节内容
func (c *KnowledgeController) GetChapterContent(ctx *gin.Context) {
	topic := ctx.Param("topic")
	module := ctx.Param("module")
	chapter := ctx.Param("chapter")

	// 获取章节内容
	chapterContent, err := c.knowledgeService.GetChapterContent(topic, module, chapter)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Chapter not found"})
		return
	}

	// 转换为响应格式
	response := ChapterContentResponse{
		Topic:     topic,
		Module:    module,
		Chapter:   chapter,
		Title:     chapterContent.Title,
		Content:   chapterContent.HTMLContent,
		CodeBlocks: chapterContent.CodeBlocks,
		Exercises: chapterContent.Exercises,
	}

	ctx.JSON(http.StatusOK, response)
}

// QueryKnowledge 查询知识库（RAG）
func (c *KnowledgeController) QueryKnowledge(ctx *gin.Context) {
	var req QueryRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format"})
		return
	}

	// 查询知识库
	answer, sources, err := c.knowledgeService.QueryKnowledge(req.Query, req.Topic, req.Module, req.Chapter)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to query knowledge"})
		return
	}

	// 转换为响应格式
	response := QueryResponse{
		Answer:    answer,
		Sources:   sources,
	}

	ctx.JSON(http.StatusOK, response)
}
