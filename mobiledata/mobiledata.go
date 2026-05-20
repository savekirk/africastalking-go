// Package mobiledata implements the Africa's Talking Mobile Data API.
package mobiledata

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/savekirk/africastalking-go/internal/errs"
	"github.com/savekirk/africastalking-go/internal/phone"
	"github.com/savekirk/africastalking-go/internal/transport"
)

// Service exposes the mobile-data RPCs.
type Service struct {
	t       transport.Doer
	baseURL string // e.g. https://bundles.africastalking.com
}

// New constructs a Service.
func New(t transport.Doer, baseURL string) *Service {
	return &Service{t: t, baseURL: baseURL}
}

// Unit is the data bundle unit; only "MB" and "GB" are supported.
type Unit string

const (
	UnitMB Unit = "MB"
	UnitGB Unit = "GB"
)

// Validity windows recognised by the API.
type Validity string

const (
	ValidityDay       Validity = "Day"
	ValidityWeek      Validity = "Week"
	ValidityBiWeek    Validity = "BiWeek"
	ValidityMonth     Validity = "Month"
	ValidityQuarterly Validity = "Quarterly"
)

// Recipient is one entry in a Send call.
type Recipient struct {
	PhoneNumber string         `json:"phoneNumber"`
	Quantity    float64        `json:"quantity"`
	Unit        Unit           `json:"unit"`
	Validity    Validity       `json:"validity"`
	Metadata    map[string]any `json:"metadata"`
}

// SendParams is the input for Send.
type SendParams struct {
	IdempotencyKey string
	ProductName    string      `json:"productName"`
	Recipients     []Recipient `json:"recipients"`
}

// Send dispatches mobile data bundles.
func (s *Service) Send(ctx context.Context, p SendParams) (map[string]any, error) {
	if err := validateSend(p); err != nil {
		return nil, err
	}
	headers := map[string]string{}
	if p.IdempotencyKey != "" {
		headers["Idempotency-Key"] = p.IdempotencyKey
	}
	body := map[string]any{
		"username":    s.t.Username(),
		"productName": p.ProductName,
		"recipients":  p.Recipients,
	}
	var out map[string]any
	if err := s.t.DoJSON(ctx, transport.RequestOptions{
		Method:         http.MethodPost,
		URL:            s.baseURL + "/mobile/data/request",
		Headers:        headers,
		Body:           body,
		AcceptedStatus: []int{http.StatusOK, http.StatusCreated},
	}, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// FindTransaction returns the status of a previously initiated bundle
// purchase.
func (s *Service) FindTransaction(ctx context.Context, transactionID string) (map[string]any, error) {
	if transactionID == "" {
		return nil, errs.NewValidation([]string{"transactionId: is required"})
	}
	q := url.Values{}
	q.Set("username", s.t.Username())
	q.Set("transactionId", transactionID)

	var out map[string]any
	if err := s.t.DoJSON(ctx, transport.RequestOptions{
		Method:         http.MethodGet,
		URL:            s.baseURL + "/query/transaction/find?" + q.Encode(),
		AcceptedStatus: []int{http.StatusOK, http.StatusCreated},
	}, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// FetchWalletBalance returns the bundles wallet balance for the configured
// account.
func (s *Service) FetchWalletBalance(ctx context.Context) (map[string]any, error) {
	q := url.Values{}
	q.Set("username", s.t.Username())

	var out map[string]any
	if err := s.t.DoJSON(ctx, transport.RequestOptions{
		Method:         http.MethodGet,
		URL:            s.baseURL + "/query/wallet/balance?" + q.Encode(),
		AcceptedStatus: []int{http.StatusOK, http.StatusCreated},
	}, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func validateSend(p SendParams) error {
	msgs := []string{}
	if p.ProductName == "" {
		msgs = append(msgs, "productName: is required")
	}
	if len(p.Recipients) == 0 {
		msgs = append(msgs, "recipients: must contain at least one item")
	}
	for i, r := range p.Recipients {
		if r.PhoneNumber == "" {
			msgs = append(msgs, fmt.Sprintf("recipients[%d].phoneNumber: is required", i))
		} else if !phone.IsValid(r.PhoneNumber) {
			msgs = append(msgs, fmt.Sprintf("recipients[%d].phoneNumber: %s is not a valid phone number", i, r.PhoneNumber))
		}
		if r.Quantity <= 0 {
			msgs = append(msgs, fmt.Sprintf("recipients[%d].quantity: must be positive", i))
		}
		switch r.Unit {
		case UnitMB, UnitGB:
		default:
			msgs = append(msgs, fmt.Sprintf("recipients[%d].unit: must be MB or GB", i))
		}
		switch r.Validity {
		case ValidityDay, ValidityWeek, ValidityBiWeek, ValidityMonth, ValidityQuarterly:
		default:
			msgs = append(msgs, fmt.Sprintf("recipients[%d].validity: must be one of Day/Week/BiWeek/Month/Quarterly", i))
		}
		if r.Metadata == nil {
			msgs = append(msgs, fmt.Sprintf("recipients[%d].metadata: is required", i))
		}
	}
	if len(msgs) > 0 {
		return errs.NewValidation(msgs)
	}
	return nil
}
