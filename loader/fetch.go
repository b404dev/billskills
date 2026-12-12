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

	"gopkg.in/yaml.v3"
)

// Skill is one installable skill parsed from a SKILL.md file.
type Skill struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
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

		idx := strings.Index(hdr.Name, ".agents/skills/")
		if idx < 0 {
			continue
		}
		rel := hdr.Name[idx:]
		dst := filepath.Join(tmp, rel)

		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(dst, 0o755); err != nil {
				return nil, cleanup, err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				return nil, cleanup, err
			}
			if err := writeTarFile(dst, tr, hdr.Mode); err != nil {
				return nil, cleanup, err
			}
		}
	}

	skills, err := parseSkills(filepath.Join(tmp, ".agents", "skills"))
	if err != nil {
		return nil, cleanup, err
	}
	return skills, cleanup, nil
}

func writeTarFile(dst string, r io.Reader, mode int64) error {
	f, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, os.FileMode(mode))
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.Copy(f, r)
	return err
}

func parseSkills(dir string) ([]Skill, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var skills []Skill
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		s, err := parseSkill(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		skills = append(skills, s)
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
			_ = yaml.Unmarshal([]byte(rest[:i]), &s)
		}
	}
	if s.Name == "" {
		s.Name = filepath.Base(dir)
	}
	return s, nil
}
