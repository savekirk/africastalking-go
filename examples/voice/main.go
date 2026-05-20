// Command voice-example demonstrates two voice flows:
//
//  1. An outbound call (./voice call <from> <to>).
//  2. An HTTP webhook that responds to incoming calls with an ActionBuilder
//     XML payload (./voice serve :8080).
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/savekirk/africastalking-go"
	"github.com/savekirk/africastalking-go/voice"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: voice {call|serve} ...")
	}
	switch os.Args[1] {
	case "call":
		if len(os.Args) < 4 {
			log.Fatal("usage: voice call <from> <to>")
		}
		runCall(os.Args[2], os.Args[3])
	case "serve":
		addr := ":8080"
		if len(os.Args) >= 3 {
			addr = os.Args[2]
		}
		runServer(addr)
	default:
		log.Fatalf("unknown subcommand: %s", os.Args[1])
	}
}

func runCall(from, to string) {
	client, err := africastalking.New(africastalking.Options{
		Username: getenv("AT_USERNAME", "sandbox"),
		APIKey:   os.Getenv("AT_API_KEY"),
	})
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	resp, err := client.Voice.Call(ctx, voice.CallParams{
		CallFrom: from,
		CallTo:   []string{to},
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, e := range resp.Entries {
		fmt.Printf("%s -> %s (session %s)\n", e.PhoneNumber, e.Status, e.SessionID)
	}
}

func runServer(addr string) {
	http.HandleFunc("/voice", func(w http.ResponseWriter, r *http.Request) {
		xml, err := voice.NewActionBuilder().
			Say("Welcome to the Africa's Talking Go demo.", voice.SayOptions{Voice: "woman"}).
			GetDigits(
				voice.GetDigitsChild{Say: &voice.GetDigitsSay{Text: "Press 1 to continue."}},
				voice.GetDigitsOptions{NumDigits: 1, Timeout: 10},
			).
			Build()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/xml")
		_, _ = w.Write([]byte(xml))
	})

	log.Printf("voice webhook listening on %s (POST /voice)", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
