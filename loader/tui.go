package main

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type step int

const (
	stepSplash step = iota
	stepFetching
	stepSkills
	stepAgents
	stepConfirm
	stepDone
)

type fetchDoneMsg struct {
	skills  []Skill
	cleanup func()
	err     error
}

// theme holds the colors for the current terminal background.
type theme struct {
	accent   lipgloss.Color
	accentHi lipgloss.Color
	cursorBg lipgloss.Color
	fg       lipgloss.Color
	dim      lipgloss.Color
	border   lipgloss.Color
	good     lipgloss.Color
	bad      lipgloss.Color
}

// makeTheme returns the palette. The whole UI sits on a dark starfield, so the
// colors are tuned for a dark backdrop regardless of the terminal theme.
func makeTheme() theme {
	return theme{
		accent:   "#A78BFA",
		accentHi: "#DDD6FE",
		cursorBg: "#2A2456",
		fg:       "#E5E7EB",
		dim:      "#8B8CA0",
		border:   "#5B4C8A",
		good:     "#34D399",
		bad:      "#F87171",
	}
}

type model struct {
	repo, ref, projectDir string

	skills   []Skill
	skillSel []bool
	agentSel []bool

	step       step
	cursor     int
	splash     *splash
	splashDone bool
	fetching   bool
	fetchErr   error
	cleanupFn  func()
	spinner    spinner.Model
	targets    []installTarget
	results    []installResult

	width, height int
	theme         theme
}

func newModel(repo, ref, projectDir string) model {
	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("#A78BFA"))
	return model{
		repo:       repo,
		ref:        ref,
		projectDir: projectDir,
		agentSel:   []bool{true, true, true},
		step:       stepSplash,
		splash:     newSplash(),
		fetching:   true,
		spinner:    sp,
		theme:      makeTheme(),
	}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, m.fetchCmd, splashTickCmd(), splashContinueCmd())
}

func (m model) fetchCmd() tea.Msg {
	skills, cleanup, err := fetchSkills(m.repo, m.ref)
	return fetchDoneMsg{skills: skills, cleanup: cleanup, err: err}
}

// cleanup runs the temp-dir cleanup exactly once.
func (m *model) cleanup() {
	if m.cleanupFn != nil {
		m.cleanupFn()
		m.cleanupFn = nil
	}
}

// advanceFromSplash leaves the splash for the skills list, or the fetching
// spinner if the skills are not ready yet.
func (m *model) advanceFromSplash() {
	if len(m.skills) > 0 {
		m.step = stepSkills
		m.cursor = 0
	} else {
		m.step = stepFetching
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case splashTickMsg:
		m.splash.step()
		return m, splashTickCmd()

	case splashContinueMsg:
		m.splashDone = true
		if m.step == stepSplash {
			m.advanceFromSplash()
		}
		return m, nil

	case fetchDoneMsg:
		m.fetching = false
		m.cleanupFn = msg.cleanup
		if msg.err != nil {
			m.fetchErr = msg.err
			return m, nil
		}
		m.skills = msg.skills
		m.skillSel = make([]bool, len(msg.skills))
		for i := range m.skillSel {
			m.skillSel[i] = true
		}
		m.cursor = 0
		if m.step != stepSplash || m.splashDone {
			m.step = stepSkills
		}
		return m, nil

	case spinner.TickMsg:
		if m.fetching {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			return m, cmd
		}
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			m.cleanup()
			return m, tea.Quit
		case "q":
			m.cleanup()
			return m, tea.Quit
		}

		switch m.step {
		case stepSplash:
			m.splashDone = true
			m.advanceFromSplash()
			return m, nil
		case stepSkills:
			m = handleListKeys(m, len(m.skills), &m.skillSel, msg)
			if msg.String() == "enter" {
				m.cursor = 0
				m.step = stepAgents
			}
			return m, nil
		case stepAgents:
			m = handleListKeys(m, len(agents), &m.agentSel, msg)
			switch msg.String() {
			case "enter":
				m.cursor = 0
				m.targets = planInstall(m.projectDir, m.skills, m.skillSel, m.agentSel)
				m.step = stepConfirm
			case "esc", "left":
				m.cursor = 0
				m.step = stepSkills
			}
			return m, nil
		case stepConfirm:
			return m.updateConfirm(msg)
		case stepDone:
			m.cleanup()
			return m, tea.Quit
		}
	}
	return m, nil
}

// handleListKeys applies cursor movement and selection toggling for a list of
// n items. The selection slice is mutated through sel.
func handleListKeys(m model, n int, sel *[]bool, msg tea.KeyMsg) model {
	switch msg.String() {
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < n-1 {
			m.cursor++
		}
	case " ":
		(*sel)[m.cursor] = !(*sel)[m.cursor]
	case "a":
		for i := range *sel {
			(*sel)[i] = true
		}
	case "n":
		for i := range *sel {
			(*sel)[i] = false
		}
	}
	return m
}

