package widget

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"github.com/arthurdaquinosilva/tuikit/frametest"
	"github.com/arthurdaquinosilva/tuikit/style"
)

func TestCardFillsItsBox(t *testing.T) {
	for _, cards := range style.CardStyles() {
		frametest.WithCards(t, cards)
		testCardFillsItsBox(t)
	}
}

func testCardFillsItsBox(t *testing.T) {
	for _, theme := range style.Names() {
		frametest.WithTheme(t, theme, termenv.TrueColor)
		for _, sz := range [][2]int{{8, 3}, {20, 5}, {40, 12}, {120, 30}} {
			w, h := sz[0], sz[1]
			body := []string{strings.Repeat("x", 300), "short", "", "a\x1b[31mcolour\x1b[0m"}
			c := Card("A rather long card title", "info on the right", body, w, h, true)
			lines := strings.Split(c, "\n")
			if len(lines) != h {
				t.Fatalf("%s %dx%d: %d lines", theme, w, h, len(lines))
			}
			for i, l := range lines {
				if ansi.StringWidth(l) != w {
					t.Fatalf("%s %dx%d: line %d is %d wide: %q", theme, w, h, i, ansi.StringWidth(l), ansi.Strip(l))
				}
			}
		}
	}
	if Card("t", "", nil, 5, 5, false) != "" || Card("t", "", nil, 20, 2, false) != "" {
		t.Fatal("a card too small to draw should be empty")
	}
}

func TestFilledCard(t *testing.T) {
	frametest.WithCards(t, style.Filled)
	if CardChrome != 4 || CardTop != 3 || CardBody(10) != 6 {
		t.Fatalf("filled geometry: chrome %d, top %d, body %d", CardChrome, CardTop, CardBody(10))
	}
	frametest.WithTheme(t, "dark", termenv.TrueColor)
	lines := strings.Split(Card("Title", "info", []string{"body", "a\x1b[31mred\x1b[0m b"}, 30, 7, false), "\n")
	plain := ansi.Strip(strings.Join(lines, "\n"))
	if strings.ContainsAny(plain, "╭╮╰╯│─") {
		t.Fatalf("a filled card has no border:\n%s", plain)
	}
	if strings.TrimSpace(ansi.Strip(lines[0])) != "" || !strings.HasPrefix(ansi.Strip(lines[1]), "   Title") ||
		!strings.HasPrefix(ansi.Strip(lines[3]), "   body") {
		t.Fatalf("want a blank row, the title and the body aligned:\n%s", plain)
	}
	// The background is set again after every reset inside, so that a
	// coloured word does not end it.
	for i, l := range lines {
		if strings.Count(l, "\x1b[0m") != strings.Count(l, "\x1b[0m\x1b[48;2;") {
			if !strings.HasSuffix(l, "\x1b[0m") || strings.Count(l, "\x1b[0m") != strings.Count(l, "\x1b[0m\x1b[48;2;")+1 {
				t.Fatalf("line %d loses its background: %q", i, l)
			}
		}
	}
	frametest.WithTheme(t, "mono", termenv.ANSI)
	c := strings.Split(Card("Title", "", []string{"body"}, 30, 7, false), "\n")
	if !strings.Contains(c[0], "╭") {
		t.Fatal("mono has no background to show, so its cards keep the border")
	}
	if !strings.Contains(c[CardTop], "body") {
		t.Fatalf("a bordered card with filled sizes starts its body at CardTop (%d):\n%s", CardTop, strings.Join(c, "\n"))
	}
	if err := style.SetCards("round"); err == nil {
		t.Fatal("an unknown card style should be refused")
	}
}

func TestBars(t *testing.T) {
	for _, theme := range []string{"dark", "mono"} {
		frametest.WithTheme(t, theme, termenv.TrueColor)
		for w := 1; w < 40; w += 3 {
			for _, f := range []float64{-1, 0, 0.26, 0.5, 1, 7} {
				if got := ansi.StringWidth(Bar(f, w, style.C.Green)); got != w {
					t.Fatalf("%s: Bar(%v, %d) is %d wide", theme, f, w, got)
				}
			}
			segs := []Segment{{0.333, style.C.Blue}, {0.333, style.C.Purple}, {0.5, style.C.Yellow}}
			if got := ansi.StringWidth(StackedBar(segs, w)); got != w {
				t.Fatalf("%s: StackedBar overflows to 1+: %d wide, want %d", theme, got, w)
			}
		}
	}
	// Largest remainder: three equal thirds of 10 cells give 3, 3 and 4,
	// never 3, 3, 3 with a gap.
	frametest.WithTheme(t, "mono", termenv.ANSI)
	bar := ansi.Strip(StackedBar([]Segment{{1.0 / 3, style.C.Blue}, {1.0 / 3, style.C.Purple}, {1.0 / 3, style.C.Yellow}}, 10))
	if strings.Contains(bar, "·") {
		t.Fatalf("thirds should fill the bar: %q", bar)
	}
}

