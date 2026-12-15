package chrome

import (
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/arthurdaquinosilva/tuikit/format"
	"github.com/arthurdaquinosilva/tuikit/layout"
	"github.com/arthurdaquinosilva/tuikit/style"
)

// Timeline is the footer of an app showing its past: the moment shown and
// how long ago it was, a bar for all the readings the app remembers, with
// the moments worth jumping to marked on it, then key hints or a status.
//
//	◀ 15:01:02  16s ago  ●━━━▲━━━━━━━┃───────  esc live   [ ] step
//
// The app keeps the readings; the timeline knows them by position, the
// oldest being 0.
type Timeline struct {
	Time  time.Time     // the moment shown, in the time zone to show it in
	Ago   time.Duration // how long before the present it was
	Pos   int           // its reading's position
	Len   int           // how many readings there are
	Marks []Mark
	Right string // hints or a status, already styled; cut when too long
}

// Mark is a moment worth jumping to.
type Mark struct {
	Pos   int
	Glyph string // one cell wide
	Color lipgloss.Color
	Rank  int // where marks share a cell, the highest shows
}

// parts places the bar between the moment shown and the right side.
func (t Timeline) parts(w int) (when, right string, barX, barW int) {
	when = "  " + style.FG(style.C.Purple).Render("◀") + " " + style.S.Text.Render(t.Time.Format("15:04:05")) +
		style.S.Muted.Render("  "+format.Elapsed(t.Ago)+" ago")
	whenW := layout.Width(when)
	// The bar gets at least a third of the width; a long status is cut.
	rightW := min(layout.Width(t.Right), max(0, w-whenW-4-max(12, w/3)))
	barX = whenW + 2
	return when, layout.Fit(t.Right, rightW), barX, max(0, w-barX-rightW-3)
}

// cell is where on a bar barW wide the reading at pos is.
func (t Timeline) cell(pos, barW int) int {
	if barW <= 1 || t.Len <= 1 {
		return barW - 1
	}
	return pos * (barW - 1) / (t.Len - 1)
}

// Render draws the timeline as one line, w wide.
func (t Timeline) Render(w int) string {
	when, right, _, barW := t.parts(w)
	marks := make([]*Mark, barW)
	for i := range t.Marks {
		m := &t.Marks[i]
		if c := t.cell(m.Pos, barW); c >= 0 && c < barW && (marks[c] == nil || m.Rank > marks[c].Rank) {
			marks[c] = m
		}
	}
	cur := t.cell(t.Pos, barW)
	var b strings.Builder
	for i, m := range marks {
		switch {
		case i == cur:
			b.WriteString(style.FG(style.C.Purple).Render("┃"))
		case m != nil:
			b.WriteString(style.FG(m.Color).Render(m.Glyph))
		case i < cur:
			b.WriteString(style.S.Subtle.Render("━"))
		default:
			b.WriteString(style.S.Faint.Render("─"))
		}
	}
	return layout.Fit(when+"  "+b.String()+"  "+right, w)
}

// PosAt is the position of the reading under column x of a timeline w
// wide, for a click; ok is false outside the bar.
func (t Timeline) PosAt(x, w int) (pos int, ok bool) {
	_, _, barX, barW := t.parts(w)
	c := x - barX
	if c < 0 || c >= barW || t.Len == 0 {
		return 0, false
	}
	if barW == 1 || t.Len == 1 {
		return t.Len - 1, true
	}
	return (c*(t.Len-1) + (barW-1)/2) / (barW - 1), true
}