func (m model) updateConfirm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		m.results = applyInstall(m.projectDir, m.targets)
		m.step = stepDone
	case "up", "k":
		m.cursor = max(0, m.cursor-1)
	case "down", "j":
		if m.cursor+1 < len(m.targets) {
			m.cursor++
		}
	case " ":
		if len(m.targets) > 0 && m.targets[m.cursor].differs() {
			m.targets[m.cursor].replace = !m.targets[m.cursor].replace
		}
	case "esc", "left":
		m.cursor = 0
		m.step = stepAgents
	}
	return m, nil
}

// ---------- rendering ----------

func (m model) View() string {
	w, h := m.width, m.height
	if w <= 0 {
		w = 100
	}
	if h <= 0 {
		h = 30
	}
	m.splash.ensure(w, h)
	sky := m.skyGrid(w, h)

	if m.step == stepSplash {
		drawTitle(sky, w, h)
		drawFooterLines(sky, w, h)
		return renderSky(sky)
	}

	return composite(sky, strings.Split(m.cardView(), "\n"), w, h)
}

// cardView renders the UI as an opaque, centered card.
func (m model) cardView() string {
	inner := m.contentWidth() - 6
	if inner < 12 {
		inner = 12
	}
	header := lipgloss.NewStyle().AlignHorizontal(lipgloss.Center).Width(inner).Render(m.headerView())
	content := m.contentView()
	footer := lipgloss.NewStyle().AlignHorizontal(lipgloss.Center).Width(inner).Render(m.footerView())

	body := lipgloss.JoinVertical(lipgloss.Left, header, "", content, "", footer)
	return lipgloss.NewStyle().
		Background(panel).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(m.theme.border).
		Padding(1, 2).
		Width(m.contentWidth()).
		Render(body)
}

func (m model) headerView() string {
	title := gradientText("billskills", m.theme.accent, m.theme.accentHi)
	sub := lipgloss.NewStyle().Foreground(m.theme.dim).Italic(true).
		Render("load shared skills into your agents")
	return lipgloss.JoinVertical(lipgloss.Center, title, sub)
}

func (m model) footerView() string {
	var hint string
	switch m.step {
	case stepSkills, stepAgents:
		hint = "↑/↓ move   space toggle   a all   n none   enter continue   q quit"
	case stepConfirm:
		hint = "↑/↓ review   space keep/replace   enter apply   esc back"
	case stepDone:
		hint = "any key quit"
	default:
		hint = "q quit"
	}
	return lipgloss.NewStyle().
		Foreground(m.theme.dim).
		Render(hint)
}

func (m model) contentView() string {
	switch m.step {
	case stepFetching:
		return m.fetchingView()
	case stepSkills:
		return m.skillsView()
	case stepAgents:
		return m.agentsView()
	case stepConfirm:
		return m.confirmView()
	case stepDone:
		return m.doneView()
	}
	return ""
}

func (m model) contentWidth() int {
	w := m.width
	if w <= 0 {
		w = 100
	}
	if w > 100 {
		w = 100
	}
	return w - 4
}

func (m model) fetchingView() string {
	if m.fetchErr != nil {
		return lipgloss.JoinVertical(lipgloss.Left,
			lipgloss.NewStyle().Foreground(m.theme.bad).Bold(true).Render("✗ failed to fetch skills"),
			"",
			lipgloss.NewStyle().Foreground(m.theme.dim).Render(m.fetchErr.Error()),
		)
	}
	line := lipgloss.JoinHorizontal(lipgloss.Center,
		m.spinner.View(),
		lipgloss.NewStyle().Foreground(m.theme.fg).Render("  Fetching skills from "+m.repo+"@"+m.ref+"…"),
	)
	return line
}

type row struct {
	title string
	desc  string
	sel   bool
}

func (m model) listView(title string, rows []row) string {
	inner := m.contentWidth() - 6
	if inner < 12 {
		inner = 12
	}

	// Fit the name column to the longest name so descriptions get the room.
	titleCol := 4
	for _, r := range rows {
		if w := lipgloss.Width(r.title); w > titleCol {
			titleCol = w
		}
	}
	titleCol++
	if titleCol > 16 {
		titleCol = 16
	}
	// Two-cell leading marker + "◉ " + name column + "  " separator.
	descWidth := inner - titleCol - 6
	if descWidth < 8 {
		descWidth = 8
	}

	lines := make([]string, 0, len(rows))
	for i, r := range rows {
		mark := "○"
		markColor := m.theme.dim
		if r.sel {
			mark = "◉"
			markColor = m.theme.accent
		}

		nameStyle := lipgloss.NewStyle().Foreground(m.theme.fg)
		if r.sel {
			nameStyle = nameStyle.Bold(true)
		}

		line := lipgloss.JoinHorizontal(lipgloss.Left,
			lipgloss.NewStyle().Foreground(markColor).Render(mark),
			" ",
			nameStyle.Width(titleCol).Render(r.title),
			"  ",
			lipgloss.NewStyle().Foreground(m.theme.dim).Italic(true).Render(truncate(r.desc, descWidth)),
		)

		// A two-cell leading marker keeps the text column aligned.
		if i == m.cursor {
			line = "❯ " + line
			line = lipgloss.NewStyle().
				Background(m.theme.cursorBg).
				Width(inner).
				Render(line)
		} else {
			line = "  " + line
		}
		lines = append(lines, line)
	}

	head := lipgloss.NewStyle().Foreground(m.theme.accent).Bold(true).Render(title)
	return lipgloss.JoinVertical(lipgloss.Left, head, "", strings.Join(lines, "\n"))
}

