package httpx

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/leoarkiteto/zelo/internal/shared/security"
)

func csrfCookies(rec *httptest.ResponseRecorder) []*http.Cookie {
	var out []*http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == "zelo_csrf" {
			out = append(out, c)
		}
	}
	return out
}

func TestSetAnonymousCSRFNoCookieIssuesNew(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/login", nil)

	tok := SetAnonymousCSRF(rec, req)

	if !security.ValidCSRFTokenFormat(tok) {
		t.Fatalf("token %q is not well-formed", tok)
	}
	cs := csrfCookies(rec)
	if len(cs) != 1 {
		t.Fatalf("got %d zelo_csrf cookies, want 1", len(cs))
	}
	c := cs[0]
	if c.Value != tok {
		t.Fatalf("cookie value %q != returned token %q", c.Value, tok)
	}
	if c.Path != "/" || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode {
		t.Fatalf("cookie attrs = path %q httpOnly %v sameSite %v", c.Path, c.HttpOnly, c.SameSite)
	}
}

func TestSetAnonymousCSRFReusesWellFormedCookie(t *testing.T) {
	existing, err := security.NewCSRFToken()
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/login", nil)
	req.AddCookie(&http.Cookie{Name: "zelo_csrf", Value: existing})

	tok := SetAnonymousCSRF(rec, req)

	if tok != existing {
		t.Fatalf("token = %q, want existing %q", tok, existing)
	}
	if got := rec.Header().Values("Set-Cookie"); len(got) != 0 {
		t.Fatalf("Set-Cookie = %v, want none", got)
	}
}

func TestSetAnonymousCSRFReplacesMalformedCookie(t *testing.T) {
	valid, err := security.NewCSRFToken()
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]string{
		"short":        "abc",
		"empty":        "",
		"plus":         strings.Repeat("a", 42) + "+",
		"slash":        strings.Repeat("a", 42) + "/",
		"padded":       valid + "=",
		"wrong length": valid + "AAAA",
	}
	for name, bad := range cases {
		t.Run(name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/login", nil)
			req.AddCookie(&http.Cookie{Name: "zelo_csrf", Value: bad})

			tok := SetAnonymousCSRF(rec, req)

			if tok == bad {
				t.Fatalf("malformed cookie %q was reused", bad)
			}
			if !security.ValidCSRFTokenFormat(tok) {
				t.Fatalf("new token %q is not well-formed", tok)
			}
			cs := csrfCookies(rec)
			if len(cs) != 1 || cs[0].Value != tok {
				t.Fatalf("cookies = %v, want exactly one carrying %q", cs, tok)
			}
		})
	}
}
