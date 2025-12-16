package main

import (
	"code-teacher/backend/knowledge-engine-service/config"
	"code-teacher/backend/knowledge-engine-service/controller"
	"code-teacher/backend/knowledge-engine-service/service"
	"fmt"

	"github.com/gin-gonic/gin"
)

func main() {
	// 加载配置
	cfg := config.LoadConfig()

	// 创建服务实例
	knowledgeService := service.NewKnowledgeService(cfg.KnowledgeBasePath)
	// 初始化知识库索引
	if err := knowledgeService.InitializeIndex(); err != nil {
		fmt.Printf("Failed to initialize knowledge index: %v\n", err)
		return
	}

	// 创建控制器实例
	knowledgeController := controller.NewKnowledgeController(knowledgeService)

	// 创建Gin引擎
	router := gin.Default()

	// 注册路由
	apiV1 := router.Group("/api/v1")
	{
		// 知识内容路由
		apiV1.GET("/knowledge/:topic/:module/:chapter", knowledgeController.GetChapterContent)
		// 知识查询路由（RAG）
		apiV1.POST("/knowledge/query", knowledgeController.QueryKnowledge)
	}

	// 健康检查
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
			"service": "knowledge-engine-service",
		})
	})

	// 启动服务器
	serverAddr := fmt.Sprintf(":%d", cfg.Server.Port)
	fmt.Printf("Knowledge Engine Service starting on %s\n", serverAddr)
	if err := router.Run(serverAddr); err != nil {
		fmt.Printf("Failed to start Knowledge Engine Service: %v\n", err)
	}
}
