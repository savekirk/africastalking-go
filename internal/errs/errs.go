// Package errs holds the canonical error types shared by every service
// package. They are re-exported by the root africastalking package.
package errs

import (
	"fmt"
	"strings"
)

// ValidationError indicates a problem with caller-supplied parameters.
type ValidationError struct {
	Messages []string
}

func (e *ValidationError) Error() string {
	return strings.Join(e.Messages, "; ")
}

// NewValidation returns a *ValidationError; intended for service packages.
func NewValidation(msgs []string) *ValidationError {
	return &ValidationError{Messages: msgs}
}

// APIError represents a non-2xx response from the Africa's Talking API.
type APIError struct {
	StatusCode int
	Body       []byte
	Message    string
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("africastalking: HTTP %d: %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("africastalking: HTTP %d: %s", e.StatusCode, string(e.Body))
}
