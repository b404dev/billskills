package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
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
	Skill, Dir, Action string
	Files              int
	Err                error
}

type installTarget struct {
	skill    Skill
	dir      string
	current  fileTree // nil when no installation exists
	incoming fileTree
	replace  bool
	err      error
}

// openSkillsDir opens each agent directory relative to its parent. A project
// may use skill symlinks managed by Git; the installer leaves those alone.
func openSkillsDir(project, agentDir string, create bool) (*os.Root, error) {
	if create {
		if err := os.MkdirAll(project, 0o755); err != nil {
			return nil, err
		}
	}
	root, err := os.OpenRoot(project)
	if err != nil {
		return nil, err
	}
	for _, name := range []string{filepath.Dir(agentDir), filepath.Base(agentDir)} {
		if create {
			err = root.Mkdir(name, 0o755)
			if err != nil && !errors.Is(err, fs.ErrExist) {
				root.Close()
				return nil, err
			}
		}
		child, err := openDirectory(root, name)
		root.Close()
		if err != nil {
			return nil, err
		}
		root = child
	}
	return root, nil
}

func openDirectory(parent *os.Root, name string) (*os.Root, error) {
	info, err := parent.Lstat(name)
	if err != nil {
		return nil, err
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		return nil, fmt.Errorf("%s is a symlink", name)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s must be a directory", name)
	}
	return parent.OpenRoot(name)
}

func planInstall(project string, skills []Skill, skillSel, agentSel []bool) []installTarget {
	var targets []installTarget
	for i, selected := range skillSel {
		if !selected {
			continue
		}
		sk := skills[i]
		var incoming fileTree
		var err error
		if validSkillName(sk.Name) {
			incoming, err = sourceTree(sk, nil)
		} else {
			err = fmt.Errorf("invalid skill name %q", sk.Name)
		}
		seen := map[string]bool{}
		for j, selected := range agentSel {
			a := agents[j]
			if !selected || seen[a.Dir] {
				continue
			}
			seen[a.Dir] = true
			t := installTarget{skill: sk, dir: a.Dir, incoming: incoming, err: err}
			if t.err == nil {
				t.current, t.err = installedTree(project, a.Dir, sk.Name)
			}
			targets = append(targets, t)
		}
	}
	return targets
}

func installedTree(project, dir, name string) (fileTree, error) {
	parent, err := openSkillsDir(project, dir, false)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer parent.Close()
	return directoryTree(parent, name)
}

func directoryTree(parent *os.Root, name string) (fileTree, error) {
	root, err := openDirectory(parent, name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return readTree(root, nil)
}

func (t installTarget) differs() bool {
	return t.err == nil && t.current != nil && !maps.Equal(t.current, t.incoming)
}

func applyInstall(project string, targets []installTarget) []installResult {
	var results []installResult
	for _, t := range targets {
		r := installResult{Skill: t.skill.Name, Dir: t.dir, Err: t.err}
		switch {
		case r.Err != nil:
		case t.current == nil:
			r.Action = "installed"
			r.Files, r.Err = t.publish(project)
		case !t.differs():
			r.Action = "up to date"
		case !t.replace:
			r.Action = "kept local copy"
		default:
			r.Action = "replaced"
			r.Files, r.Err = t.publish(project)
		}
		results = append(results, r)
	}
	return results
}

// The private work directory stages a complete skill on the same filesystem
// and serializes installers for this destination. Keep the backup if recovery fails.
func (t installTarget) publish(project string) (count int, err error) {
	parent, err := openSkillsDir(project, t.dir, true)
	if err != nil {
		return 0, err
	}
	defer parent.Close()
	name := t.skill.Name
	work := ".billskills-" + name
	if err := parent.Mkdir(work, 0o700); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return 0, fmt.Errorf("install already in progress or interrupted; inspect %s", filepath.Join(project, t.dir, work))
		}
		return 0, err
	}
	removeWork := true
	defer func() {
		if removeWork {
			err = errors.Join(err, parent.RemoveAll(work))
		}
	}()
	stage := filepath.Join(work, "new")
	if err := parent.Mkdir(stage, 0o755); err != nil {
		return 0, err
	}
	dst, err := parent.OpenRoot(stage)
	if err != nil {
		return 0, err
	}
	staged, err := sourceTree(t.skill, dst)
	dst.Close()
	if err != nil {
		return 0, err
	}
	if !maps.Equal(staged, t.incoming) {
		return 0, errors.New("source changed since review; run the installer again")
	}

	current, err := directoryTree(parent, name)
	if err != nil {
		return 0, err
	}
	if (current == nil) != (t.current == nil) || !maps.Equal(current, t.current) {
		return 0, errors.New("destination changed since review; run the installer again")
	}
	if t.current != nil {
		exchanged, exchangeErr := exchangeSkill(parent, name, work)
		if exchangeErr != nil {
			return 0, exchangeErr
		}
		if exchanged {
			return staged.fileCount(), nil
		}
		backup := filepath.Join(work, "previous")
		if err := parent.Rename(name, backup); err != nil {
			return 0, err
		}
		defer func() {
			if err != nil {
				if restoreErr := parent.Rename(backup, name); restoreErr != nil {
					removeWork = false
					err = fmt.Errorf("%w; original saved at %s: %v", err, filepath.Join(t.dir, backup), restoreErr)
				}
			}
		}()
	}
	if err := parent.Rename(stage, name); err != nil {
		return 0, err
	}
	return staged.fileCount(), nil
}

type fileEntry struct {
	mode   fs.FileMode
	digest [sha256.Size]byte
}

type fileTree map[string]fileEntry

func (staged fileTree) fileCount() int {
	count := 0
	for _, entry := range staged {
		if entry.mode.IsRegular() {
			count++
		}
	}
	return count
}

func sourceTree(sk Skill, dst *os.Root) (fileTree, error) {
	root, err := os.OpenRoot(sk.Dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return readTree(root, dst)
}

// Compare content, permissions and directory entries, including empty dirs.
// The same walk optionally writes a fresh staged copy.
func readTree(src, dst *os.Root) (fileTree, error) {
	tree := make(fileTree)
	err := fs.WalkDir(src.FS(), ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || path == "." {
			return err
		}
		name := filepath.FromSlash(path)
		info, err := d.Info()
		if err != nil {
			return err
		}
		entry := fileEntry{mode: info.Mode()}
		switch {
		case d.IsDir():
			if dst != nil {
				if err := dst.Mkdir(name, entry.mode.Perm()); err != nil {
					return err
				}
			}
		case entry.mode.IsRegular():
			file, err := src.Open(name)
			if err != nil {
				return err
			}
			defer file.Close()
			hash := sha256.New()
			var writer io.Writer = hash
			var out *os.File
			if dst != nil {
				out, err = dst.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, entry.mode.Perm())
				if err != nil {
					return err
				}
				writer = io.MultiWriter(hash, out)
			}
			_, err = io.Copy(writer, file)
			if out != nil {
				err = errors.Join(err, out.Close())
			}
			if err != nil {
				return err
			}
			copy(entry.digest[:], hash.Sum(nil))
		default:
			return fmt.Errorf("unsupported file type at %s", path)
		}
		tree[path] = entry
		return nil
	})
	return tree, err
}
