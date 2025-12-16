package router

import (
	"code-teacher/backend/practice-environment-service/config"
	"code-teacher/backend/practice-environment-service/controller"
	"code-teacher/backend/practice-environment-service/docker"
	"code-teacher/backend/practice-environment-service/service"

	"github.com/gin-gonic/gin"
	gorm "gorm.io/gorm"
)

// SetupRouter 设置路由
func SetupRouter(db *gorm.DB, cfg *config.Config) *gin.Engine {
	// 创建路由
	r := gin.Default()

	// 创建docker客户端
	dockerClient, err := docker.NewDockerClient(cfg.Docker.Host, cfg.Docker.APIVersion)
	if err != nil {
		panic(err)
	}

	// 创建服务实例
	envService := service.NewPracticeEnvironmentService(db, cfg, dockerClient)
	templateService := service.NewTemplateService(db, cfg)

	// 创建控制器实例
	envController := controller.NewPracticeEnvironmentController(envService)
	templateController := controller.NewTemplateController(templateService)

	// API路由组
	api := r.Group("/api")
	{
		// 实践环境路由
		environments := api.Group("/environments")
		{
			environments.POST("", envController.CreateEnvironment)
			environments.GET("", envController.GetAllEnvironments)
			environments.GET("/:id", envController.GetEnvironmentByID)
			environments.GET("/user/:user_id", envController.GetEnvironmentsByUserID)
			environments.DELETE("/:id", envController.DeleteEnvironment)
			environments.POST("/:id/start", envController.StartEnvironment)
			environments.POST("/:id/stop", envController.StopEnvironment)
			environments.GET("/:id/status", envController.GetEnvironmentStatus)
		}

		// 模板路由
		templates := api.Group("/templates")
		{
			templates.POST("", templateController.CreateTemplate)
			templates.GET("", templateController.GetAllTemplates)
			templates.GET("/:id", templateController.GetTemplateByID)
			templates.GET("/template-id/:template_id", templateController.GetTemplateByTemplateID)
			templates.PUT("/:id", templateController.UpdateTemplate)
			templates.DELETE("/:id", templateController.DeleteTemplate)
		}
	}

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	return r
}
