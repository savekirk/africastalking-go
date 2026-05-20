// Package africastalking is the official-style Go SDK for the Africa's
// Talking HTTP APIs.
//
// The package layout mirrors the Africa's Talking platform: each product
// lives in its own sub-package (sms, voice, airtime, mobiledata, insights,
// whatsapp, token, application, ussd) and is reached through the top-level
// Client.
//
// All methods that perform network I/O accept a [context.Context] as their
// first argument and return either a typed value or an error. Errors from
// the API are wrapped in [*APIError]; client-side validation failures are
// wrapped in [*ValidationError]. Use [errors.As] (or the IsValidation /
// IsAPIError helpers) to inspect them.
package africastalking
