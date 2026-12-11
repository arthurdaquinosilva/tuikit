// Package widget draws the building blocks of a tuikit screen: cards,
// bars, area graphs and their history buffer.
package widget

import (
	"strings"

	"github.com/arthurdaquinosilva/tuikit/layout"
	"github.com/arthurdaquinosilva/tuikit/style"
)

// Card geometry. A card is a rounded, faint border with the title set in
// the top edge, one row of top padding and CardPadX columns of padding on
// each side.
const (
	CardPadX   = 2
	CardChrome = 3 // top border + padding row + bottom border
)

// CardInner is the content width of a card w cells wide.
func CardInner(w int) int { return w - 2 - 2*CardPadX }

// CardBody is the number of content rows in a card h rows tall.
func CardBody(h int) int { return h - CardChrome }

// Card draws a card of exactly w×h cells:
//
//	╭─ title ─────────── info ─╮
//	│                          │
//	│  body…                   │
//	╰──────────────────────────╯
//
// info is right-aligned in the top edge and dropped first when space runs
// out. focused highlights the border. Body lines are fitted to the inner
// width and cut at the inner height.
func Card(title, info string, body []string, w, h int, focused bool) string {
	if w < 8 || h < CardChrome {
		return ""
	}
	bs := style.S.Border
	if focused {
		bs = style.FG(style.C.BorderHi)
	}
	inner := CardInner(w)

	t := " " + style.S.Title.Render(title) + " "
	i := ""
	if info != "" {
		i = " " + info + " "
	}
	fill := w - 3 - layout.Width(t) - layout.Width(i) - 1
	if fill < 1 {
		i = ""
		fill = w - 3 - layout.Width(t) - 1
	}
	if fill < 0 {
		t = ""
		fill = w - 4
	}
	var b strings.Builder
	b.WriteString(bs.Render("╭─") + t + bs.Render(strings.Repeat("─", fill)) + i + bs.Render("─╮"))

	side := bs.Render("│")
	pad := strings.Repeat(" ", CardPadX)
	for row := 0; row < h-2; row++ {
		line := ""
		if j := row - 1; j >= 0 && j < len(body) {
			line = body[j]
		}
		b.WriteString("\n" + side + pad + layout.Fit(line, inner) + pad + side)
	}
	b.WriteString("\n" + bs.Render("╰"+strings.Repeat("─", w-2)+"╯"))
	return b.String()
}
