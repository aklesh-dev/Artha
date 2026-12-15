package handler

import (
	"net/http"

	"github.com/aklesh-dev/artha/internal/features/cases/dto"
	"github.com/aklesh-dev/artha/internal/features/cases/service"
	"github.com/aklesh-dev/artha/internal/middleware"
	"github.com/aklesh-dev/artha/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type CaseHandler struct {
	svc *service.CaseService
}

func NewCaseHandler(svc *service.CaseService) *CaseHandler {
	return &CaseHandler{svc: svc}
}

// Create handles POST /api/v1/cases.
func (h *CaseHandler) Create(c *gin.Context) {
	var req dto.CreateCaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(middleware.NewAppErrorWithDetails(http.StatusBadRequest, "Validation failed", err.Error()))
		return
	}

	caseItem, err := h.svc.Create(c.Request.Context(), req)
	if err != nil {
		c.Error(middleware.NewAppErrorWithDetails(http.StatusInternalServerError, "Failed to create case", err.Error()))
		return
	}

	response.Success(c, http.StatusCreated, "Case registered successfully", caseItem, nil)
}

// GetByID handles GET /api/v1/cases/:id.
func (h *CaseHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	caseItem, err := h.svc.GetById(c.Request.Context(), id)
	if err != nil || caseItem == nil {
		c.Error(middleware.NewAppError(http.StatusNotFound, "Case not found"))
		return
	}
	response.Success(c, http.StatusOK, "Case retrieved", caseItem, nil)
}
