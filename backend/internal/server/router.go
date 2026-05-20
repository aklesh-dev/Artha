package server

import (
	"net/http"

	"github.com/aklesh-dev/artha/internal/config"
	casesHandler "github.com/aklesh-dev/artha/internal/features/cases/handler"
	casesRepository "github.com/aklesh-dev/artha/internal/features/cases/repository"
	casesService "github.com/aklesh-dev/artha/internal/features/cases/service"

	docsHandler "github.com/aklesh-dev/artha/internal/features/documents/handler"
	docsRepository "github.com/aklesh-dev/artha/internal/features/documents/repository"
	docsService "github.com/aklesh-dev/artha/internal/features/documents/service"

	landHandler "github.com/aklesh-dev/artha/internal/features/land/handler"
	landRepo "github.com/aklesh-dev/artha/internal/features/land/repository"
	landSvc "github.com/aklesh-dev/artha/internal/features/land/service"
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

	// 🔹 Land Feature Wiring
	landRepo := landRepo.NewPgxLandRepo(db)
	landSvc := landSvc.NewLandService(landRepo, landSvc.DefaultConfig(), landSvc.ValuationRules{
		Version:               "v1.0",
		GovernmentRatePerSqFt: 1500.0, // Example: NRB rate per sq. ft.
		MarketRatePerSqFt:     2800.0, // Example: Local market rate
		DistressPercentage:    80.0,
	})
	landHdl := landHandler.NewLandHandler(landSvc)

	// 🔹 Route Definitions
	router.GET("/health/ready", func(c *gin.Context) {
		if err := db.Ping(c.Request.Context()); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})

	v1 := router.Group("/api/v1")
	{
		cases := v1.Group("/cases")
		cases.POST("", caseHdl.Create)
		cases.GET("/:id", caseHdl.GetByID)

		docs := v1.Group("/cases/:case_id/documents")
		docs.POST("/sign", docHdl.GetUploadSign)
		docs.POST("/confirm", docHdl.ConfirmUpload)

		land := v1.Group("/cases/:case_id/land")
		land.POST("", landHdl.CreateAssessment)

	}

	return router
}
