package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"strings"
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

	results := applyInstall(proj, planInstall(proj, skills, skillSel, agentSel))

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

func writeTestFile(t *testing.T, name, contents string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
}

func assertContents(t *testing.T, path, want string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil || string(data) != want {
		t.Fatalf("%s: got %q, %v; want %q", path, data, err, want)
	}
}

func TestArchiveAndMetadataPaths(t *testing.T) {
	const prefix = "repo-main/.agents/skills/"
	for _, path := range []string{"crit/../SKILL.md", "crit//SKILL.md", `crit\SKILL.md`} {
		_, cleanup, err := extractSkills(bytes.NewReader(gzipTarball(t, map[string]string{
			prefix + "crit/SKILL.md": "skill",
			prefix + path:            "invalid",
		})))
		cleanup()
		if err == nil {
			t.Errorf("accepted archive path %q", path)
		}
	}
	files := map[string]string{
		prefix + "crit/SKILL.md":                         "---\nname: crit\ndir: elsewhere\n---\n",
		"repo-main/docs/.agents/skills/example/SKILL.md": "nested example",
	}
	skills, cleanup, err := extractSkills(bytes.NewReader(gzipTarball(t, files)))
	defer cleanup()
	if err != nil || len(skills) != 1 {
		t.Fatalf("extracted %v: %v", skills, err)
	}
	assertContents(t, filepath.Join(skills[0].Dir, "SKILL.md"), files[prefix+"crit/SKILL.md"])
	for _, name := range []string{"..", "group/crit", `group\crit`, ".billskills-crit"} {
		writeTestFile(t, filepath.Join(skills[0].Dir, "SKILL.md"), "---\nname: "+name+"\n---\n")
		if _, err := parseSkill(skills[0].Dir); err == nil {
			t.Errorf("accepted skill name %q", name)
		}
	}
}

func TestReinstallChoices(t *testing.T) {
	proj := t.TempDir()
	source := t.TempDir()
	writeTestFile(t, filepath.Join(source, "SKILL.md"), "new")
	for _, dir := range []string{".agents", ".claude"} {
		base := filepath.Join(proj, dir, "skills", "crit")
		writeTestFile(t, filepath.Join(base, "SKILL.md"), "local")
		writeTestFile(t, filepath.Join(base, "old", "extra"), "retain by default")
	}
	m := newModel("repo", "main", proj)
	m.height = 30
	m.step = stepAgents
	m.skills = []Skill{{Name: "crit", Dir: source}}
	m.skillSel = []bool{true}
	m = press(m, tea.KeyEnter)
	if !strings.Contains(m.confirmView(), "changed · keep local copy") || len(m.targets) != 2 {
		t.Fatal(m.confirmView())
	}
	m = press(m, tea.KeyDown)
	m = press(m, tea.KeySpace)
	if !strings.Contains(m.confirmView(), "replace entire skill") {
		t.Fatal(m.confirmView())
	}
	m = press(m, tea.KeyEnter)
	if m.results[0].Action != "kept local copy" || m.results[1].Action != "replaced" || m.results[1].Err != nil {
		t.Fatalf("results: %+v", m.results)
	}
	kept := filepath.Join(proj, ".agents", "skills", "crit")
	replaced := filepath.Join(proj, ".claude", "skills", "crit")
	assertContents(t, filepath.Join(kept, "SKILL.md"), "local")
	assertContents(t, filepath.Join(kept, "old", "extra"), "retain by default")
	assertContents(t, filepath.Join(replaced, "SKILL.md"), "new")
	if _, err := os.Stat(filepath.Join(replaced, "old")); !os.IsNotExist(err) {
		t.Fatalf("old directory remains: %v", err)
	}
	results := applyInstall(proj, planInstall(proj, m.skills, m.skillSel, m.agentSel))
	if results[1].Action != "up to date" || results[1].Files != 0 || results[1].Err != nil {
		t.Fatalf("repeat install: %+v", results[1])
	}
}

func TestInstallRechecksReviewedDestination(t *testing.T) {
	for _, existing := range []bool{false, true} {
		proj := t.TempDir()
		sk := Skill{Name: "crit", Dir: t.TempDir()}
		writeTestFile(t, filepath.Join(sk.Dir, "SKILL.md"), "new")
		dest := filepath.Join(proj, agents[0].Dir, sk.Name, "SKILL.md")
		if existing {
			writeTestFile(t, dest, "reviewed")
		}
		targets := planInstall(proj, []Skill{sk}, []bool{true}, []bool{true})
		targets[0].replace = existing
		writeTestFile(t, dest, "edited after review")
		result := applyInstall(proj, targets)[0]
		if result.Err == nil {
			t.Fatal("expected a conflict")
		}
		assertContents(t, dest, "edited after review")
	}
}

func TestInstallLeavesLinkedDestinationsAlone(t *testing.T) {
	for _, rel := range []string{".agents", ".agents/skills", ".agents/skills/crit", ".agents/skills/crit/helper"} {
		t.Run(rel, func(t *testing.T) {
			proj := t.TempDir()
			link := filepath.Join(proj, rel)
			if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
				t.Fatal(err)
			}
			external := t.TempDir()
			if err := os.Symlink(external, link); err != nil {
				t.Skipf("symlink unavailable: %v", err)
			}
			sk := Skill{Name: "crit", Dir: t.TempDir()}
			writeTestFile(t, filepath.Join(sk.Dir, "SKILL.md"), "new")
			targets := planInstall(proj, []Skill{sk}, []bool{true}, []bool{true})
			if result := applyInstall(proj, targets)[0]; result.Err == nil {
				t.Fatal("expected a linked destination to be skipped")
			}
			if _, err := os.Readlink(link); err != nil {
				t.Fatal(err)
			}
			if entries, err := os.ReadDir(external); err != nil || len(entries) != 0 {
				t.Fatalf("linked directory was modified: %v, %v", entries, err)
			}
		})
	}
}

func TestConcurrentInstalls(t *testing.T) {
	project := t.TempDir()
	sk := Skill{Name: "crit", Dir: t.TempDir()}
	writeTestFile(t, filepath.Join(sk.Dir, "SKILL.md"), "incoming")
	path := filepath.Join(project, agents[0].Dir, sk.Name, "SKILL.md")
	writeTestFile(t, path, "previous")
	targets := planInstall(project, []Skill{sk}, []bool{true}, []bool{true})
	targets[0].replace = true
	start := make(chan struct{})
	done := make(chan installResult, 2)
	for range 2 {
		go func() {
			<-start
			done <- applyInstall(project, targets)[0]
		}()
	}
	close(start)
	first, second := <-done, <-done
	if (first.Err == nil) == (second.Err == nil) {
		t.Fatalf("expected one successful install, got %+v and %+v", first, second)
	}
	assertContents(t, path, "incoming")
}
