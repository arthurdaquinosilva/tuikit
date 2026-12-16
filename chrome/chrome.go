// Package chrome draws what surrounds a tuikit app's content: the header
// with its logo, status and tabs, the rule under it, the footer of key
// hints, and the help screen. Screen puts them together into a frame that
// fills the terminal exactly.
//
//	                                                  (breathing room)
//	 █▀█ █ █ █   █▀▀ █▀▀                 host  ·  up 3d  ·  ● live 1s
//	 █▀▀ █▄█ █▄▄ ▄▄█ ██▄   Overview   Processes   System
//	──────────────────────━━━━━━━━━━━━──────────────────────────────
//	                                                  (breathing room)
//	 body…
//	  ↑↓ select    enter details    ? all keys    q quit
package chrome

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/arthurdaquinosilva/tuikit/layout"
	"github.com/arthurdaquinosilva/tuikit/style"
)

const (
	// MinWidth and MinHeight are the smallest terminal Screen draws in;
	// below them it asks for a bigger window.
	MinWidth  = 70
	MinHeight = 20

	// Rows of chrome above the body: a blank row, two header rows, the
	// rule and a blank row.
	Top = 5

	// TabRow is the screen row of the tab labels, for mouse hit-testing
	// together with the rule beneath it (TabRow+1).
	TabRow = 2
)

// Height is the rows of chrome: Top, and the footer below the body, with a
// blank row above it when cards are filled, as no border ends the last one.
// It follows style.SetCards.
var Height = Top + 1

func init() {
	style.OnChange(func() { Height = Top + 1 + footGap() })
}

func footGap() int {
	if style.IsFilled() {
		return 1
	}
	return 0
}

// BodySize is the area left for content in a w×h terminal: one column of
// margin on each side, and the chrome rows above and below.
func BodySize(w, h int) (bw, bh int) { return w - 2, h - Height }

// Logo is an app's name drawn two rows tall, typically in half blocks:
// Rows[0] holds the top half of each letter, Rows[1] the bottom half.
// Letters are shaded left to right along Colors, or the theme's gradient.
type Logo struct {
	Rows [2][]string
	// Colors returns the colours to shade the letters along, from the
	// current theme's colours (style.C), so that the logo follows a theme
	// change; nil means the theme's gradient. Letters between two colours
	// get a blend of them.
	Colors func() []lipgloss.Color
}

// Width is the logo's width in cells: its letters with one-cell gaps.
func (l Logo) Width() int { return layout.Width(strings.Join(l.Rows[0], " ")) }

// Line renders one row (0 or 1) of the logo.
func (l Logo) Line(row int) string {
	stops := style.C.Gradient
	if l.Colors != nil {
		stops = l.Colors()
	}
	g := style.Ramp(len(l.Rows[row]), stops...)
	var b strings.Builder
	for i, letter := range l.Rows[row] {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(lipgloss.NewStyle().Foreground(g[i]).Render(letter))
	}
	return b.String()
}

// String renders both rows.
func (l Logo) String() string { return l.Line(0) + "\n" + l.Line(1) }

// Tab is one view of the app. Short is used when the full names do not fit.
type Tab struct {
	Name, Short string
}

// TabSpan is where a tab's label sits on the tab row.
type TabSpan struct {
	Label string
	X     int
}

// Header is the top of the screen.
type Header struct {
	Logo   Logo
	Tabs   []Tab
	Active int // the active tab, or -1 for none (a help or detail screen)
	// Status items sit right of the logo's top half, joined by dots. When
	// the terminal is too narrow they are dropped from the front, so list
	// the least important first.
	Status []string
}

func (h Header) tabStart() int { return 1 + h.Logo.Width() + 3 }

// Layout places the tab labels for a terminal w cells wide, falling back to
// tighter gaps and then short names when the full names do not fit. Render,
// Rule and TabAt all use it, so drawing and hit-testing always agree.
func (h Header) Layout(w int) []TabSpan {
	try := func(short bool, gap int) ([]TabSpan, bool) {
		spans := make([]TabSpan, len(h.Tabs))
		x := h.tabStart()
		for i, t := range h.Tabs {
			label := t.Name
			if short && t.Short != "" {
				label = t.Short
			}
			spans[i] = TabSpan{label, x}
			x += layout.Width(label) + gap
		}
		return spans, x-gap+1 <= w
	}
	if spans, ok := try(false, 3); ok {
		return spans
	}
	if spans, ok := try(false, 2); ok {
		return spans
	}
	spans, _ := try(true, 2)
	return spans
}

// TabAt maps a mouse x position on the tab row to a tab index.
func (h Header) TabAt(x, w int) (int, bool) {
	for i, s := range h.Layout(w) {
		if x >= s.X-1 && x < s.X+layout.Width(s.Label)+1 {
			return i, true
		}
	}
	return 0, false
}

