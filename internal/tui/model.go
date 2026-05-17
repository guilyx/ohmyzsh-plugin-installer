package tui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/guilyx/ohmyzsh-plugin-installer/internal/catalog"
	"github.com/guilyx/ohmyzsh-plugin-installer/internal/check"
	"github.com/guilyx/ohmyzsh-plugin-installer/internal/deps"
	"github.com/guilyx/ohmyzsh-plugin-installer/internal/install"
	"github.com/guilyx/ohmyzsh-plugin-installer/internal/meta"
	"github.com/guilyx/ohmyzsh-plugin-installer/internal/state"
)

type screen int

const (
	screenWelcome screen = iota
	screenChecks
	screenMenu
	screenInstalled
	screenBrowse
	screenBundles
	screenDetail
	screenInstalling
	screenDone
)

type fixMsg struct {
	component string
	err       error
}

type installDoneMsg struct {
	summary install.Summary
}

type Model struct {
	width, height int
	screen        screen
	catalog       *catalog.Catalog
	bundles       *catalog.BundleList
	env           *check.Env
	preflight     []check.Result
	pluginStates  []state.Entry
	cursor        int
	category      string
	categories    []string
	filtered      []state.Entry
	selected      map[string]bool
	search        string
	searching     bool
	detailEntry   *state.Entry
	spinner       spinner.Model
	lastSummary   install.Summary
	useSudo       bool
	fixing        string
	installedOnly bool
}

func New(cat *catalog.Catalog, bundles *catalog.BundleList, env *check.Env) Model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	cats := append([]string{"all"}, cat.Categories()...)
	m := Model{
		screen:     screenWelcome,
		catalog:    cat,
		bundles:    bundles,
		env:        env,
		preflight:  check.RunPreflight(env),
		categories: cats,
		category:   "all",
		selected:   make(map[string]bool),
		spinner:    s,
		useSudo:    true,
	}
	m.refreshStates()
	return m
}

func (m *Model) refreshStates() {
	entries, err := state.Scan(m.env, m.catalog)
	if err != nil {
		m.pluginStates = nil
		return
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Status.SortOrder() != entries[j].Status.SortOrder() {
			return entries[i].Status.SortOrder() < entries[j].Status.SortOrder()
		}
		return entries[i].Plugin.DisplayName < entries[j].Plugin.DisplayName
	})
	m.pluginStates = entries
	m.refreshFilter()
}

func (m Model) Init() tea.Cmd {
	return m.spinner.Tick
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		if !m.layout().ok {
			if msg.String() == "ctrl+c" || msg.String() == "q" {
				return m, tea.Quit
			}
			return m, nil
		}
		if m.screen == screenInstalling {
			return m, nil
		}
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "q":
			return m.handleQuit()
		case "enter":
			return m.handleEnter()
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
			m.clampCursorToList()
			return m, nil
		case "down", "j":
			m.cursor++
			m.clampCursorToList()
			return m, nil
		case " ":
			return m.toggleSelect()
		case "/":
			if m.screen == screenBrowse {
				m.searching = true
			}
			return m, nil
		case "backspace":
			if m.searching && len(m.search) > 0 {
				m.search = m.search[:len(m.search)-1]
				m.refreshFilter()
			}
			return m, nil
		case "esc":
			if m.searching {
				m.searching = false
				return m, nil
			}
			return m.goBack()
		case "c":
			if m.screen == screenBrowse {
				m.cycleCategory()
			}
			return m, nil
		case "i":
			if m.screen == screenBrowse {
				m.installedOnly = !m.installedOnly
				m.refreshFilter()
				m.cursor = 0
			}
			return m, nil
		case "t":
			ToggleTheme()
			return m, nil
		default:
			if m.searching && len(msg.Runes) > 0 {
				m.search += string(msg.Runes)
				m.refreshFilter()
			}
		}

	case fixMsg:
		m.fixing = ""
		if msg.err != nil {
			m.preflight = append(m.preflight, check.Result{
				Name:    msg.component,
				Status:  check.StatusWarn,
				Message: "fix failed: " + msg.err.Error(),
			})
		} else {
			m.env = check.DetectEnv()
			m.preflight = check.RunPreflight(m.env)
			m.refreshStates()
		}
		return m, nil

	case installDoneMsg:
		m.env = check.DetectEnv()
		m.lastSummary = msg.summary
		m.refreshStates()
		m.screen = screenDone
		m.cursor = 0
		return m, nil
	}

	if m.screen == screenInstalling {
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}

	var cmd tea.Cmd
	m.spinner, cmd = m.spinner.Update(msg)
	return m, cmd
}

