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

func (h *CaseHandler) Create(c *gin.Context) {
	var req dto.CreateCaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(&middleware.AppError{
			Code:    http.StatusBadRequest,
			Message: "Validation failed",
			Details: err.Error(),
		})
		return
	}

	caseItem, err := h.svc.Create(c.Request.Context(), req)
	if err != nil {
		c.Error(&middleware.AppError{Code: http.StatusInternalServerError, Message: "Failed to create case", Details: err.Error()})
		return
	}

	response.Success(c, http.StatusCreated, "Case registered successfully", caseItem, nil)

}

func (h *CaseHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	caseItem, err := h.svc.GetById(c.Request.Context(), id)
	if err != nil {
		c.Error(&middleware.AppError{Code: http.StatusNotFound, Message: "Case not found"})
		return
	}
	response.Success(c, http.StatusOK, "Case retrieved", caseItem, nil)
}
