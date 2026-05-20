// Package ussd provides helpers for building USSD endpoints that the Africa's
// Talking platform can POST to. The HTTP shape is form-encoded in and
// text/plain out with "CON " or "END " prefixes.
package ussd

import (
	"context"
	"errors"
	"net/http"
)

// Request is the parsed body of a USSD callback.
type Request struct {
	SessionID   string
	PhoneNumber string
	NetworkCode string
	ServiceCode string
	Text        string
}

// Response is what the handler returns to the platform.
type Response struct {
	Text       string
	EndSession bool
}

// Handler is the signature for caller-supplied USSD logic.
type Handler func(ctx context.Context, r Request) (Response, error)

// Service is the factory for HTTP handlers; it exists for parity with other
// service packages so it can be hung off the Client.
type Service struct{}

// New returns a Service.
func New() *Service { return &Service{} }

// Handler builds a net/http handler wrapping the supplied user logic.
func (s *Service) Handler(h Handler) http.Handler { return NewHTTPHandler(h) }

const (
	contentType    = "text/plain"
	sessionContine = "CON "
	sessionEnd     = "END "
)

// NewHTTPHandler returns an http.Handler that parses the incoming form body
// and writes the appropriate "CON "/"END " response.
func NewHTTPHandler(h Handler) http.Handler {
	if h == nil {
		panic("ussd: NewHTTPHandler called with nil handler")
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form: "+err.Error(), http.StatusBadRequest)
			return
		}
		req := Request{
			SessionID:   r.PostFormValue("sessionId"),
			PhoneNumber: r.PostFormValue("phoneNumber"),
			NetworkCode: r.PostFormValue("networkCode"),
			ServiceCode: r.PostFormValue("serviceCode"),
			Text:        r.PostFormValue("text"),
		}
		resp, err := h(r.Context(), req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if resp.Text == "" {
			http.Error(w, errors.New("ussd: response Text is required").Error(), http.StatusInternalServerError)
			return
		}
		prefix := sessionContine
		if resp.EndSession {
			prefix = sessionEnd
		}
		w.Header().Set("Content-Type", contentType)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(prefix + resp.Text))
	})
}
