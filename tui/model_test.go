package tui_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/simonteague6/psst"
	"github.com/simonteague6/psst/tui"
)

type source func(context.Context) ([]byte, error)

func (f source) Fetch(ctx context.Context) ([]byte, error) { return f(ctx) }

const data = `[{"id":"one","company_name":"First","title":"Intern","category":"Software","active":true,"is_visible":true,"terms":["Summer 2027"],"locations":["Remote in USA"],"date_posted":1800000000,"url":"https://example.org/one"},{"id":"two","company_name":"Second","title":"Engineer","category":"Software","active":true,"is_visible":true,"terms":["Summer 2027"],"locations":["Remote in Canada"],"date_posted":1700000000,"url":"https://example.org/two"}]`

func key(s string) tea.KeyMsg                               { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }
func advance(m tea.Model, msg tea.Msg) (tea.Model, tea.Cmd) { return m.Update(msg) }
func TestTerminalDiscoveryRun(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	opened := []string{}
	m := tea.Model(tui.NewModel(psst.NewSession(source(func(context.Context) ([]byte, error) { return []byte(data), nil })), func(u string) error { opened = append(opened, u); return nil }))
	if !strings.Contains(m.View(), "Loading") {
		t.Fatal(m.View())
	}
	init := m.Init()
	if init == nil {
		t.Fatal("no launch refresh")
	}
	m, _ = advance(m, init())
	if !strings.Contains(m.View(), "Select one profile") {
		t.Fatal(m.View())
	}
	m, _ = advance(m, key("j"))
	m, _ = advance(m, key("j"))
	m, _ = advance(m, tea.KeyMsg{Type: tea.KeyEnter})
	m, _ = advance(m, key("0"))
	m, _ = advance(m, tea.KeyMsg{Type: tea.KeyEnter})
	if !strings.Contains(m.View(), "positive") {
		t.Fatal(m.View())
	}
	m, _ = advance(m, tea.KeyMsg{Type: tea.KeyBackspace})
	m, _ = advance(m, key("2"))
	m, _ = advance(m, tea.KeyMsg{Type: tea.KeyEnter})
	if !strings.Contains(m.View(), "First") || !strings.Contains(m.View(), "Added to source") || strings.Contains(m.View(), "https://example.org/one") || !strings.Contains(m.View(), "j/k") {
		t.Fatal(m.View())
	}
	m, _ = advance(m, key("j"))
	if !strings.Contains(m.View(), "Second") {
		t.Fatal(m.View())
	}
	m, cmd := advance(m, key("o"))
	if cmd == nil {
		t.Fatal("no browser effect")
	}
	m, _ = advance(m, cmd())
	if len(opened) != 1 || opened[0] != "https://example.org/two" {
		t.Fatalf("opened %v", opened)
	}
	m, cmd = advance(m, key("?"))
	if !strings.Contains(m.View(), "Keybindings") {
		t.Fatal(m.View())
	}
	m, cmd = advance(m, key("q"))
	if cmd == nil || cmd() != tea.Quit() {
		t.Fatal("quit failed")
	}
}
func TestLaunchFailureIsActionable(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	m := tea.Model(tui.NewModel(psst.NewSession(source(func(context.Context) ([]byte, error) { return nil, errors.New("offline") })), func(string) error { return nil }))
	m, _ = advance(m, m.Init()())
	if !strings.Contains(m.View(), "refresh failed") || !strings.Contains(m.View(), "retry") {
		t.Fatal(m.View())
	}
}
func TestTerminalShowsCachedDatasetWarning(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	path := filepath.Join(t.TempDir(), "psst", "listings.json")
	clock := func() time.Time { return time.Date(2027, 1, 16, 10, 30, 0, 0, time.UTC) }
	cached := psst.NewCachedSession(source(func(context.Context) ([]byte, error) { return []byte(data), nil }), path, clock)
	if err := cached.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	m := tea.Model(tui.NewModel(psst.NewCachedSession(source(func(context.Context) ([]byte, error) { return nil, errors.New("offline") }), path, clock), func(string) error { return nil }))
	m, _ = advance(m, m.Init()())
	m, _ = advance(m, key("j"))
	m, _ = advance(m, key("j"))
	m, _ = advance(m, tea.KeyMsg{Type: tea.KeyEnter})
	m, _ = advance(m, key("1"))
	m, _ = advance(m, tea.KeyMsg{Type: tea.KeyEnter})
	if !strings.Contains(m.View(), "Cached dataset") || !strings.Contains(m.View(), "2027-01-16 10:30") || !strings.Contains(m.View(), "First") {
		t.Fatal(m.View())
	}
}

func TestBrowserFailureKeepsShortlist(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	m := tea.Model(tui.NewModel(psst.NewSession(source(func(context.Context) ([]byte, error) { return []byte(data), nil })), func(string) error { return errors.New("browser unavailable") }))
	m, _ = advance(m, m.Init()())
	m, _ = advance(m, key("j"))
	m, _ = advance(m, key("j"))
	m, _ = advance(m, tea.KeyMsg{Type: tea.KeyEnter})
	m, _ = advance(m, key("1"))
	m, _ = advance(m, tea.KeyMsg{Type: tea.KeyEnter})
	before := m.View()
	m, cmd := advance(m, key("o"))
	m, _ = advance(m, cmd())
	if !strings.Contains(m.View(), "browser unavailable") || !strings.Contains(m.View(), "First") || !strings.Contains(before, "First") {
		t.Fatal(m.View())
	}
}

