package application_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/savekirk/africastalking-go/application"
	"github.com/savekirk/africastalking-go/internal/testdoer"
)

func TestFetchApplicationData(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("username") != "sandbox" {
			t.Errorf("missing username")
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"UserData":{"balance":"KES 1000.00"}}`))
	}))
	t.Cleanup(srv.Close)
	svc := application.New(testdoer.New("sandbox"), srv.URL)
	resp, err := svc.FetchApplicationData(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.UserData.Balance != "KES 1000.00" {
		t.Errorf("Balance = %q", resp.UserData.Balance)
	}
}
