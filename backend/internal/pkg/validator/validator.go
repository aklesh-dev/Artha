package validator

import (
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

func Init() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		// Todo: Register custom validators here later (e.g., nepali phone, kitta format)
		_ = v
	}
}
