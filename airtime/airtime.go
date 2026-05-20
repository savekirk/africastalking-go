// Package airtime implements the Africa's Talking Airtime API.
package airtime

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/savekirk/africastalking-go/internal/errs"
	"github.com/savekirk/africastalking-go/internal/phone"
	"github.com/savekirk/africastalking-go/internal/transport"
)

// Service exposes the airtime RPCs.
type Service struct {
	t   transport.Doer
	url string
}

// New constructs a Service.
func New(t transport.Doer, sendURL string) *Service {
	return &Service{t: t, url: sendURL}
}

// Recipient describes one airtime recipient.
type Recipient struct {
	PhoneNumber  string  // E.164
	CurrencyCode string  // e.g. "KES"
	Amount       float64 // numeric amount
}

// SendParams is the input for Send.
type SendParams struct {
	IdempotencyKey string
	Recipients     []Recipient
	MaxNumRetry    int // optional; sent only when > 0.
}

// SendResponse is the wire response from /version1/airtime/send.
type SendResponse struct {
	NumSent       int      `json:"numSent"`
	TotalAmount   string   `json:"totalAmount"`
	TotalDiscount string   `json:"totalDiscount"`
	Responses     []SendResponseRecipient `json:"responses"`
	ErrorMessage  string   `json:"errorMessage,omitempty"`
}

// SendResponseRecipient is one entry in SendResponse.Responses.
type SendResponseRecipient struct {
	PhoneNumber  string `json:"phoneNumber"`
	ErrorMessage string `json:"errorMessage"`
	Amount       string `json:"amount"`
	Discount     string `json:"discount"`
	Status       string `json:"status"`
	RequestID    string `json:"requestId"`
}

// Send dispatches airtime to the given recipients.
func (s *Service) Send(ctx context.Context, p SendParams) (*SendResponse, error) {
	if err := validateSend(p); err != nil {
		return nil, err
	}
	wireRecipients := make([]map[string]string, 0, len(p.Recipients))
	for _, r := range p.Recipients {
		wireRecipients = append(wireRecipients, map[string]string{
			"phoneNumber": r.PhoneNumber,
			"amount":      fmt.Sprintf("%s %v", r.CurrencyCode, r.Amount),
		})
	}
	recipientsJSON, _ := json.Marshal(wireRecipients)

	body := url.Values{}
	body.Set("username", s.t.Username())
	body.Set("recipients", string(recipientsJSON))
	if p.MaxNumRetry > 0 {
		body.Set("maxNumRetry", strconv.Itoa(p.MaxNumRetry))
	}

	headers := map[string]string{}
	if p.IdempotencyKey != "" {
		headers["Idempotency-Key"] = p.IdempotencyKey
	}

	var out SendResponse
	if err := s.t.DoJSON(ctx, transport.RequestOptions{
		Method:         http.MethodPost,
		URL:            s.url,
		Headers:        headers,
		Body:           body,
		AcceptedStatus: []int{http.StatusCreated, http.StatusOK},
	}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// FindTransactionStatus returns the status of a previously initiated airtime
// transaction.
func (s *Service) FindTransactionStatus(ctx context.Context, transactionID string) (map[string]any, error) {
	if transactionID == "" {
		return nil, errs.NewValidation([]string{"transactionId: is required"})
	}
	q := url.Values{}
	q.Set("username", s.t.Username())
	q.Set("transactionId", transactionID)

	// As per JS lib, this endpoint lives under the API host (not the
	// /version1 prefix); we derive it from the configured send URL.
	target := deriveBaseFromSendURL(s.url) + "/query/transaction/find?" + q.Encode()
	var out map[string]any
	if err := s.t.DoJSON(ctx, transport.RequestOptions{
		Method:         http.MethodGet,
		URL:            target,
		AcceptedStatus: []int{http.StatusOK},
	}, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// deriveBaseFromSendURL strips the trailing /version1/airtime/send path,
// returning the API host (used for the transaction-find endpoint).
func deriveBaseFromSendURL(sendURL string) string {
	const suffix = "/version1/airtime/send"
	if len(sendURL) > len(suffix) && sendURL[len(sendURL)-len(suffix):] == suffix {
		return sendURL[:len(sendURL)-len(suffix)]
	}
	return sendURL
}

func validateSend(p SendParams) error {
	msgs := []string{}
	if len(p.Recipients) == 0 {
		msgs = append(msgs, "recipients: must contain at least one item")
	}
	for i, r := range p.Recipients {
		if r.PhoneNumber == "" {
			msgs = append(msgs, fmt.Sprintf("recipients[%d].phoneNumber: is required", i))
		} else if !phone.IsValid(r.PhoneNumber) {
			msgs = append(msgs, fmt.Sprintf("recipients[%d].phoneNumber: %s is not a valid phone number", i, r.PhoneNumber))
		}
		if r.CurrencyCode == "" {
			msgs = append(msgs, fmt.Sprintf("recipients[%d].currencyCode: is required", i))
		}
		if r.Amount <= 0 {
			msgs = append(msgs, fmt.Sprintf("recipients[%d].amount: must be a positive number", i))
		}
	}
	if len(msgs) > 0 {
		return errs.NewValidation(msgs)
	}
	return nil
}
