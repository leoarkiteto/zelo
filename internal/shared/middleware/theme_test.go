package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/leoarkiteto/zelo/internal/shared/theme"
)

func themeFor(t *testing.T, cookie *http.Cookie) theme.Theme {
	t.Helper()
	var got theme.Theme
	h := WithTheme(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		got = theme.From(r.Context())
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	if cookie != nil {
		req.AddCookie(cookie)
	}
	h.ServeHTTP(httptest.NewRecorder(), req)
	return got
}

func TestWithThemeCookie(t *testing.T) {
	cases := map[string]theme.Theme{
		"dark": theme.Dark, "light": theme.Light, "system": theme.System,
		"": theme.System, "neon": theme.System, "\"><script>": theme.System,
	}
	for val, want := range cases {
		if got := themeFor(t, &http.Cookie{Name: theme.CookieName, Value: val}); got != want {
			t.Errorf("cookie %q -> %q, want %q", val, got, want)
		}
	}
}

func TestWithThemeNoCookie(t *testing.T) {
	if got := themeFor(t, nil); got != theme.System {
		t.Errorf("no cookie -> %q, want system", got)
	}
}
