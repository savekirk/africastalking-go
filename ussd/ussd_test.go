package ussd_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/savekirk/africastalking-go/ussd"
)

func post(t *testing.T, h http.Handler, form url.Values) (int, string) {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	resp, err := http.Post(srv.URL, "application/x-www-form-urlencoded", strings.NewReader(form.Encode()))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

func TestHandlerContinue(t *testing.T) {
	h := ussd.NewHTTPHandler(func(ctx context.Context, r ussd.Request) (ussd.Response, error) {
		if r.SessionID != "s1" {
			t.Errorf("SessionID = %q", r.SessionID)
		}
		return ussd.Response{Text: "What's your name?"}, nil
	})
	code, body := post(t, h, url.Values{
		"sessionId":   {"s1"},
		"phoneNumber": {"+254711111111"},
		"text":        {""},
	})
	if code != http.StatusOK {
		t.Fatalf("status = %d", code)
	}
	if body != "CON What's your name?" {
		t.Errorf("body = %q", body)
	}
}

func TestHandlerEnd(t *testing.T) {
	h := ussd.NewHTTPHandler(func(ctx context.Context, r ussd.Request) (ussd.Response, error) {
		return ussd.Response{Text: "Thanks " + r.Text, EndSession: true}, nil
	})
	code, body := post(t, h, url.Values{"sessionId": {"s"}, "text": {"Alice"}})
	if code != http.StatusOK {
		t.Fatalf("status = %d", code)
	}
	if body != "END Thanks Alice" {
		t.Errorf("body = %q", body)
	}
}

func TestHandlerEmptyTextErrors(t *testing.T) {
	h := ussd.NewHTTPHandler(func(ctx context.Context, r ussd.Request) (ussd.Response, error) {
		return ussd.Response{}, nil
	})
	code, _ := post(t, h, url.Values{"sessionId": {"s"}})
	if code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", code)
	}
}