func (m Model) handleQuit() (tea.Model, tea.Cmd) {
	switch m.screen {
	case screenWelcome, screenMenu:
		return m, tea.Quit
	default:
		return m.goBack()
	}
}

func (m Model) goBack() (tea.Model, tea.Cmd) {
	m.searching = false
	switch m.screen {
	case screenWelcome, screenMenu:
		return m, tea.Quit
	case screenChecks:
		m.screen = screenWelcome
	case screenInstalled, screenBrowse, screenBundles:
		m.screen = screenMenu
	case screenDetail:
		m.screen = screenBrowse
	case screenDone:
		m.screen = screenMenu
		m.selected = make(map[string]bool)
	default:
		m.screen = screenMenu
	}
	m.cursor = 0
	return m, nil
}

func (m *Model) refreshInstalledFilter() {
	m.filtered = state.FilterByStatus(m.pluginStates,
		state.StatusActive,
		state.StatusEnabledMissing,
		state.StatusInstalledUnused,
		state.StatusStandalone,
	)
	if m.cursor >= len(m.filtered) && len(m.filtered) > 0 {
		m.cursor = len(m.filtered) - 1
	}
}

func (m *Model) refreshFilter() {
	var base []state.Entry
	for _, e := range m.pluginStates {
		if m.installedOnly && !e.IsManaged() {
			continue
		}
		if m.category != "" && m.category != "all" && e.Plugin.Category != m.category {
			continue
		}
		if m.search != "" {
			hay := strings.ToLower(e.Plugin.ID + " " + e.Plugin.DisplayName + " " + e.Plugin.Description)
			if !strings.Contains(hay, strings.ToLower(m.search)) {
				continue
			}
		}
		base = append(base, e)
	}
	m.filtered = base
	if m.cursor >= len(m.filtered) && len(m.filtered) > 0 {
		m.cursor = len(m.filtered) - 1
	}
}

func (m Model) handleEnter() (tea.Model, tea.Cmd) {
	switch m.screen {
	case screenWelcome:
		m.screen = screenChecks
		m.cursor = 0
		return m, nil
	case screenChecks:
		if m.cursor < len(m.preflight) {
			r := m.preflight[m.cursor]
			if r.Status == check.StatusMissing {
				return m, m.runFix(r.Name)
			}
		}
		if !check.HasMissingRequired(m.preflight) {
			m.screen = screenMenu
			m.cursor = 0
		}
		return m, nil
	case screenMenu:
		switch m.cursor {
		case 0:
			m.screen = screenInstalled
			m.cursor = 0
			m.refreshInstalledFilter()
		case 1:
			m.screen = screenBrowse
			m.installedOnly = false
			m.cursor = 0
			m.refreshFilter()
		case 2:
			m.screen = screenBundles
			m.cursor = 0
		case 3:
			if len(m.selected) > 0 {
				return m.startInstall()
			}
		case 4:
			return m, tea.Quit
		}
		return m, nil
	case screenInstalled, screenBrowse:
		if m.cursor < len(m.filtered) {
			e := m.filtered[m.cursor]
			m.detailEntry = &e
			m.screen = screenDetail
		}
		return m, nil
	case screenBundles:
		if m.cursor < len(m.bundles.Bundles) {
			b := m.bundles.Bundles[m.cursor]
			m.selected = make(map[string]bool)
			for _, id := range b.Plugins {
				m.selected[id] = true
			}
			return m.startInstall()
		}
		return m, nil
	case screenDetail:
		if m.detailEntry != nil {
			m.selected = map[string]bool{m.detailEntry.Plugin.ID: true}
			return m.startInstall()
		}
		return m, nil
	case screenDone:
		m.screen = screenMenu
		m.cursor = 0
		m.selected = make(map[string]bool)
		return m, nil
	}
	return m, nil
}

