package main

import (
	"log/slog"

	"github.com/aklesh-dev/artha/internal/config"
	"github.com/aklesh-dev/artha/internal/database"
	"github.com/aklesh-dev/artha/internal/features/cases/handler"
	"github.com/aklesh-dev/artha/internal/features/cases/repository"
	"github.com/aklesh-dev/artha/internal/features/cases/service"
	"github.com/aklesh-dev/artha/internal/logger"
	"github.com/aklesh-dev/artha/internal/middleware"
	"github.com/aklesh-dev/artha/internal/pkg/validator"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	log := logger.New(cfg.LogLevel)
	validator.Init()

	pool, err := database.NewPostgresPool(cfg.DB)
	if err != nil {
		log.Error("DB connection failed", slog.String("error", err.Error()))
		panic(err)
	}
	defer pool.Close()

	caseRepo := repository.NewPgxCaseRepo(pool)
	casesvc := service.NewCaseService(caseRepo)
	caseHdl := handler.NewCaseHandler(casesvc)

	r := gin.New()
	r.Use(gin.Recovery(), middleware.ErrorHandler())

	// Only enable logger in dev mode
	if cfg.AppEnv != "production" {
		r.Use(gin.Logger())
	}

	// 🔐 Security: Set GIN mode + trusted proxies
	gin.SetMode(cfg.GinMode)
	if cfg.AppEnv == "production" {
		// Replace with your actual proxy IPs / CIDR blocks
		r.SetTrustedProxies([]string{"10.0.0.0/8"})
	} else {
		r.SetTrustedProxies([]string{"127.0.0.1", "::1"})
	}

	v1 := r.Group("/api/v1")
	{
		cases := v1.Group("/cases")
		cases.POST("", caseHdl.Create)
		cases.GET("/:id", caseHdl.GetByID)
	}

	addr := ":" + cfg.AppPort
	log.Info("Starting server",
		slog.String("port", addr),
		slog.String("env", cfg.AppEnv),
		slog.String("gin_mode", cfg.GinMode),
	)

	if err := r.Run(addr); err != nil {
		log.Error("Server failed", slog.String("error", err.Error()))
	}
}
