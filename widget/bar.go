package widget

import (
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/arthurdaquinosilva/tuikit/style"
)

// Bar renders frac∈[0,1] as a thin horizontal bar w cells wide, with
// half-cell precision, on a faint track.
func Bar(frac float64, w int, c lipgloss.Color) string {
	if w <= 0 {
		return ""
	}
	frac = Clamp(frac, 0, 1)
	units := int(math.Round(frac * float64(w*2)))
	full, half := units/2, units%2
	s := strings.Repeat(style.BarFull, full)
	used := full
	if half > 0 {
		s += style.BarHalf
		used++
	}
	if style.Mono() { // one segment: no glyph needed, just filled vs. track
		return style.FG(c).Render(s) + style.S.Faint.Render(strings.Repeat("·", w-used))
	}
	return style.FG(c).Render(s) + style.S.Faint.Render(strings.Repeat(style.BarFull, w-used))
}

// Segment is one part of a stacked bar.
type Segment struct {
	Frac  float64
	Color lipgloss.Color
}

// StackedBar renders consecutive segments in one bar w cells wide. Cells
// are allocated by the largest-remainder method, so rounding never makes
// the bar longer than w or drops a visible segment unfairly.
func StackedBar(segs []Segment, w int) string {
	if w <= 0 {
		return ""
	}
	cells := make([]int, len(segs))
	rems := make([]float64, len(segs))
	total := 0
	var sum float64
	for i, s := range segs {
		f := Clamp(s.Frac, 0, 1)
		if sum+f > 1 {
			f = 1 - sum
		}
		sum += f
		exact := f * float64(w)
		cells[i] = int(exact)
		rems[i] = exact - float64(cells[i])
		total += cells[i]
	}
	target := int(math.Round(sum * float64(w)))
	for total < target {
		best := -1
		for i := range rems {
			if best < 0 || rems[i] > rems[best] {
				best = i
			}
		}
		if best < 0 || rems[best] <= 0 {
			break
		}
		cells[best]++
		rems[best] = -1
		total++
	}
	var b strings.Builder
	for i, s := range segs {
		b.WriteString(style.Fill(s.Color, cells[i]))
	}
	if total < w {
		track := style.BarFull
		if style.Mono() {
			track = "·"
		}
		b.WriteString(style.S.Faint.Render(strings.Repeat(track, w-total)))
	}
	return b.String()
}

// Clamp limits v to [lo, hi].
func Clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }
