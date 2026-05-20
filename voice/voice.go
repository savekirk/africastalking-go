// Package voice implements the Africa's Talking Voice API plus the
// ActionBuilder used to generate response XML for the voice webhook.
package voice

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"github.com/savekirk/africastalking-go/internal/errs"
	"github.com/savekirk/africastalking-go/internal/phone"
	"github.com/savekirk/africastalking-go/internal/transport"
)

// Service exposes the voice RPCs.
type Service struct {
	t       transport.Doer
	baseURL string // e.g. https://voice.africastalking.com
}

// New constructs a Service.
func New(t transport.Doer, baseURL string) *Service {
	return &Service{t: t, baseURL: baseURL}
}

// CallParams is the input for Call.
type CallParams struct {
	CallFrom        string
	CallTo          []string
	ClientRequestID string
}

// CallResponse is the wire shape returned by /call.
type CallResponse struct {
	Entries      []CallEntry `json:"entries"`
	ErrorMessage string      `json:"errorMessage,omitempty"`
}

// CallEntry is one entry in CallResponse.Entries.
type CallEntry struct {
	PhoneNumber string `json:"phoneNumber"`
	SessionID   string `json:"sessionId"`
	Status      string `json:"status"`
}

// Call initiates an outbound call to one or more recipients.
func (s *Service) Call(ctx context.Context, p CallParams) (*CallResponse, error) {
	msgs := []string{}
	if p.CallFrom == "" {
		msgs = append(msgs, "callFrom: is required")
	} else if !phone.IsValid(p.CallFrom) {
		msgs = append(msgs, "callFrom: must be a valid phone number")
	}
	if len(p.CallTo) == 0 {
		msgs = append(msgs, "callTo: must contain at least one number")
	}
	for _, n := range p.CallTo {
		if !phone.IsValid(n) {
			msgs = append(msgs, "callTo: "+n+" is not a valid phone number")
		}
	}
	if len(msgs) > 0 {
		return nil, errs.NewValidation(msgs)
	}

	body := url.Values{}
	body.Set("username", s.t.Username())
	body.Set("from", p.CallFrom)
	body.Set("to", strings.Join(p.CallTo, ","))
	if p.ClientRequestID != "" {
		body.Set("clientRequestId", p.ClientRequestID)
	}

	var out CallResponse
	if err := s.t.DoJSON(ctx, transport.RequestOptions{
		Method:         http.MethodPost,
		URL:            s.baseURL + "/call",
		Body:           body,
		AcceptedStatus: []int{http.StatusOK, http.StatusCreated},
	}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetNumQueuedCalls returns the number of queued calls for the given numbers.
func (s *Service) GetNumQueuedCalls(ctx context.Context, phoneNumbers []string) (map[string]any, error) {
	if len(phoneNumbers) == 0 {
		return nil, errs.NewValidation([]string{"phoneNumbers: is required"})
	}
	body := map[string]any{
		"username":     s.t.Username(),
		"phoneNumbers": phoneNumbers,
	}
	var out map[string]any
	if err := s.t.DoJSON(ctx, transport.RequestOptions{
		Method:         http.MethodPost,
		URL:            s.baseURL + "/queueStatus",
		Body:           body,
		AcceptedStatus: []int{http.StatusOK, http.StatusCreated},
	}, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// UploadMediaParams is the input for UploadMediaFile.
type UploadMediaParams struct {
	URL         string
	PhoneNumber string
}

// UploadMediaFile uploads a media file URL to the voice account.
func (s *Service) UploadMediaFile(ctx context.Context, p UploadMediaParams) (map[string]any, error) {
	msgs := []string{}
	if p.URL == "" {
		msgs = append(msgs, "url: is required")
	} else if !strings.HasPrefix(p.URL, "https://") {
		msgs = append(msgs, "url: must be an https URL")
	}
	if p.PhoneNumber == "" {
		msgs = append(msgs, "phoneNumber: is required")
	}
	if len(msgs) > 0 {
		return nil, errs.NewValidation(msgs)
	}

	body := map[string]any{
		"username":    s.t.Username(),
		"url":         p.URL,
		"phoneNumber": p.PhoneNumber,
	}
	var out map[string]any
	if err := s.t.DoJSON(ctx, transport.RequestOptions{
		Method:         http.MethodPost,
		URL:            s.baseURL + "/mediaUpload",
		Body:           body,
		AcceptedStatus: []int{http.StatusOK, http.StatusCreated},
	}, &out); err != nil {
		return nil, err
	}
	return out, nil
}
