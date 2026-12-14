package httpx

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/leoarkiteto/zelo/internal/shared/middleware"
	"github.com/leoarkiteto/zelo/internal/shared/security"
)

// headerCounter counts WriteHeader calls reaching the underlying writer.
type headerCounter struct {
	http.ResponseWriter
	codes []int
}

func (h *headerCounter) WriteHeader(code int) {
	h.codes = append(h.codes, code)
	h.ResponseWriter.WriteHeader(code)
}

var errRender = errors.New("render failed")

func failingComponent() templ.Component {
	return templ.ComponentFunc(func(context.Context, io.Writer) error { return errRender })
}

// serveRender runs h behind the Logging middleware, as in the real server.
func serveRender(ctx context.Context, h http.HandlerFunc) *headerCounter {
	hc := &headerCounter{ResponseWriter: httptest.NewRecorder()}
	req := httptest.NewRequest(http.MethodGet, "/x", nil).WithContext(ctx)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	middleware.Logging(logger)(h).ServeHTTP(hc, req)
	return hc
}

func TestRenderFailureAfterWriteHeaderDoesNotWriteHeaderAgain(t *testing.T) {
	hc := serveRender(context.Background(), func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		Render(w, r, failingComponent())
	})
	if len(hc.codes) != 1 || hc.codes[0] != http.StatusForbidden {
		t.Fatalf("underlying WriteHeader calls = %v, want [403]", hc.codes)
	}
}

func TestRenderFailureWithCancelledContextDoesNotWriteHeaderAgain(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	hc := serveRender(ctx, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		Render(w, r, failingComponent())
	})
	if len(hc.codes) != 1 {
		t.Fatalf("underlying WriteHeader calls = %v, want exactly one", hc.codes)
	}
	// Even on an untouched response a gone client gets no second attempt.
	hc = serveRender(ctx, func(w http.ResponseWriter, r *http.Request) {
		Render(w, r, failingComponent())
	})
	if len(hc.codes) != 0 {
		t.Fatalf("WriteHeader calls for a cancelled request = %v, want none", hc.codes)
	}
}

func TestRenderFailureOnUntouchedResponseSends500(t *testing.T) {
	hc := serveRender(context.Background(), func(w http.ResponseWriter, r *http.Request) {
		Render(w, r, failingComponent())
	})
	if len(hc.codes) != 1 || hc.codes[0] != http.StatusInternalServerError {
		t.Fatalf("underlying WriteHeader calls = %v, want [500]", hc.codes)
	}
}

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
