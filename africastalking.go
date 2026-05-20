package africastalking

import (
	"net/http"
	"strings"

	"github.com/savekirk/africastalking-go/airtime"
	"github.com/savekirk/africastalking-go/application"
	"github.com/savekirk/africastalking-go/insights"
	"github.com/savekirk/africastalking-go/mobiledata"
	"github.com/savekirk/africastalking-go/sms"
	"github.com/savekirk/africastalking-go/token"
	"github.com/savekirk/africastalking-go/ussd"
	"github.com/savekirk/africastalking-go/voice"
	"github.com/savekirk/africastalking-go/whatsapp"
)

// Options configures a Client.
type Options struct {
	Username string // required; "sandbox" enables the sandbox environment.
	APIKey   string // required.
	Format   string // "json" (default) or "xml".

	// HTTPClient is an optional override; if nil a 30 second-timeout client is
	// used.
	HTTPClient *http.Client
}

func (o Options) acceptHeader() string {
	if strings.EqualFold(o.Format, "xml") {
		return "application/xml"
	}
	return "application/json"
}

func (o Options) isSandbox() bool {
	return strings.EqualFold(o.Username, "sandbox")
}

// Client is the entry point to all Africa's Talking services.
type Client struct {
	http *HTTPClient

	SMS         *sms.Service
	Voice       *voice.Service
	Airtime     *airtime.Service
	MobileData  *mobiledata.Service
	Insights    *insights.Service
	WhatsApp    *whatsapp.Service
	Token       *token.Service
	Application *application.Service
	// Account is an alias for Application, kept for parity with the Node SDK.
	Account *application.Service

	// USSD provides helpers for building USSD HTTP handlers.
	USSD *ussd.Service
}

// New validates opts and returns a fully wired client.
func New(opts Options) (*Client, error) {
	msgs := []string{}
	if strings.TrimSpace(opts.Username) == "" {
		msgs = append(msgs, "Username: is required")
	}
	if strings.TrimSpace(opts.APIKey) == "" {
		msgs = append(msgs, "APIKey: is required")
	}
	if opts.Format != "" && !strings.EqualFold(opts.Format, "json") && !strings.EqualFold(opts.Format, "xml") {
		msgs = append(msgs, `Format: must be one of ["json","xml"]`)
	}
	if len(msgs) > 0 {
		return nil, NewValidationError(msgs...)
	}

	hc := NewHTTPClient(opts)
	urls := hc.URLs()

	app := application.New(hc, urls.User)
	c := &Client{
		http:        hc,
		SMS:         sms.New(hc, sms.Endpoints{Bulk: urls.SMS, Content: urls.Content}),
		Voice:       voice.New(hc, urls.Voice),
		Airtime:     airtime.New(hc, urls.Airtime),
		MobileData:  mobiledata.New(hc, urls.MobileData),
		Insights:    insights.New(hc, urls.Insights),
		WhatsApp:    whatsapp.New(hc, urls.Chat),
		Token:       token.New(hc, urls.AuthToken),
		Application: app,
		Account:     app,
		USSD:        ussd.New(),
	}
	return c, nil
}

// HTTP exposes the underlying transport for advanced use cases (e.g. swapping
// the base URL in tests via the optional WithBaseURL helper).
func (c *Client) HTTP() *HTTPClient { return c.http }
