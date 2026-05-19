package server

import (
	"github.com/aklesh-dev/artha/internal/config"
	casesHandler "github.com/aklesh-dev/artha/internal/features/cases/handler"
	casesRepository "github.com/aklesh-dev/artha/internal/features/cases/repository"
	casesService "github.com/aklesh-dev/artha/internal/features/cases/service"

	docsHandler "github.com/aklesh-dev/artha/internal/features/documents/handler"
	docsRepository "github.com/aklesh-dev/artha/internal/features/documents/repository"
	docsService "github.com/aklesh-dev/artha/internal/features/documents/service"
	"github.com/aklesh-dev/artha/internal/middleware"
	"github.com/aklesh-dev/artha/internal/pkg/validator"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func setupRouter(cfg *config.Config, db *pgxpool.Pool) *gin.Engine {
	validator.Init()
	gin.SetMode(cfg.GinMode)

	router := gin.New()
	router.Use(gin.Recovery(), middleware.ErrorHandler())
	if cfg.AppEnv != "production" {
		router.Use(gin.Logger())
	}
	router.SetTrustedProxies([]string{"127.0.0.1", "::1"})

	// 🔹 Dependency Injection (Feature Wiring)
	caseRepo := casesRepository.NewPgxCaseRepo(db)
	caseSvc := casesService.NewCaseService(caseRepo)
	caseHdl := casesHandler.NewCaseHandler(caseSvc)

	docRepo := docsRepository.NewPgxDocRepo(db)
	docSvc := docsService.NewDocumentService(docRepo, cfg.Cloudinary)
	docHdl := docsHandler.NewDocumentHandler(docSvc)

	// 🔹 Route Definitions
	v1 := router.Group("/api/v1")
	{
		cases := v1.Group("/cases")
		cases.POST("", caseHdl.Create)
		cases.GET("/:id", caseHdl.GetByID)

		docs := v1.Group("/cases/:case_id/documents")
		docs.POST("/sign", docHdl.GetUploadSign)
		docs.POST("/confirm", docHdl.ConfirmUpload)
	}

	return router
}
