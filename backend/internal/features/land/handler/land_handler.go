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

func (h *LandHandler) CreateAssessment(c *gin.Context) {
	caseID := c.Param("case_id")

	var req dto.CreateLandRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(&middleware.AppError{Code: http.StatusBadRequest, Message: "Invalid land data", Details: err.Error()})
		return
	}

	assessment, err := h.svc.CreateAssessment(c.Request.Context(), caseID, req)
	if err != nil {
		c.Error(&middleware.AppError{Code: http.StatusInternalServerError, Message: "Failed to calculate valuation"})
		return
	}

	resp := dto.CalculateValuationResponse{
		TotalSqFt:           assessment.TotalSqFt,
		ConversionFactor:    assessment.ConversionFactor,
		GovernmentValuation: *assessment.GovernmentValuation,
		CommercialValuation: *assessment.CommercialValuation,
		FairMarketValue:     *assessment.FairMarketValue,
		DistressValue:       *assessment.DistressValue,
		Breakdown:           service.FormatBreakdown(assessment.MeasurementSystem, assessment.RawUnits, assessment.TotalSqFt),
	}

	response.Success(c, http.StatusCreated, "Land valuation calculated", resp, nil)
}
