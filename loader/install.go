package main

import (
	"io"
	"os"
	"path/filepath"
)

// Agent is a target the user can install skills into.
type Agent struct {
	Name string
	Dir  string // relative to the project root
	Hint string
}

// agents is the list of supported targets. Codex and OpenCode both read
// .agents/skills, while Claude Code reads .claude/skills.
var agents = []Agent{
	{Name: "Codex", Dir: ".agents/skills", Hint: "read natively by Codex"},
	{Name: "OpenCode", Dir: ".agents/skills", Hint: "read natively by OpenCode"},
	{Name: "Claude Code", Dir: ".claude/skills", Hint: "shared via .claude/skills"},
}

type installResult struct {
	Skill string
	Dir   string
	Files int
	Err   error
}

// installSkills copies each selected skill into each selected agent directory.
func installSkills(projectDir string, skills []Skill, skillSel, agentSel []bool) []installResult {
	var dirs []string
	seen := map[string]bool{}
	for i, on := range agentSel {
		if !on {
			continue
		}
		d := agents[i].Dir
		if !seen[d] {
			seen[d] = true
			dirs = append(dirs, d)
		}
	}

	var results []installResult
	for i, on := range skillSel {
		if !on {
			continue
		}
		sk := skills[i]
		for _, d := range dirs {
			n, err := copyDir(sk.Dir, filepath.Join(projectDir, d, sk.Name))
			results = append(results, installResult{Skill: sk.Name, Dir: d, Files: n, Err: err})
		}
	}
	return results
}

// copyDir copies the contents of src into dst, returning the number of files
// copied. Existing files are overwritten.
func copyDir(src, dst string) (int, error) {
	n := 0
	err := filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode())
		if err != nil {
			in.Close()
			return err
		}
		_, copyErr := io.Copy(out, in)
		in.Close()
		closeErr := out.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
		n++
		return nil
	})
	return n, err
}
