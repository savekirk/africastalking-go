// Package whatsapp implements the Africa's Talking WhatsApp Chat API.
package whatsapp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/savekirk/africastalking-go/internal/errs"
	"github.com/savekirk/africastalking-go/internal/phone"
	"github.com/savekirk/africastalking-go/internal/transport"
)

// Service exposes the WhatsApp RPCs.
type Service struct {
	t       transport.Doer
	baseURL string // e.g. https://chat.africastalking.com
}

// New constructs a Service.
func New(t transport.Doer, baseURL string) *Service {
	return &Service{t: t, baseURL: baseURL}
}

// MessageBody is implemented by every concrete WhatsApp message body type.
// The interface is sealed via the unexported isMessageBody marker.
type MessageBody interface {
	isMessageBody()
	validate() []string
}

// TextBody is a plain text message.
type TextBody struct {
	Message string `json:"message"`
}

func (TextBody) isMessageBody() {}
func (b TextBody) validate() []string {
	if b.Message == "" {
		return []string{"body.message: is required"}
	}
	return nil
}

// TemplateBody triggers a pre-approved template message.
type TemplateBody struct {
	TemplateID  string   `json:"templateId"`
	HeaderValue string   `json:"headerValue"`
	BodyValues  []string `json:"bodyValues"`
}

func (TemplateBody) isMessageBody() {}
func (b TemplateBody) validate() []string {
	msgs := []string{}
	if b.TemplateID == "" {
		msgs = append(msgs, "body.templateId: is required")
	}
	if b.HeaderValue == "" {
		msgs = append(msgs, "body.headerValue: is required")
	}
	if b.BodyValues == nil {
		msgs = append(msgs, "body.bodyValues: is required")
	}
	return msgs
}

// MediaType enumerates accepted media kinds.
type MediaType string

const (
	MediaImage MediaType = "Image"
	MediaVideo MediaType = "Video"
	MediaAudio MediaType = "Audio"
	MediaVoice MediaType = "Voice"
)

// MediaBody is a media (image/video/audio/voice) message.
type MediaBody struct {
	MediaType MediaType `json:"mediaType"`
	URL       string    `json:"url"`
	Caption   string    `json:"caption,omitempty"`
}

func (MediaBody) isMessageBody() {}
func (b MediaBody) validate() []string {
	msgs := []string{}
	switch b.MediaType {
	case MediaImage, MediaVideo, MediaAudio, MediaVoice:
	default:
		msgs = append(msgs, "body.mediaType: must be Image/Video/Audio/Voice")
	}
	if b.URL == "" {
		msgs = append(msgs, "body.url: is required")
	}
	return msgs
}

// InteractiveListBody is an interactive WhatsApp list.
type InteractiveListBody struct {
	Action InteractiveListAction `json:"action"`
	Body   *InteractiveText      `json:"body,omitempty"`
	Header *InteractiveText      `json:"header,omitempty"`
	Footer *InteractiveText      `json:"footer,omitempty"`
}

// InteractiveListAction is the action of an interactive list.
type InteractiveListAction struct {
	Button   string                  `json:"button,omitempty"`
	Sections []InteractiveListSection `json:"sections"`
}

// InteractiveListSection groups rows under a title.
type InteractiveListSection struct {
	Title        string                   `json:"title,omitempty"`
	ProductItems []map[string]any         `json:"product_items,omitempty"`
	Rows         []InteractiveListRow     `json:"rows,omitempty"`
}

// InteractiveListRow is one selectable row.
type InteractiveListRow struct {
	ID          string `json:"id,omitempty"`
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
}

// InteractiveText holds a text-only sub-field.
type InteractiveText struct {
	Text string `json:"text"`
}

func (InteractiveListBody) isMessageBody() {}
func (b InteractiveListBody) validate() []string { return nil }

// InteractiveButtonBody is an interactive button group.
type InteractiveButtonBody struct {
	Action InteractiveButtonAction `json:"action"`
	Body   *InteractiveText        `json:"body,omitempty"`
	Header *InteractiveText        `json:"header,omitempty"`
}

// InteractiveButtonAction holds a list of buttons.
type InteractiveButtonAction struct {
	Buttons []InteractiveButton `json:"buttons"`
}

// InteractiveButton is one button.
type InteractiveButton struct {
	ID    string `json:"id,omitempty"`
	Title string `json:"title,omitempty"`
}

func (InteractiveButtonBody) isMessageBody() {}
func (b InteractiveButtonBody) validate() []string { return nil }

// SendMessageParams is the input for SendMessage.
type SendMessageParams struct {
	WaNumber    string      `json:"waNumber"`
	PhoneNumber string      `json:"phoneNumber"`
	Body        MessageBody `json:"body"`
}

