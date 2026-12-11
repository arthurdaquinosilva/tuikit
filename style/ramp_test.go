package style

import (
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestRamp(t *testing.T) {
	a, b, c := lipgloss.Color("#000000"), lipgloss.Color("#ff8000"), lipgloss.Color("#ffffff")
	got := Ramp(3, a, b)
	if got[0] != a || got[1] != "#804000" || got[2] != b {
		t.Errorf("Ramp(3, a, b) = %v", got)
	}
	five := []lipgloss.Color{a, b, c, b, a}
	for i, x := range Ramp(5, five...) {
		if x != five[i] {
			t.Errorf("as many stops as colours: %d is %s, want %s", i, x, five[i])
		}
	}
	if got := Ramp(5, a, b, c); got[1] != "#804000" || got[2] != b || got[3] != "#ffc080" {
		t.Errorf("three stops over five: %v", got)
	}
	if got := Ramp(3, "mono:a", "mono:b"); got[0] != "mono:a" || got[2] != "mono:b" {
		t.Errorf("tokens: %v", got)
	}
	if got := Ramp(2); len(got) != 2 || got[0] != C.Accent {
		t.Errorf("no stops: %v", got)
	}
}
