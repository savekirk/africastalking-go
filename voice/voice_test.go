package voice_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/savekirk/africastalking-go/internal/testdoer"
	"github.com/savekirk/africastalking-go/voice"
)

func TestCall(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/call" {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"entries":[{"phoneNumber":"+254711111111","sessionId":"s","status":"Queued"}]}`))
	}))
	t.Cleanup(srv.Close)
	svc := voice.New(testdoer.New("sandbox"), srv.URL)
	resp, err := svc.Call(context.Background(), voice.CallParams{
		CallFrom: "+254711111000",
		CallTo:   []string{"+254711111111"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.Entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(resp.Entries))
	}
}

func TestCallValidation(t *testing.T) {
	svc := voice.New(testdoer.New("sandbox"), "http://invalid")
	if _, err := svc.Call(context.Background(), voice.CallParams{}); err == nil {
		t.Fatalf("expected validation error")
	}
}

func TestUploadMediaFile(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/mediaUpload" {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	}))
	t.Cleanup(srv.Close)
	svc := voice.New(testdoer.New("sandbox"), srv.URL)
	_, err := svc.UploadMediaFile(context.Background(), voice.UploadMediaParams{
		URL:         "https://example.com/foo.wav",
		PhoneNumber: "+254711111111",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
