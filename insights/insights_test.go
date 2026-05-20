package insights_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/savekirk/africastalking-go/insights"
	"github.com/savekirk/africastalking-go/internal/testdoer"
)

func TestCheckSimSwapState(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/sim-swap" {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"Processed","responses":[{"phoneNumber":"+254711111111","status":"Success"}]}`))
	}))
	t.Cleanup(srv.Close)
	svc := insights.New(testdoer.New("sandbox"), srv.URL)
	resp, err := svc.CheckSimSwapState(context.Background(), []string{"+254711111111"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Status != "Processed" {
		t.Errorf("status = %q", resp.Status)
	}
}

func TestCheckSimSwapStateValidation(t *testing.T) {
	svc := insights.New(testdoer.New("sandbox"), "http://invalid")
	if _, err := svc.CheckSimSwapState(context.Background(), []string{"not-a-number"}); err == nil {
		t.Fatalf("expected validation error")
	}
}