// truncate shortens s to at most max cells, ending in an ellipsis when cut.
func truncate(s string, max int) string {
	if lipgloss.Width(s) <= max {
		return s
	}
	runes := []rune(s)
	w := 0
	i := 0
	for ; i < len(runes); i++ {
		cw := lipgloss.Width(string(runes[i]))
		if w+cw > max-1 { // leave a cell for the ellipsis
			break
		}
		w += cw
	}
	return string(runes[:i]) + "…"
}

func (m model) skillsView() string {
	rows := make([]row, len(m.skills))
	for i, s := range m.skills {
		rows[i] = row{title: s.Name, desc: s.Description, sel: m.skillSel[i]}
	}
	return m.listView("Select skills", rows)
}

func (m model) agentsView() string {
	rows := make([]row, len(agents))
	for i, a := range agents {
		rows[i] = row{title: a.Name, desc: a.Hint, sel: m.agentSel[i]}
	}
	return m.listView("Select agents", rows)
}

func (m model) confirmView() string {
	lines := []string{"Review installation in " + m.projectDir}
	if len(m.targets) == 0 {
		return strings.Join(append(lines, "Nothing selected."), "\n")
	}
	// Keep the focused destination visible when there are many skills.
	visible := max(1, m.height-14)
	start := max(0, m.cursor-visible+1)
	end := min(start+visible, len(m.targets))
	for i := start; i < end; i++ {
		t := m.targets[i]
		var action string
		switch {
		case t.err != nil:
			action = "skip (" + t.err.Error() + ")"
		case t.current == nil:
			action = "install new"
		case !t.differs():
			action = "up to date"
		case t.replace:
			action = "changed · replace entire skill"
		default:
			action = "changed · keep local copy"
		}
		cursor := "  "
		if i == m.cursor {
			cursor = "❯ "
		}
		lines = append(lines, cursor+filepath.Join(t.dir, t.skill.Name)+"  "+action)
	}
	if end-start < len(m.targets) {
		lines = append(lines, fmt.Sprintf("%d–%d of %d", start+1, end, len(m.targets)))
	}
	if m.targets[m.cursor].differs() {
		lines = append(lines, "Replacing also removes local-only files.")
	}
	return strings.Join(lines, "\n")
}

func (m model) doneView() string {
	var lines []string
	for _, r := range m.results {
		if r.Err != nil {
			lines = append(lines,
				lipgloss.NewStyle().Foreground(m.theme.bad).Render("✗ "+r.Skill+" → "+r.Dir+" — "+r.Err.Error()))
			continue
		}
		action := r.Action
		if r.Files > 0 {
			action += " (" + strconv.Itoa(r.Files) + " files)"
		}
		lines = append(lines, lipgloss.NewStyle().Foreground(m.theme.good).Render("✓ "+r.Skill+" → "+r.Dir+" · "+action))
	}

	head := lipgloss.NewStyle().Foreground(m.theme.good).Bold(true).Render("Done")
	tip := lipgloss.NewStyle().Foreground(m.theme.dim).Italic(true).
		Render("Now try a skill in your agent, e.g. $crit, $kiss or $ship.")
	return lipgloss.JoinVertical(lipgloss.Left, head, "", strings.Join(lines, "\n"), "", tip)
}

// ---------- color helpers ----------

func gradientText(s string, from, to lipgloss.Color) string {
	var b strings.Builder
	n := len(s)
	for i, ch := range s {
		var t float64
		if n > 1 {
			t = float64(i) / float64(n-1)
		}
		c := blendColor(from, to, t)
		b.WriteString(lipgloss.NewStyle().Foreground(c).Bold(true).Render(string(ch)))
	}
	return b.String()
}

func blendColor(a, b lipgloss.Color, t float64) lipgloss.Color {
	ar, ag, ab := hexRGB(string(a))
	br, bg, bb := hexRGB(string(b))
	r := ar + int(float64(br-ar)*t)
	g := ag + int(float64(bg-ag)*t)
	bl := ab + int(float64(bb-ab)*t)
	return lipgloss.Color(fmt.Sprintf("#%02X%02X%02X", r, g, bl))
}

func hexRGB(hex string) (r, g, b int) {
	h := strings.TrimPrefix(hex, "#")
	if len(h) < 6 {
		return 0, 0, 0
	}
	v, err := strconv.ParseUint(h[:6], 16, 32)
	if err != nil {
		return 0, 0, 0
	}
	return int(v >> 16 & 0xFF), int(v >> 8 & 0xFF), int(v & 0xFF)
}
