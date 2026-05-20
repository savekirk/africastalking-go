// Package sms implements the Africa's Talking SMS API.
package sms

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/savekirk/africastalking-go/internal/phone"
	"github.com/savekirk/africastalking-go/internal/transport"
)

// Endpoints groups the base URLs the SMS service writes to. They differ between
// sandbox and production environments.
type Endpoints struct {
	Bulk    string // {base}/messaging
	Content string // {content_base}
}

// Service exposes the SMS RPCs.
type Service struct {
	t   transport.Doer
	ep  Endpoints
}

// New constructs a Service.
func New(t transport.Doer, ep Endpoints) *Service {
	return &Service{t: t, ep: ep}
}

// SendParams is the input for Send/SendBulk/SendPremium.
type SendParams struct {
	// To accepts one or more recipient phone numbers in E.164 format.
	To []string
	// From is the sender ID or short code (optional).
	From string
	// SenderID is an alias for From, kept for parity with the Node SDK.
	SenderID string
	// Message is the SMS body.
	Message string

	// Bulk-only knobs.
	Enqueue *bool // tri-state; nil = unset.

	// Premium-only knobs.
	Keyword              string
	LinkID               string
	RetryDurationInHours int
}

// SMSMessageData mirrors the wire shape returned by the bulk/premium send
// endpoints.
type SMSMessageData struct {
	Message    string      `json:"Message"`
	Recipients []Recipient `json:"Recipients"`
	Status     string      `json:"status,omitempty"`
}

// SendResponse wraps SMSMessageData under the top-level key the API returns.
type SendResponse struct {
	SMSMessageData SMSMessageData `json:"SMSMessageData"`
}

// Recipient is one entry in SMSMessageData.Recipients.
type Recipient struct {
	StatusCode int    `json:"statusCode"`
	Number     string `json:"number"`
	Status     string `json:"status"`
	Cost       string `json:"cost"`
	MessageID  string `json:"messageId"`
}

// Send sends a bulk SMS. Use SendBatch to send several distinct SendParams in
// one call.
func (s *Service) Send(ctx context.Context, p SendParams) (*SendResponse, error) {
	return s.send(ctx, p, true, false)
}

// SendBulk is an explicit alias for Send.
func (s *Service) SendBulk(ctx context.Context, p SendParams) (*SendResponse, error) {
	return s.Send(ctx, p)
}

// SendPremium sends a premium SMS.
func (s *Service) SendPremium(ctx context.Context, p SendParams) (*SendResponse, error) {
	return s.send(ctx, p, false, true)
}

// BatchResult is one result in a SendBatch call.
type BatchResult struct {
	Response *SendResponse
	Err      error
}

// SendBatch runs Send for each entry sequentially (preserving JS Promise.all
// ordering) and returns per-entry results.
//
// Errors are captured per entry rather than returned at the top level, matching
// the JS Promise.allSettled semantics.
func (s *Service) SendBatch(ctx context.Context, batch []SendParams) []BatchResult {
	out := make([]BatchResult, len(batch))
	for i, p := range batch {
		resp, err := s.Send(ctx, p)
		out[i] = BatchResult{Response: resp, Err: err}
	}
	return out
}

