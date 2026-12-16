package layout

import (
	"strings"
	"testing"

	"github.com/arthurdaquinosilva/tuikit/style"
)

func TestGapFollowsTheCards(t *testing.T) {
	_ = style.SetCards(style.Filled)
	filled := GapX
	_ = style.SetCards(style.Bordered)
	if filled != 2 || GapX != 1 {
		t.Fatalf("GapX: %d filled, %d bordered; want 2 and 1", filled, GapX)
	}
}

func TestFit(t *testing.T) {
	red := "\x1b[31mhello\x1b[0m"
	for _, tc := range []struct {
		in   string
		w    int
		want int
	}{{"abc", 5, 5}, {"abcdef", 4, 4}, {red, 3, 3}, {red, 8, 8}, {"日本語", 4, 4}, {"x", 0, 0}} {
		if got := Width(Fit(tc.in, tc.w)); got != tc.want {
			t.Errorf("Fit(%q, %d) is %d cells", tc.in, tc.w, got)
		}
	}
	if got := Fit("abcdef", 4); !strings.HasSuffix(got, "…") {
		t.Errorf("truncation should end in an ellipsis: %q", got)
	}
	if got := FitLeft("ab", 4); got != "  ab" {
		t.Errorf("FitLeft: %q", got)
	}
}

func TestSpread(t *testing.T) {
	if got := Spread("ab", "cd", 8); got != "ab    cd" {
		t.Errorf("%q", got)
	}
	if got := Spread("abcdef", "gh", 6); got != "abcdef" {
		t.Errorf("left should win when both do not fit: %q", got)
	}
}

func TestSplitAddsUp(t *testing.T) {
	for w := 20; w < 300; w += 7 {
		for _, fr := range [][]float64{{0.5, 0.5}, {0.3, 0.3, 0.4}, {0.62, 0.38}} {
			sum := GapX * (len(fr) - 1)
			for _, x := range Split(w, fr...) {
				sum += x
			}
			if sum != w {
				t.Fatalf("Split(%d, %v) adds up to %d", w, fr, sum)
			}
		}
	}
}

func TestLinesAndStack(t *testing.T) {
	ls := Lines("a\nb\nc\nd", 3, 2)
	if len(ls) != 2 || ls[0] != "a  " {
		t.Fatalf("%q", ls)
	}
	if got := len(Lines("a", 3, 4)); got != 4 {
		t.Fatalf("padding to 4 lines gave %d", got)
	}
	if got := Stack("a", "", "b"); got != "a\n\nb" {
		t.Fatalf("Stack: %q", got)
	}
	if got := Row("a\nb", "c"); got != "a c\nb  " {
		t.Fatalf("Row: %q", got)
	}
}
