package config

import (
	"os"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv   string
	GinMode  string
	AppPort  string
	DB       DBConfig
	LogLevel string
}

type DBConfig struct {
	DatabaseURL        string
	MaxConns, MinConns int32
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	appEnv := getEnv("APP_ENV", "development")
	ginMode := gin.DebugMode
	if appEnv == "production" {
		ginMode = gin.ReleaseMode
	}

	max, _ := strconv.ParseInt(os.Getenv("DB_MAX_CONNS"), 10, 32)
	min, _ := strconv.ParseInt(os.Getenv("DB_MIN_CONNS"), 10, 32)

	return &Config{
		AppEnv:   appEnv,
		GinMode:  ginMode,
		AppPort:  getEnv("APP_PORT", "8080"),
		LogLevel: getEnv("LOG_LEVEL", "info"),

		DB: DBConfig{
			DatabaseURL: os.Getenv("DBURL"),
			MaxConns:    int32(max),
			MinConns:    int32(min),
		},
	}, nil

}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