func (s *Service) send(ctx context.Context, p SendParams, bulk, premium bool) (*SendResponse, error) {
	if err := validateSend(p, bulk, premium); err != nil {
		return nil, err
	}
	body := url.Values{}
	body.Set("username", s.t.Username())
	body.Set("to", strings.Join(p.To, ","))
	body.Set("message", p.Message)
	if p.From != "" {
		body.Set("from", p.From)
	} else if p.SenderID != "" {
		body.Set("from", p.SenderID)
	}

	if bulk {
		body.Set("bulkSMSMode", "1")
		if p.Enqueue != nil {
			if *p.Enqueue {
				body.Set("enqueue", "1")
			} else {
				body.Set("enqueue", "0")
			}
		}
	}
	if premium {
		body.Set("bulkSMSMode", "0")
		body.Set("keyword", p.Keyword)
		if p.LinkID != "" {
			body.Set("linkId", p.LinkID)
		}
		if p.RetryDurationInHours > 0 {
			body.Set("retryDurationInHours", strconv.Itoa(p.RetryDurationInHours))
		}
	}

	target := s.ep.Bulk
	if !bulk {
		target = s.ep.Content + "/messaging"
	}

	var out SendResponse
	err := s.t.DoJSON(ctx, transport.RequestOptions{
		Method:         http.MethodPost,
		URL:            target,
		Body:           body,
		AcceptedStatus: []int{http.StatusCreated, http.StatusOK},
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func validateSend(p SendParams, bulk, premium bool) error {
	msgs := []string{}
	if len(p.To) == 0 {
		msgs = append(msgs, "to: is required")
	}
	for _, n := range p.To {
		if !phone.IsValid(n) {
			msgs = append(msgs, "to: "+n+" is not a valid phone number")
		}
	}
	if p.Message == "" {
		msgs = append(msgs, "message: is required")
	}
	if premium && p.Keyword == "" {
		msgs = append(msgs, "keyword: is required for premium SMS")
	}
	_ = bulk
	if len(msgs) > 0 {
		return newValidationError(msgs)
	}
	return nil
}

// FetchParams optionally filters the FetchMessages endpoint.
type FetchParams struct {
	LastReceivedID int
	Keyword        string
	ShortCode      string
}

// FetchResponse wraps the FetchMessages reply shape.
type FetchResponse struct {
	SMSMessageData struct {
		Messages []FetchedMessage `json:"Messages"`
	} `json:"SMSMessageData"`
}

// FetchedMessage is one entry in a FetchMessages response.
type FetchedMessage struct {
	LinkID      string `json:"linkId"`
	Text        string `json:"text"`
	To          string `json:"to"`
	ID          int    `json:"id"`
	Date        string `json:"date"`
	From        string `json:"from"`
}

// FetchMessages retrieves inbound messages received since LastReceivedID.
func (s *Service) FetchMessages(ctx context.Context, p FetchParams) (*FetchResponse, error) {
	q := url.Values{}
	q.Set("username", s.t.Username())
	q.Set("lastReceivedId", strconv.Itoa(p.LastReceivedID))
	if p.Keyword != "" {
		q.Set("keyword", p.Keyword)
	}
	if p.ShortCode != "" {
		q.Set("shortCode", p.ShortCode)
	}
	var out FetchResponse
	err := s.t.DoJSON(ctx, transport.RequestOptions{
		Method:         http.MethodGet,
		URL:            s.ep.Bulk + "?" + q.Encode(),
		AcceptedStatus: []int{http.StatusOK},
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// SubscriptionParams is the input for Create/DeleteSubscription.
type SubscriptionParams struct {
	ShortCode   string
	Keyword     string
	PhoneNumber string
}

// CreateSubscription registers a subscription. The wire response is returned
// as-is (it varies across products).
func (s *Service) CreateSubscription(ctx context.Context, p SubscriptionParams) (map[string]any, error) {
	if err := validateSubscription(p); err != nil {
		return nil, err
	}
	body := url.Values{}
	body.Set("username", s.t.Username())
	body.Set("shortCode", p.ShortCode)
	body.Set("keyword", p.Keyword)
	body.Set("phoneNumber", p.PhoneNumber)

	var out map[string]any
	err := s.t.DoJSON(ctx, transport.RequestOptions{
		Method:         http.MethodPost,
		URL:            s.ep.Content + "/subscription/create",
		Body:           body,
		AcceptedStatus: []int{http.StatusCreated, http.StatusOK},
	}, &out)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// FetchSubscriptionParams filters the FetchSubscription endpoint.
type FetchSubscriptionParams struct {
	ShortCode      string
	Keyword        string
	LastReceivedID int
}

// FetchSubscription returns active subscriptions for the given keyword.
func (s *Service) FetchSubscription(ctx context.Context, p FetchSubscriptionParams) (map[string]any, error) {
	if p.ShortCode == "" || p.Keyword == "" {
		return nil, newValidationError([]string{"shortCode: is required", "keyword: is required"})
	}
	q := url.Values{}
	q.Set("username", s.t.Username())
	q.Set("lastReceivedId", strconv.Itoa(p.LastReceivedID))
	q.Set("keyword", p.Keyword)
	q.Set("shortCode", p.ShortCode)

	var out map[string]any
	err := s.t.DoJSON(ctx, transport.RequestOptions{
		Method:         http.MethodGet,
		URL:            s.ep.Content + "/subscription?" + q.Encode(),
		AcceptedStatus: []int{http.StatusOK},
	}, &out)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteSubscription removes a subscription.
func (s *Service) DeleteSubscription(ctx context.Context, p SubscriptionParams) (map[string]any, error) {
	if err := validateSubscription(p); err != nil {
		return nil, err
	}
	body := url.Values{}
	body.Set("username", s.t.Username())
	body.Set("shortCode", p.ShortCode)
	body.Set("keyword", p.Keyword)
	body.Set("phoneNumber", p.PhoneNumber)

	var out map[string]any
	err := s.t.DoJSON(ctx, transport.RequestOptions{
		Method:         http.MethodPost,
		URL:            s.ep.Content + "/subscription/delete",
		Body:           body,
		AcceptedStatus: []int{http.StatusOK, http.StatusCreated},
	}, &out)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func validateSubscription(p SubscriptionParams) error {
	msgs := []string{}
	if p.ShortCode == "" {
		msgs = append(msgs, "shortCode: is required")
	}
	if p.Keyword == "" {
		msgs = append(msgs, "keyword: is required")
	}
	if p.PhoneNumber == "" {
		msgs = append(msgs, "phoneNumber: is required")
	}
	if len(msgs) > 0 {
		return newValidationError(msgs)
	}
	return nil
}