func TestTerminalDecisionsHistoryAndUndoAfterRestart(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	launch := func() tea.Model {
		m := tea.Model(tui.NewModel(psst.NewSession(source(func(context.Context) ([]byte, error) { return []byte(data), nil })), func(string) error { return nil }))
		m, _ = advance(m, m.Init()())
		m, _ = advance(m, key("j"))
		m, _ = advance(m, key("j"))
		m, _ = advance(m, tea.KeyMsg{Type: tea.KeyEnter})
		m, _ = advance(m, key("2"))
		m, _ = advance(m, tea.KeyMsg{Type: tea.KeyEnter})
		return m
	}
	m := launch()
	m, _ = advance(m, key("a"))
	if !strings.Contains(m.View(), "Applied") || !strings.Contains(m.View(), "Second") || !strings.Contains(m.View(), "First") {
		t.Fatal(m.View())
	}
	m, _ = advance(m, key("j"))
	m, _ = advance(m, key("d"))
	if !strings.Contains(m.View(), "Dismissed") || !strings.Contains(m.View(), "First") {
		t.Fatal(m.View())
	}
	restarted := launch()
	if !strings.Contains(restarted.View(), "No matching opportunities") {
		t.Fatal(restarted.View())
	}
	restarted, _ = advance(restarted, key("h"))
	if !strings.Contains(restarted.View(), "First") || !strings.Contains(restarted.View(), "Applied") || !strings.Contains(restarted.View(), "Dismissed") {
		t.Fatal(restarted.View())
	}
	restarted, _ = advance(restarted, key("u"))
	if !strings.Contains(restarted.View(), "Status cleared") {
		t.Fatal(restarted.View())
	}
	restarted, _ = advance(restarted, key("esc"))
	if !strings.Contains(restarted.View(), "No matching opportunities") {
		t.Fatal("undo changed current batch: " + restarted.View())
	}
	next := launch()
	if !strings.Contains(next.View(), "First") || strings.Contains(next.View(), "Second") {
		t.Fatal(next.View())
	}
}

func TestTerminalShowMoreAppendsWithoutReplacingCurrentBatch(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	feed := `[{"id":"one","company_name":"First","title":"Intern","category":"Software","active":true,"is_visible":true,"terms":["Summer 2027"],"locations":["Remote in USA"],"date_posted":1800000003,"url":"https://example.org/one"},{"id":"two","company_name":"Second","title":"Intern","category":"Software","active":true,"is_visible":true,"terms":["Summer 2027"],"locations":["Remote in USA"],"date_posted":1800000002,"url":"https://example.org/two"},{"id":"three","company_name":"Third","title":"Intern","category":"Software","active":true,"is_visible":true,"terms":["Summer 2027"],"locations":["Remote in USA"],"date_posted":1800000001,"url":"https://example.org/three"}]`
	m := tea.Model(tui.NewModel(psst.NewSession(source(func(context.Context) ([]byte, error) { return []byte(feed), nil })), func(string) error { return nil }))
	m, _ = advance(m, m.Init()())
	m, _ = advance(m, key("j"))
	m, _ = advance(m, key("j"))
	m, _ = advance(m, tea.KeyMsg{Type: tea.KeyEnter})
	m, _ = advance(m, key("1"))
	m, _ = advance(m, tea.KeyMsg{Type: tea.KeyEnter})
	m, _ = advance(m, key("a"))
	if strings.Contains(m.View(), "Second") {
		t.Fatal(m.View())
	}
	m, _ = advance(m, key("m"))
	if !strings.Contains(m.View(), "First") || !strings.Contains(m.View(), "Second") || !strings.Contains(m.View(), "Applied") {
		t.Fatal(m.View())
	}
	m, _ = advance(m, key("m"))
	if !strings.Contains(m.View(), "Third") || strings.Count(m.View(), "First") != 1 {
		t.Fatal(m.View())
	}
	m, _ = advance(m, key("m"))
	if !strings.Contains(m.View(), "No more matching opportunities") || strings.Count(m.View(), "Third") != 1 {
		t.Fatal(m.View())
	}
}

func TestTerminalFailedDecisionSaveDoesNotClaimApplied(t *testing.T) {
	configHome := filepath.Join(t.TempDir(), "config")
	if err := os.MkdirAll(configHome, 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", configHome)
	blocked := filepath.Join(t.TempDir(), "occupied")
	if err := os.WriteFile(blocked, []byte("file"), 0600); err != nil {
		t.Fatal(err)
	}
	s := psst.NewSession(source(func(context.Context) ([]byte, error) { return []byte(data), nil }))
	m := tea.Model(tui.NewModel(s, func(string) error { return nil }))
	m, _ = advance(m, m.Init()())
	s.SetDecisionsPath(filepath.Join(blocked, "decisions.json"))
	m, _ = advance(m, key("j"))
	m, _ = advance(m, key("j"))
	m, _ = advance(m, tea.KeyMsg{Type: tea.KeyEnter})
	m, _ = advance(m, key("1"))
	m, _ = advance(m, tea.KeyMsg{Type: tea.KeyEnter})
	m, _ = advance(m, key("o")) // browser result intentionally not processed: no status effect
	m, _ = advance(m, key("a"))
	if !strings.Contains(m.View(), "decision not saved") || strings.Contains(m.View(), "Applied") {
		t.Fatal(m.View())
	}
	m, _ = advance(m, key("h"))
	if !strings.Contains(m.View(), "No applied or dismissed") {
		t.Fatal(m.View())
	}
}
