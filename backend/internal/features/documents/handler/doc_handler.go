package handler

import (
	"net/http"

	"github.com/aklesh-dev/artha/internal/features/documents/dto"
	"github.com/aklesh-dev/artha/internal/features/documents/service"
	"github.com/aklesh-dev/artha/internal/middleware"
	"github.com/aklesh-dev/artha/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type DocumentHandler struct {
	svc *service.DocumentService
}

func NewDocumentHandler(svc *service.DocumentService) *DocumentHandler {
	return &DocumentHandler{svc: svc}
}

// GetUploadSign handles POST /api/v1/cases/:id/documents/sign.
func (h *DocumentHandler) GetUploadSign(c *gin.Context) {
	caseID := c.Param("id")

	sign, err := h.svc.GenerateUploadSignature(caseID)
	if err != nil {
		c.Error(middleware.NewAppError(http.StatusInternalServerError, "Failed to generate upload signature"))
		return
	}
	response.Success(c, http.StatusOK, "Upload signature generated", sign, nil)
}

// ConfirmUpload handles POST /api/v1/cases/:id/documents/confirm.
func (h *DocumentHandler) ConfirmUpload(c *gin.Context) {
	caseID := c.Param("id")

	var req dto.ConfirmUploadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(middleware.NewAppErrorWithDetails(http.StatusBadRequest, "Invalid request payload", err.Error()))
		return
	}

	doc, err := h.svc.ConfirmUpload(c.Request.Context(), caseID, req)
	if err != nil {
		c.Error(middleware.NewAppError(http.StatusInternalServerError, "Failed to confirm upload"))
		return
	}
	response.Success(c, http.StatusCreated, "Document confirmed & saved", doc, nil)
}
