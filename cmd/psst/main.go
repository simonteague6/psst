package main

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/simonteague6/psst"
	"github.com/simonteague6/psst/source"
	"github.com/simonteague6/psst/tui"
)

func openBrowser(url string) error {
	name := "open"
	args := []string{url}
	if runtime.GOOS == "linux" {
		name = "xdg-open"
	}
	return exec.Command(name, args...).Run()
}

var version = "dev"

func main() {
	if len(os.Args) == 2 && os.Args[1] == "--version" {
		fmt.Println("psst " + version)
		return
	}
	root := os.Getenv("XDG_CACHE_HOME")
	if root == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintln(os.Stderr, "Psst: cannot find user storage:", err)
			os.Exit(1)
		}
		root = filepath.Join(home, ".cache")
	}
	client := &http.Client{Timeout: 30 * time.Second}
	cachePath := filepath.Join(root, "psst", "listings.json")
	model := tui.NewModel(psst.NewCachedSession(source.HTTP{Client: client}, cachePath, time.Now), openBrowser)
	if _, err := tea.NewProgram(model, tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "Psst:", err)
		os.Exit(1)
	}
}
