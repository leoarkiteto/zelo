// Package httpx provides shared HTTP handler helpers.
package httpx

import (
	"log"
	"net/http"

	"github.com/a-h/templ"
	"github.com/leoarkiteto/zelo/internal/shared/i18n"
	"github.com/leoarkiteto/zelo/internal/shared/middleware"
	"github.com/leoarkiteto/zelo/internal/shared/model"
	"github.com/leoarkiteto/zelo/internal/shared/security"
	"github.com/leoarkiteto/zelo/internal/shared/templates/organisms"
)

// headerReporter is implemented by the logging middleware's response writer.
type headerReporter interface{ HeaderWritten() bool }

// Render renders a templ component, returning a 500 on failure. The 500 is only
// sent while the response is still untouched: when the client already went away
// (cancelled request context) or the status line was already sent (e.g. the
// handler called WriteHeader(403) before rendering), a second WriteHeader would
// only trigger net/http's "superfluous response.WriteHeader call", so the
// failure is just logged.
func Render(w http.ResponseWriter, r *http.Request, comp templ.Component) {
	err := comp.Render(r.Context(), w)
	if err == nil {
		return
	}
	if r.Context().Err() != nil {
		return // client gone; nothing useful can be sent
	}
	log.Printf("render %s %s: %v", r.Method, r.URL.Path, err)
	if hr, ok := w.(headerReporter); ok && hr.HeaderWritten() {
		return
	}
	http.Error(w, "Failed to render page", http.StatusInternalServerError)
}

// RenderError renders the shared error page with the given status and message
// in the request's resolved interface language.
func RenderError(w http.ResponseWriter, r *http.Request, status int, message string) {
	w.WriteHeader(status)
	Render(w, r, organisms.ErrorPage(organisms.ErrorPageData{
		Status:  status,
		Message: message,
		Locale:  i18n.LanguageFrom(r.Context()),
	}))
}

// anonCSRFCookieName is the double-submit CSRF cookie used by public forms.
// It must match the name the CSRF middleware checks.
const anonCSRFCookieName = "zelo_csrf"

// SetAnonymousCSRF returns the token to embed in a public form. If the request
// already carries a well-formed zelo_csrf cookie it is reused and no cookie is
// set; otherwise a new double-submit CSRF cookie is issued.
func SetAnonymousCSRF(w http.ResponseWriter, r *http.Request) string {
	if v := AnonymousCSRFValue(r); security.ValidCSRFTokenFormat(v) {
		return v
	}
	tok, err := security.NewCSRFToken()
	if err != nil {
		return ""
	}
	http.SetCookie(w, &http.Cookie{
		Name:     anonCSRFCookieName,
		Value:    tok,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	return tok
}

// CurrentUser returns the authenticated user from the request context.
func CurrentUser(r *http.Request) *model.User {
	return middleware.UserFrom(r.Context())
}

// CurrentSession returns the active session from the request context.
func CurrentSession(r *http.Request) *model.Session {
	return middleware.SessionFrom(r.Context())
}

// AnonymousCSRFValue returns the zelo_csrf cookie value from the request.
func AnonymousCSRFValue(r *http.Request) string {
	c, err := r.Cookie(anonCSRFCookieName)
	if err != nil {
		return ""
	}
	return c.Value
}