func (m Model) toggleSelect() (tea.Model, tea.Cmd) {
	if m.screen != screenBrowse && m.screen != screenInstalled {
		return m, nil
	}
	if m.cursor >= len(m.filtered) {
		return m, nil
	}
	id := m.filtered[m.cursor].Plugin.ID
	if m.selected[id] {
		delete(m.selected, id)
	} else {
		m.selected[id] = true
	}
	return m, nil
}

func (m Model) runFix(component string) tea.Cmd {
	m.fixing = component
	pm := deps.DetectPackageManager()
	opts := deps.DefaultInstallOpts(m.useSudo)
	return func() tea.Msg {
		err := install.InstallRemediation(component, pm, opts)
		return fixMsg{component: component, err: err}
	}
}

func (m Model) startInstall() (tea.Model, tea.Cmd) {
	var ids []string
	for id := range m.selected {
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return m, nil
	}
	plugins, err := m.catalog.ResolveIDs(ids)
	if err != nil {
		m.lastSummary = install.Summary{HadFailures: true}
		m.lastSummary.Steps = []install.StepResult{{
			Action: "error", Message: err.Error(), Err: err,
		}}
		m.screen = screenDone
		return m, nil
	}
	if conflicts := catalog.CheckConflicts(plugins); len(conflicts) > 0 {
		m.lastSummary = install.Summary{HadFailures: true}
		m.lastSummary.Steps = []install.StepResult{{
			Action: "error", Message: strings.Join(conflicts, "; "),
			Err:    fmt.Errorf("%s", strings.Join(conflicts, "; ")),
		}}
		m.screen = screenDone
		return m, nil
	}
	m.screen = screenInstalling
	return m, func() tea.Msg {
		summary, _ := install.Run(plugins, install.Options{
			Env:             m.env,
			UseSudo:         m.useSudo,
			ExplicitSudo:    m.useSudo,
			ContinueOnError: true,
		})
		return installDoneMsg{summary: summary}
	}
}

func (m Model) View() string {
	lay := m.layout()
	if !lay.ok {
		return appStyle.Width(lay.width).Height(lay.height).Render(viewTooSmall(lay))
	}

	switch m.screen {
	case screenWelcome:
		return m.renderFrameStatic("", m.viewWelcomeBody())
	case screenInstalling:
		body := lipgloss.JoinVertical(lipgloss.Left,
			"",
			m.spinner.View(),
			dimStyle.Render("  Working…"),
		)
		return m.renderFrameStatic(titleStyle.Render("Installing"), body)
	case screenDetail:
		return m.renderFrameStatic("", m.viewDetailBody())
	default:
		title, lines, titleRows := m.viewListContent()
		return m.renderFrame(title, lines, titleRows)
	}
}

func (m *Model) clampCursorToList() {
	n := m.listLen()
	m.cursor = clampCursor(m.cursor, n)
}

func (m Model) listLen() int {
	switch m.screen {
	case screenChecks:
		return len(m.preflight)
	case screenMenu:
		return 5
	case screenBundles:
		return len(m.bundles.Bundles)
	case screenInstalled, screenBrowse:
		return len(m.filtered)
	case screenDone:
		_, lines, _ := m.linesDone()
		return len(lines)
	default:
		return 0
	}
}

func (m Model) footerHelp() string {
	var base string
	switch m.screen {
	case screenWelcome:
		base = "enter continue · q quit"
	case screenChecks:
		base = "↑/↓ · enter fix/continue · esc back · q quit"
	case screenMenu:
		base = "↑/↓ · enter · q quit"
	case screenInstalled:
		base = "↑/↓ · space select · enter details · esc menu"
	case screenBrowse:
		base = "↑/↓ · space · / search · c category · i installed · enter · esc menu"
	case screenBundles:
		base = "enter install bundle · esc menu"
	case screenDetail:
		base = "enter install · esc back"
	case screenDone:
		base = "enter main menu · esc menu · q quit"
	default:
		base = "esc back · q quit"
	}
	return base + " · " + themeHint()
}

