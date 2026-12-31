package chrome

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"github.com/arthurdaquinosilva/tuikit/frametest"
	"github.com/arthurdaquinosilva/tuikit/layout"
	"github.com/arthurdaquinosilva/tuikit/style"
	"github.com/arthurdaquinosilva/tuikit/widget"
)

var testLogo = Logo{Rows: [2][]string{{"█▀█", "█ █"}, {"█▀▀", "█▄█"}}}

func header(active int) Header {
	return Header{
		Logo:   testLogo,
		Tabs:   []Tab{{"Overview", "Over"}, {"Processes", "Proc"}, {"System", "Sys"}, {"Learn", ""}, {"Network", "Net"}},
		Active: active,
		Status: []string{"a-very-long-hostname.example", "up 3d 7h", "● live 1s"},
	}
}

func TestScreenFillsTheTerminal(t *testing.T) {
	for _, cards := range style.CardStyles() {
		frametest.WithCards(t, cards)
		testScreenFillsTheTerminal(t)
	}
	frametest.WithCards(t, style.Filled)
	lines := strings.Split(Screen{Header: header(0), Footer: "keys"}.Render(80, 24), "\n")
	if lines[len(lines)-1] != "keys"+strings.Repeat(" ", 76) || strings.TrimSpace(lines[len(lines)-2]) != "" {
		t.Fatalf("filled cards want a blank row above the footer: %q", lines[len(lines)-2:])
	}
}

func testScreenFillsTheTerminal(t *testing.T) {
	for _, theme := range style.Names() {
		frametest.WithTheme(t, theme, termenv.TrueColor)
		for _, sz := range frametest.Sizes {
			w, h := sz[0], sz[1]
			bw, bh := BodySize(w, h)
			body := widget.Card("Card", "info", []string{strings.Repeat("y", 500)}, bw, bh, false)
			for _, active := range []int{-1, 0, 4} {
				s := Screen{Header: header(active), Body: body, Footer: Footer([]string{Hint("q", "quit")}, "status", w)}
				frametest.Check(t, fmt.Sprintf("%s/%dx%d/tab%d", theme, w, h, active), s.Render(w, h), w, h)
			}
		}
	}
	small := Screen{Header: header(0)}.Render(50, 10)
	if !strings.Contains(small, "too small") {
		t.Fatal("expected a request for a bigger terminal")
	}
}

func TestTabsAreClickableAtEveryWidth(t *testing.T) {
	h := header(0)
	for w := MinWidth; w <= 220; w += 5 {
		spans := h.Layout(w)
		for i, sp := range spans {
			if got, ok := h.TabAt(sp.X, w); !ok || got != i {
				t.Errorf("w=%d: click on %q gives %d", w, sp.Label, got)
			}
		}
		last := spans[len(spans)-1]
		if end := last.X + layout.Width(last.Label); end > w {
			t.Errorf("w=%d: tabs end at %d", w, end)
		}
		row := strings.Split(ansi.Strip(h.Render(w)), "\n")[1]
		for _, sp := range spans {
			if got := string([]rune(row)[sp.X : sp.X+len([]rune(sp.Label))]); got != sp.Label {
				t.Errorf("w=%d: %q drawn at %d, found %q", w, sp.Label, sp.X, got)
			}
		}
	}
	if _, ok := h.TabAt(0, 120); ok {
		t.Error("the logo is not a tab")
	}
}

func TestHeaderDropsStatusFromTheFront(t *testing.T) {
	top := strings.Split(ansi.Strip(header(0).Render(50)), "\n")[0]
	if strings.Contains(top, "hostname") || !strings.Contains(top, "live") {
		t.Fatalf("narrow header should keep the last status item only: %q", top)
	}
	wide := strings.Split(ansi.Strip(header(0).Render(200)), "\n")[0]
	if !strings.Contains(wide, "hostname") {
		t.Fatalf("wide header should show everything: %q", wide)
	}
}

func TestFooterKeepsQuit(t *testing.T) {
	hints := []string{Hint("↑↓", "select"), Hint("enter", "details"), Hint("/", "filter"), Hint("t", "tree"), Hint("q", "quit")}
	f := ansi.Strip(Footer(hints, "a status message", 50))
	if !strings.Contains(f, "quit") || ansi.StringWidth(f) != 50 {
		t.Fatalf("%q (%d wide)", f, ansi.StringWidth(f))
	}
	if q := ansi.Strip(Question("Delete?", 80)); !strings.Contains(q, "Delete?") || !strings.Contains(q, "confirm") {
		t.Fatalf("%q", q)
	}
}

func TestPrompt(t *testing.T) {
	for _, w := range []int{30, 80, 200} {
		p := Prompt("New branch", "feature/x", w)
		if got := ansi.StringWidth(p); got != w {
			t.Errorf("%d: %d wide", w, got)
		}
		if s := ansi.Strip(p); !strings.Contains(s, "New branch") {
			t.Errorf("%d: %q", w, s)
		}
	}
	if s := ansi.Strip(Prompt("Name", "x", 80)); !strings.Contains(s, "enter confirm") || !strings.Contains(s, "esc cancel") {
		t.Errorf("%q", s)
	}
}

func TestHelp(t *testing.T) {
	groups := []Group{{"General", []Binding{{"q", "quit"}, {"?", "help"}}}, {"Table", []Binding{{"↑↓", "move"}}}}
	for _, w := range []int{60, 140} {
		frametest.Check(t, fmt.Sprintf("help@%d", w), Help("v1", groups, []string{"note"}, w, 20), w, 20)
	}
}

// Help taller than its card scrolls, says which lines are in view, and
// stops with its last line at the bottom.
func TestHelpScrolled(t *testing.T) {
	var items []Binding
	for i := 0; i < 40; i++ {
		items = append(items, Binding{fmt.Sprint("k", i), fmt.Sprint("does ", i)})
	}
	groups := []Group{{"Many", items}}
	n := len(HelpLines(groups, []string{"the note"}, 60))
	rows := widget.CardBody(20)
	for _, off := range []int{0, 5, 1000} {
		s := HelpScrolled("v1", groups, []string{"the note"}, 60, 20, off)
		frametest.Check(t, fmt.Sprintf("help+%d", off), s, 60, 20)
		top := max(0, min(off, n-rows))
		plain := ansi.Strip(s)
		if want := fmt.Sprintf("%d–%d of %d", top+1, top+rows, n); !strings.Contains(plain, want) {
			t.Errorf("off %d: want %q in\n%s", off, want, plain)
		}
		if off == 1000 && !strings.Contains(plain, "the note") {
			t.Errorf("scrolled to the end, the note is not in view:\n%s", plain)
		}
	}
	if s := ansi.Strip(Help("v1", groups[:0], nil, 60, 20)); strings.Contains(s, " of ") {
		t.Errorf("help that fits counts its lines:\n%s", s)
	}
}

// Help's key column fits the longest keys, so none is cut.
func TestHelpFitsLongKeys(t *testing.T) {
	groups := []Group{{Title: "Move", Items: []Binding{{Keys: "pgup pgdn ctrl+u", Desc: "a page up or down"}, {Keys: "q", Desc: "quit"}}}}
	for _, w := range []int{70, 120, 200} {
		for _, l := range HelpLines(groups, nil, w) {
			if strings.Contains(ansi.Strip(l), "…") {
				t.Errorf("%d wide: %q", w, ansi.Strip(l))
			}
		}
	}
}
