package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config 应用配置结构体
type Config struct {
	ServerPort     int
	DatabaseConfig DatabaseConfig
	JWTConfig      JWTConfig
}

// DatabaseConfig 数据库配置结构体
type DatabaseConfig struct {
	Driver   string
	Host     string
	Port     int
	DBName   string
	User     string
	Password string
}

// JWTConfig JWT配置结构体
type JWTConfig struct {
	SecretKey string
	ExpiresIn int
}

// LoadConfig 加载配置
func LoadConfig() (*Config, error) {
	// 加载.env文件
	if err := godotenv.Load(); err != nil {
		fmt.Println("Warning: .env file not found, using environment variables")
	}

	// 服务器配置
	serverPort, err := strconv.Atoi(getEnv("SERVER_PORT", "8082"))
	if err != nil {
		return nil, fmt.Errorf("invalid SERVER_PORT: %v", err)
	}

	// 数据库配置
	dbPort, err := strconv.Atoi(getEnv("DB_PORT", "5432"))
	if err != nil {
		return nil, fmt.Errorf("invalid DB_PORT: %v", err)
	}

	// JWT配置
	jwtExpiresIn, err := strconv.Atoi(getEnv("JWT_EXPIRES_IN", "86400"))
	if err != nil {
		return nil, fmt.Errorf("invalid JWT_EXPIRES_IN: %v", err)
	}

	config := &Config{
		ServerPort: serverPort,
		DatabaseConfig: DatabaseConfig{
			Driver:   getEnv("DB_DRIVER", "sqlite"),
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     dbPort,
			DBName:   getEnv("DB_NAME", "learning_path.db"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "postgres"),
		},
		JWTConfig: JWTConfig{
			SecretKey: getEnv("JWT_SECRET_KEY", "your-secret-key"),
			ExpiresIn: jwtExpiresIn,
		},
	}

	return config, nil
}

// getEnv 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
