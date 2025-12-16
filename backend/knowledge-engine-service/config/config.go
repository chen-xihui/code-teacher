package config

import (
	"os"
	"strconv"
)

// Config 知识引擎服务配置
type Config struct {
	Server            ServerConfig
	KnowledgeBasePath string
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Port int
}

// LoadConfig 从环境变量加载配置
func LoadConfig() *Config {
	port, _ := strconv.Atoi(getEnv("KNOWLEDGE_ENGINE_PORT", "8083"))

	return &Config{
		Server: ServerConfig{
			Port: port,
		},
		KnowledgeBasePath: getEnv("KNOWLEDGE_BASE_PATH", "../../knowledge_base"),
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
