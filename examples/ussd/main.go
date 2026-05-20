// Command ussd-example runs a tiny two-screen USSD menu over HTTP.
//
//	go run ./examples/ussd            # listens on :8080
//	go run ./examples/ussd :9000      # custom address
//
// Then point an Africa's Talking USSD callback at http://<host>:8080/ussd.
package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/savekirk/africastalking-go/ussd"
)

func main() {
	addr := ":8080"
	if len(os.Args) >= 2 {
		addr = os.Args[1]
	}

	handler := ussd.NewHTTPHandler(func(ctx context.Context, r ussd.Request) (ussd.Response, error) {
		switch r.Text {
		case "":
			return ussd.Response{Text: "Welcome\n1. Check balance\n2. Quit"}, nil
		case "1":
			return ussd.Response{Text: "Your balance is KES 1,000.", EndSession: true}, nil
		case "2":
			return ussd.Response{Text: "Goodbye!", EndSession: true}, nil
		default:
			return ussd.Response{Text: "Invalid choice.", EndSession: true}, nil
		}
	})

	mux := http.NewServeMux()
	mux.Handle("/ussd", handler)

	log.Printf("ussd listening on %s (POST /ussd)", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
