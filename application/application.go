// Package application implements the Africa's Talking Application (a.k.a.
// Account) API.
package application

import (
	"context"
	"net/http"
	"net/url"

	"github.com/savekirk/africastalking-go/internal/transport"
)

// Service exposes application-level endpoints.
type Service struct {
	t   transport.Doer
	url string
}

// New constructs a Service.
func New(t transport.Doer, userURL string) *Service {
	return &Service{t: t, url: userURL}
}

// ApplicationData mirrors the wire shape returned by /user.
type ApplicationData struct {
	UserData struct {
		Balance string `json:"balance"`
	} `json:"UserData"`
}

// FetchApplicationData returns balance and other application-level data.
func (s *Service) FetchApplicationData(ctx context.Context) (*ApplicationData, error) {
	q := url.Values{}
	q.Set("username", s.t.Username())
	var out ApplicationData
	if err := s.t.DoJSON(ctx, transport.RequestOptions{
		Method:         http.MethodGet,
		URL:            s.url + "?" + q.Encode(),
		AcceptedStatus: []int{http.StatusOK},
	}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// FetchAccount is an alias for FetchApplicationData kept for parity with the
// Node SDK.
func (s *Service) FetchAccount(ctx context.Context) (*ApplicationData, error) {
	return s.FetchApplicationData(ctx)
}
