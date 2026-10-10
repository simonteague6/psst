package tui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// shortcutBar emphasizes keys without changing the shortcut labels.
func shortcutBar(s string) string {
	var groups []string
	for _, group := range strings.Split(s, "   ") {
		key, description, _ := strings.Cut(group, " ")
		if alias, ok := strings.CutPrefix(description, "/ "); ok {
			otherKey, rest, _ := strings.Cut(alias, " ")
			key += " / " + otherKey
			description = rest
		}
		groups = append(groups, styled(key, accent, true)+" "+styled(description, muted, false))
	}
	return strings.Join(groups, "   ")
}

func noticeText(s string) string {
	for _, action := range []struct{ label, color string }{
		{"Marked as applied", appliedColor},
		{"Dismissed", dismissedColor},
		{"Status cleared", muted},
	} {
		if rest, ok := strings.CutPrefix(s, action.label+":"); ok {
			return styled(action.label, action.color, false) + styled(":"+text(rest), secondary, false)
		}
	}
	return styled(text(s), secondary, false)
}

func (m Model) helpWidth() int {
	if m.width < 20 || m.height < 7 {
		return max(1, m.width)
	}
	return min(48, m.width-6)
}

func (m Model) helpLines() []string {
	key := func(k, description string) string {
		return styled(k+strings.Repeat(" ", max(1, 15-ansi.StringWidth(k))), accent, true) + styled(description, primary, false)
	}
	lines := []string{
		styled("Navigation", accent, true),
		key("j/k or ↑/↓", "Move selection"),
		key("PgUp/PgDn", "Scroll"),
		"",
		styled("Opportunities", accent, true),
		key("o", "Open application link"),
		key("a", "Mark as applied"),
		key("d", "Dismiss"),
		key("u", "Clear status"),
		key("m", "Show more"),
		key("h", "Toggle history"),
	}
	return strings.Split(ansi.Hardwrap(strings.Join(lines, "\n"), m.helpWidth(), true), "\n")
}

func (m Model) helpPageSize() int {
	if m.width < 20 || m.height < 7 {
		return max(1, m.height-2)
	}
	return m.height - 6
}

func (m Model) helpView() string {
	base := m
	base.help = false
	base.scroll = m.returnScroll
	frame := strings.Split(base.View(), "\n")
	lines := m.helpLines()
	width := m.helpWidth()
	page := min(len(lines), m.helpPageSize())
	offset := min(max(0, m.scroll), max(0, len(lines)-page))
	body := lines[offset : offset+page]
	footer := shortcutBar("? / Esc close   q quit")
	if len(lines) > page {
		footer = shortcutBar("PgUp/PgDn scroll   ? close")
	}
	title := "─ Keybindings "
	panel := []string{styled("┌"+title+strings.Repeat("─", max(0, width-ansi.StringWidth(title)))+"┐", accent, false)}
	row := func(s string) string {
		s = ansi.Truncate(s, width, "")
		return styled("│", accent, false) + s + strings.Repeat(" ", max(0, width-ansi.StringWidth(s))) + styled("│", accent, false)
	}
	panel = append(panel, row(""))
	for _, line := range body {
		panel = append(panel, row(line))
	}
	panel = append(panel, row(""), row(footer), styled("└"+strings.Repeat("─", width)+"┘", accent, false))
	// Tiny terminals use a scrollable text view rather than an unusable border.
	if m.width < 20 || m.height < 7 {
		panel = append([]string{}, body...)
		if m.height >= 3 {
			panel = append([]string{styled("Keybindings", accent, true)}, panel...)
		}
		if m.height >= 2 {
			panel = append(panel, ansi.Truncate(footer, m.width, ""))
		}
	}
	x := max(0, (m.width-ansi.StringWidth(panel[0]))/2)
	if m.width < 20 || m.height < 7 {
		x = 0
	}
	y := max(0, (m.height-len(panel))/2)
	for i, line := range panel {
		if y+i >= len(frame) {
			break
		}
		line = paintBackground(ansi.Truncate(line, m.width-x, ""), blockBackground)
		end := min(m.width, x+ansi.StringWidth(line))
		frame[y+i] = ansi.Cut(frame[y+i], 0, x) + line + ansi.Cut(frame[y+i], end, m.width)
	}
	return strings.Join(frame, "\n")
}
