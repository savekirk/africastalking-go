// Command sms-example sends a single SMS using the sandbox environment.
//
// Run with:
//
//	AT_USERNAME=sandbox AT_API_KEY=xxxx \
//	    go run ./examples/sms +254711XXXYYY "hello from go"
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/savekirk/africastalking-go"
	"github.com/savekirk/africastalking-go/sms"
)

func main() {
	if len(os.Args) < 3 {
		log.Fatal("usage: sms <to> <message>")
	}
	to, message := os.Args[1], os.Args[2]

	client, err := africastalking.New(africastalking.Options{
		Username: getenv("AT_USERNAME", "sandbox"),
		APIKey:   os.Getenv("AT_API_KEY"),
	})
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	resp, err := client.SMS.Send(ctx, sms.SendParams{
		To:      []string{to},
		Message: message,
	})
	if err != nil {
		var apiErr *africastalking.APIError
		if errors.As(err, &apiErr) {
			log.Fatalf("api error: status=%d body=%s", apiErr.StatusCode, apiErr.Body)
		}
		log.Fatal(err)
	}

	fmt.Printf("queued %d recipient(s)\n", len(resp.SMSMessageData.Recipients))
	for _, r := range resp.SMSMessageData.Recipients {
		fmt.Printf("  %s -> %s (%s)\n", r.Number, r.Status, r.Cost)
	}
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
