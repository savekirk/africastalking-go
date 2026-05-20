package voice

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// ActionBuilder builds the XML response payload expected by the Africa's
// Talking voice webhook. The builder is fluent: each method returns the
// builder so calls can be chained, and any validation error sets an internal
// error flag that surfaces at Build time.
type ActionBuilder struct {
	xml       strings.Builder
	finalized bool
	err       error
}

// NewActionBuilder returns a fresh ActionBuilder.
func NewActionBuilder() *ActionBuilder {
	b := &ActionBuilder{}
	b.xml.WriteString(`<?xml version="1.0" encoding="UTF-8"?><Response>`)
	return b
}

// Build finalises the builder and returns the generated XML. It is an error
// to call Build more than once on the same builder.
func (b *ActionBuilder) Build() (string, error) {
	if b.err != nil {
		return "", b.err
	}
	if b.finalized {
		return "", errors.New("voice: ActionBuilder.Build already called")
	}
	b.finalized = true
	b.xml.WriteString(`</Response>`)
	return b.xml.String(), nil
}

func (b *ActionBuilder) fail(err error) *ActionBuilder {
	if b.err == nil {
		b.err = err
	}
	return b
}

func (b *ActionBuilder) writeTag(tag string, attrs map[string]string, text string, selfClose bool) {
	b.xml.WriteByte('<')
	b.xml.WriteString(tag)
	if len(attrs) > 0 {
		// Deterministic attribute order: sort keys.
		keys := make([]string, 0, len(attrs))
		for k := range attrs {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			b.xml.WriteByte(' ')
			b.xml.WriteString(k)
			b.xml.WriteString(`="`)
			b.xml.WriteString(attrs[k])
			b.xml.WriteByte('"')
		}
	}
	if selfClose && text == "" {
		b.xml.WriteString(`/>`)
		return
	}
	b.xml.WriteByte('>')
	if text != "" {
		b.xml.WriteString(text)
	}
	b.xml.WriteString(`</`)
	b.xml.WriteString(tag)
	b.xml.WriteByte('>')
}

// SayOptions are the optional attributes for Say.
type SayOptions struct {
	Voice    string // optional
	PlayBeep *bool  // optional
}

func (o SayOptions) attrs() map[string]string {
	m := map[string]string{}
	if o.Voice != "" {
		m["voice"] = o.Voice
	}
	if o.PlayBeep != nil {
		if *o.PlayBeep {
			m["playBeep"] = "true"
		} else {
			m["playBeep"] = "false"
		}
	}
	return m
}

// Say appends a <Say> element.
func (b *ActionBuilder) Say(text string, opts SayOptions) *ActionBuilder {
	if text == "" {
		return b.fail(errors.New("voice: Say text is required"))
	}
	b.writeTag("Say", opts.attrs(), text, false)
	return b
}

// Play appends a <Play> element.
func (b *ActionBuilder) Play(url string) *ActionBuilder {
	if !isHTTPS(url) {
		return b.fail(errors.New("voice: Play url must be https"))
	}
	b.writeTag("Play", map[string]string{"url": url}, "", true)
	return b
}

// GetDigitsOptions are the optional attributes for GetDigits.
type GetDigitsOptions struct {
	FinishOnKey string // default "#"
	NumDigits   int
	Timeout     int
	CallbackURL string
}

func (o GetDigitsOptions) attrs() map[string]string {
	m := map[string]string{}
	finish := o.FinishOnKey
	if finish == "" {
		finish = "#"
	}
	m["finishOnKey"] = finish
	if o.NumDigits > 0 {
		m["numDigits"] = fmt.Sprintf("%d", o.NumDigits)
	}
	if o.Timeout > 0 {
		m["timeout"] = fmt.Sprintf("%d", o.Timeout)
	}
	if o.CallbackURL != "" {
		m["callbackUrl"] = o.CallbackURL
	}
	return m
}

// GetDigitsChild is one of Say/Play (mutually exclusive).
type GetDigitsChild struct {
	Say  *GetDigitsSay
	Play *GetDigitsPlay
}

// GetDigitsSay wraps a child <Say>.
type GetDigitsSay struct {
	Text    string
	Options SayOptions
}

// GetDigitsPlay wraps a child <Play>.
type GetDigitsPlay struct {
	URL string
}

// GetDigits appends a <GetDigits> element containing a single child.
func (b *ActionBuilder) GetDigits(child GetDigitsChild, opts GetDigitsOptions) *ActionBuilder {
	if (child.Say == nil) == (child.Play == nil) {
		return b.fail(errors.New("voice: GetDigits requires exactly one of Say or Play"))
	}
	if b.err != nil {
		return b
	}

	// Open tag with attributes.
	b.xml.WriteString(`<GetDigits`)
	attrs := opts.attrs()
	keys := make([]string, 0, len(attrs))
	for k := range attrs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		b.xml.WriteByte(' ')
		b.xml.WriteString(k)
		b.xml.WriteString(`="`)
		b.xml.WriteString(attrs[k])
		b.xml.WriteByte('"')
	}
	b.xml.WriteByte('>')
	if child.Say != nil {
		if child.Say.Text == "" {
			return b.fail(errors.New("voice: GetDigits.Say text is required"))
		}
		b.writeTag("Say", child.Say.Options.attrs(), child.Say.Text, false)
	}
	if child.Play != nil {
		if !isHTTPS(child.Play.URL) {
			return b.fail(errors.New("voice: GetDigits.Play url must be https"))
		}
		b.writeTag("Play", map[string]string{"url": child.Play.URL}, "", true)
	}
	b.xml.WriteString(`</GetDigits>`)
	return b
}

