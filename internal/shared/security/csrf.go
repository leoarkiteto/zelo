package security

import (
	"crypto/subtle"
	"encoding/base64"
	"fmt"
)

// ValidCSRFTokenFormat reports whether s has the shape NewCSRFToken produces:
// base64url (no padding) of exactly 32 bytes. It checks format only, not
// authenticity.
func ValidCSRFTokenFormat(s string) bool {
	b, err := base64.RawURLEncoding.DecodeString(s)
	return err == nil && len(b) == 32
}

// NewCSRFToken returns a fresh random CSRF token.
func NewCSRFToken() (string, error) {
	tok, err := randomToken()
	if err != nil {
		return "", fmt.Errorf("generate csrf token: %w", err)
	}
	return tok, nil
}

// ValidateCSRF compares a submitted CSRF token against the stored token using
// a constant-time comparison.
func ValidateCSRF(submitted, stored string) bool {
	return subtle.ConstantTimeCompare([]byte(submitted), []byte(stored)) == 1
}
