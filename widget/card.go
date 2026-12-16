// Package widget draws the building blocks of a tuikit screen: cards,
// bars, area graphs and their history buffer.
package widget

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/arthurdaquinosilva/tuikit/layout"
	"github.com/arthurdaquinosilva/tuikit/style"
)

// Card geometry. A bordered card is a rounded, faint border with the title
// set in the top edge, one row of top padding and CardPadX columns of
// padding on each side. A filled card takes the same cells on a background,
// with a blank row above its title (see style.SetCards).
const CardPadX = 2

// CardChrome is the rows a card takes besides its body: the top border, a
// padding row and the bottom border, and for a filled card a blank row above
// its title too. It follows style.SetCards.
var CardChrome = 3

// CardTop is the rows above a card's body, for finding what a click hit.
var CardTop = 2

func init() {
	style.OnChange(func() {
		CardChrome = 3
		if style.IsFilled() {
			CardChrome = 4
		}
		CardTop = CardChrome - 1
	})
}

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
	if w < 8 || h < 3 { // a bordered card's chrome; filled ones need 4
		return ""
	}
	if style.IsFilled() && !style.Mono() && h >= 4 {
		return filledCard(title, info, body, w, h, focused)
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
	// The body starts CardTop rows down: one padding row, or two when cards
	// are filled but this one keeps its border (mono), so that clicks land.
	padRows := CardTop - 1
	for row := 0; row < h-2; row++ {
		line := ""
		if j := row - padRows; j >= 0 && j < len(body) {
			line = body[j]
		}
		b.WriteString("\n" + side + pad + layout.Fit(line, inner) + pad + side)
	}
	b.WriteString("\n" + bs.Render("╰"+strings.Repeat("─", w-2)+"╯"))
	return b.String()
}

// filledCard is Card on a background: a blank row, the title aligned with
// the body, a blank row, the body, and a blank row at the bottom. The focused card's background is a little bluer.
func filledCard(title, info string, body []string, w, h int, focused bool) string {
	// Barely off the terminal's background (DarkFg is that colour): a
	// quarter of the way to Tile. The focused card is a touch bluer.
	bg := style.Ramp(5, style.C.DarkFg, style.C.Tile)[1]
	if focused {
		bg = style.Ramp(33, bg, style.C.BorderHi)[1]
	}
	// Every style inside ends with a reset, which would end the background
	// too: start it again after each one.
	on, ok := strings.CutSuffix(lipgloss.NewStyle().Background(bg).Render("x"), "x\x1b[0m")
	if !ok {
		on = "" // no colour: plain text
	}
	paint := func(s string) string {
		if on == "" {
			return s
		}
		return on + strings.ReplaceAll(s, "\x1b[0m", "\x1b[0m"+on) + "\x1b[0m"
	}
	inner := CardInner(w)
	edge := 1 + CardPadX // where the body starts: the side, then padding

	t := style.S.Title.Render(title)
	if focused {
		t = style.FG(style.C.Accent).Bold(true).Render(title)
	}
	i := info
	if layout.Width(t)+1+layout.Width(i) > w-2*edge {
		i = ""
	}
	if layout.Width(t) > w-2*edge {
		t = layout.Fit(t, w-2*edge)
	}
	gap := w - 2*edge - layout.Width(t) - layout.Width(i)
	side := strings.Repeat(" ", edge)

	blank := paint(strings.Repeat(" ", w))
	var b strings.Builder
	b.WriteString(blank + "\n" + paint(side+t+strings.Repeat(" ", gap)+i+side))
	for row := 0; row < h-3; row++ {
		line := ""
		if j := row - 1; j >= 0 && j < len(body) {
			line = body[j]
		}
		b.WriteString("\n" + paint(side+layout.Fit(line, inner)+side))
	}
	b.WriteString("\n" + blank)
	return b.String()
}
