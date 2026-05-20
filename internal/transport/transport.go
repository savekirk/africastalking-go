// Package transport defines the minimal contract that every service
// sub-package depends on. It is satisfied by *africastalking.HTTPClient.
package transport

import "context"

// RequestOptions mirrors africastalking.RequestOptions. We re-declare it here
// to keep the dependency direction one-way (services depend on transport,
// not on the root package).
type RequestOptions struct {
	Method         string
	URL            string
	Headers        map[string]string
	Body           any
	AcceptedStatus []int
}

// Doer is implemented by *africastalking.HTTPClient.
type Doer interface {
	Do(ctx context.Context, opts RequestOptions) ([]byte, error)
	DoJSON(ctx context.Context, opts RequestOptions, out any) error
	Username() string
	Accept() string
}
