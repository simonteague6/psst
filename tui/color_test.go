package tui_test

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
	"github.com/simonteague6/psst"
	"github.com/simonteague6/psst/tui"
)

// effectiveCells interprets SGR background state as a terminal would, including
// resets emitted by nested styles. Unpainted cells retain the terminal default.
type colorCell struct{ glyph, bg string }

var sgr = regexp.MustCompile(`^\x1b\[([0-9;]*)m`)

func effectiveCells(frame string) [][]colorCell {
	var rows [][]colorCell
	row := []colorCell{}
	bg := "default"
	for len(frame) > 0 {
		if frame[0] == '\x1b' {
			if match := sgr.FindStringSubmatch(frame); match != nil {
				params := strings.Split(match[1], ";")
				for i := 0; i < len(params); i++ {
					n, _ := strconv.Atoi(params[i])
					switch n {
					case 0, 49:
						bg = "default"
					case 48:
						if i+4 < len(params) && params[i+1] == "2" {
							bg = fmt.Sprintf("#%02x%02x%02x", decimal(params[i+2]), decimal(params[i+3]), decimal(params[i+4]))
							i += 4
						}
					}
				}
				frame = frame[len(match[0]):]
				continue
			}
			// Skip other CSI control sequences, never treat their bytes as cells.
			if strings.HasPrefix(frame, "\x1b[") {
				if end := strings.IndexAny(frame[2:], "mABCDEFGHJKSTfhl"); end >= 0 {
					frame = frame[end+3:]
					continue
				}
			}
		}
		r, size := utf8.DecodeRuneInString(frame)
		frame = frame[size:]
		if r == '\n' {
			rows = append(rows, row)
			row = nil
			continue
		}
		width := ansi.StringWidth(string(r))
		for j := 0; j < width; j++ {
			row = append(row, colorCell{string(r), bg})
		}
	}
	rows = append(rows, row)
	return rows
}
func decimal(s string) int { n, _ := strconv.Atoi(s); return n }

func TestFramePaintsEffectiveBackground(t *testing.T) {
	previous := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(previous) })
	for _, size := range []tea.WindowSizeMsg{{Width: 203, Height: 48}, {Width: 80, Height: 24}, {Width: 12, Height: 8}, {Width: 3, Height: 3}, {Width: 1, Height: 1}} {
		t.Run(fmt.Sprintf("%dx%d", size.Width, size.Height), func(t *testing.T) {
			m := discovery(t)
			m, _ = m.Update(size)
			cells := effectiveCells(m.View())
			if len(cells) != size.Height {
				t.Fatalf("rows: %d", len(cells))
			}
			for y, row := range cells {
				if len(row) != size.Width {
					t.Fatalf("row %d width %d", y, len(row))
				}
				for x, c := range row {
					if c.bg == "default" {
						t.Fatalf("unpainted cell (%d,%d) %q", x, y, c.glyph)
					}
				}
			}
			if size.Width < 10 {
				return
			}
			for _, y := range []int{0, size.Height - 1} {
				for x := 0; x < size.Width; x++ {
					if cells[y][x].bg != "#1c2024" {
						t.Fatalf("frame (%d,%d) bg %s glyph %q", x, y, cells[y][x].bg, cells[y][x].glyph)
					}
				}
			}
			selected, unselected := -1, -1
			for y, row := range cells {
				var s strings.Builder
				for _, c := range row {
					s.WriteString(c.glyph)
				}
				if strings.Contains(s.String(), "Intern") {
					selected = y
				}
				if strings.Contains(s.String(), "Engineer") {
					unselected = y
				}
			}
			for _, target := range []struct {
				name string
				y    int
				bg   string
			}{{"Intern", selected, "#343c41"}, {"Engineer", unselected, "#282e33"}} {
				if target.y < 0 && size.Width <= 12 {
					continue
				}
				assertCardRectangle(t, cells, target.name, target.y, size.Width, target.bg, 7)
			}
		})
	}
}

