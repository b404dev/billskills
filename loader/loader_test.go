package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// gzipTarball builds an in-memory gzipped tarball from a map of name -> content.
func gzipTarball(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for name, content := range files {
		if err := tw.WriteHeader(&tar.Header{
			Name: name,
			Mode: 0o644,
			Size: int64(len(content)),
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestExtractSkills(t *testing.T) {
	md := "---\nname: crit\ndescription: Review work and give constructive criticism.\n---\n\n# Critique\n"
	files := map[string]string{
		"billskills-main/.agents/skills/crit/SKILL.md": md,
		"billskills-main/.agents/skills/kiss/SKILL.md": "---\nname: kiss\ndescription: Simplify.\n---\n",
		"billskills-main/README.md":                    "unrelated",
	}
	skills, cleanup, err := extractSkills(bytes.NewReader(gzipTarball(t, files)))
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()

	if len(skills) != 2 {
		t.Fatalf("got %d skills, want 2", len(skills))
	}
	// parseSkills sorts by name, so crit then kiss.
	if skills[0].Name != "crit" || skills[1].Name != "kiss" {
		t.Fatalf("unexpected order: %+v", skills)
	}
	if skills[0].Description != "Review work and give constructive criticism." {
		t.Fatalf("bad description: %q", skills[0].Description)
	}
	// README must not leak into the skill dir.
	if _, err := os.Stat(filepath.Join(skills[0].Dir, "..", "..", "README.md")); !os.IsNotExist(err) {
		t.Fatalf("README should not have been extracted")
	}
}

func TestInstallSkills(t *testing.T) {
	src := t.TempDir()
	crit := filepath.Join(src, "crit")
	if err := os.MkdirAll(crit, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(crit, "SKILL.md"), []byte("---\nname: crit\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(crit, "extra.txt"), []byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}

	proj := t.TempDir()
	skills := []Skill{{Name: "crit", Dir: crit}}
	skillSel := []bool{true}
	agentSel := []bool{true, true, true} // Codex + OpenCode + Claude

	results := installSkills(proj, skills, skillSel, agentSel)

	// Codex and OpenCode share .agents/skills, so two unique target dirs.
	if len(results) != 2 {
		t.Fatalf("got %d results, want 2", len(results))
	}
	for _, r := range results {
		if r.Err != nil {
			t.Fatal(r.Err)
		}
		if r.Files != 2 {
			t.Fatalf("expected 2 files copied, got %d", r.Files)
		}
	}

	for _, rel := range []string{
		".agents/skills/crit/SKILL.md",
		".agents/skills/crit/extra.txt",
		".claude/skills/crit/SKILL.md",
		".claude/skills/crit/extra.txt",
	} {
		if _, err := os.Stat(filepath.Join(proj, rel)); err != nil {
			t.Fatalf("missing %s: %v", rel, err)
		}
	}
}

// press feeds a key to the model and returns the updated model.
func press(m model, key tea.KeyType) model {
	nm, _ := m.Update(tea.KeyMsg{Type: key})
	return nm.(model)
}

// TestTUIFlow drives the full skills -> agents -> confirm -> done flow and
// asserts files are installed. No TTY or network needed.
func TestTUIFlow(t *testing.T) {
	src := t.TempDir()
	crit := filepath.Join(src, "crit")
	if err := os.MkdirAll(crit, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(crit, "SKILL.md"), []byte("---\nname: crit\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	proj := t.TempDir()
	m := newModel("repo", "main", proj)
	m.skills = []Skill{{Name: "crit", Dir: crit}}
	m.skillSel = []bool{true}
	m.step = stepSkills
	m.cleanupFn = func() {}

	if m.step != stepSkills {
		t.Fatalf("expected skills step, got %v", m.step)
	}
	m = press(m, tea.KeyEnter) // -> agents
	if m.step != stepAgents {
		t.Fatalf("expected agents step, got %v", m.step)
	}
	m = press(m, tea.KeyEnter) // -> confirm
	if m.step != stepConfirm {
		t.Fatalf("expected confirm step, got %v", m.step)
	}
	m = press(m, tea.KeyEnter) // -> install -> done
	if m.step != stepDone {
		t.Fatalf("expected done step, got %v", m.step)
	}
	if len(m.results) != 2 {
		t.Fatalf("expected 2 install results, got %d", len(m.results))
	}

	for _, rel := range []string{".agents/skills/crit/SKILL.md", ".claude/skills/crit/SKILL.md"} {
		if _, err := os.Stat(filepath.Join(proj, rel)); err != nil {
			t.Fatalf("missing %s: %v", rel, err)
		}
	}
}