// Render draws the two header rows: the logo's top half with the status on
// the right, then its bottom half with the tabs.
func (h Header) Render(w int) string {
	var tabs strings.Builder
	tabs.WriteString(" " + h.Logo.Line(1))
	pos := 1 + h.Logo.Width()
	for i, sp := range h.Layout(w) {
		tabs.WriteString(strings.Repeat(" ", max(0, sp.X-pos)))
		if i == h.Active {
			tabs.WriteString(style.S.Bold.Render(sp.Label))
		} else {
			tabs.WriteString(style.S.Muted.Render(sp.Label))
		}
		pos = sp.X + layout.Width(sp.Label)
	}
	sep := style.S.Faint.Render("  ·  ")
	top := " " + h.Logo.Line(0)
	items := h.Status
	for {
		right := strings.Join(items, sep) + " "
		if len(items) == 0 {
			right = ""
		}
		if layout.Width(top)+layout.Width(right)+2 <= w || len(items) <= 1 {
			return layout.Spread(top, right, w) + "\n" + layout.Fit(tabs.String(), w)
		}
		items = items[1:]
	}
}

// Rule draws a faint full-width rule with an accent underline beneath the
// active tab.
func (h Header) Rule(w int) string {
	if h.Active < 0 || h.Active >= len(h.Tabs) {
		return style.S.Faint.Render(strings.Repeat("─", w))
	}
	sp := h.Layout(w)[h.Active]
	pos, aw := sp.X, layout.Width(sp.Label)
	return style.S.Faint.Render(strings.Repeat("─", max(0, pos-1))) +
		style.FG(style.C.Accent).Render(strings.Repeat("━", aw+2)) +
		style.S.Faint.Render(strings.Repeat("─", max(0, w-pos-1-aw)))
}

// Screen is one full frame.
type Screen struct {
	Header Header
	Body   string // BodySize(w, h) cells: cut or padded to fit exactly
	Footer string // one row, see Footer
}

// Render draws the frame in exactly w×h cells, or a request for a bigger
// terminal when w×h is below MinWidth×MinHeight.
func (s Screen) Render(w, h int) string {
	if w <= 0 || h <= 0 {
		return ""
	}
	if w < MinWidth || h < MinHeight {
		msg := fmt.Sprintf("Terminal too small: %d×%d\nneed at least %d×%d", w, h, MinWidth, MinHeight)
		return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, style.S.Muted.Render(msg))
	}
	bw, bh := BodySize(w, h)
	lines := layout.Lines(s.Body, bw, bh)
	for i, l := range lines {
		lines[i] = " " + l + " "
	}
	return "\n" + s.Header.Render(w) + "\n" + s.Header.Rule(w) + "\n\n" +
		strings.Join(lines, "\n") + strings.Repeat("\n", 1+footGap()) + layout.Fit(s.Footer, w)
}

// Loading is a body showing the logo and a message, centred.
func Loading(l Logo, msg string, w, h int) string {
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, l.String()+"\n\n"+style.S.Muted.Render(msg))
}

// Hint renders a key and what it does: "q quit".
func Hint(key, desc string) string { return style.S.Key.Render(key) + " " + style.S.Muted.Render(desc) }

// Footer lays out hints on the left and an optional message on the right
// (a status, an active filter). When space runs short it drops hints from
// the end but keeps the last one (usually "q quit"), and truncates only
// when two hints still do not fit.
func Footer(hints []string, right string, w int) string {
	avail := w - 2
	if right != "" {
		right += "  "
		avail = w - layout.Width(right) - 2
	}
	left := "  " + strings.Join(hints, "    ")
	for len(hints) > 2 && layout.Width(left) > avail {
		hints = append(hints[:len(hints)-2], hints[len(hints)-1])
		left = "  " + strings.Join(hints, "    ")
	}
	if layout.Width(left) > avail {
		left = layout.Fit(left, max(0, avail))
	}
	return layout.Spread(left, right, w)
}

// Prompt is a footer that asks for text: label in the alert style, then
// field, the text being typed with its cursor (a bubbles textinput's
// View, say), then how to answer. Like Question, it replaces the footer
// rather than opening a dialog.
func Prompt(label, field string, w int) string {
	hints := "   " + Hint("enter", "confirm") + "   " + Hint("esc", "cancel")
	head := " " + style.Alert().Render(" "+label+" ") + " "
	room := w - layout.Width(head) - layout.Width(hints)
	if room < 10 {
		hints, room = "", w-layout.Width(head)
	}
	return layout.Fit(head+layout.Fit(field, max(0, room))+hints, w)
}

// Question is a footer that asks for confirmation: msg in the alert style,
// followed by how to answer.
func Question(msg string, w int) string {
	return layout.Fit(" "+style.Alert().Render(" "+msg+" ")+"   "+Hint("y", "confirm")+"   "+Hint("any key", "cancel"), w)
}
