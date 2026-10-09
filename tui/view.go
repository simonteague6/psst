package tui

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/simonteague6/psst"
)

const (
	background         = "#1c2024"
	blockBackground    = "#292e33"
	selectedBackground = "#353c42"
	primary            = "#edf1f2"
	secondary          = "#c1cbd0"
	muted              = "#aab5bc"
	accent             = "#9ccae4"
	appliedColor       = "#94c9a0"
	dismissedColor     = "#e39797"
)

// text removes terminal control sequences from source data before layout.
func text(s string) string {
	return strings.Map(func(r rune) rune {
		if r < ' ' || r == 127 || (r >= 128 && r <= 159) {
			return ' '
		}
		return r
	}, ansi.Strip(s))
}

func styled(s, color string, bold bool) string {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Bold(bold).Render(s)
}

// paintBackground reasserts the row's fill after nested ANSI styles reset it.
// Lipgloss wrapping a styled string alone cannot restore background after resets.
var sgrSequence = regexp.MustCompile(`\x1b\[[0-9;]*m`)
var backgroundSequence = regexp.MustCompile(`\x1b\[48;[0-9;]*m`)

func paintBackground(row, color string) string {
	probe := lipgloss.NewStyle().Background(lipgloss.Color(color)).Render("x")
	fill := backgroundSequence.FindString(probe)
	if fill == "" { // terminals without color support
		return row
	}
	return fill + sgrSequence.ReplaceAllStringFunc(row, func(sequence string) string {
		return sequence + fill
	})
}

func statusColor(status psst.Status) string {
	switch status {
	case psst.Applied:
		return appliedColor
	case psst.Dismissed:
		return dismissedColor
	default:
		return muted
	}
}

func statusLabel(status psst.Status) string {
	switch status {
	case psst.Applied:
		return styled("Applied", appliedColor, true)
	case psst.Dismissed:
		return styled("Dismissed", dismissedColor, true)
	default:
		return ""
	}
}

// Status labels occupy the top padding row so actions never change card height.
func card(lines []string, selected bool, width int, status ...psst.Status) string {
	bg := blockBackground
	marker := "██"
	markerColor := muted
	if selected {
		bg = selectedBackground
		markerColor = accent
	}
	if len(status) > 0 {
		markerColor = statusColor(status[0])
	}
	if width < 4 {
		marker = "▎"
	}
	inner := max(1, width-4)
	if width < 4 {
		inner = width
	}
	var rows []string
	if width >= 4 {
		label := ""
		if len(status) > 0 {
			label = ansi.Truncate(statusLabel(status[0]), inner, "")
		}
		rows = append(rows, label)
	} else if selected {
		rows = append(rows, styled(marker, accent, false))
	}
	for _, line := range lines {
		rows = append(rows, strings.Split(ansi.Hardwrap(ansi.Wrap(line, inner, ""), inner, true), "\n")...)
	}
	if width >= 4 {
		rows = append(rows, "")
	}
	style := lipgloss.NewStyle().Foreground(lipgloss.Color(primary))
	for i, row := range rows {
		prefix := styled(marker, markerColor, false) + " "
		if width < 4 {
			prefix = ""
		}
		value := ansi.Truncate(prefix+row, width, "")
		rows[i] = paintBackground(style.Render(value+strings.Repeat(" ", max(0, width-ansi.StringWidth(value)))), bg)
	}
	return strings.Join(rows, "\n")
}

// compactWidth leaves room for the strip and padding, capped by the viewport.
func compactWidth(labels []string, available int) int {
	longest := 0
	for _, label := range labels {
		longest = max(longest, ansi.StringWidth(text(label)))
	}
	return min(available, longest+4)
}

func configDisplayPath(path string) string {
	if home, err := os.UserHomeDir(); err == nil {
		if relative, err := filepath.Rel(home, path); err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
			return filepath.Join("~", relative)
		}
	}
	return path
}

