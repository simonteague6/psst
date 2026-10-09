package tui_test

import (
	"context"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/simonteague6/psst"
	"github.com/simonteague6/psst/tui"
)

func TestTerminalSelectsOneProfileBeforeCount(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	m := tea.Model(tui.NewModel(psst.NewSession(source(func(context.Context) ([]byte, error) { return []byte(data), nil })), func(string) error { return nil }))
	m, _ = m.Update(m.Init()())
	if !strings.Contains(m.View(), "profiles.toml") || !strings.Contains(m.View(), "California in-person") || strings.Index(m.View(), "profiles.toml") < strings.Index(m.View(), "Remote") {
		t.Fatal(m.View())
	}
	m, _ = m.Update(key("j"))
	m, _ = m.Update(key("j"))
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !strings.Contains(m.View(), "Remote") || !strings.Contains(m.View(), "count") {
		t.Fatal(m.View())
	}
	m, _ = m.Update(key("1"))
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !strings.Contains(m.View(), "First") || strings.Contains(m.View(), "Second") {
		t.Fatal(m.View())
	}
}
