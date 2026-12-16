package theme

import (
	"context"
	"testing"
)

func TestValid(t *testing.T) {
	for _, th := range []Theme{Light, Dark, System} {
		if !th.Valid() {
			t.Errorf("%q should be valid", th)
		}
	}
	for _, th := range []Theme{"", "LIGHT", "auto", "dark "} {
		if th.Valid() {
			t.Errorf("%q should be invalid", th)
		}
	}
}

func TestResolve(t *testing.T) {
	cases := map[string]Theme{
		"light": Light, "dark": Dark, "system": System,
		"": System, "bogus": System, "Dark": System, "<script>": System,
	}
	for in, want := range cases {
		if got := Resolve(in); got != want {
			t.Errorf("Resolve(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestContext(t *testing.T) {
	if got := From(context.Background()); got != System {
		t.Errorf("unset From = %q, want system", got)
	}
	if got := From(WithTheme(context.Background(), Dark)); got != Dark {
		t.Errorf("From = %q, want dark", got)
	}
	if got := From(WithTheme(context.Background(), Theme("evil"))); got != System {
		t.Errorf("invalid From = %q, want system", got)
	}
}

func TestCookieName(t *testing.T) {
	if CookieName != "zelo_theme" {
		t.Errorf("CookieName = %q", CookieName)
	}
}