// assertCardRectangle checks every cell in the contiguous block around a named text row.
// At full width the expected height also detects missing top or bottom padding.
func assertCardRectangle(t *testing.T, cells [][]colorCell, name string, textY, width int, bg string, fullWidthRows int) {
	t.Helper()
	if textY < 0 {
		t.Fatalf("missing card %s", name)
	}
	if cells[textY][2].bg != bg {
		t.Fatalf("%s text row (%d,%d) bg %s want %s", name, 2, textY, cells[textY][2].bg, bg)
	}
	start, end := textY, textY
	for start > 0 && cells[start-1][2].bg == bg {
		start--
	}
	for end+1 < len(cells) && cells[end+1][2].bg == bg {
		end++
	}
	if width >= 80 && end-start+1 != fullWidthRows {
		t.Fatalf("%s rectangle spans rows %d..%d, want %d rows", name, start, end, fullWidthRows)
	}
	if width >= 80 && textY != start+1 {
		t.Fatalf("%s missing top padding row: text %d, start %d", name, textY, start)
	}
	if width >= 80 {
		for _, y := range []int{start - 1, end + 1} {
			if y >= 0 && y < len(cells) && cells[y][2].bg != "#1c2024" {
				t.Fatalf("%s outside rectangle row %d bg %s", name, y, cells[y][2].bg)
			}
		}
	}
	cardRight := 2
	for cardRight < width && cells[textY][cardRight].bg == bg {
		cardRight++
	}
	for y := start; y <= end; y++ {
		if width >= 80 {
			for _, x := range []int{0, 1, width - 2, width - 1} {
				if cells[y][x].bg != "#1c2024" {
					t.Fatalf("%s margin (%d,%d) bg %s", name, x, y, cells[y][x].bg)
				}
			}
		}
		for x := 2; x < cardRight; x++ {
			if cells[y][x].bg != bg {
				t.Fatalf("%s card (%d,%d) bg %s want %s glyph %q", name, x, y, cells[y][x].bg, bg, cells[y][x].glyph)
			}
		}
		if cells[textY][2].glyph == "█" {
			if cells[y][2].glyph != "█" || cells[y][3].glyph != "█" {
				t.Fatalf("%s status rail missing at row %d", name, y)
			}
		} else if bg == "#343c41" && cells[y][3].glyph != "▎" {
			t.Fatalf("%s selected marker missing at row %d: %q", name, y, cells[y][3].glyph)
		}
	}
}

func TestProfileCardsPaintSelectedAndUnselectedRows(t *testing.T) {
	previous := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(previous) })
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	var m tea.Model = tui.NewModel(psst.NewSession(source(func(context.Context) ([]byte, error) { return []byte(data), nil })), func(string) error { return nil })
	m, _ = m.Update(m.Init()())
	m, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	cells := effectiveCells(m.View())
	selected, unselected := -1, -1
	for y, row := range cells {
		var s strings.Builder
		for _, c := range row {
			s.WriteString(c.glyph)
		}
		if strings.Contains(s.String(), "California in-person") {
			selected = y
		}
		if strings.Contains(s.String(), "Remote") {
			unselected = y
		}
	}
	assertCardRectangle(t, cells, "California in-person", selected, 80, "#343c41", 3)
	assertCardRectangle(t, cells, "Remote", unselected, 80, "#282e33", 3)
	for _, y := range []int{selected, unselected} {
		for x := 2; x < 26; x++ {
			if cells[y][x].bg == "#1c2024" {
				t.Fatalf("profile card ends before longest name plus padding at column %d", x)
			}
		}
		for x := 26; x < 80; x++ {
			if cells[y][x].bg != "#1c2024" {
				t.Fatalf("profile card exceeds longest name plus padding at column %d", x)
			}
		}
	}
}

func TestHistoryCardsPaintSelectedAndUnselectedRectangles(t *testing.T) {
	previous := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(previous) })
	m := discovery(t)
	m, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m, _ = m.Update(key("a"))
	m, _ = m.Update(key("j"))
	m, _ = m.Update(key("d"))
	m, _ = m.Update(key("h"))
	cells := effectiveCells(m.View())
	for _, target := range []struct {
		name string
		bg   string
	}{{"Intern", "#343c41"}, {"Engineer", "#282e33"}} {
		textY := -1
		for y, row := range cells {
			var line strings.Builder
			for _, cell := range row {
				line.WriteString(cell.glyph)
			}
			if strings.Contains(line.String(), target.name) {
				textY = y
				break
			}
		}
		assertCardRectangle(t, cells, target.name, textY, 80, target.bg, 4)
	}
}

func TestOtherScreensPaintTerminalCells(t *testing.T) {
	previous := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(previous) })
	m := discovery(t)
	for _, stage := range []struct {
		name string
		keys []string
	}{{"opportunities", nil}, {"history", []string{"a", "h"}}, {"help", []string{"?"}}, {"back", []string{"esc"}}} {
		for _, k := range stage.keys {
			m, _ = m.Update(key(k))
		}
		for _, size := range []tea.WindowSizeMsg{{Width: 80, Height: 24}, {Width: 20, Height: 7}, {Width: 16, Height: 6}, {Width: 3, Height: 3}, {Width: 1, Height: 1}} {
			m, _ = m.Update(size)
			cells := effectiveCells(m.View())
			for y, row := range cells {
				if len(row) != size.Width {
					t.Fatalf("%s row %d width %d", stage.name, y, len(row))
				}
				for x, c := range row {
					if c.bg == "default" {
						t.Fatalf("%s unpainted (%d,%d)", stage.name, x, y)
					}
				}
			}
		}
	}
}
