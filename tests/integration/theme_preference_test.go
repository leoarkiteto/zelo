package integration

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestIntegrationThemePreferenceAppliedAcrossSignOut proves the theme contract
// through the composed router: POST /profile/theme keeps the choice in a
// browser cookie, and every page renders it on <html>, the anonymous login
// page included. Without a choice the theme is "system".
func TestIntegrationThemePreferenceAppliedAcrossSignOut(t *testing.T) {
	router := newApp(t)
	ts := httptest.NewServer(router)
	defer ts.Close()
	base := ts.URL
	client := loginAsSyndic(t, base)

	assertTheme := func(step, path, want string) {
		t.Helper()
		code, body := getPage(t, client, base, path)
		if code != http.StatusOK || !strings.Contains(body, `data-theme="`+want+`"`) {
			t.Fatalf("%s: GET %s = %d, want 200 with data-theme=%q", step, path, code, want)
		}
	}

	assertTheme("before choosing", "/profile", "system")

	code, _ := postForm(t, client, base, "/profile/theme", map[string]string{
		"theme": "dark", "csrf_token": csrfFrom(t, client, base, "/profile"),
	})
	if code != http.StatusSeeOther {
		t.Fatalf("choose dark = %d, want 303", code)
	}
	assertTheme("after choosing dark", "/profile", "dark")

	// The choice belongs to the browser, not to the session: it survives sign-out.
	code, _ = postForm(t, client, base, "/logout", map[string]string{
		"csrf_token": csrfFrom(t, client, base, "/"),
	})
	if code != http.StatusSeeOther {
		t.Fatalf("logout = %d, want 303", code)
	}
	assertTheme("after sign-out", "/login", "dark")
}
