package tui

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/simonteague6/psst"
)

type loadResult struct{ err error }
type openResult struct{ err error }

// Model drives the public discovery session; browser opening is an injected effect.
type Model struct {
	session      *psst.Session
	open         func(string) error
	stage        string
	input        string
	shortlist    psst.Shortlist
	selected     int
	notice       string
	help         bool
	profileIndex int
	historyIndex int
	statuses     map[string]psst.Status
}

func NewModel(s *psst.Session, open func(string) error) Model {
	return Model{session: s, open: open, stage: "loading", statuses: make(map[string]psst.Status)}
}
func (m Model) Init() tea.Cmd {
	return func() tea.Msg { return loadResult{err: m.session.Load(context.Background())} }
}
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case loadResult:
		if v.err != nil {
			m.stage = "error"
			m.notice = v.err.Error()
		} else {
			m.stage = "profile"
		}
	case openResult:
		if v.err != nil {
			m.notice = "Could not open application link: " + v.err.Error()
		} else {
			m.notice = "Application link opened. No application status was changed."
		}
	case tea.KeyMsg:
		switch v.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
		if m.stage == "profile" {
			switch v.String() {
			case "j", "down":
				if m.profileIndex < len(m.session.Profiles())-1 {
					m.profileIndex++
				}
			case "k", "up":
				if m.profileIndex > 0 {
					m.profileIndex--
				}
			case "enter":
				if err := m.session.SelectProfile(m.session.Profiles()[m.profileIndex]); err != nil {
					m.notice = err.Error()
				} else {
					m.stage = "count"
					m.notice = ""
				}
			}
		} else if m.stage == "count" {
			switch v.Type {
			case tea.KeyBackspace:
				if len(m.input) > 0 {
					m.input = m.input[:len(m.input)-1]
				}
				return m, nil
			case tea.KeyEnter:
				count, err := strconv.Atoi(m.input)
				if err != nil {
					m.notice = "Enter a positive requested count."
					return m, nil
				}
				result, err := m.session.Shortlist(count)
				if err != nil {
					m.notice = err.Error()
					return m, nil
				}
				m.shortlist = result
				m.stage = "shortlist"
				m.notice = ""
				return m, nil
			case tea.KeyRunes:
				for _, c := range v.Runes {
					if c >= '0' && c <= '9' {
						m.input += string(c)
					} else {
						m.notice = "Enter a positive requested count."
					}
				}
			}
		} else if m.stage == "history" {
			history := m.session.History()
			switch v.String() {
			case "j", "down":
				if m.historyIndex < len(history)-1 {
					m.historyIndex++
				}
			case "k", "up":
				if m.historyIndex > 0 {
					m.historyIndex--
				}
			case "u":
				if len(history) > 0 {
					id := history[m.historyIndex].ID
					if err := m.session.Undo(id); err != nil {
						m.notice = err.Error()
					} else {
						delete(m.statuses, id)
						m.notice = "Undone decision for " + history[m.historyIndex].Company + ". Eligible for future selection."
						if m.historyIndex >= len(history)-1 && m.historyIndex > 0 {
							m.historyIndex--
						}
					}
				}
			case "esc", "h":
				m.stage = "shortlist"
			}
		} else if m.stage == "shortlist" {
			switch v.String() {
			case "m":
				batch, err := m.session.ShowMore()
				if err != nil {
					m.notice = err.Error()
				} else {
					m.shortlist.Opportunities = append(m.shortlist.Opportunities, batch.Opportunities...)
					m.shortlist.Message = batch.Message
					m.notice = ""
				}
			case "h":
				m.stage = "history"
				m.historyIndex = 0
				m.notice = ""
			case "a", "d", "u":
				if len(m.shortlist.Opportunities) > 0 {
					opp := m.shortlist.Opportunities[m.selected]
					if v.String() == "u" {
						if err := m.session.Undo(opp.ID); err != nil {
							m.notice = err.Error()
						} else {
							delete(m.statuses, opp.ID)
							m.notice = "Undone decision for " + opp.Company + ". Eligible for future selection."
						}
					} else {
						status := psst.Applied
						if v.String() == "d" {
							status = psst.Dismissed
						}
						if err := m.session.Decide(opp.ID, status); err != nil {
							m.notice = err.Error()
						} else {
							m.statuses[opp.ID] = status
							m.notice = strings.ToUpper(string(status[:1])) + string(status[1:]) + " " + opp.Company + ". Saved locally."
						}
					}
				}
			case "j", "down":
				if m.selected < len(m.shortlist.Opportunities)-1 {
					m.selected++
				}
			case "k", "up":
				if m.selected > 0 {
					m.selected--
				}
			case "?":
				m.help = !m.help
			case "o":
				if len(m.shortlist.Opportunities) > 0 {
					link := m.shortlist.Opportunities[m.selected].ApplicationURL
					return m, func() tea.Msg { return openResult{err: m.open(link)} }
				}
			}
		}
	}
	return m, nil
}
func (m Model) View() string {
	var b strings.Builder
	b.WriteString("Psst — Fresh internship leads. Pick a few. Go apply.\n")
	switch m.stage {
	case "loading":
		b.WriteString("Loading source dataset…\n")
	case "error":
		b.WriteString("Refresh error: " + m.notice + "\n")
	case "profile":
		if m.session.CreatedConfig() {
			fmt.Fprintf(&b, "Example configuration created: %s\n", m.session.ConfigPath())
		} else {
			fmt.Fprintf(&b, "Edit profiles in %s\n", m.session.ConfigPath())
		}
		b.WriteString("Select one profile (j/k or arrows, Enter confirm; q quit):\n")
		for i, name := range m.session.Profiles() {
			marker := " "
			if i == m.profileIndex {
				marker = ">"
			}
			fmt.Fprintf(&b, "%s %s\n", marker, name)
		}
	case "count":
		fmt.Fprintf(&b, "Profile: %s. Requested count: %s\nEnter count, Enter confirm; q quit.\n", m.session.Profiles()[m.profileIndex], m.input)
	case "history":
		b.WriteString("Excluded opportunities (all profiles):\n")
		history := m.session.History()
		if len(history) == 0 {
			b.WriteString("No applied or dismissed opportunities.\n")
		}
		for i, d := range history {
			marker := " "
			if i == m.historyIndex {
				marker = ">"
			}
			fmt.Fprintf(&b, "%s %s — %s [%s] (source ID: %s)\n", marker, d.Company, d.Role, d.Status, d.ID)
		}
		b.WriteString("j/k or arrows navigate; u undo selected decision; Esc or h return; q quit.\n")
	case "shortlist":
		b.WriteString(m.shortlist.Message + "\n")
		if m.shortlist.Warning != "" {
			b.WriteString(m.shortlist.Warning + "\n")
		}
		for i, opp := range m.shortlist.Opportunities {
			marker := " "
			if i == m.selected {
				marker = ">"
			}
			fmt.Fprintf(&b, "%s %d. %s — %s", marker, i+1, opp.Company, opp.Role)
			if status := m.statuses[opp.ID]; status != "" {
				fmt.Fprintf(&b, " [%s]", status)
			}
			fmt.Fprintf(&b, "\n    Locations: %s | Season: %s | Added to source: %s\n    Apply: %s\n", strings.Join(opp.Locations, ", "), strings.Join(opp.Seasons, ", "), opp.SourceAddedDate, opp.ApplicationURL)
		}
		b.WriteString("j/k or arrows navigate; o open link; a applied; d dismiss; u undo; m show more; h history; ? help; q quit.\n")
		if m.help {
			b.WriteString("Help: Opening a link does not apply for you. Check eligibility at the application page. Remote geography is the source label, not a US eligibility claim.\n")
		}
	}
	if m.notice != "" && m.stage != "error" {
		b.WriteString(m.notice + "\n")
	}
	return b.String()
}
