package main

import (
	"fmt"
	"log"
	"strconv"

	"github.com/joho/godotenv"

	"code-teacher/backend/user-service/config"
	"code-teacher/backend/user-service/router"
	"code-teacher/backend/user-service/service"
)

func main() {
	// 加载.env文件
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: No .env file found")
	}

	// 加载配置
	cfg := config.LoadConfig()

	// 初始化用户服务（使用内存存储代替数据库）
	userService := service.NewUserService(nil, cfg)

	// 设置路由
	r := router.SetupRouter(userService)

	// 启动服务器
	port := strconv.Itoa(cfg.Server.Port)
	address := fmt.Sprintf(":%s", port)
	log.Printf("User service starting on %s", address)
	if err := r.Run(address); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
