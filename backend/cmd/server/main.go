package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/aklesh-dev/artha/internal/config"
	"github.com/aklesh-dev/artha/internal/database"
	"github.com/aklesh-dev/artha/internal/features/cases/handler"
	"github.com/aklesh-dev/artha/internal/features/cases/repository"
	"github.com/aklesh-dev/artha/internal/features/cases/service"

	"github.com/aklesh-dev/artha/internal/logger"
	"github.com/aklesh-dev/artha/internal/middleware"
	"github.com/aklesh-dev/artha/internal/pkg/validator"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/aklesh-dev/artha/internal/features/documents/handler"
	"github.com/aklesh-dev/artha/internal/features/documents/repository"
	"github.com/aklesh-dev/artha/internal/features/documents/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	log := logger.New(cfg.LogLevel)
	// 🔹 MUST be called before any route binding happens
	validator.Init() // ← This registers our custom "regex" validator

	// 🔹 Connect to DB
	pool, err := database.NewPostgresPool(cfg.DB)
	if err != nil {
		log.Error("DB connection failed", slog.String("error", err.Error()))
		panic(err)
	}
	defer pool.Close()

	// 🔹 Initialize repositories, services, and handlers
	caseRepo := repository.NewPgxCaseRepo(pool)
	casesvc := service.NewCaseService(caseRepo)
	caseHdl := handler.NewCaseHandler(casesvc)

	docRepo := repository.NewPGXDocRepo(pool)
	docSvc := service.NewDocumentService(docRepo, cfg.Cloudinary)
	docHdl := handler.NewDocumentHandler(docSvc)

	// 🔹 Initialize Gin router with custom error handling and logging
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

	configCors := cors.DefaultConfig()
	configCors.AllowOrigins = []string{"http://localhost:3000"}
	if cfg.AppEnv == "production" {
		allowedOrigins := os.Getenv("ALLOWED_ORIGINS")
		if allowedOrigins != "" {
			configCors.AllowOrigins = strings.Split(allowedOrigins, ",")
		} else {
			log.Warn("ALLOWED_ORIGINS not set, defaulting to http://localhost:3000")
		}
	}
	configCors.AllowCredentials = true
	configCors.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	configCors.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}
	r.Use(cors.New(configCors))

	r.GET("/health/ready", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		if err := pool.Ping(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy", "error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	})

	v1 := r.Group("/api/v1")
	{
		cases := v1.Group("/cases")
		cases.POST("", caseHdl.Create)
		cases.GET("/:id", caseHdl.GetByID)
	}

	documents := v1.Group("/cases/:case_id/documents")
	documents.POST("/sign", docHdl.GetUploadSign)
	documents.POST("/confirm", docHdl.ConfirmUpload)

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
