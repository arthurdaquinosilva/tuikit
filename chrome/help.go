package chrome

import (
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
	inner := widget.CardInner(w)
	colW, cols := inner, 1
	if inner >= 100 {
		cols, colW = 2, (inner-4)/2
	}
	render := func(g Group) []string {
		out := []string{style.S.Title.Render(g.Title)}
		for _, b := range g.Items {
			out = append(out, "  "+style.S.Key.Render(layout.Fit(b.Keys, 12))+style.S.Subtle.Render(b.Desc))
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
	return widget.Card("Keyboard & mouse", info, append(body, note...), w, h, true)
}
