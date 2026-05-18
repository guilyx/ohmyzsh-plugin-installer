package tui

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/guilyx/ohmyzsh-plugin-installer/internal/meta"
)

func renderHeader(width int) string {
	logo := lipgloss.NewStyle().
		Foreground(active.accent).
		Bold(true).
		Render(` omzpi `)

	badge := lipgloss.NewStyle().
		Foreground(active.muted).
		Background(active.surface).
		Padding(0, 1).
		Render("v" + meta.Version)

	themeBadge := lipgloss.NewStyle().
		Foreground(active.muted).
		Background(active.bg).
		Padding(0, 1).
		Render(string(activeTheme))

	tagline := lipgloss.NewStyle().
		Foreground(active.muted).
		Italic(true).
		Render(meta.Tagline)

	sep := width - padH
	if sep < 20 {
		sep = 20
	}
	line := lipgloss.NewStyle().
		Foreground(active.border).
		Render(repeatChar("─", sep))

	return lipgloss.JoinVertical(lipgloss.Left,
		lipgloss.JoinHorizontal(lipgloss.Left, logo, badge, themeBadge)+"  "+tagline,
		line,
	)
}

func repeatChar(s string, n int) string {
	if n <= 0 {
		return ""
	}
	out := make([]byte, 0, len(s)*n)
	for i := 0; i < n; i++ {
		out = append(out, s...)
	}
	return string(out)
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
