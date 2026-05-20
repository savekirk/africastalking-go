// Package validate provides a shared *validator.Validate instance with the
// custom validators registered (currently just "phone").
package validate

import (
	"strings"
	"sync"

	"github.com/go-playground/validator/v10"

	"github.com/savekirk/africastalking-go/internal/phone"
)

var (
	once     sync.Once
	instance *validator.Validate
)

// V returns the lazily-initialised, process-wide validator instance.
func V() *validator.Validate {
	once.Do(func() {
		v := validator.New(validator.WithRequiredStructEnabled())
		_ = v.RegisterValidation("phone", func(fl validator.FieldLevel) bool {
			return phone.IsValid(fl.Field().String())
		})
		_ = v.RegisterValidation("phones", func(fl validator.FieldLevel) bool {
			s, ok := fl.Field().Interface().([]string)
			if !ok {
				return false
			}
			for _, p := range s {
				if !phone.IsValid(p) {
					return false
				}
			}
			return len(s) > 0
		})
		instance = v
	})
	return instance
}

// Messages flattens validator errors into a slice of human-readable strings.
func Messages(err error) []string {
	if err == nil {
		return nil
	}
	var ve validator.ValidationErrors
	if !asValidatorErrors(err, &ve) {
		return []string{err.Error()}
	}
	out := make([]string, 0, len(ve))
	for _, fe := range ve {
		var b strings.Builder
		b.WriteString(fe.Field())
		b.WriteString(": ")
		switch fe.Tag() {
		case "required":
			b.WriteString("is required")
		case "phone":
			b.WriteString("must be a valid phone number")
		case "phones":
			b.WriteString("must contain only valid phone numbers")
		case "min":
			b.WriteString("must have at least ")
			b.WriteString(fe.Param())
			b.WriteString(" item(s)")
		case "oneof":
			b.WriteString("must be one of [")
			b.WriteString(fe.Param())
			b.WriteString("]")
		case "url":
			b.WriteString("must be a valid URL")
		case "uri":
			b.WriteString("must be a valid URI")
		default:
			b.WriteString("failed ")
			b.WriteString(fe.Tag())
			b.WriteString(" validation")
		}
		out = append(out, b.String())
	}
	return out
}

func asValidatorErrors(err error, ve *validator.ValidationErrors) bool {
	if v, ok := err.(validator.ValidationErrors); ok {
		*ve = v
		return true
	}
	return false
}
