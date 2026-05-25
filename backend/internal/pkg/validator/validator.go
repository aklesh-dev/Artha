package validator

import (
	"regexp"
	"sync"

	"github.com/Masterminds/semver/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

// Global cache to avoid compiling the same regex pattern repeatedly
var regexCache sync.Map

func Init() {
	v, ok := binding.Validator.Engine().(*validator.Validate)
	if !ok {
		return
	}

	// 1. Optimized Regex Validator
	err := v.RegisterValidation("regex", func(fl validator.FieldLevel) bool {
		pattern := fl.Param()
		if pattern == "" {
			return false
		}

		// Check cache first
		var re *regexp.Regexp
		if val, cached := regexCache.Load(pattern); cached {
			re = val.(*regexp.Regexp)
		} else {
			var err error
			re, err = regexp.Compile(pattern)
			if err != nil {
				// Panic here because a bad regex tag is a developer bug, not user input error
				panic("invalid regex pattern in struct tag: " + pattern)
			}
			regexCache.Store(pattern, re)
		}

		return re.MatchString(fl.Field().String())
	})
	if err != nil {
		panic("failed to register regex validator: " + err.Error())
	}

	// 2. Semver Validator
	err = v.RegisterValidation("semver", func(fl validator.FieldLevel) bool {
		_, err := semver.NewVersion(fl.Field().String())
		return err == nil
	})
	if err != nil {
		panic("failed to register semver validator: " + err.Error())
	}
}
