package handlers

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/leoarkiteto/zelo/internal/shared/middleware"
	"github.com/leoarkiteto/zelo/internal/shared/model"
	"github.com/leoarkiteto/zelo/internal/shared/theme"
)

func themeRouter(secure bool) http.Handler {
	user := model.User{ID: "u1", Email: "syndic@example.com", Status: model.UserStatusActive}
	sess := model.Session{TokenHash: "th", UserID: "u1", CondominiumID: "c1", CSRFToken: "tok"}
	mux := http.NewServeMux()
	RegisterRoutes(mux, Deps{
		Roles:         &fakeRoles{roles: []model.Role{model.RoleSyndic}},
		Profile:       &fakeProfileService{},
		SecureCookies: secure,
	})
	var root http.Handler = mux
	root = middleware.WithLocale(root)
	root = middleware.WithTheme(root)
	root = middleware.WithUser(fakeSessionReader{sess: sess}, fakeUserLoader{u: user})(root)
	root = middleware.CSRF(fakeSessionReader{sess: sess})(root)
	return root
}

func postTheme(h http.Handler, form url.Values) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/profile/theme", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func themeCookie(rec *httptest.ResponseRecorder) *http.Cookie {
	for _, c := range rec.Result().Cookies() {
		if c.Name == theme.CookieName {
			return c
		}
	}
	return nil
}

func TestThemePOSTValidSetsCookie(t *testing.T) {
	for _, v := range []string{"light", "dark", "system"} {
		rec := postTheme(themeRouter(false), url.Values{"theme": {v}, "csrf_token": {"tok"}})
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/profile" {
			t.Fatalf("%s: got %d %q, want 303 /profile", v, rec.Code, rec.Header().Get("Location"))
		}
		c := themeCookie(rec)
		if c == nil || c.Value != v {
			t.Fatalf("%s: cookie = %+v", v, c)
		}
		if !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.Path != "/" || c.Secure {
			t.Errorf("%s: bad cookie attributes %+v", v, c)
		}
		if c.MaxAge < int((364 * 24 * time.Hour).Seconds()) {
			t.Errorf("%s: MaxAge = %d, want about one year", v, c.MaxAge)
		}
	}
}

func TestThemePOSTSecureCookie(t *testing.T) {
	rec := postTheme(themeRouter(true), url.Values{"theme": {"dark"}, "csrf_token": {"tok"}})
	if c := themeCookie(rec); c == nil || !c.Secure {
		t.Fatalf("cookie must be Secure when SecureCookies is set: %+v", c)
	}
}

func TestThemePOSTInvalidReturns400NoCookie(t *testing.T) {
	for _, v := range []string{"", "neon", "Dark", "dark;x", "system "} {
		rec := postTheme(themeRouter(false), url.Values{"theme": {v}, "csrf_token": {"tok"}})
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%q: got %d, want 400", v, rec.Code)
		}
		if c := themeCookie(rec); c != nil {
			t.Errorf("%q: cookie must not be set, got %+v", v, c)
		}
	}
}

func TestThemePOSTRequiresCSRF(t *testing.T) {
	for _, form := range []url.Values{
		{"theme": {"dark"}},
		{"theme": {"dark"}, "csrf_token": {"wrong"}},
	} {
		rec := postTheme(themeRouter(false), form)
		if rec.Code != http.StatusForbidden {
			t.Errorf("got %d, want 403", rec.Code)
		}
		if c := themeCookie(rec); c != nil {
			t.Errorf("cookie set without CSRF: %+v", c)
		}
	}
}

func TestThemePOSTRequiresAuth(t *testing.T) {
	mux := http.NewServeMux()
	RegisterRoutes(mux, Deps{Roles: &fakeRoles{}, Profile: &fakeProfileService{}})
	rec := postTheme(mux, url.Values{"theme": {"dark"}})
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/login" {
		t.Fatalf("got %d %q, want 303 /login", rec.Code, rec.Header().Get("Location"))
	}
	if themeCookie(rec) != nil {
		t.Fatal("cookie set for anonymous request")
	}
}
