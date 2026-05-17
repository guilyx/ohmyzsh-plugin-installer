package tui

import "github.com/charmbracelet/lipgloss"

// ThemeName is the active color scheme.
type ThemeName string

const (
	ThemeDark  ThemeName = "dark"
	ThemeLight ThemeName = "light"
)

type palette struct {
	bg, surface, border, text, muted       lipgloss.Color
	accent, accent2                        lipgloss.Color
	ok, warn, err, info                    lipgloss.Color
	selectedFG, selectedBG                 lipgloss.Color
}

var (
	activeTheme ThemeName = ThemeDark
	active      palette

	appStyle, titleStyle, subtitleStyle lipgloss.Style
	okStyle, failStyle, warnStyle, infoStyle lipgloss.Style
	selectedStyle, normalStyle, dimStyle, helpStyle lipgloss.Style
	borderStyle lipgloss.Style
	statusActiveStyle, statusWarnStyle, statusDimStyle, statusInfoStyle lipgloss.Style
	issueLinkStyle lipgloss.Style
)

func init() {
	applyTheme(ThemeDark)
}

var palettes = map[ThemeName]palette{
	ThemeDark: {
		bg: lipgloss.Color("235"), surface: lipgloss.Color("237"), border: lipgloss.Color("240"),
		text: lipgloss.Color("252"), muted: lipgloss.Color("245"),
		accent: lipgloss.Color("208"), accent2: lipgloss.Color("214"),
		ok: lipgloss.Color("78"), warn: lipgloss.Color("221"), err: lipgloss.Color("203"), info: lipgloss.Color("117"),
		selectedFG: lipgloss.Color("252"), selectedBG: lipgloss.Color("208"),
	},
	ThemeLight: {
		bg: lipgloss.Color("255"), surface: lipgloss.Color("254"), border: lipgloss.Color("250"),
		text: lipgloss.Color("235"), muted: lipgloss.Color("243"),
		accent: lipgloss.Color("166"), accent2: lipgloss.Color("172"),
		ok: lipgloss.Color("28"), warn: lipgloss.Color("172"), err: lipgloss.Color("160"), info: lipgloss.Color("25"),
		selectedFG: lipgloss.Color("255"), selectedBG: lipgloss.Color("166"),
	},
}

func applyTheme(name ThemeName) {
	p, ok := palettes[name]
	if !ok {
		name = ThemeDark
		p = palettes[ThemeDark]
	}
	activeTheme = name
	active = p

	appStyle = lipgloss.NewStyle().Background(p.bg).Foreground(p.text)
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(p.accent).MarginBottom(0)
	subtitleStyle = lipgloss.NewStyle().Foreground(p.muted)
	okStyle = lipgloss.NewStyle().Foreground(p.ok).Bold(true)
	failStyle = lipgloss.NewStyle().Foreground(p.err).Bold(true)
	warnStyle = lipgloss.NewStyle().Foreground(p.warn).Bold(true)
	infoStyle = lipgloss.NewStyle().Foreground(p.info)
	selectedStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(p.selectedFG).
		Background(p.selectedBG).
		PaddingLeft(1).PaddingRight(1)
	normalStyle = lipgloss.NewStyle().Foreground(p.text).PaddingLeft(1).PaddingRight(1)
	dimStyle = lipgloss.NewStyle().Foreground(p.muted)
	helpStyle = lipgloss.NewStyle().Foreground(p.muted).MarginTop(1)
	borderStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(p.border).
		Background(p.surface).
		Padding(0, 1)
	statusActiveStyle = lipgloss.NewStyle().Foreground(p.ok).Bold(true)
	statusWarnStyle = lipgloss.NewStyle().Foreground(p.warn)
	statusDimStyle = lipgloss.NewStyle().Foreground(p.muted)
	statusInfoStyle = lipgloss.NewStyle().Foreground(p.info)
	issueLinkStyle = lipgloss.NewStyle().Foreground(p.accent2).Underline(true)
}

// ToggleTheme switches dark ↔ light and returns the new theme name.
func ToggleTheme() ThemeName {
	if activeTheme == ThemeDark {
		applyTheme(ThemeLight)
	} else {
		applyTheme(ThemeDark)
	}
	return activeTheme
}

// CurrentTheme returns the active theme name.
func CurrentTheme() ThemeName {
	return activeTheme
}

// themeHint returns a short label for the footer.
func themeHint() string {
	return "t theme (" + string(activeTheme) + ")"
}
