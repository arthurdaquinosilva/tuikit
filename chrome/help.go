package chrome

import (
	"fmt"

	"github.com/arthurdaquinosilva/tuikit/layout"
	"github.com/arthurdaquinosilva/tuikit/style"
	"github.com/arthurdaquinosilva/tuikit/widget"
)

// Binding documents one key.
type Binding struct {
	Keys, Desc string
}

// Group is a titled list of bindings.
type Group struct {
	Title string
	Items []Binding
}

// Help draws the keyboard help as a w×h card: groups in one column, or two
// when the card is wide enough, followed by the note lines.
func Help(info string, groups []Group, note []string, w, h int) string {
	return HelpScrolled(info, groups, note, w, h, 0)
}

// HelpScrolled is Help scrolled down by off lines, for help taller than its
// card; off is clamped so that the last line is at the bottom at most.
// When not every line fits, the info gains the lines in view: "1–20 of 48".
func HelpScrolled(info string, groups []Group, note []string, w, h, off int) string {
	lines := HelpLines(groups, note, w)
	rows := widget.CardBody(h)
	off = max(0, min(off, len(lines)-rows))
	if len(lines) > rows && rows > 0 {
		if info != "" {
			info += style.S.Faint.Render("  ·  ")
		}
		info += style.S.Muted.Render(fmt.Sprintf("%d–%d of %d", off+1, min(off+rows, len(lines)), len(lines)))
	}
	end := min(len(lines), off+max(0, rows))
	return widget.Card("Keyboard & mouse", info, lines[min(off, end):end], w, h, true)
}

// HelpLines is the help's body in a card w wide: every line Help would
// draw were the card tall enough. An app scrolling the help clamps its
// offset with len(HelpLines(...)).
func HelpLines(groups []Group, note []string, w int) []string {
	inner := widget.CardInner(w)
	colW, cols := inner, 1
	if inner >= 100 {
		cols, colW = 2, (inner-4)/2
	}
	// The key column fits the longest keys, so none is cut, but takes at
	// most a third of a column: a description needs the room more.
	keyW := 12
	for _, g := range groups {
		for _, b := range g.Items {
			keyW = max(keyW, layout.Width(b.Keys)+2)
		}
	}
	keyW = min(keyW, max(12, colW/3))
	render := func(g Group) []string {
		out := []string{style.S.Title.Render(g.Title)}
		for _, b := range g.Items {
			out = append(out, "  "+style.S.Key.Render(layout.Fit(b.Keys, keyW))+style.S.Subtle.Render(b.Desc))
		}
		return append(out, "")
	}
	var left, right []string
	for i, g := range groups {
		if cols == 2 && i%2 == 1 {
			right = append(right, render(g)...)
		} else {
			left = append(left, render(g)...)
		}
	}
	body := left
	if cols == 2 {
		body = nil
		for i := 0; i < max(len(left), len(right)); i++ {
			l, r := "", ""
			if i < len(left) {
				l = left[i]
			}
			if i < len(right) {
				r = right[i]
			}
			body = append(body, layout.Fit(l, colW)+"    "+r)
		}
	}
	return append(body, note...)
}
