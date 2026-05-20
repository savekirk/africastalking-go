// Package insights implements the Africa's Talking Insights API (currently
// just SIM swap state).
package insights

import (
	"context"
	"errors"
	"net/http"

	"github.com/savekirk/africastalking-go/internal/errs"
	"github.com/savekirk/africastalking-go/internal/phone"
	"github.com/savekirk/africastalking-go/internal/transport"
)

// Service exposes the insights RPCs.
type Service struct {
	t       transport.Doer
	baseURL string // e.g. https://insights.africastalking.com
}

// New constructs a Service.
func New(t transport.Doer, baseURL string) *Service {
	return &Service{t: t, baseURL: baseURL}
}

// SimSwapResponse is the wire shape returned by /v1/sim-swap.
type SimSwapResponse struct {
	Status    string         `json:"status"`
	Responses []SimSwapEntry `json:"responses"`
}

// SimSwapEntry is one entry in SimSwapResponse.Responses.
type SimSwapEntry struct {
	PhoneNumber string `json:"phoneNumber"`
	Status      string `json:"status"`
	Description string `json:"description,omitempty"`
}

// CheckSimSwapState queries the SIM swap status for one or more numbers.
func (s *Service) CheckSimSwapState(ctx context.Context, phoneNumbers []string) (*SimSwapResponse, error) {
	if err := validate(phoneNumbers); err != nil {
		return nil, err
	}
	body := map[string]any{
		"username":     s.t.Username(),
		"phoneNumbers": phoneNumbers,
	}
	var out SimSwapResponse
	if err := s.t.DoJSON(ctx, transport.RequestOptions{
		Method:         http.MethodPost,
		URL:            s.baseURL + "/v1/sim-swap",
		Body:           body,
		AcceptedStatus: []int{http.StatusOK, http.StatusCreated},
	}, &out); err != nil {
		return nil, err
	}
	if out.Status != "Processed" {
		return &out, errors.New("africastalking: sim-swap not processed: " + out.Status)
	}
	return &out, nil
}

func validate(numbers []string) error {
	if len(numbers) == 0 {
		return errs.NewValidation([]string{"phoneNumbers: is required"})
	}
	msgs := []string{}
	for _, n := range numbers {
		if !phone.IsValid(n) {
			msgs = append(msgs, "phoneNumbers: "+n+" is not a valid phone number")
		}
	}
	if len(msgs) > 0 {
		return errs.NewValidation(msgs)
	}
	return nil
}
