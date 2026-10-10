package tui_test

import (
	"context"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/simonteague6/psst"
	"github.com/simonteague6/psst/tui"
)

func discovery(t *testing.T) tea.Model {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	var m tea.Model = tui.NewModel(psst.NewSession(source(func(context.Context) ([]byte, error) { return []byte(data), nil })), func(string) error { return nil })
	m, _ = m.Update(m.Init()())
	m, _ = m.Update(key("j"))
	m, _ = m.Update(key("j"))
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m, _ = m.Update(key("2"))
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	return m
}

func TestFullscreenResizeAndSelection(t *testing.T) {
	m := discovery(t)
	for _, size := range []tea.WindowSizeMsg{{Width: 80, Height: 24}, {Width: 32, Height: 10}, {Width: 12, Height: 6}, {Width: 1, Height: 1}} {
		m, _ = m.Update(size)
		view := m.View()
		lines := strings.Split(view, "\n")
		if len(lines) != size.Height {
			t.Fatalf("height %d: got %d", size.Height, len(lines))
		}
		for _, line := range lines {
			if ansi.StringWidth(line) > size.Width {
				t.Fatalf("overflow width %d: %q", size.Width, line)
			}
		}
	}
	m, _ = m.Update(tea.WindowSizeMsg{Width: 40, Height: 10})
	m, _ = m.Update(key("j"))
	if !strings.Contains(ansi.Strip(m.View()), "Engineer") {
		t.Fatal("selected role not visible: " + m.View())
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyPgDown})
	if !strings.Contains(ansi.Strip(m.View()), "Added to source") {
		t.Fatal("cannot scroll to selected details: " + m.View())
	}
	m, _ = m.Update(key("k"))
	if !strings.Contains(ansi.Strip(m.View()), "Intern") {
		t.Fatal("previous selected role not visible")
	}
}

func TestHistoryHidesSourceIDsAndHelpPreservesSelection(t *testing.T) {
	m := discovery(t)
	m, _ = m.Update(key("a"))
	m, _ = m.Update(key("h"))
	view := ansi.Strip(m.View())
	if strings.Contains(view, "source ID:") || strings.Contains(view, "one") || !strings.Contains(view, "Applied") || strings.Index(view, "Applied") > strings.Index(view, "Intern") {
		t.Fatal(view)
	}
	m, _ = m.Update(key("?"))
	if !strings.Contains(m.View(), "Keybindings") {
		t.Fatal(m.View())
	}
	m, _ = m.Update(key("u")) // help must not mutate the underlying history
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if !strings.Contains(m.View(), "Applied") {
		t.Fatal(m.View())
	}
}

func TestLongOpportunityDetailsRemainAccessible(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	feed := strings.Replace(data, "Intern", "Software Engineer Intern with a very long title", 1)
	feed = strings.Replace(feed, "Remote in USA", "Remote in USA, Austin TX, San Antonio TX, Dallas TX", 1)
	var m tea.Model = tui.NewModel(psst.NewSession(source(func(context.Context) ([]byte, error) { return []byte(feed), nil })), func(string) error { return nil })
	m, _ = m.Update(m.Init()())
	m, _ = m.Update(key("j"))
	m, _ = m.Update(key("j"))
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m, _ = m.Update(key("1"))
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m, _ = m.Update(tea.WindowSizeMsg{Width: 28, Height: 8})
	var seen strings.Builder
	for i := 0; i < 8; i++ {
		view := m.View()
		for _, line := range strings.Split(view, "\n") {
			if ansi.StringWidth(line) > 28 {
				t.Fatal("overflow: " + line)
			}
		}
		seen.WriteString(ansi.Strip(view))
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyPgDown})
	}
	for _, want := range []string{"Software Engineer", "Dallas", "TX", "Summer 2027", "2027-01-15"} {
		if !strings.Contains(seen.String(), want) {
			t.Fatalf("lost %q: %s", want, seen.String())
		}
	}
}

func TestUndoWithoutStatusIdentifiesOpportunity(t *testing.T) {
	m := discovery(t)
	m, _ = m.Update(key("u"))
	view := ansi.Strip(m.View())
	if !strings.Contains(view, "No applied or dismissed status for Intern at First") || strings.Contains(view, `"one"`) {
		t.Fatal(view)
	}
}

