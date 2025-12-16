package main

import (
	"fmt"
	"log"

	"code-teacher/backend/learning-path-service/config"
	"code-teacher/backend/learning-path-service/controller"
	"code-teacher/backend/learning-path-service/service"

	"github.com/gin-gonic/gin"
)

func main() {
	// 加载配置
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 初始化服务
	learningPathService := service.NewLearningPathService(nil, cfg)
	moduleService := service.NewModuleService(nil, cfg)
	progressService := service.NewProgressService(nil, cfg)

	// 初始化控制器
	learningPathController := controller.NewLearningPathController(learningPathService)
	moduleController := controller.NewModuleController(moduleService)
	progressController := controller.NewProgressController(progressService)

	// 设置Gin路由
	r := gin.Default()

	// API路由组
	api := r.Group("/api/v1")
	{
		// 学习路径路由
		paths := api.Group("/paths")
		{
			paths.POST("", learningPathController.CreatePath)
			paths.GET("", learningPathController.GetAllPaths)
			paths.GET("/:id", learningPathController.GetPathByID)
			paths.PUT("/:id", learningPathController.UpdatePath)
			paths.DELETE("/:id", learningPathController.DeletePath)
		}

		// 模块路由
		modules := api.Group("/modules")
		{
			modules.POST("", moduleController.CreateModule)
			modules.GET("", moduleController.GetAllModules)
			modules.GET("/:id", moduleController.GetModuleByID)
			modules.PUT("/:id", moduleController.UpdateModule)
			modules.DELETE("/:id", moduleController.DeleteModule)
		}

		// 进度路由
		progress := api.Group("/progress")
		{
			progress.POST("", progressController.UpdateProgress)
			progress.GET("/user/:user_id", progressController.GetUserProgress)
			progress.GET("/user/:user_id/path/:path_id", progressController.GetUserPathProgress)
		}
	}

	// 启动服务器
	addr := fmt.Sprintf(":%d", cfg.ServerPort)
	log.Printf("Learning path service starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
