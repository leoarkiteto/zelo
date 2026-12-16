package middleware

import (
	"net/http"

	"github.com/leoarkiteto/zelo/internal/shared/theme"
)

// WithTheme reads the zelo_theme cookie and stores the resolved theme in the
// request context. A missing or invalid cookie resolves to System, so an
// arbitrary cookie value never reaches the context.
func WithTheme(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t := theme.System
		if c, err := r.Cookie(theme.CookieName); err == nil {
			t = theme.Resolve(c.Value)
		}
		next.ServeHTTP(w, r.WithContext(theme.WithTheme(r.Context(), t)))
	})
}
