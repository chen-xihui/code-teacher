package config

import (
	"os"

	"github.com/joho/godotenv"
)

// Config 实践环境服务配置
type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Docker   DockerConfig
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Port string
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Driver   string
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

// DockerConfig Docker配置
type DockerConfig struct {
	Host       string
	APIVersion string
	Timeout    int
}

// LoadConfig 加载配置
func LoadConfig() (*Config, error) {
	// 加载.env文件
	err := godotenv.Load()
	if err != nil {
		// 如果.env文件不存在，使用环境变量
	}

	// 初始化配置
	cfg := &Config{
		Server: ServerConfig{
			Port: getEnv("PORT", "8084"),
		},
		Database: DatabaseConfig{
			Driver:   getEnv("DB_DRIVER", "postgres"),
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "password"),
			DBName:   getEnv("DB_NAME", "practice_environment_db"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		Docker: DockerConfig{
			Host:       getEnv("DOCKER_HOST", "unix:///var/run/docker.sock"),
			APIVersion: getEnv("DOCKER_API_VERSION", "1.45"),
			Timeout:    30,
		},
	}

	return cfg, nil
}

// getEnv 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
