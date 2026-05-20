# africastalking-go

Idiomatic Go SDK for the [Africa's Talking](https://africastalking.com) HTTP
APIs. It mirrors the official [Node.js
wrapper](https://github.com/AfricasTalkingLtd/africastalking-node.js) but
follows Go conventions: per-service sub-packages, `context.Context` on every
RPC, typed errors, and small focused types.

> Status: unofficial port. The API surface is stable but has not yet been
> exercised against production traffic.

## Installation

```sh
go get github.com/savekirk/africastalking-go
```

This module targets **Go 1.26+**. A [`mise`](https://mise.jdx.dev) toolfile is
included; run `mise install` to provision the toolchain.

## Quick start

```go
package main

import (
    "context"
    "log"
    "time"

    "github.com/savekirk/africastalking-go"
    "github.com/savekirk/africastalking-go/sms"
)

func main() {
    client, err := africastalking.New(africastalking.Options{
        Username: "sandbox",         // or your production username
        APIKey:   "your-api-key",
    })
    if err != nil {
        log.Fatal(err)
    }

    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()

    resp, err := client.SMS.Send(ctx, sms.SendParams{
        To:      []string{"+254711XXXYYY"},
        Message: "Hello from Go",
    })
    if err != nil {
        log.Fatal(err)
    }
    log.Printf("queued %d recipient(s)", len(resp.SMSMessageData.Recipients))
}
```

## Services

| Sub-package    | What it covers                                              |
|----------------|-------------------------------------------------------------|
| `sms`          | Send / bulk / premium SMS, fetch inbox, manage subscriptions |
| `voice`        | Outbound calls, queue status, media upload, `ActionBuilder` XML helper |
| `airtime`      | Send airtime (with `Idempotency-Key`), look up transaction status |
| `mobiledata`   | Send mobile data bundles, query transactions and wallet balance |
| `insights`     | Sim-swap checks                                             |
| `whatsapp`     | Text / template / media / interactive message bodies        |
| `token`        | Generate short-lived auth tokens                            |
| `application`  | Fetch account / user metadata (alias: `Client.Account`)     |
| `ussd`         | `http.Handler` for building USSD callback endpoints         |

Every service constructor is exported so you can also use a sub-package
directly without going through `africastalking.Client`. For example:

```go
svc := sms.New(myDoer, sms.Endpoints{Bulk: "...", Content: "..."})
```

## Errors

Two error types are returned from every RPC:

- **`*africastalking.ValidationError`** – returned _before_ the request is
  sent when input fails local validation (missing fields, malformed phone
  numbers, etc.). The `Errors` slice contains one human-readable message per
  problem.
- **`*africastalking.APIError`** – returned when the platform replies with a
  non-2xx status. Inspect `StatusCode` and `Body`.

```go
if _, err := client.SMS.Send(ctx, params); err != nil {
    var ve *africastalking.ValidationError
    var ae *africastalking.APIError
    switch {
    case errors.As(err, &ve):
        // local input is invalid
    case errors.As(err, &ae):
        // platform returned an error
    default:
        // transport / context error
    }
}
```

Helpers `africastalking.IsValidation(err)` and `africastalking.IsAPIError(err)`
are also provided.

## Phone number validation

Phone numbers are validated with
[`github.com/nyaruka/phonenumbers`](https://github.com/nyaruka/phonenumbers).
Provide numbers in international E.164 form (`+2547XXXXXXXX`).

## Voice ActionBuilder

```go
xml, err := voice.NewActionBuilder().
    Say("Welcome!", voice.SayOptions{Voice: "woman"}).
    GetDigits(
        voice.GetDigitsChild{Say: &voice.GetDigitsSay{Text: "Press 1"}},
        voice.GetDigitsOptions{NumDigits: 1, Timeout: 10},
    ).
    Build()
```

Attributes are emitted in deterministic (alphabetical) order so the output
is friendly to golden tests.

## USSD

```go
handler := ussd.NewHTTPHandler(func(ctx context.Context, r ussd.Request) (ussd.Response, error) {
    if r.Text == "" {
        return ussd.Response{Text: "1. Balance\n2. Quit"}, nil
    }
    return ussd.Response{Text: "Goodbye", EndSession: true}, nil
})
http.Handle("/ussd", handler)
```

## Examples

Runnable examples live under [`examples/`](./examples):

- `examples/sms` – send an SMS from the CLI.
- `examples/voice` – initiate an outbound call, or serve an XML webhook.
- `examples/ussd` – host a two-screen USSD menu over HTTP.

## Development

```sh
mise install                     # provision Go via .mise.toml
mise exec -- go vet ./...
mise exec -- go test ./...
```

Tests use `net/http/httptest` and do not require network access.

## License

MIT, matching the upstream Node.js SDK. See [`LICENSE`](./LICENSE).
