package africastalking

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/savekirk/africastalking-go/internal/errs"
	"github.com/savekirk/africastalking-go/internal/transport"
)

const defaultTimeout = 30 * time.Second

// RequestOptions is re-exported from the internal transport package so callers
// can build requests without importing internal/.
type RequestOptions = transport.RequestOptions

// HTTPClient is the low-level transport shared by every service. It encodes
// requests, applies auth headers, and normalises Africa's Talking error
// responses into *APIError values.
type HTTPClient struct {
	httpClient *http.Client
	username   string
	apiKey     string
	accept     string // e.g. "application/json"
	urls       URLs
}

// NewHTTPClient builds an HTTPClient from validated Options.
func NewHTTPClient(opts Options) *HTTPClient {
	hc := opts.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: defaultTimeout}
	}
	return &HTTPClient{
		httpClient: hc,
		username:   opts.Username,
		apiKey:     opts.APIKey,
		accept:     opts.acceptHeader(),
		urls:       BuildURLs(opts.isSandbox()),
	}
}

// Username returns the configured username (services include it in request
// bodies).
func (c *HTTPClient) Username() string { return c.username }

// URLs exposes the resolved endpoint URLs for the current environment.
func (c *HTTPClient) URLs() URLs { return c.urls }

// Accept returns the Accept header value configured on the client.
func (c *HTTPClient) Accept() string { return c.accept }

// Do performs the configured request and returns the response body bytes.
//
// On a non-accepted status code Do returns an *APIError; on transport failure
// it returns the wrapped underlying error.
func (c *HTTPClient) Do(ctx context.Context, opts RequestOptions) ([]byte, error) {
	if opts.Method == "" {
		opts.Method = http.MethodGet
	}
	body, contentType, err := encodeBody(opts.Body)
	if err != nil {
		return nil, fmt.Errorf("africastalking: encode body: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, opts.Method, opts.URL, body)
	if err != nil {
		return nil, fmt.Errorf("africastalking: build request: %w", err)
	}
	req.Header.Set("apiKey", c.apiKey)
	req.Header.Set("Accept", c.accept)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for k, v := range opts.Headers {
		req.Header.Set(k, v)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("africastalking: do request: %w", err)
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("africastalking: read response: %w", err)
	}

	accepted := opts.AcceptedStatus
	if len(accepted) == 0 {
		accepted = []int{http.StatusOK, http.StatusCreated}
	}
	for _, code := range accepted {
		if resp.StatusCode == code {
			return respBody, nil
		}
	}
	return nil, &errs.APIError{
		StatusCode: resp.StatusCode,
		Body:       respBody,
		Message:    extractMessage(respBody),
	}
}

// DoJSON is a convenience that decodes the response body into out.
func (c *HTTPClient) DoJSON(ctx context.Context, opts RequestOptions, out any) error {
	body, err := c.Do(ctx, opts)
	if err != nil {
		return err
	}
	if out == nil || len(body) == 0 {
		return nil
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("africastalking: decode response: %w", err)
	}
	return nil
}

func encodeBody(body any) (io.Reader, string, error) {
	switch v := body.(type) {
	case nil:
		return nil, "", nil
	case url.Values:
		return strings.NewReader(v.Encode()), "application/x-www-form-urlencoded", nil
	case []byte:
		return bytes.NewReader(v), "application/json", nil
	case string:
		return strings.NewReader(v), "application/json", nil
	default:
		buf, err := json.Marshal(v)
		if err != nil {
			return nil, "", err
		}
		return bytes.NewReader(buf), "application/json", nil
	}
}

// extractMessage tries to pull a human-readable message from common AT error
// shapes; on failure it returns "".
func extractMessage(body []byte) string {
	if len(body) == 0 {
		return ""
	}
	var generic map[string]any
	if err := json.Unmarshal(body, &generic); err != nil {
		return ""
	}
	for _, key := range []string{"message", "Message", "description", "error", "errorMessage"} {
		if v, ok := generic[key]; ok {
			if s, ok := v.(string); ok {
				return s
			}
		}
	}
	return ""
}

// ErrInvalidOptions is returned by New when Options fail validation.
var ErrInvalidOptions = errors.New("africastalking: invalid options")