func (m Model) content(width int) (string, int) {
	var parts []string
	anchor := 0
	add := func(s string) {
		parts = append(parts, ansi.Hardwrap(ansi.Wrap(s, width, ""), width, true))
	}
	switch m.stage {
	case "loading":
		add("Loading source dataset…")
	case "error":
		add("Refresh error: " + text(m.notice))
	case "profile":
		add("Select one profile")
		profiles := m.session.Profiles()
		profileWidth := compactWidth(profiles, width)
		for i, name := range profiles {
			if i == m.profileIndex {
				anchor = lipgloss.Height(strings.Join(parts, "\n\n")) + 1
			}
			add(card([]string{styled(text(name), primary, true)}, i == m.profileIndex, profileWidth))
		}
		configLabel := "Profiles: "
		if m.session.CreatedConfig() {
			configLabel = "Created profiles: "
		}
		add(styled(configLabel+text(configDisplayPath(m.session.ConfigPath())), muted, false))
	case "count":
		add("Profile: " + text(m.session.Profiles()[m.profileIndex]))
		add(card([]string{"Requested count: " + m.input + "▏", "Enter how many opportunities you want."}, true, width))
	case "history":
		add("Excluded opportunities (all profiles)")
		history := m.session.History()
		if len(history) == 0 {
			add("No applied or dismissed opportunities.")
		}
		for i, d := range history {
			if i == m.historyIndex {
				anchor = lipgloss.Height(strings.Join(parts, "\n\n")) + 1
			}
			add(card([]string{styled(text(d.Role), primary, true), styled(text(d.Company), secondary, false)}, i == m.historyIndex, width, d.Status))
		}
	case "shortlist":
		if len(m.shortlist.Opportunities) > 0 {
			add("Found a few openings.")
		}
		// Session messages also carry empty/exhausted results and partial-match notices.
		if !(strings.HasPrefix(m.shortlist.Message, "Showing ") && strings.HasSuffix(m.shortlist.Message, " opportunities.")) {
			add(text(m.shortlist.Message))
		}
		if m.shortlist.Warning != "" {
			add(text(m.shortlist.Warning))
		}
		for i, opp := range m.shortlist.Opportunities {
			if i == m.selected {
				anchor = lipgloss.Height(strings.Join(parts, "\n\n")) + 1
			}
			status := m.statuses[opp.ID]
			lines := []string{styled(text(opp.Role), primary, true), styled(text(opp.Company), secondary, false)}
			lines = append(lines, "Locations: "+text(strings.Join(opp.Locations, ", ")), "Season: "+text(strings.Join(opp.Seasons, ", ")), styled("Added to source: "+text(opp.SourceAddedDate), muted, false))
			add(card(lines, i == m.selected, width, status))
		}
	}
	return strings.Join(parts, "\n\n"), anchor
}

func (m Model) footer() string {
	switch m.stage {
	case "profile":
		return "j/k navigate   Enter confirm   ? help   q quit"
	case "count":
		return "Enter confirm   Backspace edit   ? help   q quit"
	case "history":
		return "j/k navigate   u undo   Esc return   ? help   q quit"
	case "shortlist":
		return "j/k navigate   o open   a applied   d dismiss   u undo   m more   h history   ? help   q quit"
	default:
		return "? help   q quit"
	}
}

// layout reserves one row each for the header and shortcut bar.
func (m Model) layout() ([]string, int) {
	if m.help {
		return m.helpLines(), 0
	}
	content, anchor := m.content(m.contentWidth())
	return strings.Split(ansi.Hardwrap(content, m.contentWidth(), true), "\n"), anchor
}

func (m Model) contentWidth() int {
	if m.width >= 10 {
		return m.width - 4
	}
	return max(1, m.width)
}

func (m *Model) clampScroll() {
	lines, _ := m.layout()
	page := max(1, m.height-2)
	if m.help {
		page = m.helpPageSize()
	}
	m.scroll = min(max(0, m.scroll), max(0, len(lines)-page))
}

func (m *Model) followSelection() {
	lines, anchor := m.layout()
	page := max(1, m.height-2)
	// Preserve context when the selected block is already fully visible.
	end := anchor
	for end < len(lines) && (end == anchor || strings.TrimSpace(ansi.Strip(lines[end])) != "") {
		end++
	}
	if anchor < m.scroll || end > m.scroll+page {
		m.scroll = anchor
	}
	m.clampScroll()
}

func (m Model) View() string {
	if m.height < 1 || m.width < 1 {
		return ""
	}
	if m.help {
		return m.helpView()
	}
	lines, _ := m.layout()
	page := max(1, m.height-2)
	offset := min(max(0, m.scroll), max(0, len(lines)-page))
	header := styled("psst", accent, true)
	if m.notice != "" && m.stage != "error" {
		header += "  " + noticeText(m.notice)
	}
	rows := []string{header}
	if m.height == 1 {
		rows = lines[offset : offset+1]
	} else if m.height == 2 {
		rows = append(rows, lines[offset])
	} else {
		for i := 0; i < m.height-2; i++ {
			row := ""
			if offset+i < len(lines) {
				row = lines[offset+i]
			}
			rows = append(rows, row)
		}
		footer := m.footer()
		if len(lines) > page {
			footer = "PgUp/PgDn scroll   " + footer
		}
		if ansi.StringWidth(footer) > m.contentWidth() {
			footer = "? help   q quit"
			if m.contentWidth() < ansi.StringWidth(footer) {
				footer = "? help"
			}
		}
		rows = append(rows, shortcutBar(footer))
	}
	margin := ""
	if m.width >= 10 {
		margin = "  "
	}
	for i, row := range rows {
		row = ansi.Truncate(row, m.width-ansi.StringWidth(margin), "")
		padding := strings.Repeat(" ", max(0, m.width-ansi.StringWidth(margin)-ansi.StringWidth(row)))
		if backgroundSequence.MatchString(row) {
			rows[i] = paintBackground(margin, background) + row + paintBackground(padding, background)
		} else {
			rows[i] = paintBackground(margin+row+padding, background)
		}
	}
	return strings.Join(rows, "\n")
}
