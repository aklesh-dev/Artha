package server

import (
	"fmt"
	"net/http"
	"path/filepath"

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

	reportsHandler "github.com/aklesh-dev/artha/internal/features/reports/handler"
	reportsRepo "github.com/aklesh-dev/artha/internal/features/reports/repository"
	reportsSvc "github.com/aklesh-dev/artha/internal/features/reports/service"

	"github.com/aklesh-dev/artha/internal/middleware"
	"github.com/aklesh-dev/artha/internal/pkg/cloudinary"
	"github.com/aklesh-dev/artha/internal/pkg/validator"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func setupRouter(cfg *config.Config, db *pgxpool.Pool) *gin.Engine {
	validator.Init()
	gin.SetMode(cfg.GinMode)

	// 🔹 Initialize shared Cloudinary service ONCE
	cldSvc, err := cloudinary.NewService(cfg.Cloudinary)
	if err != nil {
		// In production: use proper logger
		panic(fmt.Sprintf("Failed to initialize Cloudinary: %v", err))
	}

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
	docSvc := docsService.NewDocumentService(docRepo, cldSvc) // ✅ Pass shared Cloudinary service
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

	absTempDir, _ := filepath.Abs("./tmp/reports")

	// 🔹 Reports Feature Wiring
	templateCache := reportsSvc.NewTemplateCache("./templates/reports")
	renderer := reportsSvc.NewPDFRenderer(templateCache, absTempDir)
	reportRepo := reportsRepo.NewPgxReportRepo(db)
	reportSvc := reportsSvc.NewReportService(reportRepo, renderer, cldSvc) // ✅ cldSvc from pkg/cloudinary
	reportHdl := reportsHandler.NewReportHandler(reportSvc)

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

		docs := v1.Group("/cases/:id/documents")
		docs.POST("/sign", docHdl.GetUploadSign)
		docs.POST("/confirm", docHdl.ConfirmUpload)

		land := v1.Group("/cases/:id/land")
		land.POST("", landHdl.CreateAssessment)

		reports := v1.Group("/cases/:id/reports")
		reports.POST("/generate", reportHdl.Generate)
		reports.GET("/:report_id/download", reportHdl.Download)

	}

	return router
}
