package token_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/savekirk/africastalking-go/internal/testdoer"
	"github.com/savekirk/africastalking-go/token"
)

func TestGenerateAuthTokenHappyPath(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s", r.Method)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"token":"abc","lifetimeInSeconds":"60"}`))
	}))
	t.Cleanup(srv.Close)
	svc := token.New(testdoer.New("sandbox"), srv.URL)
	resp, err := svc.GenerateAuthToken(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Token != "abc" {
		t.Errorf("Token = %q, want abc", resp.Token)
	}
}

func TestGenerateAuthTokenMissingToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"token":"None","description":"boom"}`))
	}))
	t.Cleanup(srv.Close)
	svc := token.New(testdoer.New("sandbox"), srv.URL)
	_, err := svc.GenerateAuthToken(context.Background())
	if err == nil {
		t.Fatalf("expected error")
	}
}
