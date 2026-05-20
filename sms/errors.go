package sms

import "github.com/savekirk/africastalking-go/internal/errs"

func newValidationError(msgs []string) error {
	return errs.NewValidation(msgs)
}
