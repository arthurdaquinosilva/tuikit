// Package layout measures and arranges text that may contain ANSI escape
// sequences: fitting it to exact widths and joining blocks.
//
// Every tuikit screen fills its terminal exactly, line for line and cell
// for cell, so nothing jumps between frames. These helpers are how: Fit
// every line to its width, and join blocks of equal height.
package layout

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/arthurdaquinosilva/tuikit/style"
)

// Spacing between cards: whitespace, not lines, separates content. A cell
// is about twice as tall as it is wide, so filled cards, which show their
// gaps, get two columns beside them to match one row above and below.
// GapX follows style.SetCards.
var GapX = 1 // columns between side-by-side cards

const GapY = 1 // blank rows between stacked cards

func init() {
	style.OnChange(func() {
		GapX = 1
		if style.IsFilled() {
			GapX = 2
		}
	})
}

// Width returns the display width of s, ignoring ANSI escape sequences.
func Width(s string) int { return ansi.StringWidth(s) }

// Fit truncates (with an ellipsis) or right-pads s to exactly w cells.
func Fit(s string, w int) string {
	if w <= 0 {
		return ""
	}
	sw := Width(s)
	if sw > w {
		s = ansi.Truncate(s, w, "…")
		sw = Width(s)
	}
	if sw < w {
		s += strings.Repeat(" ", w-sw)
	}
	return s
}

// FitLeft right-aligns s in w cells.
func FitLeft(s string, w int) string {
	sw := Width(s)
	if sw > w {
		return ansi.Truncate(s, w, "…")
	}
	return strings.Repeat(" ", w-sw) + s
}

// Spread places left and right at opposite ends of w cells. When both do
// not fit, left wins.
func Spread(left, right string, w int) string {
	gap := w - Width(left) - Width(right)
	if gap < 1 {
		return Fit(left, w)
	}
	return left + strings.Repeat(" ", gap) + right
}

// HJoin places multi-line blocks side by side, top-aligned, with sep
// between them.
func HJoin(sep string, blocks ...string) string {
	if sep != "" && len(blocks) > 1 {
		out := make([]string, 0, len(blocks)*2-1)
		for i, b := range blocks {
			if i > 0 {
				out = append(out, sep)
			}
			out = append(out, b)
		}
		blocks = out
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, blocks...)
}

// Row joins cards side by side with GapX columns between them.
func Row(blocks ...string) string { return HJoin(strings.Repeat(" ", GapX), blocks...) }

// Stack joins blocks vertically with GapY blank rows between them; empty
// blocks are skipped.
func Stack(blocks ...string) string {
	out := make([]string, 0, len(blocks))
	for _, b := range blocks {
		if b != "" {
			out = append(out, b)
		}
	}
	return strings.Join(out, strings.Repeat("\n", GapY+1))
}

// Split divides w into widths proportional to fracs, leaving GapX between
// them. The last width takes the rounding remainder, so the parts and gaps
// always add up to exactly w.
func Split(w int, fracs ...float64) []int {
	avail := w - GapX*(len(fracs)-1)
	out := make([]int, len(fracs))
	used := 0
	for i, f := range fracs {
		if i == len(fracs)-1 {
			out[i] = avail - used
			break
		}
		out[i] = int(float64(avail) * f)
		used += out[i]
	}
	return out
}

// Lines splits s into exactly h lines, each fitted to w cells: the shape
// of a screen region.
func Lines(s string, w, h int) []string {
	lines := strings.Split(s, "\n")
	if len(lines) > h {
		lines = lines[:h]
	}
	for len(lines) < h {
		lines = append(lines, "")
	}
	for i, l := range lines {
		lines[i] = Fit(l, w)
	}
	return lines
}