func (m Model) viewWelcomeBody() string {
	lay := m.layout()
	center := lipgloss.Place(lay.contentW, lay.contentH-2, lipgloss.Center, lipgloss.Center,
		lipgloss.JoinVertical(lipgloss.Center,
			subtitleStyle.Render("Welcome to your plugin workshop"),
			"",
			dimStyle.Render("Discover, install, and manage Oh My Zsh plugins"),
			dimStyle.Render("with safe .zshrc backups."),
			"",
			infoStyle.Render("→ Press Enter to run preflight checks"),
		),
	)
	return center
}

func (m Model) viewListContent() (title string, lines []string, titleRows int) {
	switch m.screen {
	case screenChecks:
		return m.linesChecks()
	case screenMenu:
		return m.linesMenu()
	case screenInstalled:
		return m.linesInstalled()
	case screenBrowse:
		return m.linesBrowse()
	case screenBundles:
		return m.linesBundles()
	case screenDone:
		return m.linesDone()
	default:
		return "", nil, 0
	}
}

func (m Model) linesChecks() (string, []string, int) {
	title := titleStyle.Render("Preflight")
	var lines []string
	lay := m.layout()
	msgW := lay.contentW - 24
	if msgW < 20 {
		msgW = 20
	}
	for i, r := range m.preflight {
		style := normalStyle
		if i == m.cursor {
			style = selectedStyle
		}
		status := okStyle.Render("ok")
		switch r.Status {
		case check.StatusMissing:
			status = failStyle.Render("fail")
		case check.StatusWarn:
			status = warnStyle.Render("warn")
		}
		line := fmt.Sprintf("%-16s %s  %s", r.Name, status, truncate(r.Message, msgW))
		if r.Status == check.StatusMissing {
			line += dimStyle.Render("  ↵ install")
		}
		lines = append(lines, style.Render(line))
	}
	if m.fixing != "" {
		lines = append(lines, "", m.spinner.View()+"  installing "+m.fixing+"…")
	}
	if !check.HasMissingRequired(m.preflight) {
		lines = append(lines, "", okStyle.Render("Ready.")+"  "+dimStyle.Render("Press Enter for the main menu."))
	}
	return title, lines, 2
}

func (m Model) linesMenu() (string, []string, int) {
	managed := 0
	for _, e := range m.pluginStates {
		if e.IsManaged() {
			managed++
		}
	}
	items := []string{
		fmt.Sprintf("My plugins (%d on disk or in .zshrc)", managed),
		"Browse catalog",
		"Install a bundle",
		fmt.Sprintf("Install selected (%d)", len(m.selected)),
		"Quit",
	}
	title := titleStyle.Render("Main menu")
	var lines []string
	for i, item := range items {
		style := normalStyle
		prefix := "  "
		if i == m.cursor {
			style = selectedStyle
			prefix = "▸ "
		}
		lines = append(lines, style.Render(prefix+item))
	}
	return title, lines, 2
}

func (m Model) linesInstalled() (string, []string, int) {
	title := titleStyle.Render("My plugins") + subtitleStyle.Render("  · grouped by status")
	entries := state.FilterByStatus(m.pluginStates,
		state.StatusActive,
		state.StatusEnabledMissing,
		state.StatusInstalledUnused,
		state.StatusStandalone,
	)
	return title, m.formatEntryLines(entries, true), 2
}

func (m Model) linesBrowse() (string, []string, int) {
	searchHint := ""
	if m.searching {
		searchHint = "  search: " + m.search + "_"
	}
	filterHint := ""
	if m.installedOnly {
		filterHint = "  [installed only]"
	}
	title := titleStyle.Render("Catalog") + subtitleStyle.Render("  · "+m.category+filterHint+searchHint)
	return title, m.formatEntryLines(m.filtered, false), 2
}

func (m Model) formatEntryLines(entries []state.Entry, grouped bool) []string {
	if len(entries) == 0 {
		return []string{dimStyle.Render("No plugins in this view.")}
	}
	lay := m.layout()
	detailW := lay.contentW - 6
	var lines []string
	lastStatus := state.Status("")
	for i, e := range entries {
		if grouped && e.Status != lastStatus {
			lines = append(lines, dimStyle.Render("── "+e.Status.Label()+" ──"))
			lastStatus = e.Status
		}
		style := normalStyle
		if i == m.cursor {
			style = selectedStyle
		}
		mark := " "
		if m.selected[e.Plugin.ID] {
			mark = "◉"
		}
		badge := statusBadge(e.Status.Label())
		line := fmt.Sprintf("%s %s  %s", mark, badge, e.Plugin.DisplayName)
		lines = append(lines, style.Render(line))
		if i == m.cursor {
			lines = append(lines, dimStyle.Render("   "+truncate(e.Detail, detailW)))
		}
	}
	return lines
}

