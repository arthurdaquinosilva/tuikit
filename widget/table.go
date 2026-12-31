package widget

import (
	"fmt"
	"strings"

	"github.com/arthurdaquinosilva/tuikit/layout"
	"github.com/arthurdaquinosilva/tuikit/style"
)

// Column is one column of a Table.
type Column struct {
	ID     int    // the app's name for the column, handed back to Table.Cell
	Title  string // shown muted above the column
	Width  int    // in cells; for the Flex column, the least it needs
	Right  bool   // right-align the title and the cells: numbers
	Prio   int    // 0 never drops; when space runs short, the highest Prio drops first
	Flex   bool   // takes the width left over, as a name or command column does; at most one
	Active bool   // the title is set in the accent colour: the column the rows are sorted by
}

// TableGap is the whitespace between a table's columns.
const TableGap = 2

// minFlex is the narrowest a flex column becomes when nothing else can
// drop.
const minFlex = 8

// FitColumns returns the columns to show in w cells: it drops columns,
// highest Prio first and of equal ones the rightmost, until the rest fit
// with TableGap between them, then gives the width left over to the Flex
// column. Columns with Prio 0 never drop.
func FitColumns(cols []Column, w int) []Column {
	out := append([]Column(nil), cols...)
	need := func() int {
		n := 0
		for i, c := range out {
			if i > 0 {
				n += TableGap
			}
			n += c.Width
		}
		return n
	}
	for need() > w {
		worst := -1
		for i, c := range out {
			if c.Prio > 0 && (worst < 0 || c.Prio > out[worst].Prio || (c.Prio == out[worst].Prio && i > worst)) {
				worst = i
			}
		}
		if worst < 0 {
			break
		}
		out = append(out[:worst], out[worst+1:]...)
	}
	for i := range out {
		if out[i].Flex {
			others := need() - out[i].Width
			out[i].Width = max(w-others, min(out[i].Width, minFlex))
			break
		}
	}
	return out
}

// Cursor is the selected row of a list and the first row in view.
type Cursor struct {
	Pos, Offset int
}

// Move shifts the selection by d within n rows and scrolls so that it
// stays in a window rows tall.
func (c *Cursor) Move(d, n, rows int) {
	c.Pos = max(0, min(n-1, c.Pos+d))
	c.Scroll(n, rows)
}

// Scroll adjusts Offset so that Pos is in a window rows tall over n rows,
// without leaving empty rows at the end.
func (c *Cursor) Scroll(n, rows int) {
	if rows <= 0 {
		return
	}
	c.Pos = max(0, min(n-1, c.Pos))
	if c.Pos < c.Offset {
		c.Offset = c.Pos
	}
	if c.Pos >= c.Offset+rows {
		c.Offset = c.Pos - rows + 1
	}
	if top := n - rows; c.Offset > top {
		c.Offset = top
	}
	if c.Offset < 0 {
		c.Offset = 0
	}
}

// Table is a list of rows under column titles, drawn in a card: the
// selected row highlighted, the window scrolled to keep it in view.
type Table struct {
	Columns []Column
	Rows    int // how many rows there are
	// Cell renders row i's column c. For the selected row it must return
	// plain text, as the selection paints its own colours. Cells are
	// fitted to the column's width, so a cell that already is that wide
	// (a bar, pre-aligned text) is drawn exactly as returned.
	Cell   func(i int, c Column, selected bool) string
	Cursor Cursor
	Above  []string // lines above the column titles, such as a toolbar
	Empty  string   // said, muted, when there are no rows
	// Count, when set, says what the rows first to last (counted from 0)
	// show, for the info's "1–20 of 312": the items from to to (counted
	// from 1) of total. A list whose items take more than one row, such as
	// a graph with lines between its commits, counts its items.
	Count func(first, last int) (from, to, total int)
}

// Width is how wide a card the table needs to show every column in full:
// the widest cell (or title) of each column, the gaps between them, the
// lines above, and the card's border and padding. It reads at most the
// first tableWidthRows rows. An app splitting the screen gives a list this
// much and its detail the rest, so short lists leave room for the detail.
func (t Table) Width() int {
	need := 0
	for _, l := range t.Above {
		need = max(need, layout.Width(l))
	}
	cols := 0
	for j, c := range t.Columns {
		cw := layout.Width(c.Title)
		if !c.Flex {
			cw = max(cw, c.Width)
		}
		for i := 0; i < min(t.Rows, tableWidthRows); i++ {
			cw = max(cw, layout.Width(t.Cell(i, c, false)))
		}
		if j > 0 {
			cols += TableGap
		}
		cols += cw
	}
	return max(need, cols) + CardInnerPad
}

// tableWidthRows bounds the rows Width reads, so a long list stays fast.
const tableWidthRows = 500

// CardInnerPad is what a card adds around its content: its border and its
// padding on both sides.
const CardInnerPad = 2 + 2*CardPadX

// TableRows is how many rows a table shows in a card h tall with above
// lines over its column titles.
func TableRows(h, above int) int { return max(0, CardBody(h)-above-1) }

// Render draws the table as a card of exactly w×h cells. When not every
// row fits, info gains the rows in view: "1–20 of 312".
func (t Table) Render(title, info string, w, h int, focused bool) string {
	inner := CardInner(w)
	cols := FitColumns(t.Columns, inner)
	rows := TableRows(h, len(t.Above))
	cur := t.Cursor
	cur.Scroll(t.Rows, rows)
	gap := strings.Repeat(" ", TableGap)

	body := append([]string(nil), t.Above...)
	var head strings.Builder
	for i, c := range cols {
		if i > 0 {
			head.WriteString(gap)
		}
		st := style.S.Muted
		if c.Active {
			st = style.FG(style.C.Accent)
		}
		head.WriteString(st.Render(fitCell(c.Title, c)))
	}
	body = append(body, head.String())
	for r := 0; r < rows && cur.Offset+r < t.Rows; r++ {
		i := cur.Offset + r
		sel := i == cur.Pos
		var b strings.Builder
		for j, c := range cols {
			if j > 0 {
				b.WriteString(gap)
			}
			b.WriteString(fitCell(t.Cell(i, c, sel), c))
		}
		line := b.String()
		if sel {
			line = style.Selected().Render(layout.Fit(line, inner))
		}
		body = append(body, line)
	}
	if t.Rows == 0 && t.Empty != "" {
		body = append(body, "", style.S.Muted.Render(t.Empty))
	}
	if t.Rows > rows && rows > 0 {
		if info != "" {
			info += style.S.Faint.Render("  ·  ")
		}
		from, to, total := cur.Offset+1, min(cur.Offset+rows, t.Rows), t.Rows
		if t.Count != nil {
			from, to, total = t.Count(cur.Offset, to-1)
		}
		info += style.S.Muted.Render(fmt.Sprintf("%d–%d of %d", from, to, total))
	}
	return Card(title, info, body, w, h, focused)
}

// fitCell fits s to its column, leaving it untouched when it already fits
// exactly.
func fitCell(s string, c Column) string {
	if layout.Width(s) == c.Width {
		return s
	}
	if c.Right {
		return layout.FitLeft(s, c.Width)
	}
	return layout.Fit(s, c.Width)
}

// PlainBar is a bar of w cells without colour, for a cell of a selected
// row, where the selection paints the colours.
func PlainBar(frac float64, w int) string {
	n := int(Clamp(frac, 0, 1)*float64(w) + 0.5)
	return strings.Repeat(style.BarFull, n) + strings.Repeat(" ", w-n)
}
