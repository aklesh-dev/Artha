package validator

import (
	"regexp"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

func Init() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		// 🔹 Custom validator: "regex" tag
		// Usage: binding:"regex=^[0-9]+(?:/[0-9]+)?$"
		err := v.RegisterValidation("regex", func(fl validator.FieldLevel) bool {
			// Get the regex pattern from the tag parameter
			pattern := fl.Param()

			// Compile the regex (cache this in production!)
			re, err := regexp.Compile(pattern)
			if err != nil {
				// If regex is invalid, fail validation
				return false
			}

			// Get the field value and test against regex
			value := fl.Field().String()
			return re.MatchString(value)
		})
		if err != nil {
			panic("failed to register regex validator: " + err.Error())
		}

		// 🔹 Optional: Register more custom validators here later
		// Example: nepali_phone, pan_number, kitta_format, etc.
	}
}
