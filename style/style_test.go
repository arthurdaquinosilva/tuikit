package style

import (
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestSetAndNames(t *testing.T) {
	t.Cleanup(func() { _ = Set("dark") })
	for _, n := range Names() {
		if err := Set(n); err != nil {
			t.Fatalf("%s: %v", n, err)
		}
		if Current() != n || Mono() != (n == "mono") {
			t.Fatalf("Set(%q): current %q, mono %v", n, Current(), Mono())
		}
		if len(C.Gradient) == 0 || C.Text == "" {
			t.Fatalf("%s: colours not set", n)
		}
	}
	if err := Set("neon"); err == nil {
		t.Fatal("unknown theme accepted")
	}
}

func TestOnChangeAndRegister(t *testing.T) {
	t.Cleanup(func() { _ = Set("dark"); delete(palettes, "test") })
	calls := 0
	var seen lipgloss.Color
	OnChange(func() { calls++; seen = C.Accent })
	if calls != 1 {
		t.Fatal("OnChange should run once at registration")
	}
	Register("test", Palette{Text: "#111111", Accent: "#abcdef"})
	if err := Set("test"); err != nil {
		t.Fatal(err)
	}
	if calls != 2 || seen != "#abcdef" {
		t.Fatalf("after Set: %d calls, accent %q", calls, seen)
	}
	if len(C.Gradient) != 1 || C.Gradient[0] != "#abcdef" {
		t.Fatalf("a palette without a gradient should use the accent: %v", C.Gradient)
	}
	onChange = onChange[:len(onChange)-1]
}

func TestConfigureHonoursNoColor(t *testing.T) {
	prev := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(prev); _ = Set("dark") })

	t.Setenv("NO_COLOR", "1")
	lipgloss.SetColorProfile(termenv.Ascii) // what termenv picks under NO_COLOR
	if err := Configure(""); err != nil {
		t.Fatal(err)
	}
	if Current() != "mono" || lipgloss.ColorProfile() != termenv.ANSI {
		t.Fatalf("NO_COLOR gave theme %q, profile %v", Current(), lipgloss.ColorProfile())
	}
	if err := Configure("light"); err != nil || Current() != "light" {
		t.Fatalf("an explicit theme should win over NO_COLOR: %q, %v", Current(), err)
	}
}

func TestMonoGlyphs(t *testing.T) {
	t.Cleanup(func() { _ = Set("dark") })
	_ = Set("mono")
	seen := map[string]bool{}
	for _, c := range []lipgloss.Color{C.Blue, C.Purple, C.Yellow, C.Teal, C.Orange, C.Cyan} {
		g := Fill(c, 1)
		if seen[g] {
			t.Fatalf("two bar colours share the glyph %q in mono", g)
		}
		seen[g] = true
		if Dot(c) != g {
			t.Fatalf("legend dot %q does not match its bar glyph %q", Dot(c), g)
		}
	}
}
