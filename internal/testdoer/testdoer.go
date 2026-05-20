// Package testdoer provides a minimal transport.Doer implementation that
// targets an httptest.Server, for use in service-package tests.
package testdoer

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/savekirk/africastalking-go/internal/errs"
	"github.com/savekirk/africastalking-go/internal/transport"
)

// Doer is a tiny transport.Doer for tests. Username and Accept are
// configurable. The underlying *http.Client defaults to http.DefaultClient.
type Doer struct {
	Client     *http.Client
	UsernameV  string
	AcceptV    string
	APIKey     string
	OnRequest  func(*http.Request) // optional hook for assertions.
}

// New returns a Doer with sensible defaults.
func New(username string) *Doer {
	return &Doer{
		Client:    &http.Client{},
		UsernameV: username,
		AcceptV:   "application/json",
		APIKey:    "test-key",
	}
}

// Username implements transport.Doer.
func (d *Doer) Username() string { return d.UsernameV }

// Accept implements transport.Doer.
func (d *Doer) Accept() string { return d.AcceptV }

// Do implements transport.Doer.
func (d *Doer) Do(ctx context.Context, opts transport.RequestOptions) ([]byte, error) {
	body, contentType, err := encode(opts.Body)
	if err != nil {
		return nil, fmt.Errorf("testdoer: encode: %w", err)
	}
	method := opts.Method
	if method == "" {
		method = http.MethodGet
	}
	req, err := http.NewRequestWithContext(ctx, method, opts.URL, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("apiKey", d.APIKey)
	req.Header.Set("Accept", d.AcceptV)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for k, v := range opts.Headers {
		req.Header.Set(k, v)
	}
	if d.OnRequest != nil {
		// Buffer the body so the hook can read it and we can still send it.
		if req.Body != nil {
			raw, _ := io.ReadAll(req.Body)
			req.Body = io.NopCloser(bytes.NewReader(raw))
			clone := req.Clone(ctx)
			clone.Body = io.NopCloser(bytes.NewReader(raw))
			d.OnRequest(clone)
		} else {
			d.OnRequest(req.Clone(ctx))
		}
	}
	resp, err := d.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	accepted := opts.AcceptedStatus
	if len(accepted) == 0 {
		accepted = []int{http.StatusOK, http.StatusCreated}
	}
	for _, c := range accepted {
		if resp.StatusCode == c {
			return respBody, nil
		}
	}
	return nil, &errs.APIError{StatusCode: resp.StatusCode, Body: respBody}
}

// DoJSON implements transport.Doer.
func (d *Doer) DoJSON(ctx context.Context, opts transport.RequestOptions, out any) error {
	body, err := d.Do(ctx, opts)
	if err != nil {
		return err
	}
	if out == nil || len(body) == 0 {
		return nil
	}
	return json.Unmarshal(body, out)
}

func encode(body any) (io.Reader, string, error) {
	switch v := body.(type) {
	case nil:
		return nil, "", nil
	case url.Values:
		return strings.NewReader(v.Encode()), "application/x-www-form-urlencoded", nil
	case string:
		return strings.NewReader(v), "application/json", nil
	case []byte:
		return bytes.NewReader(v), "application/json", nil
	default:
		raw, err := json.Marshal(v)
		if err != nil {
			return nil, "", err
		}
		return bytes.NewReader(raw), "application/json", nil
	}
}
