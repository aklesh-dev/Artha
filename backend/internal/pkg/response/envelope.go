package response

import "github.com/gin-gonic/gin"

type Meta struct {
	Page  int `json:"page,omitempty"`
	Limit int `json:"limit,omitempty"`
	Total int `json:"total,omitempty"`
}

type Envelope struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Data    any    `json:"data,omitempty"`
	Meta    *Meta  `json:"meta,omitempty"`
}

func Success(c *gin.Context, code int, msg string, data any, meta *Meta) {
	c.JSON(code, Envelope{Success: true, Message: msg, Data: data, Meta: meta})
}

func Error(c *gin.Context, code int, msg string, details any) {
	c.JSON(code, Envelope{Success: false, Message: msg, Data: details})
}
