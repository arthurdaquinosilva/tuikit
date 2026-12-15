package chrome

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"github.com/arthurdaquinosilva/tuikit/frametest"
	"github.com/arthurdaquinosilva/tuikit/layout"
	"github.com/arthurdaquinosilva/tuikit/style"
)

func timeline(pos, n int) Timeline {
	return Timeline{Time: time.Date(2026, 1, 1, 15, 0, 0, 0, time.Local), Ago: 90 * time.Second, Pos: pos, Len: n, Right: Hint("esc", "live"),
		Marks: []Mark{{Pos: 0, Glyph: "●", Rank: 1}, {Pos: 0, Glyph: "◆", Rank: 2}, {Pos: 0, Glyph: "▲", Rank: 1}}}
}

func TestTimelineFillsItsLine(t *testing.T) {
	for _, theme := range style.Names() {
		frametest.WithTheme(t, theme, termenv.TrueColor)
		for w := 1; w <= 220; w++ {
			for _, tl := range []Timeline{timeline(0, 1), timeline(3, 10), timeline(3599, 3600), {}} {
				for _, right := range []string{"", tl.Right, strings.Repeat("long ", 60)} {
					tl.Right = right
					if got := layout.Width(tl.Render(w)); got != w {
						t.Fatalf("%s: %d wide, want %d", theme, got, w)
					}
				}
			}
		}
	}
}

func TestTimelineMarks(t *testing.T) {
	got := ansi.Strip(timeline(5, 10).Render(100))
	if !strings.HasPrefix(got, "  ◀ 15:00:00  1m 30s ago  ◆━") || strings.ContainsAny(got, "●▲") {
		t.Errorf("the highest rank should show: %q", got)
	}
	if strings.Count(got, "┃") != 1 || !strings.Contains(got, "━┃─") {
		t.Errorf("the moment shown: %q", got)
	}
}

// A click on the cell that shows a reading goes to one that shows there.
func TestTimelineClicks(t *testing.T) {
	for _, n := range []int{1, 2, 7, 400, 3600} {
		for _, w := range []int{70, 100, 160} {
			tl := timeline(0, n)
			_, _, barX, barW := tl.parts(w)
			last := -1
			for x := barX; x < barX+barW; x++ {
				pos, ok := tl.PosAt(x, w)
				if !ok || pos < last || pos >= n {
					t.Fatalf("n=%d w=%d x=%d: %d, %v", n, w, x, pos, ok)
				}
				last = pos
			}
			if last != n-1 {
				t.Errorf("n=%d w=%d: the end of the bar is %d", n, w, last)
			}
			if first, _ := tl.PosAt(barX, w); n > 1 && first > n/barW {
				t.Errorf("n=%d w=%d: the start of the bar is %d", n, w, first)
			}
			for _, x := range []int{0, barX - 1, barX + barW} {
				if _, ok := tl.PosAt(x, w); ok {
					t.Error(fmt.Sprint("a click outside the bar counts: ", x))
				}
			}
		}
	}
}
