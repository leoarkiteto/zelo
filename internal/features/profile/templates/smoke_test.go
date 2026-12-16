package templates

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	organisms "github.com/leoarkiteto/zelo/internal/shared/templates/organisms"

	"github.com/leoarkiteto/zelo/internal/shared/i18n"
	"github.com/leoarkiteto/zelo/internal/shared/theme"
)

func renderToString(t *testing.T, c templ.Component) string {
	t.Helper()
	var buf bytes.Buffer
	if err := c.Render(context.Background(), &buf); err != nil {
		t.Fatalf("render: %v", err)
	}
	return buf.String()
}

func shell(locale i18n.Language) *organisms.ShellData {
	return &organisms.ShellData{
		User:   &organisms.UserView{Email: "syndic@example.com", Initial: "S"},
		Nav:    []organisms.NavItem{{Label: "Painel", Path: "/", Active: true}},
		CSRF:   "token",
		Locale: locale,
	}
}

func TestProfilePageRendersBothLanguageOptions(t *testing.T) {
	html := renderToString(t, ProfilePage(ProfilePageData{
		Shell:           shell(i18n.LanguageEN),
		CurrentLanguage: i18n.LanguageEN,
	}))
	for _, want := range []string{"🇺🇸", "🇧🇷", "🇵🇹", "English", "Português (BR)", "Português (PT)", `name="language"`, `value="en"`, `value="pt-br"`, `value="pt-pt"`} {
		if !strings.Contains(html, want) {
			t.Errorf("profile page is missing %q", want)
		}
	}
}

func TestProfilePageMarksPTPTSelected(t *testing.T) {
	html := renderToString(t, ProfilePage(ProfilePageData{
		Shell:           shell(i18n.LanguagePTPT),
		CurrentLanguage: i18n.LanguagePTPT,
	}))
	if !strings.Contains(html, `value="pt-pt" checked`) {
		t.Errorf("pt-pt option is not marked selected")
	}
	if strings.Contains(html, `value="en" checked`) || strings.Contains(html, `value="pt-br" checked`) {
		t.Errorf("other options are checked while pt-pt is current")
	}
}

func TestProfilePageMarksCurrentLanguageSelected(t *testing.T) {
	html := renderToString(t, ProfilePage(ProfilePageData{
		Shell:           shell(i18n.LanguagePTBR),
		CurrentLanguage: i18n.LanguagePTBR,
	}))
	if !strings.Contains(html, `value="pt-br" checked`) {
		t.Errorf("current language option is not marked selected")
	}
}

func TestProfilePageRendersAppearanceSection(t *testing.T) {
	ctx := theme.WithTheme(context.Background(), theme.Dark)
	var buf bytes.Buffer
	err := ProfilePage(ProfilePageData{
		Shell:           shell(i18n.LanguageEN),
		CurrentLanguage: i18n.LanguageEN,
	}).Render(ctx, &buf)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	html := buf.String()
	for _, want := range []string{
		"Appearance", `method="POST"`, `action="/profile/theme"`, `name="csrf_token"`,
		`name="theme" value="light" aria-pressed="false"`,
		`name="theme" value="dark" aria-pressed="true"`,
		`name="theme" value="system" aria-pressed="false"`,
		"Light", "Dark", "System",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("profile page is missing %q", want)
		}
	}
	if strings.Count(html, `aria-pressed="true"`) != 1 {
		t.Errorf("exactly one theme button must be pressed")
	}
	// The form is a plain POST: no htmx on it.
	start := strings.Index(html, `action="/profile/theme"`)
	end := strings.Index(html[start:], "</form>")
	if strings.Contains(html[start:start+end], "hx-") {
		t.Errorf("theme form must not use htmx")
	}
}

func TestProfilePageAppearanceDefaultsToSystem(t *testing.T) {
	html := renderToString(t, ProfilePage(ProfilePageData{
		Shell:           shell(i18n.LanguageEN),
		CurrentLanguage: i18n.LanguageEN,
	}))
	if !strings.Contains(html, `name="theme" value="system" aria-pressed="true"`) {
		t.Errorf("system must be pressed when no theme is in the context")
	}
}
