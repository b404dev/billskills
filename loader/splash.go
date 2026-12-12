package main

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	splashTickInterval = 100 * time.Millisecond
	splashDuration     = 2600 * time.Millisecond
)

// night is the deep-navy backdrop the starfield is always drawn against.
const night = lipgloss.Color("#0B0D1E")

// panel is the opaque card the UI sits on, a touch lighter than the sky.
const panel = lipgloss.Color("#14162E")

type splashTickMsg struct{}
type splashContinueMsg struct{}

func splashTickCmd() tea.Cmd {
	return tea.Tick(splashTickInterval, func(time.Time) tea.Msg { return splashTickMsg{} })
}

func splashContinueCmd() tea.Cmd {
	return tea.Tick(splashDuration, func(time.Time) tea.Msg { return splashContinueMsg{} })
}

type star struct {
	x, y  int
	phase int // 0 dim, 1 mid, 2 bright
	glyph int // which glyph/hue to use
}

type shootingStar struct {
	x, y, dx, dy int
	age, life    int
}

type splash struct {
	stars []star
	shoot []shootingStar
	rng   *rand.Rand
	w, h  int
}

func newSplash() *splash {
	return &splash{rng: rand.New(rand.NewSource(time.Now().UnixNano()))}
}

// ensure (re)builds the starfield when the terminal size changes.
func (s *splash) ensure(w, h int) {
	if s.w == w && s.h == h && len(s.stars) > 0 {
		return
	}
	s.w, s.h = w, h

	count := w * h / 24
	if count < 70 {
		count = 70
	}
	if count > 500 {
		count = 500
	}
	s.stars = make([]star, count)
	for i := range s.stars {
		s.stars[i] = star{
			x:     s.rng.Intn(w),
			y:     s.rng.Intn(h),
			phase: s.rng.Intn(3),
			glyph: s.rng.Intn(4),
		}
	}
	s.shoot = s.shoot[:0]
}

// step advances the twinkle animation and shooting stars.
func (s *splash) step() {
	for i := range s.stars {
		if s.rng.Float64() < 0.06 {
			s.stars[i].phase = (s.stars[i].phase + 1) % 3
		}
	}

	kept := s.shoot[:0]
	for _, ss := range s.shoot {
		ss.x += ss.dx
		ss.y += ss.dy
		ss.age++
		if ss.age < ss.life && ss.x < s.w+10 && ss.y < s.h+10 {
			kept = append(kept, ss)
		}
	}
	s.shoot = kept

	if len(s.shoot) < 3 && s.rng.Float64() < 0.06 {
		s.shoot = append(s.shoot, shootingStar{
			x:    s.rng.Intn(s.w/2 + 1),
			y:    s.rng.Intn(s.h/3 + 1),
			dx:   1 + s.rng.Intn(2),
			dy:   1,
			life: 25 + s.rng.Intn(15),
		})
	}
}

// ---------- rendering ----------

type cell struct {
	r     rune
	color lipgloss.Color
}

var brightGlyphs = []rune{'✦', '✧', '✶', '⋆'}
var starHues = []lipgloss.Color{"#FFFFFF", "#C4B5FD", "#FFD6A5", "#A5C8FF"}

func starCell(s star) cell {
	switch s.phase {
	case 2:
		return cell{r: brightGlyphs[s.glyph%len(brightGlyphs)], color: starHues[s.glyph%len(starHues)]}
	case 1:
		return cell{r: '∙', color: lipgloss.Color("#7A7A9E")}
	default:
		return cell{r: '·', color: lipgloss.Color("#3A3A5C")}
	}
}

// skyGrid builds a full-screen grid of twinkling stars and shooting stars.
func (m model) skyGrid(w, h int) [][]cell {
	grid := make([][]cell, h)
	for i := range grid {
		grid[i] = make([]cell, w)
	}
	for _, s := range m.splash.stars {
		if s.x >= 0 && s.x < w && s.y >= 0 && s.y < h {
			grid[s.y][s.x] = starCell(s)
		}
	}
	for _, ss := range m.splash.shoot {
		drawShootingStar(grid, ss)
	}
	return grid
}

// drawTitle clears a clean band in the starfield and lays the wordmark over it.
func drawTitle(grid [][]cell, w, h int) {
	rows := titleArt()
	th := len(rows)
	tw := 0
	for _, r := range rows {
		if len(r) > tw {
			tw = len(r)
		}
	}

	// On narrow terminals fall back to a single-line wordmark.
	if w < tw+8 {
		word := []rune("billskills")
		y := h/2 - 1
		x := (w - len(word)) / 2
		clearBand(grid, x-1, y-1, len(word)+2, 3)
		for i, ch := range word {
			if y >= 0 && y < len(grid) && x+i >= 0 && x+i < len(grid[0]) {
				grid[y][x+i] = cell{r: ch, color: gradientTitle(float64(i) / float64(len(word)-1))}
			}
		}
		return
	}

	x0 := (w - tw) / 2
	y0 := (h - th) / 2
	if y0 < 0 {
		y0 = 0
	}
	clearBand(grid, x0-2, y0-1, tw+4, th+2)

	from, to := lipgloss.Color("#C084FC"), lipgloss.Color("#F9A8D4")
	n := tw - 1
	if n < 1 {
		n = 1
	}
	for r, row := range rows {
		for c, ch := range row {
			if ch == ' ' {
				continue
			}
			y, x := y0+r, x0+c
			if y >= 0 && y < len(grid) && x >= 0 && x < len(grid[0]) {
				grid[y][x] = cell{r: ch, color: blendColor(from, to, float64(c)/float64(n))}
			}
		}
	}
}

