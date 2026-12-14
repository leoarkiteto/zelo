package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/leoarkiteto/zelo/internal/features/profile/domain"
	"github.com/leoarkiteto/zelo/internal/shared/i18n"
	"github.com/leoarkiteto/zelo/internal/shared/model"
)

// TestProfileToggleFlagsAndAccessibility proves US3: the toggle renders
// exactly two options with the country flags (aria-hidden) plus accessible
// text labels, and the current language is clearly marked selected (FR-002,
// FR-012).
func TestProfileToggleFlagsAndAccessibility(t *testing.T) {
	user := &model.User{ID: "u1", Email: "syndic@example.com", Status: model.UserStatusActive}
	sess := &model.Session{TokenHash: "th", UserID: "u1", CondominiumID: "c1", CSRFToken: "x"}
	svc := &fakeProfileService{profile: domain.Profile{Language: i18n.LanguageEN}}
	router := profileRouter(user, sess, svc)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/profile", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /profile = %d, want 200", rec.Code)
	}
	body := rec.Body.String()

	// Exactly three options with flags and labels.
	if strings.Count(body, `name="language"`) != 3 {
		t.Errorf("expected exactly 3 language options, got %d", strings.Count(body, `name="language"`))
	}
	for _, want := range []string{"🇺🇸", "🇧🇷", "🇵🇹", "English", "Português (BR)", "Português (PT)"} {
		if !strings.Contains(body, want) {
			t.Errorf("toggle is missing %q", want)
		}
	}
	// Flags are decorative: aria-hidden, never the only identifier (FR-012).
	if !strings.Contains(body, `aria-hidden="true"`) {
		t.Errorf("flags are not marked aria-hidden")
	}
	// The active language is selected (English by default here).
	if !strings.Contains(body, `value="en" checked`) {
		t.Errorf("current language (en) is not marked selected")
	}
	// The inactive option must carry no checked attribute at all. For boolean
	// attributes presence is what matters, so a rendered checked="false" would
	// still leave the radio checked in the browser, desync the radio group from
	// the UI, and stop the change trigger from firing on the target language.
	if strings.Contains(body, `value="pt-br" checked`) || strings.Contains(body, `value="pt-pt" checked`) || strings.Contains(body, `checked="false"`) {
		t.Errorf("inactive language option must not carry a checked attribute")
	}
	// Since htmx 2.x, a "naked" hx-trigger (no hx-<verb> on the element itself)
	// never issues a request — the request config is not inherited from the
	// enclosing form. Each radio must therefore carry its own hx-post, target
	// and swap, otherwise clicking the option silently does nothing.
	if strings.Count(body, `hx-post="/profile/language"`) != 3 {
		t.Errorf("each language option must carry its own hx-post (htmx 2.x), got %d",
			strings.Count(body, `hx-post="/profile/language"`))
	}
	if strings.Count(body, `hx-target="#app-shell"`) != 3 || strings.Count(body, `hx-swap="outerHTML settle:0"`) != 3 {
		t.Errorf("each language option must carry hx-target and hx-swap for the shell swap")
	}
	// settle:0 is load-bearing: with htmx's default settle delay the swapped-in
	// radios are first inserted with the old attributes and the new ones are
	// applied afterwards, which leaves no radio with its checked property set.
	// Do not write settle:0ms: htmx 4.0.0 keeps it as the string "0ms", which is
	// truthy, so attribute settling stays on and the bug comes back.
	if strings.Count(body, `settle:0`) != 3 {
		t.Errorf("each language option must disable htmx attribute settling")
	}
}
