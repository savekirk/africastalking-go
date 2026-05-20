// Package token implements the Africa's Talking Auth Token API.
package token

import (
	"context"
	"errors"
	"net/http"

	"github.com/savekirk/africastalking-go/internal/transport"
)

// Service generates short-lived auth tokens.
type Service struct {
	t   transport.Doer
	url string
}

// New constructs a Service.
func New(t transport.Doer, authURL string) *Service {
	return &Service{t: t, url: authURL}
}

// AuthTokenResponse mirrors the wire shape returned by /auth-token/generate.
type AuthTokenResponse struct {
	Token       string `json:"token"`
	Lifetime    string `json:"lifetimeInSeconds,omitempty"`
	Description string `json:"description,omitempty"`
}

// GenerateAuthToken creates a new short-lived auth token.
func (s *Service) GenerateAuthToken(ctx context.Context) (*AuthTokenResponse, error) {
	body := map[string]string{"username": s.t.Username()}
	var out AuthTokenResponse
	if err := s.t.DoJSON(ctx, transport.RequestOptions{
		Method:         http.MethodPost,
		URL:            s.url,
		Body:           body,
		AcceptedStatus: []int{http.StatusOK, http.StatusCreated},
	}, &out); err != nil {
		return nil, err
	}
	if out.Token == "" || out.Token == "None" {
		if out.Description != "" {
			return nil, errors.New("africastalking: " + out.Description)
		}
		return nil, errors.New("africastalking: token endpoint returned no token")
	}
	return &out, nil
}
