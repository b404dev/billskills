package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
)

const defaultRepo = "b404dev/billskills"

func main() {
	repo := flag.String("repo", defaultRepo, "GitHub repo (owner/name) that contains the skills")
	ref := flag.String("ref", "main", "Git branch or tag to fetch")
	dir := flag.String("dir", ".", "Project directory to install skills into")
	flag.Parse()

	projectDir, err := filepath.Abs(*dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	p := tea.NewProgram(newModel(*repo, *ref, projectDir), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
