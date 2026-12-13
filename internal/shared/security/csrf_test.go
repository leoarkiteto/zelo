package security

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestValidCSRFTokenFormat(t *testing.T) {
	tok, err := NewCSRFToken()
	if err != nil {
		t.Fatalf("NewCSRFToken() error = %v", err)
	}
	if !ValidCSRFTokenFormat(tok) {
		t.Fatalf("ValidCSRFTokenFormat(%q) = false, want true", tok)
	}
	bad := map[string]string{
		"empty":        "",
		"too short":    "abc",
		"16 bytes":     base64.RawURLEncoding.EncodeToString(make([]byte, 16)),
		"33 bytes":     base64.RawURLEncoding.EncodeToString(make([]byte, 33)),
		"plus":         strings.Repeat("a", 42) + "+",
		"slash":        strings.Repeat("a", 42) + "/",
		"padded":       base64.URLEncoding.EncodeToString(make([]byte, 32)),
		"space":        strings.Repeat("a", 42) + " ",
		"non-ascii":    strings.Repeat("a", 42) + "é",
		"std encoding": "+" + tok[1:],
	}
	for name, s := range bad {
		if ValidCSRFTokenFormat(s) {
			t.Errorf("ValidCSRFTokenFormat(%s = %q) = true, want false", name, s)
		}
	}
}

func TestCSRFTokenValidation(t *testing.T) {
	token := "valid-csrf-token"
	if !ValidateCSRF(token, token) {
		t.Fatal("ValidateCSRF() = false, want true for matching token")
	}
	if ValidateCSRF("forged-token", token) {
		t.Fatal("ValidateCSRF() = true, want false for mismatched token")
	}
}

func TestRandomTokensAreUnique(t *testing.T) {
	a, err := randomToken()
	if err != nil {
		t.Fatalf("randomToken() error = %v", err)
	}
	b, err := randomToken()
	if err != nil {
		t.Fatalf("randomToken() error = %v", err)
	}
	if a == b {
		t.Fatal("randomToken() returned duplicate values")
	}
}
