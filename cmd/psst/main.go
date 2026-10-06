package main

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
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
	return exec.Command(name, args...).Start()
}
func main() {
	client := &http.Client{Timeout: 30 * time.Second}
	model := tui.NewModel(psst.NewSession(source.HTTP{Client: client}), openBrowser)
	if _, err := tea.NewProgram(model).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "Psst:", err)
		os.Exit(1)
	}
}
