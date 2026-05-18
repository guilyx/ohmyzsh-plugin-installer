package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	"github.com/charmbracelet/lipgloss"
)

// Minimum terminal size (columns × rows).
const (
	MinWidth  = 68
	MinHeight = 18
)

const (
	headerRows = 4
	footerRows = 2
	padH       = 2 // horizontal content inset
)

type layoutInfo struct {
	width, height int
	ok            bool
	contentW      int
	contentH      int
}

func (m Model) layout() layoutInfo {
	w, h := m.width, m.height
	if w <= 0 {
		w = 80
	}
	if h <= 0 {
		h = 24
	}
	cw := w - padH
	if cw < 20 {
		cw = 20
	}
	ch := h - headerRows - footerRows
	if ch < 4 {
		ch = 4
	}
	return layoutInfo{
		width:    w,
		height:   h,
		ok:       w >= MinWidth && h >= MinHeight,
		contentW: cw,
		contentH: ch,
	}
}

func viewTooSmall(lay layoutInfo) string {
	msg := lipgloss.JoinVertical(lipgloss.Center,
		titleStyle.Render("Terminal too small"),
		"",
		subtitleStyle.Render(fmt.Sprintf("Need at least %d×%d · you have %d×%d", MinWidth, MinHeight, lay.width, lay.height)),
		"",
		dimStyle.Render("Resize the window, then continue."),
		"",
		helpStyle.Render("q quit"),
	)
	return lipgloss.Place(lay.width, lay.height, lipgloss.Center, lipgloss.Center, msg)
}

// renderFrame fills the terminal with header, scrollable body, and footer.
func (m Model) renderFrame(title string, bodyLines []string, titleRows int) string {
	lay := m.layout()
	if !lay.ok {
		return appStyle.Width(lay.width).Height(lay.height).Render(viewTooSmall(lay))
	}

	var b strings.Builder
	b.WriteString(renderHeader(lay.width))
	b.WriteString("\n")

	if title != "" {
		b.WriteString(title)
		b.WriteString("\n")
	}

	vpH := lay.contentH - titleRows
	if vpH < 3 {
		vpH = 3
	}
	body := strings.Join(bodyLines, "\n")
	b.WriteString(renderViewport(body, m.cursor, lay.contentW, vpH))
	b.WriteString("\n")

	footer := helpStyle.Width(lay.width).Render(" " + m.footerHelp() + " ")
	b.WriteString(footer)

	inner := b.String()
	return appStyle.Width(lay.width).Height(lay.height).Render(
		lipgloss.Place(lay.width, lay.height, lipgloss.Left, lipgloss.Top, inner),
	)
}

// renderFrameStatic uses the content area without a viewport (welcome, detail, installing).
func (m Model) renderFrameStatic(title string, body string) string {
	lay := m.layout()
	if !lay.ok {
		return appStyle.Width(lay.width).Height(lay.height).Render(viewTooSmall(lay))
	}

	titleBlock := ""
	if title != "" {
		titleBlock = title + "\n"
	}
	avail := lay.contentH - strings.Count(titleBlock, "\n")
	if avail < 4 {
		avail = 4
	}

	body = padLines(body, avail, lay.contentW)
	inner := lipgloss.JoinVertical(lipgloss.Left,
		renderHeader(lay.width),
		"",
		titleBlock+body,
		"",
		helpStyle.Width(lay.width).Render(" "+m.footerHelp()+" "),
	)

	return appStyle.Width(lay.width).Height(lay.height).Render(
		lipgloss.Place(lay.width, lay.height, lipgloss.Left, lipgloss.Top, inner),
	)
}

func renderViewport(content string, cursor, width, height int) string {
	if content == "" {
		content = dimStyle.Render("  (empty)")
	}
	vp := viewport.New(width, height)
	vp.SetContent(content)
	totalLines := len(strings.Split(content, "\n"))
	off := scrollOffset(cursor, height, totalLines)
	vp.SetYOffset(off)
	return vp.View()
}

func scrollOffset(cursor, viewHeight, totalLines int) int {
	if totalLines <= viewHeight {
		return 0
	}
	off := cursor - viewHeight/2
	maxOff := totalLines - viewHeight
	if maxOff < 0 {
		maxOff = 0
	}
	if off < 0 {
		return 0
	}
	if off > maxOff {
		return maxOff
	}
	return off
}

func padLines(body string, rows, width int) string {
	lines := strings.Split(body, "\n")
	for len(lines) < rows {
		lines = append(lines, "")
	}
	if len(lines) > rows {
		lines = lines[:rows]
	}
	for i, ln := range lines {
		if lipgloss.Width(ln) > width {
			lines[i] = truncateANSI(ln, width)
		}
	}
	return strings.Join(lines, "\n")
}

func truncateANSI(s string, max int) string {
	if max <= 3 {
		return "..."
	}
	// Strip ANSI for width measure would be ideal; simple rune truncate for detail text.
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}

func clampCursor(cursor, max int) int {
	if max <= 0 {
		return 0
	}
	if cursor >= max {
		return max - 1
	}
	if cursor < 0 {
		return 0
	}
	return cursor
}