// DialOptions are the optional attributes for Dial.
type DialOptions struct {
	CallerID     string
	Record       *bool
	Sequential   *bool
	MaxDuration  int
	RingBackTone string
}

// Dial appends a <Dial> element.
func (b *ActionBuilder) Dial(phoneNumbers string, opts DialOptions) *ActionBuilder {
	if phoneNumbers == "" {
		return b.fail(errors.New("voice: Dial phoneNumbers is required"))
	}
	attrs := map[string]string{"phoneNumbers": phoneNumbers}
	if opts.CallerID != "" {
		attrs["callerId"] = opts.CallerID
	}
	if opts.Record != nil {
		attrs["record"] = boolStr(*opts.Record)
	}
	if opts.Sequential != nil {
		attrs["sequential"] = boolStr(*opts.Sequential)
	}
	if opts.MaxDuration > 0 {
		attrs["maxDuration"] = fmt.Sprintf("%d", opts.MaxDuration)
	}
	if opts.RingBackTone != "" {
		if !isHTTPS(opts.RingBackTone) {
			return b.fail(errors.New("voice: Dial ringBackTone must be https"))
		}
		attrs["ringBackTone"] = opts.RingBackTone
	}
	b.writeTag("Dial", attrs, "", true)
	return b
}

// RecordOptions are the optional attributes for Record.
type RecordOptions struct {
	FinishOnKey string // default "#"
	MaxLength   int
	Timeout     int
	PlayBeep    *bool
	TrimSilence *bool
	CallbackURL string
}

// Record appends a <Record> element with a single Say or Play child.
func (b *ActionBuilder) Record(child GetDigitsChild, opts RecordOptions) *ActionBuilder {
	if (child.Say == nil) == (child.Play == nil) {
		return b.fail(errors.New("voice: Record requires exactly one of Say or Play"))
	}
	attrs := map[string]string{}
	finish := opts.FinishOnKey
	if finish == "" {
		finish = "#"
	}
	attrs["finishOnKey"] = finish
	if opts.MaxLength > 0 {
		attrs["maxLength"] = fmt.Sprintf("%d", opts.MaxLength)
	}
	if opts.Timeout > 0 {
		attrs["timeout"] = fmt.Sprintf("%d", opts.Timeout)
	}
	if opts.PlayBeep != nil {
		attrs["playBeep"] = boolStr(*opts.PlayBeep)
	}
	if opts.TrimSilence != nil {
		attrs["trimSilence"] = boolStr(*opts.TrimSilence)
	}
	if opts.CallbackURL != "" {
		if !isHTTPS(opts.CallbackURL) {
			return b.fail(errors.New("voice: Record callbackUrl must be https"))
		}
		attrs["callbackUrl"] = opts.CallbackURL
	}

	b.xml.WriteString(`<Record`)
	keys := make([]string, 0, len(attrs))
	for k := range attrs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		b.xml.WriteByte(' ')
		b.xml.WriteString(k)
		b.xml.WriteString(`="`)
		b.xml.WriteString(attrs[k])
		b.xml.WriteByte('"')
	}
	b.xml.WriteByte('>')
	if child.Say != nil {
		b.writeTag("Say", child.Say.Options.attrs(), child.Say.Text, false)
	}
	if child.Play != nil {
		b.writeTag("Play", map[string]string{"url": child.Play.URL}, "", true)
	}
	b.xml.WriteString(`</Record>`)
	return b
}

// EnqueueOptions are the optional attributes for Enqueue.
type EnqueueOptions struct {
	HoldMusic string
	Name      string
}

// Enqueue appends an <Enqueue> element.
func (b *ActionBuilder) Enqueue(opts EnqueueOptions) *ActionBuilder {
	attrs := map[string]string{}
	if opts.HoldMusic != "" {
		if !isHTTPS(opts.HoldMusic) {
			return b.fail(errors.New("voice: Enqueue holdMusic must be https"))
		}
		attrs["holdMusic"] = opts.HoldMusic
	}
	if opts.Name != "" {
		attrs["name"] = opts.Name
	}
	b.writeTag("Enqueue", attrs, "", true)
	return b
}

// DequeueOptions are the optional attributes for Dequeue.
type DequeueOptions struct {
	Name string
}

// Dequeue appends a <Dequeue> element.
func (b *ActionBuilder) Dequeue(phoneNumber string, opts DequeueOptions) *ActionBuilder {
	if phoneNumber == "" {
		return b.fail(errors.New("voice: Dequeue phoneNumber is required"))
	}
	attrs := map[string]string{"phoneNumber": phoneNumber}
	if opts.Name != "" {
		attrs["name"] = opts.Name
	}
	b.writeTag("Dequeue", attrs, "", true)
	return b
}

// Redirect appends a <Redirect> element pointing to url.
func (b *ActionBuilder) Redirect(url string) *ActionBuilder {
	if !isHTTPS(url) {
		return b.fail(errors.New("voice: Redirect url must be https"))
	}
	b.writeTag("Redirect", nil, url, false)
	return b
}

// Conference appends a <Conference/> element.
func (b *ActionBuilder) Conference() *ActionBuilder {
	b.writeTag("Conference", nil, "", true)
	return b
}

// Reject appends a <Reject/> element.
func (b *ActionBuilder) Reject() *ActionBuilder {
	b.writeTag("Reject", nil, "", true)
	return b
}

func boolStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

func isHTTPS(url string) bool { return strings.HasPrefix(url, "https://") }
