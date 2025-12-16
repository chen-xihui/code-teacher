package config

import (
	"os"
	"strconv"
)

// Config 网关服务配置
type Config struct {
	Server    ServerConfig
	Services  ServicesConfig
	JWT       JWTConfig
	RateLimit RateLimitConfig
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Port int
}

// ServicesConfig 微服务配置
type ServicesConfig struct {
	UserService                string
	LearningPathService        string
	KnowledgeEngineService     string
	PracticeEnvironmentService string
}

// JWTConfig JWT配置
type JWTConfig struct {
	Secret string
}

// RateLimitConfig 限流配置
type RateLimitConfig struct {
	RequestsPerMinute int
}

// LoadConfig 从环境变量加载配置
func LoadConfig() *Config {
	port, _ := strconv.Atoi(getEnv("GATEWAY_PORT", "8080"))
	requestsPerMinute, _ := strconv.Atoi(getEnv("RATE_LIMIT_RPM", "60"))

	return &Config{
		Server: ServerConfig{
			Port: port,
		},
		Services: ServicesConfig{
			UserService:                getEnv("USER_SERVICE_URL", "http://localhost:8085"),
			LearningPathService:        getEnv("LEARNING_PATH_SERVICE_URL", "http://localhost:8082"),
			KnowledgeEngineService:     getEnv("KNOWLEDGE_ENGINE_SERVICE_URL", "http://localhost:8083"),
			PracticeEnvironmentService: getEnv("PRACTICE_ENVIRONMENT_SERVICE_URL", "http://localhost:8084"),
		},
		JWT: JWTConfig{
			Secret: getEnv("JWT_SECRET", "your-secret-key"),
		},
		RateLimit: RateLimitConfig{
			RequestsPerMinute: requestsPerMinute,
		},
	}
}

// getEnv 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
