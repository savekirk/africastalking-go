package airtime_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/savekirk/africastalking-go/airtime"
	"github.com/savekirk/africastalking-go/internal/errs"
	"github.com/savekirk/africastalking-go/internal/testdoer"
)

func TestSendHappyPath(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Idempotency-Key"); got != "abc" {
			t.Errorf("Idempotency-Key = %q, want abc", got)
		}
		b, _ := io.ReadAll(r.Body)
		body := string(b)
		if !strings.Contains(body, "recipients=") {
			t.Errorf("missing recipients in body: %s", body)
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"numSent":1,"totalAmount":"KES 10.0000","responses":[{"phoneNumber":"+254711111111","amount":"KES 10","status":"Sent"}]}`))
	}))
	t.Cleanup(srv.Close)
	svc := airtime.New(testdoer.New("sandbox"), srv.URL+"/version1/airtime/send")
	resp, err := svc.Send(context.Background(), airtime.SendParams{
		IdempotencyKey: "abc",
		Recipients: []airtime.Recipient{
			{PhoneNumber: "+254711111111", CurrencyCode: "KES", Amount: 10},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.NumSent != 1 {
		t.Errorf("NumSent = %d, want 1", resp.NumSent)
	}
}

func TestSendValidation(t *testing.T) {
	svc := airtime.New(testdoer.New("sandbox"), "http://invalid")
	_, err := svc.Send(context.Background(), airtime.SendParams{})
	var ve *errs.ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError, got %T", err)
	}
}

func TestFindTransactionStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/query/transaction/find" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if r.URL.Query().Get("transactionId") != "tx1" {
			t.Errorf("missing transactionId")
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"Success"}`))
	}))
	t.Cleanup(srv.Close)
	svc := airtime.New(testdoer.New("sandbox"), srv.URL+"/version1/airtime/send")
	out, err := svc.FindTransactionStatus(context.Background(), "tx1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out["status"] != "Success" {
		t.Errorf("got %v", out)
	}
}
