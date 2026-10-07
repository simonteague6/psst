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
				y  int
				bg string
			}{{selected, "#343c41"}, {unselected, "#282e33"}} {
				if target.y < 0 {
					if size.Width > 12 {
						t.Fatalf("missing card %s", target.bg)
					}
					continue
				}
				for y := target.y; y >= 0 && cells[y][2].bg == target.bg; y-- {
					checkCardRow(t, cells[y], y, size.Width, target.bg)
				}
				for y := target.y + 1; y < size.Height && cells[y][2].bg == target.bg; y++ {
					checkCardRow(t, cells[y], y, size.Width, target.bg)
				}
			}
		})
	}
}

func checkCardRow(t *testing.T, row []colorCell, y, width int, bg string) {
	t.Helper()
	for x := 2; x < width-2; x++ {
		if row[x].bg != bg {
			t.Fatalf("card (%d,%d) bg %s want %s glyph %q", x, y, row[x].bg, bg, row[x].glyph)
		}
	}
	if bg == "#343c41" && row[3].glyph != "▎" {
		t.Fatalf("selected marker missing at row %d: %q", y, row[3].glyph)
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
	for _, target := range []struct {
		y  int
		bg string
	}{{selected, "#343c41"}, {unselected, "#282e33"}} {
		if target.y < 0 {
			t.Fatalf("profile card %s not visible", target.bg)
		}
		for y := target.y; y >= 0 && cells[y][2].bg == target.bg; y-- {
			checkCardRow(t, cells[y], y, 80, target.bg)
		}
		for y := target.y + 1; y < len(cells) && cells[y][2].bg == target.bg; y++ {
			checkCardRow(t, cells[y], y, 80, target.bg)
		}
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
		for _, size := range []tea.WindowSizeMsg{{Width: 80, Height: 24}, {Width: 16, Height: 6}} {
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