// SendMessage sends a WhatsApp message of any supported body type.
func (s *Service) SendMessage(ctx context.Context, p SendMessageParams) (map[string]any, error) {
	msgs := []string{}
	if p.WaNumber == "" {
		msgs = append(msgs, "waNumber: is required")
	}
	if p.PhoneNumber == "" {
		msgs = append(msgs, "phoneNumber: is required")
	} else if !phone.IsValid(p.PhoneNumber) {
		msgs = append(msgs, "phoneNumber: must be a valid phone number")
	}
	if p.Body == nil {
		msgs = append(msgs, "body: is required")
	} else {
		msgs = append(msgs, p.Body.validate()...)
	}
	if len(msgs) > 0 {
		return nil, errs.NewValidation(msgs)
	}

	// Build wire payload with username injected (matches JS spread { ...payload, username }).
	payload, err := buildSendPayload(p, s.t.Username())
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := s.t.DoJSON(ctx, transport.RequestOptions{
		Method:         http.MethodPost,
		URL:            s.baseURL + "/whatsapp/message/send",
		Body:           payload,
		AcceptedStatus: []int{http.StatusOK, http.StatusCreated},
	}, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func buildSendPayload(p SendMessageParams, username string) (map[string]any, error) {
	raw, err := json.Marshal(p)
	if err != nil {
		return nil, fmt.Errorf("whatsapp: marshal payload: %w", err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("whatsapp: build payload map: %w", err)
	}
	m["username"] = username
	return m, nil
}

// TemplateCategory enumerates accepted template categories.
type TemplateCategory string

const (
	CategoryMarketing      TemplateCategory = "MARKETING"
	CategoryUtility        TemplateCategory = "UTILITY"
	CategoryAuthentication TemplateCategory = "AUTHENTICATION"
)

// CreateTemplateParams is the input for CreateTemplate.
type CreateTemplateParams struct {
	WaNumber   string              `json:"waNumber"`
	Name       string              `json:"name"`
	Language   string              `json:"language"`
	Category   TemplateCategory    `json:"category"`
	Components TemplateComponents  `json:"components"`
}

// TemplateComponents describes the structural pieces of a template.
type TemplateComponents struct {
	Header  *TemplateHeader  `json:"header,omitempty"`
	Body    *TemplateBlock   `json:"body,omitempty"`
	Footer  *TemplateBlock   `json:"footer,omitempty"`
	Buttons *TemplateButtons `json:"buttons,omitempty"`
}

// TemplateHeader is the header section of a template.
type TemplateHeader struct {
	Type    string          `json:"type"`
	Format  string          `json:"format"`
	Text    string          `json:"text,omitempty"`
	Example map[string]any  `json:"example,omitempty"`
}

// TemplateBlock is used for body/footer.
type TemplateBlock struct {
	Type    string          `json:"type"`
	Text    string          `json:"text"`
	Example map[string]any  `json:"example,omitempty"`
}

// TemplateButtons is the buttons section.
type TemplateButtons struct {
	Type    string             `json:"type"`
	Buttons []map[string]any   `json:"buttons"`
}

// CreateTemplate creates a WhatsApp message template.
func (s *Service) CreateTemplate(ctx context.Context, p CreateTemplateParams) (map[string]any, error) {
	msgs := []string{}
	if p.WaNumber == "" {
		msgs = append(msgs, "waNumber: is required")
	}
	if p.Name == "" {
		msgs = append(msgs, "name: is required")
	}
	if len(p.Language) != 2 {
		msgs = append(msgs, "language: must be a 2-letter code")
	}
	switch p.Category {
	case CategoryMarketing, CategoryUtility, CategoryAuthentication:
	default:
		msgs = append(msgs, "category: must be MARKETING/UTILITY/AUTHENTICATION")
	}
	if len(msgs) > 0 {
		return nil, errs.NewValidation(msgs)
	}

	raw, err := json.Marshal(p)
	if err != nil {
		return nil, fmt.Errorf("whatsapp: marshal template: %w", err)
	}
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, fmt.Errorf("whatsapp: build template payload: %w", err)
	}
	payload["username"] = s.t.Username()

	var out map[string]any
	if err := s.t.DoJSON(ctx, transport.RequestOptions{
		Method:         http.MethodPost,
		URL:            s.baseURL + "/whatsapp/template/send",
		Body:           payload,
		AcceptedStatus: []int{http.StatusOK, http.StatusCreated},
	}, &out); err != nil {
		return nil, err
	}
	return out, nil
}
