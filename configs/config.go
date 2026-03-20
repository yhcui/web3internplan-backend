package config

import (
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
)

// Config 应用配置
type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Auth     AuthConfig
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Port string
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Host            string
	Port            string
	User            string
	Password        string
	DBName          string
	MaxIdleConns    int
	MaxOpenConns    int
	ConnMaxLifetime time.Duration
}

// AuthConfig 认证服务配置
type AuthConfig struct {
	APIURL  string
	Timeout time.Duration
}

// Load 从环境变量加载配置
func Load() (*Config, error) {
	// 尝试加载 .env 文件（如果存在）
	_ = godotenv.Load()

	config := &Config{
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8080"),
		},
		Database: DatabaseConfig{
			Host:            getEnv("DB_HOST", "localhost"),
			Port:            getEnv("DB_PORT", "3306"),
			User:            getEnv("DB_USER", "root"),
			Password:        getEnv("DB_PASSWORD", ""),
			DBName:          getEnv("DB_NAME", "app"),
			MaxIdleConns:    10,
			MaxOpenConns:    100,
			ConnMaxLifetime: time.Hour,
		},
		Auth: AuthConfig{
			APIURL:  getEnv("AUTH_API_URL", "https://apibeta.moledao.io/api/auth/login/intern"),
			Timeout: 30 * time.Second,
		},
	}

	// 解析连接池配置
	if maxIdle := getEnv("DB_MAX_IDLE_CONNS", ""); maxIdle != "" {
		if n, err := parseInt(maxIdle); err == nil {
			config.Database.MaxIdleConns = n
		}
	}
	if maxOpen := getEnv("DB_MAX_OPEN_CONNS", ""); maxOpen != "" {
		if n, err := parseInt(maxOpen); err == nil {
			config.Database.MaxOpenConns = n
		}
	}
	if lifetime := getEnv("DB_CONN_MAX_LIFETIME", ""); lifetime != "" {
		if d, err := time.ParseDuration(lifetime); err == nil {
			config.Database.ConnMaxLifetime = d
		}
	}

	// 解析认证服务超时配置
	if timeout := getEnv("AUTH_API_TIMEOUT", ""); timeout != "" {
		if seconds, err := parseInt(timeout); err == nil {
			config.Auth.Timeout = time.Duration(seconds) * time.Second
		}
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

// parseInt 解析整数
func parseInt(s string) (int, error) {
	var n int
	_, err := fmt.Sscanf(s, "%d", &n)
	return n, err
}
