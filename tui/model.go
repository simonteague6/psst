package tui

import (
	"context"
	"strconv"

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
	width        int
	height       int
	scroll       int
	returnScroll int
}

func NewModel(s *psst.Session, open func(string) error) Model {
	return Model{session: s, open: open, stage: "loading", width: 100, height: 60, statuses: make(map[string]psst.Status)}
}
func (m Model) Init() tea.Cmd {
	return func() tea.Msg { return loadResult{err: m.session.Load(context.Background())} }
}
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	previousStage, previousSelected, previousProfile, previousHistory := m.stage, m.selected, m.profileIndex, m.historyIndex
	switch v := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = max(1, v.Width), max(1, v.Height)
		if m.help {
			m.clampScroll()
		} else {
			m.followSelection()
		}
		return m, nil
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
			m.notice = "Opened application link"
		}
	case tea.KeyMsg:
		switch v.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
		switch v.String() {
		case "?":
			if m.help {
				m.help = false
				m.scroll = m.returnScroll
				m.clampScroll()
			} else {
				m.returnScroll = m.scroll
				m.help = true
				m.scroll = 0
			}
			return m, nil
		case "pgdown", "ctrl+d":
			m.scroll += max(1, m.height-3)
			m.clampScroll()
			return m, nil
		case "pgup", "ctrl+u":
			m.scroll -= max(1, m.height-3)
			m.clampScroll()
			return m, nil
		}
		if m.help {
			if v.String() == "esc" {
				m.help = false
				m.scroll = m.returnScroll
				m.clampScroll()
			}
			return m, nil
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
						m.notice = "Status cleared: " + history[m.historyIndex].Role + " at " + history[m.historyIndex].Company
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
							m.notice = "Status cleared: " + opp.Role + " at " + opp.Company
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
							action := "Marked as applied"
							if status == psst.Dismissed {
								action = "Dismissed"
							}
							m.notice = action + ": " + opp.Role + " at " + opp.Company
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
			case "o":
				if len(m.shortlist.Opportunities) > 0 {
					link := m.shortlist.Opportunities[m.selected].ApplicationURL
					return m, func() tea.Msg { return openResult{err: m.open(link)} }
				}
			}
		}
	}
	if m.stage != previousStage {
		m.scroll = 0
		m.followSelection()
	} else if m.selected != previousSelected || m.profileIndex != previousProfile || m.historyIndex != previousHistory {
		m.followSelection()
	}
	m.clampScroll()
	return m, nil
}
