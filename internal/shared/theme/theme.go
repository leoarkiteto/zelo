// Package theme holds the interface colour-scheme preference (light, dark or
// system). The choice lives in a browser cookie and travels in the request
// context.
package theme

import "context"

// Theme is a colour-scheme preference.
type Theme string

const (
	Light  Theme = "light"
	Dark   Theme = "dark"
	System Theme = "system"
)

// CookieName is the cookie that stores the preference in the browser.
const CookieName = "zelo_theme"

// Valid reports whether t is one of the supported themes.
func (t Theme) Valid() bool {
	return t == Light || t == Dark || t == System
}

// Resolve maps a raw string to a Theme; empty or invalid values give System.
func Resolve(s string) Theme {
	if t := Theme(s); t.Valid() {
		return t
	}
	return System
}

type ctxKey struct{}

// WithTheme stores t in ctx.
func WithTheme(ctx context.Context, t Theme) context.Context {
	return context.WithValue(ctx, ctxKey{}, t)
}

// From returns the theme in ctx, or System when unset or invalid.
func From(ctx context.Context) Theme {
	if t, ok := ctx.Value(ctxKey{}).(Theme); ok && t.Valid() {
		return t
	}
	return System
}
