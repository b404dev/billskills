package main

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"

	"gopkg.in/yaml.v3"
)

// Skill is one installable skill parsed from a SKILL.md file.
type Skill struct {
	Name        string
	Description string
	// Dir is the on-disk source directory (inside a temp dir).
	Dir string
}

// fetchSkills downloads the repo tarball, extracts only the skills, and parses
// them. It returns the skills and a cleanup func that removes the temp dir.
// If GITHUB_TOKEN (or GH_TOKEN) is set it is sent as a bearer token, so the
// loader also works against private repos.
func fetchSkills(repo, ref string) ([]Skill, func(), error) {
	url := fmt.Sprintf("https://github.com/%s/archive/%s.tar.gz", repo, ref)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, func() {}, err
	}
	if tok := firstEnv("GITHUB_TOKEN", "GH_TOKEN"); tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, func() {}, fmt.Errorf("download %s: %w", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, func() {}, fmt.Errorf("download %s: %s", url, resp.Status)
	}
	return extractSkills(resp.Body)
}

func firstEnv(keys ...string) string {
	for _, k := range keys {
		if v := os.Getenv(k); v != "" {
			return v
		}
	}
	return ""
}

// extractSkills reads a gzipped tarball from r, extracts the skills, and
// parses them. It returns the skills and a cleanup func for the temp dir.
func extractSkills(r io.Reader) ([]Skill, func(), error) {
	tmp, err := os.MkdirTemp("", "billskills-*")
	cleanup := func() { _ = os.RemoveAll(tmp) }
	if err != nil {
		return nil, cleanup, err
	}

	root, err := os.OpenRoot(tmp)
	if err != nil {
		return nil, cleanup, err
	}
	defer root.Close()

	gz, err := gzip.NewReader(r)
	if err != nil {
		return nil, cleanup, err
	}
	defer gz.Close()

	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, cleanup, err
		}

		wrapper, path, ok := strings.Cut(strings.TrimSuffix(hdr.Name, "/"), "/")
		if !ok || !strings.HasPrefix(path, ".agents/skills/") {
			continue
		}
		if !safeComponent(wrapper) || !safeArchivePath(path) {
			return nil, cleanup, fmt.Errorf("invalid archive path %q", hdr.Name)
		}
		rel, err := filepath.Localize(path)
		if err != nil {
			return nil, cleanup, err
		}

		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := root.MkdirAll(rel, 0o755); err != nil {
				return nil, cleanup, err
			}
		case tar.TypeReg:
			if err := root.MkdirAll(filepath.Dir(rel), 0o755); err != nil {
				return nil, cleanup, err
			}
			if err := writeTarFile(root, rel, tr, hdr.Mode); err != nil {
				return nil, cleanup, err
			}
		default:
			return nil, cleanup, fmt.Errorf("unsupported archive entry %q", hdr.Name)
		}
	}

	skills, err := parseSkills(filepath.Join(tmp, ".agents", "skills"))
	if err != nil {
		return nil, cleanup, err
	}
	return skills, cleanup, nil
}

func writeTarFile(root *os.Root, dst string, r io.Reader, mode int64) error {
	f, err := root.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_EXCL, os.FileMode(mode).Perm())
	if err != nil {
		return err
	}
	_, err = io.Copy(f, r)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	return closeErr
}

func safeArchivePath(path string) bool {
	for component := range strings.SplitSeq(path, "/") {
		if !safeComponent(component) {
			return false
		}
	}
	return true
}

func safeComponent(name string) bool {
	return filepath.IsLocal(name) && !strings.HasSuffix(name, ".") && !strings.HasSuffix(name, " ") &&
		!strings.ContainsAny(name, `/\:`) &&
		strings.IndexFunc(name, unicode.IsControl) < 0
}

func parseSkills(dir string) ([]Skill, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var skills []Skill
	names := make(map[string]bool)
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		s, err := parseSkill(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		key := strings.ToLower(s.Name)
		if names[key] {
			return nil, fmt.Errorf("duplicate skill name %q", s.Name)
		}
		names[key] = true
		skills = append(skills, s)
	}
	if len(skills) == 0 {
		return nil, fmt.Errorf("no skills found in .agents/skills")
	}
	sort.Slice(skills, func(i, j int) bool { return skills[i].Name < skills[j].Name })
	return skills, nil
}

func parseSkill(dir string) (Skill, error) {
	s := Skill{Dir: dir, Name: filepath.Base(dir)}
	data, err := os.ReadFile(filepath.Join(dir, "SKILL.md"))
	if err != nil {
		return s, err
	}

	text := string(data)
	if strings.HasPrefix(text, "---") {
		rest := text[3:]
		if i := strings.Index(rest, "\n---"); i >= 0 {
			var metadata struct {
				Name        string `yaml:"name"`
				Description string `yaml:"description"`
			}
			if err := yaml.Unmarshal([]byte(rest[:i]), &metadata); err != nil {
				return s, fmt.Errorf("invalid metadata in %s: %w", dir, err)
			}
			s.Name = metadata.Name
			s.Description = metadata.Description
		}
	}
	if s.Name == "" {
		s.Name = filepath.Base(dir)
	}
	if !validSkillName(s.Name) {
		return s, fmt.Errorf("invalid skill name %q", s.Name)
	}
	return s, nil
}

func validSkillName(name string) bool {
	return safeComponent(name) && !strings.HasPrefix(strings.ToLower(name), ".billskills-")
}
