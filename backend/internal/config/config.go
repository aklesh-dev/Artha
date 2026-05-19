package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv     string
	GinMode    string
	AppPort    string
	DB         DBConfig
	LogLevel   string
	Cloudinary CloudinaryConfig
}

type DBConfig struct {
	DatabaseURL        string
	MaxConns, MinConns int32
}

type CloudinaryConfig struct {
	CloudName    string
	APIKey       string
	APISecret    string
	UploadPreset string
}

func Load() (*Config, error) {
	if _, err := os.Stat(".env"); err == nil {
		if err := godotenv.Load(); err != nil {
			return nil, fmt.Errorf("failed to load .env: %w", err)
		}
	}

	appEnv := getEnv("APP_ENV", "development")
	ginMode := gin.DebugMode
	if appEnv == "production" {
		ginMode = gin.ReleaseMode
	}

	maxConns := int32(25) // sensible default
	if maxStr := os.Getenv("DB_MAX_CONNS"); maxStr != "" {
		if max, err := strconv.ParseInt(maxStr, 10, 32); err == nil && max > 0 {
			maxConns = int32(max)
		}
	}
	minConns := int32(5) // sensible default
	if minStr := os.Getenv("DB_MIN_CONNS"); minStr != "" {
		if min, err := strconv.ParseInt(minStr, 10, 32); err == nil && min > 0 {
			minConns = int32(min)
		}
	}

	return &Config{
		AppEnv:   appEnv,
		GinMode:  ginMode,
		AppPort:  getEnv("APP_PORT", "8080"),
		LogLevel: getEnv("LOG_LEVEL", "info"),

		DB: DBConfig{
			DatabaseURL: os.Getenv("DBURL"),
			MaxConns:    maxConns,
			MinConns:    minConns,
		},

		Cloudinary: CloudinaryConfig{
			CloudName:    getEnv("CLOUDINARY_CLOUD_NAME", ""),
			APIKey:       getEnv("CLOUDINARY_API_KEY", ""),
			APISecret:    getEnv("CLOUDINARY_API_SECRET", ""),
			UploadPreset: getEnv("CLOUDINARY_UPLOAD_PRESET", ""),
		},
	}, nil

}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
