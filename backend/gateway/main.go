package main

import (
	"code-teacher/backend/gateway/config"
	"code-teacher/backend/gateway/middleware"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	// 加载配置
	cfg := config.LoadConfig()

	// 创建Gin引擎
	router := gin.Default()

	// 注册中间件
	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.RateLimitMiddleware(cfg.RateLimit))

	// API版本组
	apiV1 := router.Group("/api/v1")
	{
		// 公开路由
		publicRoutes := apiV1.Group("")
		{
			// 用户服务公开路由
			publicRoutes.POST("/users/register", forwardToService(cfg.Services.UserService, false))
			publicRoutes.POST("/users/login", forwardToService(cfg.Services.UserService, false))
		}

		// 需要认证的路由
		protectedRoutes := apiV1.Group("")
		protectedRoutes.Use(middleware.AuthMiddleware(cfg.JWT.Secret))
		{
			// 用户服务
			protectedRoutes.GET("/users/profile", forwardToService(cfg.Services.UserService, false))
			protectedRoutes.PUT("/users/profile", forwardToService(cfg.Services.UserService, false))

			// 学习路径服务
			protectedRoutes.GET("/learning-paths", forwardToService(cfg.Services.LearningPathService, false))
			protectedRoutes.GET("/learning-paths/:topic", forwardToService(cfg.Services.LearningPathService, false))
			protectedRoutes.GET("/learning-paths/:topic/progress", forwardToService(cfg.Services.LearningPathService, false))
			protectedRoutes.PUT("/learning-paths/:topic/progress", forwardToService(cfg.Services.LearningPathService, false))

			// 知识引擎服务
			protectedRoutes.GET("/knowledge/:topic/:module/:chapter", forwardToService(cfg.Services.KnowledgeEngineService, false))
			protectedRoutes.POST("/knowledge/query", forwardToService(cfg.Services.KnowledgeEngineService, false))

			// 实践环境服务
			protectedRoutes.POST("/practice/environments", forwardToService(cfg.Services.PracticeEnvironmentService, true))
			protectedRoutes.GET("/practice/environments/:id", forwardToService(cfg.Services.PracticeEnvironmentService, true))
			protectedRoutes.DELETE("/practice/environments/:id", forwardToService(cfg.Services.PracticeEnvironmentService, true))
			protectedRoutes.POST("/practice/environments/:id/verify", forwardToService(cfg.Services.PracticeEnvironmentService, true))
		}
	}

	// 健康检查
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "ok",
			"timestamp": time.Now().Format(time.RFC3339),
		})
	})

	// 启动服务器
	serverAddr := fmt.Sprintf(":%d", cfg.Server.Port)
	fmt.Printf("Gateway service starting on %s\n", serverAddr)
	if err := router.Run(serverAddr); err != nil {
		fmt.Printf("Failed to start gateway service: %v\n", err)
	}
}

// forwardToService 转发请求到指定的微服务
func forwardToService(serviceURL string, isPracticeService bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 根据不同服务调整请求路径
		requestURI := c.Request.RequestURI

		// 对于实践环境服务，去掉v1前缀
		if isPracticeService {
			requestURI = requestURI[4:] // 去掉/api/v1前缀
		}

		// 创建新的请求URL
		targetURL := serviceURL + requestURI
		fmt.Printf("Forwarding request to: %s\n", targetURL)

		// 创建新的请求
		req, err := http.NewRequest(c.Request.Method, targetURL, c.Request.Body)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create request"})
			return
		}

		// 复制请求头
		for key, values := range c.Request.Header {
			for _, value := range values {
				req.Header.Add(key, value)
			}
		}

		// 发送请求到目标服务
		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to forward request"})
			return
		}
		defer resp.Body.Close()

		// 复制响应头
		for key, values := range resp.Header {
			for _, value := range values {
				c.Writer.Header().Add(key, value)
			}
		}

		// 设置响应状态码
		c.Writer.WriteHeader(resp.StatusCode)

		// 复制响应体
		buf, err := io.ReadAll(resp.Body)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read response body"})
			return
		}
		c.Writer.Write(buf)
	}
}
