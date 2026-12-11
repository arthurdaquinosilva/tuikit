package learn

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestRenderWraps(t *testing.T) {
	topics := []Topic{
		{Title: "Counters", Source: "/proc/stat", Body: []string{strings.Repeat("word ", 80)}},
		{Title: "No source", Body: []string{"short"}},
	}
	out := ansi.Strip(Render("intro", topics, 60))
	for _, l := range strings.Split(out, "\n") {
		if ansi.StringWidth(l) > 60 {
			t.Fatalf("line wider than 60: %q", l)
		}
	}
	if strings.Count(out, "source ") != 1 || !strings.Contains(out, "● Counters") || !strings.HasPrefix(out, "intro") {
		t.Fatalf("%s", out)
	}
}
