package config

import (
	"os"
)

// AppConfig 存储应用配置
type AppConfig struct {
	BarkBaseURL   string
	ServerPort    string
	MaxRetryCount int
	DatabasePath  string
	LogLevel      string
}

// Cfg 是全局配置实例
var Cfg AppConfig

// LoadConfig 加载配置
func LoadConfig() {
	// 从环境变量加载配置，提供默认值
	Cfg = AppConfig{
		BarkBaseURL:   getEnv("BARK_BASE_URL", "https://bark.860724.xyz"),
		ServerPort:    getEnv("SERVER_PORT", "8090"),
		MaxRetryCount: 3,
		DatabasePath:  getEnv("DATABASE_PATH", "bark.db"),
		LogLevel:      getEnv("LOG_LEVEL", "INFO"),
	}
}

// getEnv 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