func (m Model) linesBundles() (string, []string, int) {
	title := titleStyle.Render("Bundles")
	lay := m.layout()
	descW := lay.contentW - 20
	if descW < 16 {
		descW = 16
	}
	var lines []string
	for i, bundle := range m.bundles.Bundles {
		style := normalStyle
		if i == m.cursor {
			style = selectedStyle
		}
		line := fmt.Sprintf("%s — %s (%d plugins)",
			bundle.DisplayName, truncate(bundle.Description, descW), len(bundle.Plugins))
		lines = append(lines, style.Render(line))
	}
	return title, lines, 2
}

func (m Model) viewDetailBody() string {
	if m.detailEntry == nil {
		return dimStyle.Render("No plugin selected.")
	}
	e := *m.detailEntry
	p := e.Plugin
	lay := m.layout()
	body := fmt.Sprintf(
		"%s\n\n%s\n\nStatus: %s\n%s\n\nOMZ name: %s\nInstall: %s%s%s\n\n%s",
		p.DisplayName,
		p.Description,
		statusBadge(e.Status.Label()),
		e.Detail,
		p.Name,
		p.Install.Kind,
		formatDocs(p.Docs),
		formatNotes(p.Notes, p.Conflicts),
		dimStyle.Render("↵ install · esc back"),
	)
	return lipgloss.Place(lay.contentW, lay.contentH-2, lipgloss.Left, lipgloss.Top,
		borderStyle.Width(lay.contentW - 2).Render(body),
	)
}

func (m Model) linesDone() (string, []string, int) {
	title := titleStyle.Render("Install summary")
	var lines []string
	s := m.lastSummary
	if s.HadFailures {
		lines = append(lines, warnStyle.Render("Finished with errors"))
		lines = append(lines, dimStyle.Render(fmt.Sprintf("%d succeeded · %d failed — retry from the main menu",
			s.SuccessCount, s.FailedCount)))
	} else {
		lines = append(lines, okStyle.Render("All steps completed"))
	}
	lines = append(lines, "")
	lay := m.layout()
	msgW := lay.contentW - 36
	if msgW < 16 {
		msgW = 16
	}
	for _, r := range s.Steps {
		st := okStyle.Render("ok")
		if r.Err != nil {
			st = failStyle.Render("fail")
		}
		lines = append(lines, fmt.Sprintf("%s  %-12s %-20s %s", st, r.Action, r.PluginID, truncate(r.Message, msgW)))
	}
	lines = append(lines, "",
		dimStyle.Render("Reload: source "+m.env.ZshrcPath),
		issueLinkStyle.Render("Report: "+meta.IssuesURL),
		dimStyle.Render("↵ return to main menu"),
	)
	return title, lines, 2
}

func formatDocs(docs []string) string {
	if len(docs) == 0 {
		return ""
	}
	var s strings.Builder
	s.WriteString("\n\nDocs:\n")
	for _, d := range docs {
		s.WriteString("  " + d + "\n")
	}
	return s.String()
}

func formatNotes(notes string, conflicts []string) string {
	var s strings.Builder
	if notes != "" {
		s.WriteString("\nNote: " + notes)
	}
	if len(conflicts) > 0 {
		s.WriteString("\nConflicts: " + strings.Join(conflicts, ", "))
	}
	return s.String()
}

func truncate(s string, n int) string {
	if n <= 3 || len(s) <= n {
		return s
	}
	return s[:n-3] + "..."
}

func (m *Model) cycleCategory() {
	for i, c := range m.categories {
		if c == m.category {
			m.category = m.categories[(i+1)%len(m.categories)]
			break
		}
	}
	m.refreshFilter()
	m.cursor = 0
}

func Run(cat *catalog.Catalog, bundles *catalog.BundleList, env *check.Env) error {
	m := New(cat, bundles, env)
	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err := p.Run()
	return err
}
