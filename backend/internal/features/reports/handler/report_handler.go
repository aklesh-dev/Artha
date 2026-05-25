// internal/features/reports/handler/report_handler.go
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

// Generate handles POST /cases/:case_id/reports/generate
func (h *ReportHandler) Generate(c *gin.Context) {
	caseID := c.Param("id")

	var req dto.GenerateReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(&middleware.AppError{
			Code:    http.StatusBadRequest,
			Message: "Invalid request payload",
			Details: err.Error(),
		})
		return
	}

	// 🔹 In production: extract adminID from JWT middleware
	// For MVP: pass nil (audit trail incomplete)
	var adminID *string = nil

	report, err := h.svc.GenerateReport(c.Request.Context(), caseID, req.TemplateName, req.TemplateVersion, adminID)
	if err != nil {
		c.Error(&middleware.AppError{
			Code:    http.StatusInternalServerError,
			Message: "Failed to generate report",
			Details: err.Error(),
		})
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

// Download handles GET /reports/:report_id/download
func (h *ReportHandler) Download(c *gin.Context) {
	reportID := c.Param("report_id")

	report, err := h.svc.GetByCaseID(c.Request.Context(), reportID)
	if err != nil || report.Status != domain.StatusCompleted {
		c.Error(&middleware.AppError{
			Code:    http.StatusNotFound,
			Message: "Report not found or not ready",
		})
		return
	}

	// 🔹 In production: sign Cloudinary URL with expiry + user permissions
	c.Redirect(http.StatusTemporaryRedirect, report.PdfSecureURL)
}
