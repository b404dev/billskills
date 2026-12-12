package main

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestListRowsFitCardWidth(t *testing.T) {
	skills := []Skill{
		{Name: "crit", Description: "Review work and give constructive criticism when the user asks for a critique."},
		{Name: "kiss", Description: "Simplify code, plans, or explanations when the user asks to reduce unnecessary complexity."},
		{Name: "ship", Description: "Github dev flow for features and fixes"},
	}

	for _, w := range []int{40, 80, 100} {
		m := newModel("repo", "main", t.TempDir())
		m.skills = skills
		m.skillSel = []bool{true, true, true}
		m.step = stepSkills
		m.cursor = 0
		m.width = w
		m.height = 30

		inner := m.contentWidth() - 6
		if inner < 12 {
			inner = 12
		}

		lines := strings.Split(m.skillsView(), "\n")
		// header + a blank line + one line per skill.
		if len(lines) != 1+1+len(skills) {
			t.Fatalf("width %d: got %d lines, want %d:\n%s", w, len(lines), 1+1+len(skills), m.skillsView())
		}
		for i, line := range lines[2:] {
			if lipgloss.Width(line) > inner {
				t.Fatalf("width %d: row %q (%d cells) exceeds %d", w, line, lipgloss.Width(line), inner)
			}
			_ = i
		}
	}

	// Long descriptions are truncated with an ellipsis rather than wrapped.
	m := newModel("repo", "main", t.TempDir())
	m.skills = skills
	m.skillSel = []bool{true, true, true}
	m.step = stepSkills
	m.width = 100
	m.height = 30
	if !strings.Contains(m.skillsView(), "…") {
		t.Fatalf("expected a truncated description, got:\n%s", m.skillsView())
	}
}
