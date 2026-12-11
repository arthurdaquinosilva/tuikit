package style

import (
	"fmt"
	"math"

	"github.com/charmbracelet/lipgloss"
)

// Ramp returns n colours running evenly through stops, blending between
// neighbours: Ramp(3, a, b) is a, the colour halfway between, then b. With
// as many stops as colours it returns the stops. A colour that is not
// "#rrggbb" (as in mono) is not blended: the nearest stop stands in.
func Ramp(n int, stops ...lipgloss.Color) []lipgloss.Color {
	out := make([]lipgloss.Color, n)
	if len(stops) == 0 {
		for i := range out {
			out[i] = C.Accent
		}
		return out
	}
	for i := range out {
		if len(stops) == 1 || n == 1 {
			out[i] = stops[0]
			continue
		}
		pos := float64(i) * float64(len(stops)-1) / float64(n-1)
		j := min(int(pos), len(stops)-2)
		out[i] = blend(stops[j], stops[j+1], pos-float64(j))
	}
	return out
}

// blend is the colour t of the way from a to b.
func blend(a, b lipgloss.Color, t float64) lipgloss.Color {
	if t < 1e-9 {
		return a
	}
	if t > 1-1e-9 {
		return b
	}
	ra, ga, ba, okA := rgb(a)
	rb, gb, bb, okB := rgb(b)
	if !okA || !okB {
		if t < 0.5 {
			return a
		}
		return b
	}
	mix := func(x, y int) int { return int(math.Round(float64(x) + (float64(y)-float64(x))*t)) }
	return lipgloss.Color(fmt.Sprintf("#%02x%02x%02x", mix(ra, rb), mix(ga, gb), mix(ba, bb)))
}

func rgb(c lipgloss.Color) (r, g, b int, ok bool) {
	s := string(c)
	if len(s) != 7 || s[0] != '#' {
		return 0, 0, 0, false
	}
	_, err := fmt.Sscanf(s, "#%02x%02x%02x", &r, &g, &b)
	return r, g, b, err == nil
}
