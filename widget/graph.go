package widget

import (
	"math"

	"github.com/charmbracelet/lipgloss"

	"github.com/arthurdaquinosilva/tuikit/style"
)

var vblocks = []rune{' ', '▁', '▂', '▃', '▄', '▅', '▆', '▇', '█'}

// Block is the lower block filled to eighths/8 of a cell: ' ' for 0, '█'
// for 8 and above, for drawing levels in a single cell.
func Block(eighths int) rune { return vblocks[max(0, min(8, eighths))] }

// Graph renders an area chart of values (each in [0,1]) w cells wide and h
// rows tall, newest sample on the right, at eighth-of-a-cell resolution.
// colorFor picks each row's colour (row 0 is the bottom); use Solid or Heat.
func Graph(values []float64, w, h int, colorFor func(row, h int) lipgloss.Color) []string {
	if w <= 0 || h <= 0 {
		return nil
	}
	cols := make([]float64, w)
	off := w - len(values)
	for i := range cols {
		if j := i - off; j >= 0 && j < len(values) {
			cols[i] = Clamp(values[j], 0, 1)
		} else {
			cols[i] = -1 // no data yet
		}
	}
	lines := make([]string, h)
	buf := make([]rune, w)
	for row := h - 1; row >= 0; row-- {
		for i, v := range cols {
			if v < 0 {
				buf[i] = ' '
				continue
			}
			level := v*float64(h*8) - float64(row*8)
			// Always show a sliver on the baseline so "idle" is visible.
			if row == 0 && level < 1 {
				level = 1
			}
			buf[i] = vblocks[int(Clamp(math.Round(level), 0, 8))]
		}
		lines[h-1-row] = style.FG(colorFor(row, h)).Render(string(buf))
	}
	return lines
}

// Solid colours every row of a graph c.
func Solid(c lipgloss.Color) func(int, int) lipgloss.Color {
	return func(int, int) lipgloss.Color { return c }
}

// Heat shades a graph from green at the bottom to red at the top.
func Heat(row, h int) lipgloss.Color {
	return style.Severity(float64(row+1) / float64(h) * 0.999)
}

// Normalize scales values by their maximum (at least floor), so small
// values still show while a quiet series does not look saturated. It
// returns the scaled values and the peak used.
func Normalize(values []float64, floor float64) ([]float64, float64) {
	peak := floor
	for _, v := range values {
		peak = math.Max(peak, v)
	}
	out := make([]float64, len(values))
	for i, v := range values {
		out[i] = v / peak
	}
	return out, peak
}

// Ring is a fixed-capacity FIFO of samples: the history behind a graph.
type Ring struct {
	buf  []float64
	head int
	n    int
}

// NewRing returns an empty Ring holding up to capacity samples.
func NewRing(capacity int) *Ring { return &Ring{buf: make([]float64, capacity)} }

// Push appends v, dropping the oldest sample when full.
func (r *Ring) Push(v float64) {
	r.buf[r.head] = v
	r.head = (r.head + 1) % len(r.buf)
	if r.n < len(r.buf) {
		r.n++
	}
}

// Last returns up to n most recent samples, oldest first.
func (r *Ring) Last(n int) []float64 {
	n = min(n, r.n)
	out := make([]float64, n)
	start := (r.head - n + len(r.buf)) % len(r.buf)
	for i := 0; i < n; i++ {
		out[i] = r.buf[(start+i)%len(r.buf)]
	}
	return out
}

// Latest returns the newest sample, or 0 when empty.
func (r *Ring) Latest() float64 {
	if r.n == 0 {
		return 0
	}
	return r.buf[(r.head-1+len(r.buf))%len(r.buf)]
}

// Len is the number of samples held.
func (r *Ring) Len() int { return r.n }
