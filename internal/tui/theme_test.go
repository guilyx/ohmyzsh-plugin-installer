package tui

import "testing"

func TestToggleTheme(t *testing.T) {
	applyTheme(ThemeDark)
	if CurrentTheme() != ThemeDark {
		t.Fatalf("expected dark, got %s", CurrentTheme())
	}
	if ToggleTheme() != ThemeLight {
		t.Fatal("toggle should yield light")
	}
	if ToggleTheme() != ThemeDark {
		t.Fatal("toggle should yield dark")
	}
}
