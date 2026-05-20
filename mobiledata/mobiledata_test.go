package mobiledata_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/savekirk/africastalking-go/internal/testdoer"
	"github.com/savekirk/africastalking-go/mobiledata"
)

func TestSend(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Idempotency-Key") != "k1" {
			t.Errorf("missing idempotency key")
		}
		if r.URL.Path != "/mobile/data/request" {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"Queued"}`))
	}))
	t.Cleanup(srv.Close)
	svc := mobiledata.New(testdoer.New("sandbox"), srv.URL)
	out, err := svc.Send(context.Background(), mobiledata.SendParams{
		IdempotencyKey: "k1",
		ProductName:    "Bundles",
		Recipients: []mobiledata.Recipient{
			{
				PhoneNumber: "+254711111111",
				Quantity:    1,
				Unit:        mobiledata.UnitGB,
				Validity:    mobiledata.ValidityMonth,
				Metadata:    map[string]any{"foo": "bar"},
			},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out["status"] != "Queued" {
		t.Errorf("got %v", out)
	}
}

func TestFindTransactionValidation(t *testing.T) {
	svc := mobiledata.New(testdoer.New("sandbox"), "http://invalid")
	if _, err := svc.FindTransaction(context.Background(), ""); err == nil {
		t.Fatalf("expected validation error")
	}
}

func TestFetchWalletBalance(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/query/wallet/balance" {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"balance":"KES 100"}`))
	}))
	t.Cleanup(srv.Close)
	svc := mobiledata.New(testdoer.New("sandbox"), srv.URL)
	out, err := svc.FetchWalletBalance(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out["balance"] != "KES 100" {
		t.Errorf("got %v", out)
	}
}