func TestGraphAndRing(t *testing.T) {
	r := NewRing(5)
	if r.Latest() != 0 || len(r.Last(3)) != 0 {
		t.Fatal("empty ring")
	}
	for i := 1; i <= 7; i++ {
		r.Push(float64(i))
	}
	if got := r.Last(10); len(got) != 5 || got[0] != 3 || got[4] != 7 || r.Latest() != 7 || r.Len() != 5 {
		t.Fatalf("ring: %v latest %v", got, r.Latest())
	}
	norm, peak := Normalize(r.Last(5), 10)
	if peak != 10 || norm[4] != 0.7 {
		t.Fatalf("Normalize: %v %v", norm, peak)
	}
	lines := Graph(norm, 12, 4, Heat)
	if len(lines) != 4 {
		t.Fatalf("%d rows", len(lines))
	}
	for _, l := range lines {
		if ansi.StringWidth(l) != 12 {
			t.Fatalf("graph row %d wide", ansi.StringWidth(l))
		}
	}
	if Block(-3) != ' ' || Block(99) != '█' || Block(4) != '▄' {
		t.Fatal("Block levels")
	}
}

func TestMenu(t *testing.T) {
	items := []MenuItem{
		{Key: "s", Label: "Soft reset", Desc: "git reset --soft abc1234: keep the changes staged"},
		{Key: "m", Label: "Mixed reset", Desc: "git reset --mixed abc1234"},
		{Key: "h", Label: "Hard reset", Desc: "git reset --hard abc1234", Danger: true},
		{Key: "x", Label: "Not now", Disabled: "there is nothing to reset"},
		{Label: "Cancel"},
	}
	for _, sz := range [][2]int{{40, 8}, {60, 20}, {120, 30}, {12, 4}} {
		for sel := range items {
			got := Menu("Reset", "", items, sel, sz[0], sz[1])
			frametest.Check(t, fmt.Sprintf("menu %dx%d sel %d", sz[0], sz[1], sel), got, sz[0], sz[1])
			if sz[1] >= 8 && !strings.Contains(ansi.Strip(got), items[sel].Label) {
				t.Errorf("%dx%d: the selected item %q is scrolled out of view:\n%s", sz[0], sz[1], items[sel].Label, ansi.Strip(got))
			}
		}
	}
	if n := MenuLines(items, 0, 120); n != 3 {
		t.Errorf("MenuLines = %d", n)
	}
}

// A description too long for its card wraps below the label instead of
// being cut, and MenuLines counts the lines it takes.
func TestMenuWrapsDescriptions(t *testing.T) {
	desc := "git reset --hard: move the branch and discard the changes in the index and the work tree too"
	items := []MenuItem{{Key: "h", Label: "Hard reset", Desc: desc, Danger: true}, {Key: "c", Label: "Cancel"}}
	for _, w := range []int{30, 44, 60} {
		got := ansi.Strip(Menu("Reset", "", items, 0, w, 20))
		frametest.Check(t, fmt.Sprintf("menu %d", w), Menu("Reset", "", items, 0, w, 20), w, 20)
		if strings.Contains(got, "…") {
			t.Errorf("%d wide: a description is cut:\n%s", w, got)
		}
		var words []string
		for _, l := range strings.Split(got, "\n") {
			words = append(words, strings.Fields(strings.Trim(l, "│╭╮╰╯─ "))...)
		}
		if !strings.Contains(strings.Join(words, " "), desc) {
			t.Errorf("%d wide: the description is not all there:\n%s", w, got)
		}
		n := 1 + len(menuDesc(items, 0, w)) + 1
		if MenuLines(items, 0, w) != n || n < 3 {
			t.Errorf("%d wide: MenuLines = %d, want %d", w, MenuLines(items, 0, w), n)
		}
	}
}
