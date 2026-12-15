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

	return &Config{
		AppEnv:   appEnv,
		GinMode:  ginMode,
		AppPort:  getEnv("APP_PORT", "8080"),
		LogLevel: getEnv("LOG_LEVEL", "info"),

		DB: DBConfig{
			DatabaseURL: os.Getenv("DBURL"),
			MaxConns:    getEnvInt32("DB_MAX_CONNS", 25),
			MinConns:    getEnvInt32("DB_MIN_CONNS", 5),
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

// getEnvInt32 reads a positive int32 environment variable, falling back to
// the provided default when unset, unparseable, or non-positive.
func getEnvInt32(key string, fallback int32) int32 {
	if raw := os.Getenv(key); raw != "" {
		if v, err := strconv.ParseInt(raw, 10, 32); err == nil && v > 0 {
			return int32(v)
		}
	}
	return fallback
}
