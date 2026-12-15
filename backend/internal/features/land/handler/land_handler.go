package handler

import (
	"net/http"

	"github.com/aklesh-dev/artha/internal/features/land/dto"
	"github.com/aklesh-dev/artha/internal/features/land/service"
	"github.com/aklesh-dev/artha/internal/middleware"
	"github.com/aklesh-dev/artha/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type LandHandler struct {
	svc *service.LandService
}

func NewLandHandler(svc *service.LandService) *LandHandler {
	return &LandHandler{svc: svc}
}

// CreateAssessment handles POST /api/v1/cases/:id/land.
func (h *LandHandler) CreateAssessment(c *gin.Context) {
	caseID := c.Param("id")

	var req dto.CreateLandRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(middleware.NewAppErrorWithDetails(http.StatusBadRequest, "Invalid land data", err.Error()))
		return
	}

	assessment, err := h.svc.CreateAssessment(c.Request.Context(), caseID, req)
	if err != nil {
		c.Error(middleware.NewAppError(http.StatusInternalServerError, "Failed to calculate valuation"))
		return
	}

	breakdown := service.FormatBreakdown(assessment.MeasurementSystem, assessment.RawUnits, assessment.TotalSqFt)
	resp := dto.NewValuationResponse(assessment, breakdown)

	response.Success(c, http.StatusCreated, "Land valuation calculated", resp, nil)
}
