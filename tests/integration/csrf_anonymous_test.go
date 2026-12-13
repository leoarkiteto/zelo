package integration

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/leoarkiteto/zelo/internal/shared/security"
)

func jarCSRFCookie(t *testing.T, c *http.Client, base string) string {
	t.Helper()
	u, err := url.Parse(base)
	if err != nil {
		t.Fatal(err)
	}
	for _, ck := range c.Jar.Cookies(u) {
		if ck.Name == "zelo_csrf" {
			return ck.Value
		}
	}
	t.Fatal("no zelo_csrf cookie in jar")
	return ""
}

func TestIntegrationAnonymousCSRFReuseOnLogin(t *testing.T) {
	ts := httptest.NewServer(newApp(t))
	defer ts.Close()
	client := newClient(t)

	first := csrfFrom(t, client, ts.URL, "/login")
	cookie := jarCSRFCookie(t, client, ts.URL)
	second := csrfFrom(t, client, ts.URL, "/login")

	if first != cookie || second != cookie {
		t.Fatalf("token rotated: first=%q second=%q cookie=%q", first, second, cookie)
	}
	if got := jarCSRFCookie(t, client, ts.URL); got != cookie {
		t.Fatalf("cookie rotated to %q", got)
	}
	code, _ := postForm(t, client, ts.URL, "/login", map[string]string{
		"email": "nobody@example.com", "password": "wrong-password",
		"csrf_token": first,
	})
	if code != http.StatusUnauthorized {
		t.Fatalf("login with first page token = %d, want 401", code)
	}
}

func TestIntegrationFaviconNoSessionNoCookie(t *testing.T) {
	ts := httptest.NewServer(newApp(t))
	defer ts.Close()
	client := newClient(t)

	resp, err := client.Get(ts.URL + "/favicon.ico")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", resp.StatusCode)
	}
	if loc := resp.Header.Get("Location"); loc != "" {
		t.Fatalf("Location = %q, want none", loc)
	}
	if sc := resp.Header.Values("Set-Cookie"); len(sc) != 0 {
		t.Fatalf("Set-Cookie = %v, want none", sc)
	}
}

func TestIntegrationAnonymousCSRFLoginRejections(t *testing.T) {
	ts := httptest.NewServer(newApp(t))
	defer ts.Close()
	client := newClient(t)
	_ = csrfFrom(t, client, ts.URL, "/login") // sets the zelo_csrf cookie

	other, err := security.NewCSRFToken()
	if err != nil {
		t.Fatal(err)
	}
	if other == jarCSRFCookie(t, client, ts.URL) {
		t.Fatal("generated token collided with the cookie")
	}
	cases := map[string]map[string]string{
		"no token":               {"email": "a@example.com", "password": "x"},
		"wrong token":            {"email": "a@example.com", "password": "x", "csrf_token": "wrong"},
		"well-formed, not match": {"email": "a@example.com", "password": "x", "csrf_token": other},
	}
	for name, form := range cases {
		t.Run(name, func(t *testing.T) {
			code, _ := postForm(t, client, ts.URL, "/login", form)
			if code != http.StatusForbidden {
				t.Fatalf("status = %d, want 403", code)
			}
		})
	}
}

func TestIntegrationAnonymousCSRFReuseOnForgotPassword(t *testing.T) {
	ts := httptest.NewServer(newApp(t))
	defer ts.Close()
	client := newClient(t)

	first := csrfFrom(t, client, ts.URL, "/password/forgot")
	second := csrfFrom(t, client, ts.URL, "/password/forgot")
	if first != second {
		t.Fatalf("token rotated between GETs: %q vs %q", first, second)
	}
	code, _ := postForm(t, client, ts.URL, "/password/forgot", map[string]string{
		"email": "nobody@example.com", "csrf_token": first,
	})
	if code != http.StatusOK {
		t.Fatalf("forgot POST with first page token = %d, want 200", code)
	}
}
