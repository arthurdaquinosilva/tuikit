package widget

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"github.com/arthurdaquinosilva/tuikit/frametest"
	"github.com/arthurdaquinosilva/tuikit/style"
)

func TestFitColumns(t *testing.T) {
	cols := []Column{
		{ID: 1, Title: "PID", Width: 7, Right: true},
		{ID: 2, Title: "USER", Width: 10, Prio: 3},
		{ID: 3, Title: "BAR", Width: 10, Prio: 7},
		{ID: 4, Title: "CPU", Width: 6, Right: true},
		{ID: 5, Title: "COMMAND", Width: 24, Flex: true},
	}
	ids := func(cs []Column) (s string) {
		for _, c := range cs {
			s += fmt.Sprintf("%d:%d ", c.ID, c.Width)
		}
		return s
	}
	for _, tc := range []struct {
		w    int
		want string
	}{
		{100, "1:7 2:10 3:10 4:6 5:59 "}, // 7+10+10+6 + 4 gaps of 2 = 41
		{60, "1:7 2:10 4:6 5:31 "},       // the bar drops first
		{50, "1:7 4:6 5:33 "},            // then the user
		{30, "1:7 4:6 5:13 "},            // nothing left to drop: the flex column shrinks
		{10, "1:7 4:6 5:8 "},             // but not below 8
	} {
		if got := ids(FitColumns(cols, tc.w)); got != tc.want {
			t.Errorf("w=%d: %s, want %s", tc.w, got, tc.want)
		}
	}
	if cols[4].Width != 24 {
		t.Error("FitColumns changed its argument")
	}
}

func TestCursor(t *testing.T) {
	var c Cursor
	c.Move(15, 40, 10)
	if c.Pos != 15 || c.Offset != 6 {
		t.Errorf("down: %+v", c)
	}
	c.Move(-100, 40, 10)
	if c.Pos != 0 || c.Offset != 0 {
		t.Errorf("up past the top: %+v", c)
	}
	c = Cursor{Pos: 30, Offset: 25}
	c.Scroll(12, 10) // the list shrank under the cursor
	if c.Pos != 11 || c.Offset != 2 {
		t.Errorf("shrunk: %+v", c)
	}
}

func TestTableFillsItsCard(t *testing.T) {
	for _, cards := range style.CardStyles() {
		frametest.WithCards(t, cards)
		testTableFillsItsCard(t)
	}
}

func testTableFillsItsCard(t *testing.T) {
	cols := []Column{
		{ID: 0, Title: "NAME", Width: 10, Flex: true},
		{ID: 1, Title: "CPU", Width: 5, Right: true, Active: true},
		{ID: 2, Title: "", Width: 8, Prio: 2},
	}
	for _, theme := range style.Names() {
		frametest.WithTheme(t, theme, termenv.TrueColor)
		for _, n := range []int{0, 3, 50} {
			for _, sz := range [][2]int{{20, 6}, {50, 10}, {120, 30}} {
				w, h := sz[0], sz[1]
				tb := Table{Columns: cols, Rows: n, Cursor: Cursor{Pos: 7}, Empty: "nothing here",
					Cell: func(i int, c Column, sel bool) string {
						switch c.ID {
						case 0:
							return fmt.Sprintf("row-%d-\x1b[31mred\x1b[0m-and-long", i)
						case 1:
							return fmt.Sprint(i)
						}
						if sel {
							return PlainBar(0.5, c.Width)
						}
						return Bar(0.5, c.Width, style.C.Accent)
					}}
				lines := strings.Split(tb.Render("Things", "info", w, h, true), "\n")
				if len(lines) != h {
					t.Fatalf("%s %dx%d n=%d: %d lines", theme, w, h, n, len(lines))
				}
				for i, l := range lines {
					if ansi.StringWidth(l) != w {
						t.Fatalf("%s %dx%d n=%d: line %d is %d wide: %q", theme, w, h, n, i, ansi.StringWidth(l), ansi.Strip(l))
					}
				}
				frame := ansi.Strip(strings.Join(lines, "\n"))
				if pos := fmt.Sprintf("1–%d of 50", CardBody(h)-1); n == 50 && h == 30 && !strings.Contains(frame, pos) {
					t.Errorf("%dx%d: no position in %s", w, h, frame)
				}
				if n == 0 && h >= 10 && !strings.Contains(frame, "nothing here") {
					t.Errorf("%dx%d: empty table says nothing", w, h)
				}
			}
		}
	}
}

// Count says what the rows in view show: by default the rows themselves,
// and with Count, the items they belong to.
func TestTableCount(t *testing.T) {
	cols := []Column{{ID: 0, Title: "NAME", Width: 10, Flex: true}}
	cell := func(i int, c Column, sel bool) string { return fmt.Sprint(i) }
	tb := Table{Columns: cols, Rows: 30, Cell: cell, Cursor: Cursor{Pos: 12}}
	rows := TableRows(12, 0)
	if got := ansi.Strip(tb.Render("Things", "", 60, 12, true)); !strings.Contains(got, fmt.Sprintf("%d–13 of 30", 14-rows)) {
		t.Errorf("rows counted wrong:\n%s", got)
	}
	// Two rows an item: rows 0–1 are item 1, 2–3 item 2, and so on.
	var gotFirst, gotLast int
	tb.Count = func(first, last int) (int, int, int) {
		gotFirst, gotLast = first, last
		return first/2 + 1, last/2 + 1, 15
	}
	got := ansi.Strip(tb.Render("Things", "", 60, 12, true))
	if gotFirst != 13-rows || gotLast != 12 {
		t.Errorf("Count asked for rows %d–%d, want %d–12", gotFirst, gotLast, 13-rows)
	}
	if want := fmt.Sprintf("%d–7 of 15", (13-rows)/2+1); !strings.Contains(got, want) {
		t.Errorf("want %q in:\n%s", want, got)
	}
}

// Width is the card a table needs to show every cell in full: no less
// than its widest row, and drawn that wide nothing is cut.
func TestTableWidth(t *testing.T) {
	names := []string{"main.go", "internal/server/limiter.go", "go.mod"}
	tb := Table{
		Columns: []Column{{ID: 0, Title: "STATE", Width: 8}, {ID: 1, Title: "PATH", Width: 12, Flex: true}},
		Rows:    len(names),
		Cell: func(i int, c Column, _ bool) string {
			if c.ID == 0 {
				return "modified"
			}
			return names[i]
		},
	}
	w := tb.Width()
	if want := 8 + TableGap + len("internal/server/limiter.go") + CardInnerPad; w != want {
		t.Errorf("Width = %d, want %d", w, want)
	}
	got := ansi.Strip(tb.Render("Files", "", w, 10, false))
	if strings.Contains(got, "…") || !strings.Contains(got, "internal/server/limiter.go") {
		t.Errorf("drawn %d wide, a cell is cut:\n%s", w, got)
	}
	tb.Above = []string{strings.Repeat("x", 60)}
	if tb.Width() != 60+CardInnerPad {
		t.Errorf("a wider line above: Width = %d", tb.Width())
	}
}
