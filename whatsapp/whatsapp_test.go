package whatsapp_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/savekirk/africastalking-go/internal/testdoer"
	"github.com/savekirk/africastalking-go/whatsapp"
)

func TestSendMessageText(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/whatsapp/message/send" {
			t.Errorf("path = %s", r.URL.Path)
		}
		raw, _ := io.ReadAll(r.Body)
		var payload map[string]any
		if err := json.Unmarshal(raw, &payload); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if payload["username"] != "sandbox" {
			t.Errorf("username missing in payload: %v", payload)
		}
		body, _ := payload["body"].(map[string]any)
		if body["message"] != "hi" {
			t.Errorf("body.message = %v", body["message"])
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"Queued"}`))
	}))
	t.Cleanup(srv.Close)
	svc := whatsapp.New(testdoer.New("sandbox"), srv.URL)
	out, err := svc.SendMessage(context.Background(), whatsapp.SendMessageParams{
		WaNumber:    "+254712345678",
		PhoneNumber: "+254711111111",
		Body:        whatsapp.TextBody{Message: "hi"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out["status"] != "Queued" {
		t.Errorf("got %v", out)
	}
}

func TestSendMessageValidation(t *testing.T) {
	svc := whatsapp.New(testdoer.New("sandbox"), "http://invalid")
	_, err := svc.SendMessage(context.Background(), whatsapp.SendMessageParams{})
	if err == nil {
		t.Fatalf("expected validation error")
	}
}
