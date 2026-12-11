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
// at most 100 cells wide for readability.
func Render(intro string, topics []Topic, w int) string {
	textW := min(w-4, 100)
	var b strings.Builder
	if intro != "" {
		b.WriteString(style.S.Muted.Render(intro) + "\n\n")
	}
	for i, t := range topics {
		if i > 0 {
			b.WriteString("\n" + style.S.Faint.Render("  "+strings.Repeat("─", min(textW, 40))) + "\n\n")
		}
		b.WriteString(style.FG(style.C.Accent).Render("● ") + style.S.Bold.Render(t.Title) + "\n")
		if t.Source != "" {
			b.WriteString("  " + style.S.Muted.Render("source ") + style.FG(style.C.Cyan).Render(t.Source) + "\n")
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
