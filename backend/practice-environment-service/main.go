package main

import (
	"fmt"
	"log"

	"code-teacher/backend/practice-environment-service/config"
	"code-teacher/backend/practice-environment-service/router"

	gorm "gorm.io/gorm"
)

func main() {
	// 加载配置
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 设置路由（暂时传递nil作为db，因为没有数据库环境）
	r := router.SetupRouter(nil, cfg)

	// 启动服务器
	serverAddr := fmt.Sprintf(":%s", cfg.Server.Port)
	log.Printf("Practice Environment Service is starting on %s", serverAddr)
	log.Println("Note: Database connection is skipped for demonstration purposes.")
	if err := r.Run(serverAddr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// initDatabase 初始化数据库（暂时不实现，因为没有数据库环境）
func initDatabase(cfg *config.Config) (*gorm.DB, error) {
	return nil, nil
}
