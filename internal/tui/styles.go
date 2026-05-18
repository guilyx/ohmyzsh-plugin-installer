package tui

func statusBadge(label string) string {
	switch label {
	case "active":
		return statusActiveStyle.Render("● " + label)
	case "enabled · missing files":
		return statusWarnStyle.Render("◐ " + label)
	case "installed · not in .zshrc":
		return statusInfoStyle.Render("○ " + label)
	case "standalone":
		return statusInfoStyle.Render("◆ " + label)
	default:
		return statusDimStyle.Render("· " + label)
	}
}
