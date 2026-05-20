// Package phone wraps the phone number validation we expose to internal
// callers, currently backed by github.com/nyaruka/phonenumbers.
package phone

import "github.com/nyaruka/phonenumbers"

// IsValid reports whether value parses as a possible E.164 phone number that
// libphonenumber considers valid.
func IsValid(value string) bool {
	num, err := phonenumbers.Parse(value, "")
	if err != nil {
		return false
	}
	return phonenumbers.IsValidNumber(num)
}
