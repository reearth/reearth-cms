package user

import "strings"

type Theme string

const (
	ThemeDefault Theme = "default"
	ThemeLight   Theme = "light"
	ThemeDark    Theme = "dark"
)

// ThemeFrom parses a theme case-insensitively; unknown values give ThemeDefault.
func ThemeFrom(s string) Theme {
	switch Theme(strings.ToLower(s)) {
	case ThemeDark:
		return ThemeDark
	case ThemeLight:
		return ThemeLight
	default:
		return ThemeDefault
	}
}