func gradientTitle(t float64) lipgloss.Color {
	return blendColor(lipgloss.Color("#C084FC"), lipgloss.Color("#F9A8D4"), t)
}

func drawFooterLines(grid [][]cell, w, h int) {
	rows := titleArt()
	y0 := (h - len(rows)) / 2
	if y0 < 0 {
		y0 = 0
	}
	sub := "load shared skills into your agents"
	hint := "press any key to begin"

	subY := y0 + len(rows) + 3
	hintY := subY + 1
	if subY < len(grid) {
		clearBand(grid, 0, subY, w, 1)
		blitCentered(grid, w, subY, sub, lipgloss.Color("#C4B5FD"))
	}
	if hintY < len(grid) {
		clearBand(grid, 0, hintY, w, 1)
		blitCentered(grid, w, hintY, hint, lipgloss.Color("#6B6B8A"))
	}
}

func clearBand(grid [][]cell, x, y, bw, bh int) {
	for j := y; j < y+bh; j++ {
		if j < 0 || j >= len(grid) {
			continue
		}
		for i := x; i < x+bw; i++ {
			if i >= 0 && i < len(grid[0]) {
				grid[j][i] = cell{}
			}
		}
	}
}

func drawShootingStar(grid [][]cell, ss shootingStar) {
	for t := 0; t < 6; t++ {
		x, y := ss.x-ss.dx*t, ss.y-ss.dy*t
		if x < 0 || y < 0 || y >= len(grid) || x >= len(grid[0]) {
			continue
		}
		if t == 0 {
			grid[y][x] = cell{r: '✦', color: lipgloss.Color("#FFFFFF")}
		} else {
			grid[y][x] = cell{r: '·', color: lipgloss.Color("#8A7AB8")}
		}
	}
}

func blitCentered(grid [][]cell, w, y int, s string, color lipgloss.Color) {
	blit(grid, (w-len([]rune(s)))/2, y, s, color)
}

func blit(grid [][]cell, x, y int, s string, color lipgloss.Color) {
	if y < 0 || y >= len(grid) {
		return
	}
	for i, r := range []rune(s) {
		cx := x + i
		if cx >= 0 && cx < len(grid[0]) {
			grid[y][cx] = cell{r: r, color: color}
		}
	}
}

func renderRow(cells []cell) string {
	var b strings.Builder
	b.WriteString(ansiBg(night))
	for _, c := range cells {
		if c.r == 0 {
			c.r = ' '
		}
		if c.color != "" {
			b.WriteString(ansiFg(c.color))
			b.WriteRune(c.r)
			b.WriteString(ansiResetFg)
		} else {
			b.WriteRune(c.r)
		}
	}
	b.WriteString(ansiResetAll)
	return b.String()
}

func renderSky(grid [][]cell) string {
	rows := make([]string, len(grid))
	for i, row := range grid {
		rows[i] = renderRow(row)
	}
	return strings.Join(rows, "\n")
}

// composite overlays the (opaque, centered) UI lines onto the sky grid.
func composite(sky [][]cell, ui []string, w, h int) string {
	uiH := len(ui)
	y0 := (h - uiH) / 2
	if y0 < 0 {
		y0 = 0
	}

	out := make([]string, h)
	for y := 0; y < h; y++ {
		if y < y0 || y-y0 >= uiH {
			out[y] = renderRow(sky[y])
			continue
		}
		line := ui[y-y0]
		lw := lipgloss.Width(line)
		x0 := (w - lw) / 2
		if x0 < 0 {
			x0 = 0
		}
		right := x0 + lw
		if right > w {
			right = w
		}
		out[y] = renderRow(sky[y][:x0]) + line + renderRow(sky[y][right:])
	}
	return strings.Join(out, "\n")
}

func ansiFg(c lipgloss.Color) string {
	r, g, b := hexRGB(string(c))
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm", r, g, b)
}

func ansiBg(c lipgloss.Color) string {
	r, g, b := hexRGB(string(c))
	return fmt.Sprintf("\x1b[48;2;%d;%d;%dm", r, g, b)
}

const ansiResetFg = "\x1b[39m"
const ansiResetAll = "\x1b[0m"

// titleArt renders "billskills" in 6-row block letters, with a two-column gap
// between letters for legibility.
func titleArt() [][]rune {
	font := map[rune][]string{
		'b': {"███  ", "█  █ ", "█  █ ", "███  ", "█  █ ", "███  "},
		'i': {"███  ", " █   ", " █   ", " █   ", " █   ", "███  "},
		'l': {"█    ", "█    ", "█    ", "█    ", "█    ", "███  "},
		's': {"████ ", "█    ", "███  ", "   █ ", "   █ ", "████ "},
		'k': {"█  █ ", "█ █  ", "██   ", "█ █  ", "█  █ ", "█  █ "},
	}

	word := "billskills"
	rows := make([][]rune, 6)
	for i := range rows {
		rows[i] = []rune{}
	}
	for _, ch := range word {
		for r := 0; r < 6; r++ {
			rows[r] = append(rows[r], []rune(font[ch][r])...)
			rows[r] = append(rows[r], ' ', ' ') // two-column gap
		}
	}
	for r := range rows {
		// trim trailing spaces
		for len(rows[r]) > 0 && rows[r][len(rows[r])-1] == ' ' {
			rows[r] = rows[r][:len(rows[r])-1]
		}
	}
	return rows
}
