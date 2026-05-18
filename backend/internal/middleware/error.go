package middleware

import (
	"net/http"

	"github.com/aklesh-dev/artha/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type AppError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

func (e *AppError) Error() string {
	return e.Message
}

func ErrorHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.Next()
		if len(ctx.Errors) > 0 {
			err := ctx.Errors.Last().Err
			if ae, ok := err.(*AppError); ok {
				response.Error(ctx, ae.Code, ae.Message, ae.Details)
			} else {
				response.Error(ctx, http.StatusInternalServerError, "Internal server error", nil)
			}
		}
	}
}
