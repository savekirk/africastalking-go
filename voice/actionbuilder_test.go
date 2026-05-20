package voice_test

import (
	"strings"
	"testing"

	"github.com/savekirk/africastalking-go/voice"
)

func TestActionBuilderSayAndPlay(t *testing.T) {
	xml, err := voice.NewActionBuilder().
		Say("hello", voice.SayOptions{Voice: "woman"}).
		Play("https://example.com/foo.mp3").
		Build()
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	want := `<?xml version="1.0" encoding="UTF-8"?><Response><Say voice="woman">hello</Say><Play url="https://example.com/foo.mp3"/></Response>`
	if xml != want {
		t.Errorf("mismatch:\n got: %s\nwant: %s", xml, want)
	}
}

func TestActionBuilderPlayHTTPRejected(t *testing.T) {
	_, err := voice.NewActionBuilder().Play("http://insecure").Build()
	if err == nil {
		t.Fatalf("expected error for http url")
	}
}

func TestActionBuilderGetDigitsWithSay(t *testing.T) {
	xml, err := voice.NewActionBuilder().
		GetDigits(
			voice.GetDigitsChild{Say: &voice.GetDigitsSay{Text: "press 1"}},
			voice.GetDigitsOptions{NumDigits: 1, Timeout: 5, CallbackURL: "https://example.com/cb"},
		).
		Build()
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	// Attributes are alphabetically sorted.
	want := `<?xml version="1.0" encoding="UTF-8"?><Response><GetDigits callbackUrl="https://example.com/cb" finishOnKey="#" numDigits="1" timeout="5"><Say>press 1</Say></GetDigits></Response>`
	if xml != want {
		t.Errorf("mismatch:\n got: %s\nwant: %s", xml, want)
	}
}

func TestActionBuilderDial(t *testing.T) {
	record := true
	xml, err := voice.NewActionBuilder().
		Dial("+254711111111,+254711111112", voice.DialOptions{Record: &record, MaxDuration: 30}).
		Build()
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if !strings.Contains(xml, `<Dial maxDuration="30" phoneNumbers="+254711111111,+254711111112" record="true"/>`) {
		t.Errorf("unexpected xml: %s", xml)
	}
}

func TestActionBuilderRecordRedirectConference(t *testing.T) {
	xml, err := voice.NewActionBuilder().
		Record(
			voice.GetDigitsChild{Say: &voice.GetDigitsSay{Text: "after the beep"}},
			voice.RecordOptions{MaxLength: 10, CallbackURL: "https://example.com/cb"},
		).
		Conference().
		Redirect("https://example.com/next").
		Build()
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	for _, want := range []string{
		`<Record callbackUrl="https://example.com/cb" finishOnKey="#" maxLength="10"><Say>after the beep</Say></Record>`,
		`<Conference/>`,
		`<Redirect>https://example.com/next</Redirect>`,
	} {
		if !strings.Contains(xml, want) {
			t.Errorf("missing %q in %s", want, xml)
		}
	}
}

func TestActionBuilderBuildTwiceFails(t *testing.T) {
	b := voice.NewActionBuilder().Reject()
	if _, err := b.Build(); err != nil {
		t.Fatalf("first Build: %v", err)
	}
	if _, err := b.Build(); err == nil {
		t.Fatalf("expected error on second Build")
	}
}
