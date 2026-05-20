package africastalking

import (
	"errors"

	"github.com/savekirk/africastalking-go/internal/errs"
)

// ValidationError indicates a problem with the request parameters supplied by
// the caller (analogous to Joi validation failures in the Node.js SDK).
type ValidationError = errs.ValidationError

// APIError represents a non-2xx response from the Africa's Talking API.
type APIError = errs.APIError

// NewValidationError constructs a ValidationError from one or more messages.
func NewValidationError(msgs ...string) *ValidationError {
	return errs.NewValidation(msgs)
}

// IsValidation reports whether err (or anything it wraps) is a *ValidationError.
func IsValidation(err error) bool {
	var v *ValidationError
	return errors.As(err, &v)
}

// IsAPIError reports whether err (or anything it wraps) is an *APIError.
func IsAPIError(err error) bool {
	var a *APIError
	return errors.As(err, &a)
}
