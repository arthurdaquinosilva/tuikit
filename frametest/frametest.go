// Package frametest checks rendered frames in tests: that a frame fills the
// terminal exactly, in every theme, and that mono output has no colour.
//
// A frame that is a line short leaves stale text on screen; a line that is
// a cell too wide wraps and scrolls the whole terminal. Render every view
// of an app at every size in Sizes and Check it.
package frametest

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"github.com/arthurdaquinosilva/tuikit/style"
)

// Sizes are terminal sizes worth testing: the minimum, common laptop and
// desktop sizes, and an ultrawide.
var Sizes = [][2]int{{70, 20}, {90, 30}, {120, 36}, {160, 48}, {220, 60}}

// DumpEnv names the environment variable that, when set, makes Check print
// every frame it checks, ANSI stripped, for eyeballing layouts.
var DumpEnv = "TUIKIT_DUMP"

// Check fails t unless frame is exactly h lines, none wider than w cells.
func Check(t testing.TB, name, frame string, w, h int) {
	t.Helper()
	lines := strings.Split(frame, "\n")
	if len(lines) != h {
		t.Errorf("%s: got %d lines, want %d", name, len(lines), h)
	}
	for i, l := range lines {
		if lw := ansi.StringWidth(l); lw > w {
			t.Errorf("%s: line %d is %d cells wide, terminal is %d: %q", name, i, lw, w, ansi.Strip(l))
		}
	}
	if os.Getenv(DumpEnv) != "" {
		fmt.Printf("===== %s (%dx%d)\n%s\n", name, w, h, ansi.Strip(frame))
	}
}

// WithTheme switches to theme name and colour profile for the rest of the
// test, restoring the dark theme and the previous profile afterwards.
func WithTheme(t testing.TB, name string, profile termenv.Profile) {
	t.Helper()
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(profile)
	if err := style.Set(name); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		lipgloss.SetColorProfile(prev)
		_ = style.Set("dark")
	})
}

// WithCards switches to card style name for the rest of the test, restoring
// bordered cards afterwards.
func WithCards(t testing.TB, name string) {
	t.Helper()
	if err := style.SetCards(name); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = style.SetCards(style.Bordered) })
}

var colourSGR = regexp.MustCompile(`\x1b\[[0-9;]*(38|48);[25];`)

// NoColour fails t if frame sets any 256-colour or true-colour foreground
// or background, as mono output must not.
func NoColour(t testing.TB, name, frame string) {
	t.Helper()
	if loc := colourSGR.FindStringIndex(frame); loc != nil {
		t.Errorf("%s: colour escape in mono output: %q", name, frame[loc[0]:min(len(frame), loc[1]+10)])
	}
}
