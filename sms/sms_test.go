package sms_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/savekirk/africastalking-go/internal/errs"
	"github.com/savekirk/africastalking-go/internal/testdoer"
	"github.com/savekirk/africastalking-go/sms"
)

func newService(t *testing.T, handler http.HandlerFunc) (*sms.Service, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	doer := testdoer.New("sandbox")
	svc := sms.New(doer, sms.Endpoints{Bulk: srv.URL + "/messaging", Content: srv.URL})
	return svc, srv
}

func TestSendValidationMissingTo(t *testing.T) {
	svc, _ := newService(t, func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("server should not be hit")
	})
	_, err := svc.Send(context.Background(), sms.SendParams{Message: "hi"})
	if err == nil {
		t.Fatalf("expected validation error")
	}
	var ve *errs.ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError, got %T (%v)", err, err)
	}
}

func TestSendBulkHappyPath(t *testing.T) {
	svc, _ := newService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/messaging" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Errorf("unexpected method: %s", r.Method)
		}
		body, _ := io.ReadAll(r.Body)
		s := string(body)
		for _, want := range []string{"username=sandbox", "to=%2B254711111111", "message=hello", "bulkSMSMode=1"} {
			if !strings.Contains(s, want) {
				t.Errorf("body missing %q: %s", want, s)
			}
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"SMSMessageData":{"Message":"Sent","Recipients":[{"statusCode":101,"number":"+254711111111","status":"Success","cost":"KES 0.8000","messageId":"m1"}]}}`))
	})

	resp, err := svc.Send(context.Background(), sms.SendParams{
		To:      []string{"+254711111111"},
		Message: "hello",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got, want := resp.SMSMessageData.Message, "Sent"; got != want {
		t.Errorf("Message = %q, want %q", got, want)
	}
	if len(resp.SMSMessageData.Recipients) != 1 {
		t.Fatalf("expected 1 recipient, got %d", len(resp.SMSMessageData.Recipients))
	}
}

func TestSendAPIError(t *testing.T) {
	svc, _ := newService(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"message":"bad apiKey"}`))
	})
	_, err := svc.Send(context.Background(), sms.SendParams{
		To:      []string{"+254711111111"},
		Message: "hi",
	})
	var ae *errs.APIError
	if !errors.As(err, &ae) {
		t.Fatalf("expected *APIError, got %T", err)
	}
	if ae.StatusCode != http.StatusUnauthorized {
		t.Errorf("StatusCode = %d, want 401", ae.StatusCode)
	}
}

func TestSendBatch(t *testing.T) {
	svc, _ := newService(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"SMSMessageData":{"Message":"ok","Recipients":[]}}`))
	})
	results := svc.SendBatch(context.Background(), []sms.SendParams{
		{To: []string{"+254711111111"}, Message: "a"},
		{To: []string{"invalid"}, Message: "b"}, // should produce a per-item validation error
	})
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	if results[0].Err != nil {
		t.Errorf("first call should succeed: %v", results[0].Err)
	}
	if results[1].Err == nil {
		t.Errorf("second call should fail validation")
	}
}

func TestFetchMessages(t *testing.T) {
	svc, _ := newService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s", r.Method)
		}
		q := r.URL.Query()
		if q.Get("username") != "sandbox" {
			t.Errorf("username query missing")
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"SMSMessageData":{"Messages":[{"id":1,"text":"hi","from":"+254711","to":"123","date":"today","linkId":""}]}}`))
	})
	resp, err := svc.FetchMessages(context.Background(), sms.FetchParams{LastReceivedID: 0})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.SMSMessageData.Messages) != 1 {
		t.Fatalf("expected 1 message, got %d", len(resp.SMSMessageData.Messages))
	}
}

func TestCreateSubscriptionValidation(t *testing.T) {
	svc, _ := newService(t, func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("should not be hit")
	})
	_, err := svc.CreateSubscription(context.Background(), sms.SubscriptionParams{})
	if err == nil {
		t.Fatalf("expected validation error")
	}
}
