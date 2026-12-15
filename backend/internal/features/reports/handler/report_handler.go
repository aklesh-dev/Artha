package handler

import (
	"net/http"
	"time"

	"github.com/aklesh-dev/artha/internal/features/reports/domain"
	"github.com/aklesh-dev/artha/internal/features/reports/dto"
	"github.com/aklesh-dev/artha/internal/features/reports/service"
	"github.com/aklesh-dev/artha/internal/middleware"
	"github.com/aklesh-dev/artha/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

// ReportHandler handles HTTP requests for reports
type ReportHandler struct {
	svc *service.ReportService
}

// NewReportHandler creates a new handler
func NewReportHandler(svc *service.ReportService) *ReportHandler {
	return &ReportHandler{svc: svc}
}

// Generate handles POST /api/v1/cases/:id/reports/generate.
func (h *ReportHandler) Generate(c *gin.Context) {
	caseID := c.Param("id")

	var req dto.GenerateReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(middleware.NewAppErrorWithDetails(http.StatusBadRequest, "Invalid request payload", err.Error()))
		return
	}

	// TODO: In production, extract the admin ID from JWT middleware for the audit trail.
	var adminID *string

	report, err := h.svc.GenerateReport(c.Request.Context(), caseID, req.TemplateName, req.TemplateVersion, adminID)
	if err != nil {
		c.Error(middleware.NewAppErrorWithDetails(http.StatusInternalServerError, "Failed to generate report", err.Error()))
		return
	}

	resp := dto.GenerateReportResponse{
		ReportID:    report.ID,
		PdfURL:      report.PdfSecureURL,
		Status:      string(report.Status),
		GeneratedAt: report.GeneratedAt.Format(time.RFC3339),
	}

	response.Success(c, http.StatusCreated, "Report generated successfully", resp, nil)
}

// Download handles GET /api/v1/cases/:id/reports/:report_id/download.
func (h *ReportHandler) Download(c *gin.Context) {
	caseID := c.Param("id")

	report, err := h.svc.GetByCaseID(c.Request.Context(), caseID)
	if err != nil || report == nil || report.Status != domain.StatusCompleted {
		c.Error(middleware.NewAppError(http.StatusNotFound, "Report not found or not ready"))
		return
	}

	// TODO: In production, sign the Cloudinary URL with an expiry and user permissions.
	c.Redirect(http.StatusTemporaryRedirect, report.PdfSecureURL)
}
