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

// NewAppError creates an AppError with the given HTTP code and message.
func NewAppError(code int, message string) *AppError {
	return &AppError{Code: code, Message: message}
}

// NewAppErrorWithDetails creates an AppError that also carries details
// (e.g. a validation error string).
func NewAppErrorWithDetails(code int, message, details string) *AppError {
	return &AppError{Code: code, Message: message, Details: details}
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
