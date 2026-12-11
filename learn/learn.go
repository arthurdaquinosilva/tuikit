// Package learn renders an app's built-in explanations: a scrollable list
// of topics, each saying what something means and where it comes from.
//
// It is what makes a tuikit app teach rather than only display. Write
// topics for a curious newcomer: what the number is, why it behaves the way
// it does, and the exact source (a kernel interface, a git object, an API
// endpoint) so they can dig further.
package learn

import (
	"strings"

	"github.com/arthurdaquinosilva/tuikit/format"
	"github.com/arthurdaquinosilva/tuikit/style"
)

// Topic explains one thing.
type Topic struct {
	Title  string
	Source string   // where the data comes from, shown in code colour
	Body   []string // paragraphs, wrapped to the width
}

// Render lays out intro and topics for a viewport w cells wide, with text
// at most 100 cells wide for readability. Every line fits in w from 8
// cells up; narrower than that, lines may not fit, but Render still works.
func Render(intro string, topics []Topic, w int) string {
	w = max(w, 1)
	textW := max(1, min(w-4, 100))
	var b strings.Builder
	if intro != "" {
		for _, line := range format.Wrap(intro, min(w, 100)) {
			b.WriteString(style.S.Muted.Render(line) + "\n")
		}
		b.WriteString("\n")
	}
	for i, t := range topics {
		if i > 0 {
			b.WriteString("\n" + style.S.Faint.Render("  "+strings.Repeat("─", min(textW, 40))) + "\n\n")
		}
		for j, line := range format.Wrap(t.Title, max(1, w-2)) {
			mark := "  "
			if j == 0 {
				mark = style.FG(style.C.Accent).Render("● ")
			}
			b.WriteString(mark + style.S.Bold.Render(line) + "\n")
		}
		if t.Source != "" {
			b.WriteString(sourceLines(t.Source, min(w, 100)))
		}
		for _, p := range t.Body {
			b.WriteString("\n")
			for _, line := range format.Wrap(p, textW) {
				b.WriteString("  " + style.S.Subtle.Render(line) + "\n")
			}
		}
	}
	return b.String()
}

// sourceLines lays out "source" and src in w cells: on one line when it
// fits, continuation lines aligned under the source; in a narrow column,
// the label on a line of its own.
func sourceLines(src string, w int) string {
	const label = "  source "
	var b strings.Builder
	indent, width := len(label), w-len(label)
	if width < 24 { // too narrow for names like memory.current,
		b.WriteString("  " + style.S.Muted.Render("source") + "\n")
		indent, width = 2, max(1, w-2)
	}
	for j, line := range format.Wrap(src, width) {
		lead := strings.Repeat(" ", indent)
		if j == 0 && indent == len(label) {
			lead = "  " + style.S.Muted.Render("source ")
		}
		b.WriteString(lead + style.FG(style.C.Cyan).Render(line) + "\n")
	}
	return b.String()
}
