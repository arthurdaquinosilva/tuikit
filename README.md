# tuikit

The look and feel shared by a family of terminal apps: calm, card-based screens that fill the terminal exactly, in
four themes, and explain what they show. It grew out of [pulse](https://github.com/arthurdaquinosilva/pulse), the
system monitor, and is built on [Bubble Tea](https://github.com/charmbracelet/bubbletea) and
[Lip Gloss](https://github.com/charmbracelet/lipgloss).

Read [DESIGN.md](DESIGN.md) before building a view: it is the contract every app follows.

## Packages

| Package | What it does |
|---|---|
| `style` | Themes (`dark`, `light`, `colorblind`, `mono`), card styles (`bordered`, `filled`), the current colours `C` and styles `S`, `NO_COLOR` handling, mono glyphs |
| `layout` | ANSI-aware width, fitting and joining: `Fit`, `Spread`, `Row`, `Stack`, `Split`, `Lines` |
| `widget` | `Card`, `Bar`, `StackedBar`, `Graph` and its history `Ring` |
| `chrome` | The frame: `Logo`, `Header` with tabs and status, `Footer` of hints, `Question`, `Help`, and `Screen` to put it together |
| `learn` | Renders explanation topics for an app's Learn view |
| `format` | Short human numbers: `Bytes` (IEC), rates, counts, durations, wrapping |
| `ansisvg` | Renders a frame as an SVG, for screenshots generated in tests |
| `frametest` | Test helpers: `Check` a frame fills w×h exactly, `WithTheme`, `WithCards`, `NoColour`, standard `Sizes` |
| `termsetup` | Blank-import it from `main` so Bubble Tea's terminal colour probe cannot stall startup |

## Using it

```go
import (
	_ "github.com/arthurdaquinosilva/tuikit/termsetup" // first: stops a 5 s stall on some terminals

	"github.com/arthurdaquinosilva/tuikit/chrome"
	"github.com/arthurdaquinosilva/tuikit/layout"
	"github.com/arthurdaquinosilva/tuikit/style"
	"github.com/arthurdaquinosilva/tuikit/widget"
)

var logo = chrome.Logo{Rows: [2][]string{
	{"█▀▄", "█▀▀", "█▀▄", "█▀█"},
	{"█▄▀", "██▄", "█▀▄", "█▄█"},
}}

func (m model) View() string {
	bw, bh := chrome.BodySize(m.w, m.h)
	ws := layout.Split(bw, 0.5, 0.5)
	body := layout.Row(
		widget.Card("CPU", "8 cores", []string{style.S.Big.Render("27%")}, ws[0], bh, true),
		widget.Card("Memory", "", []string{style.S.Big.Render("14.4 GiB")}, ws[1], bh, false),
	)
	return chrome.Screen{
		Header: chrome.Header{Logo: logo, Tabs: tabs, Active: m.tab, Status: []string{"● live"}},
		Body:   body,
		Footer: chrome.Footer([]string{chrome.Hint("?", "all keys"), chrome.Hint("q", "quit")}, "", m.w),
	}.Render(m.w, m.h)
}
```

Call `style.Configure(theme)` once at startup (theme `""` picks dark, or mono under `NO_COLOR`). If an app gives
colours meanings of its own, compute them in `style.OnChange` so they follow theme switches.
`style.SetCards("filled")` draws cards on a background instead of a border; call it at startup too, before laying out,
as card sizes, gaps and the frame's height follow it.

[examples/demo](examples/demo) is a complete small app; run it with `go run ./examples/demo`.

## Development

```sh
make check    # gofmt, vet and tests
make fuzz     # fuzz the SVG renderer
make demo     # run the example
```

Apps developing against a local checkout use a `go.work` file or a `replace` directive.
