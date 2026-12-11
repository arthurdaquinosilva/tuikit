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

// Every part wraps: the intro, titles and sources as well as the body, at
// every width an app may be given, and nothing panics below that.
func TestRenderFitsEveryWidth(t *testing.T) {
	topics := []Topic{
		{Title: "Memory against its limit, and what the kernel does when a cgroup is full",
			Source: "cgroup v2 memory.current, memory.stat (anon, file, inactive_file), memory.max",
			Body:   []string{strings.Repeat("word ", 60), "a-very-long-unbreakable-identifier-like-this-one"}},
	}
	intro := "What harbor shows, where Docker keeps it, and why the numbers behave as they do."
	for w := -1; w <= 130; w++ {
		out := ansi.Strip(Render(intro, topics, w))
		if w < 8 {
			continue
		}
		for _, l := range strings.Split(out, "\n") {
			if ansi.StringWidth(l) > w {
				t.Fatalf("w=%d: line %d wide: %q", w, ansi.StringWidth(l), l)
			}
		}
		if w >= 20 && (!strings.Contains(out, "inactive_file") || !strings.Contains(out, "do.")) {
			t.Fatalf("w=%d: text lost:\n%s", w, out)
		}
	}
	out := ansi.Strip(Render(intro, topics, 40))
	if !strings.Contains(out, "  source cgroup v2 memory.current,\n         memory.stat") {
		t.Errorf("source continuation not aligned:\n%s", out)
	}
}