func TestDecisionStatusesDoNotMoveOpportunityDetails(t *testing.T) {
	m := discovery(t)
	m, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 30})
	positions := func(view string) map[string]int {
		result := make(map[string]int)
		for y, line := range strings.Split(ansi.Strip(view), "\n") {
			for _, label := range []string{"Intern", "Engineer", "Locations:", "Season:", "Added to source:"} {
				if strings.Contains(line, label) && !strings.Contains(line, "psst") {
					result[line] = y
				}
			}
		}
		return result
	}
	for _, width := range []int{80, 40, 28} {
		m, _ = m.Update(tea.WindowSizeMsg{Width: width, Height: 60})
		before := positions(m.View())
		if len(before) == 0 {
			t.Fatal("no opportunity details visible")
		}
		for _, action := range []string{"a", "d", "u"} {
			m, _ = m.Update(key(action))
			after := positions(m.View())
			for line, y := range before {
				if got, ok := after[line]; !ok || got != y {
					t.Fatalf("width %d: %s moved %q from row %d to %d", width, action, line, y, got)
				}
			}
		}
	}
}

func TestDecisionNoticeVisibleInShortTerminal(t *testing.T) {
	m := discovery(t)
	m, _ = m.Update(tea.WindowSizeMsg{Width: 60, Height: 10})
	m, _ = m.Update(key("a"))
	view := ansi.Strip(m.View())
	if strings.Count(view, "Marked as applied: Intern at First") != 1 || strings.Contains(view, "Saved locally") {
		t.Fatal("decision feedback missing or duplicated: " + view)
	}
	if strings.Index(view, "Applied") > strings.LastIndex(view, "Intern") {
		t.Fatal("status label must precede the role: " + view)
	}
	m, _ = m.Update(key("d"))
	if strings.Count(ansi.Strip(m.View()), "Dismissed: Intern at First") != 1 {
		t.Fatal(m.View())
	}
	m, _ = m.Update(key("u"))
	view = ansi.Strip(m.View())
	if strings.Count(view, "Status cleared: Intern at First") != 1 || strings.Contains(view, "Applied") || strings.Contains(view, "Dismissed") {
		t.Fatal(view)
	}
}

func TestPartialMatchExplanationIsPreserved(t *testing.T) {
	m := discovery(t)
	m, _ = m.Update(key("m"))
	if !strings.Contains(m.View(), "No more matching opportunities") {
		t.Fatal(m.View())
	}
}

func TestTwoRowTerminalShowsContent(t *testing.T) {
	m := discovery(t)
	m, _ = m.Update(tea.WindowSizeMsg{Width: 40, Height: 2})
	m, _ = m.Update(key("j"))
	for i := 0; i < 4; i++ {
		if strings.Contains(ansi.Strip(m.View()), "Engineer") {
			return
		}
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyPgDown})
	}
	t.Fatal("two-row terminal cannot reveal role: " + m.View())
}

func TestTinyWidthsKeepOpportunityTextAccessible(t *testing.T) {
	for _, width := range []int{1, 2, 3} {
		m := discovery(t)
		m, _ = m.Update(tea.WindowSizeMsg{Width: width, Height: 1})
		if !strings.Contains(ansi.Strip(m.View()), "▎") {
			t.Fatalf("width %d has no non-color selection marker", width)
		}
		var seen strings.Builder
		for i := 0; i < 180; i++ {
			seen.WriteString(strings.ReplaceAll(ansi.Strip(m.View()), " ", ""))
			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyPgDown})
		}
		for _, want := range []string{"Intern", "2027-01-15"} {
			if !strings.Contains(seen.String(), want) {
				t.Fatalf("width %d lost %q: %s", width, want, seen.String())
			}
		}
	}
}

func TestNarrowFooterRetainsHelpHint(t *testing.T) {
	m := discovery(t)
	m, _ = m.Update(tea.WindowSizeMsg{Width: 28, Height: 8})
	lines := strings.Split(ansi.Strip(m.View()), "\n")
	if !strings.Contains(lines[len(lines)-1], "? help") {
		t.Fatal(lines[len(lines)-1])
	}
	m, _ = m.Update(key("?"))
	m, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 30})
	if !strings.Contains(ansi.Strip(m.View()), "Move selection") || !strings.Contains(ansi.Strip(m.View()), "Toggle history") || strings.Contains(m.View(), "Backspace") {
		t.Fatal(m.View())
	}
}

func TestOpportunityPresentation(t *testing.T) {
	m := discovery(t)
	view := ansi.Strip(m.View())
	for _, want := range []string{"Found a few openings.", "Locations: Remote in USA", "Season: Summer 2027", "Added to source:"} {
		if !strings.Contains(view, want) {
			t.Fatalf("missing %q: %s", want, view)
		}
	}
	for _, hidden := range []string{"https://", "source ID:", "Shortlist", "Select one to review", "SIMULATED"} {
		if strings.Contains(view, hidden) {
			t.Fatalf("visible %q", hidden)
		}
	}
	if strings.Index(view, "Intern") > strings.Index(view, "First") {
		t.Fatal("role must precede company")
	}
	location := strings.Index(view, "Locations:")
	season := strings.Index(view, "Season:")
	if !strings.Contains(view[location:season], "\n") {
		t.Fatal("location and season share a line")
	}
}
