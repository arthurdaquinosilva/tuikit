// Command demo is a small tuikit app: tabs, cards, a live graph, help and a
// Learn view. Start new apps from it.
//
//	go run ./examples/demo [-theme light]
package main

import (
	_ "github.com/arthurdaquinosilva/tuikit/termsetup"

	"flag"
	"fmt"
	"math"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/arthurdaquinosilva/tuikit/chrome"
	"github.com/arthurdaquinosilva/tuikit/format"
	"github.com/arthurdaquinosilva/tuikit/layout"
	"github.com/arthurdaquinosilva/tuikit/learn"
	"github.com/arthurdaquinosilva/tuikit/style"
	"github.com/arthurdaquinosilva/tuikit/widget"
)

var logo = chrome.Logo{Rows: [2][]string{
	{"█▀▄", "█▀▀", "█▀▄▀█", "█▀█"},
	{"█▄▀", "██▄", "█ ▀ █", "█▄█"},
}}

var tabs = []chrome.Tab{{Name: "Overview", Short: "Over"}, {Name: "Learn"}}

var helpGroups = []chrome.Group{
	{Title: "General", Items: []chrome.Binding{
		{Keys: "1 2 / tab", Desc: "switch view"},
		{Keys: "T", Desc: "next theme"},
		{Keys: "space", Desc: "pause"},
		{Keys: "? q", Desc: "help · quit"},
	}},
}

var topics = []learn.Topic{
	{Title: "Where the numbers come from", Source: "math.Sin", Body: []string{
		"The demo has no data source: it draws a sine wave with a little noise, sampled ten times a second. A real app reads counters from somewhere (the kernel, a daemon, a repository), and says exactly where in each topic's source line.",
	}},
	{Title: "Why cards", Body: []string{
		"Whitespace separates content better than lines do. Each card answers one question and leads with one number. See DESIGN.md.",
	}},
}

type tickMsg time.Time

type model struct {
	w, h     int
	tab      int
	help     bool
	paused   bool
	t        float64
	hist     *widget.Ring
	learn    viewport.Model
	themeIdx int
}

func newModel() model {
	return model{hist: widget.NewRing(512), learn: viewport.New(0, 0)}
}

func tick() tea.Cmd {
	return tea.Tick(100*time.Millisecond, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func (m model) Init() tea.Cmd { return tick() }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		bw, bh := chrome.BodySize(m.w, m.h)
		m.learn.Width, m.learn.Height = widget.CardInner(bw), widget.CardBody(bh)
		m.learn.SetContent(learn.Render("What the demo shows.", topics, m.learn.Width))
	case tickMsg:
		if !m.paused {
			m.t += 0.1
			m.hist.Push(0.5 + 0.4*math.Sin(m.t) + 0.05*math.Sin(7.3*m.t))
		}
		return m, tick()
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "?":
			m.help = !m.help
		case "esc":
			m.help = false
		case "1", "2":
			m.tab, m.help = int(msg.String()[0]-'1'), false
		case "tab":
			m.tab = (m.tab + 1) % len(tabs)
		case " ":
			m.paused = !m.paused
		case "T":
			names := style.Names()
			m.themeIdx = (m.themeIdx + 1) % len(names)
			_ = style.Set(names[m.themeIdx])
			m.learn.SetContent(learn.Render("What the demo shows.", topics, m.learn.Width))
		default:
			if m.tab == 1 {
				var cmd tea.Cmd
				m.learn, cmd = m.learn.Update(msg)
				return m, cmd
			}
		}
	case tea.MouseMsg:
		if msg.Action == tea.MouseActionPress && (msg.Y == chrome.TabRow || msg.Y == chrome.TabRow+1) {
			if i, ok := m.header().TabAt(msg.X, m.w); ok {
				m.tab, m.help = i, false
			}
		}
	}
	return m, nil
}

func (m model) header() chrome.Header {
	state := style.FG(style.C.Green).Render("●") + style.S.Muted.Render(" live")
	if m.paused {
		state = style.FG(style.C.Yellow).Render("❚❚ paused")
	}
	active := m.tab
	if m.help {
		active = -1
	}
	host, _ := os.Hostname()
	return chrome.Header{Logo: logo, Tabs: tabs, Active: active,
		Status: []string{style.S.Subtle.Render(host), style.S.Muted.Render("theme ") + style.S.Subtle.Render(style.Current()), state}}
}

func (m model) View() string {
	bw, bh := chrome.BodySize(m.w, m.h)
	var body string
	hints := []string{chrome.Hint("tab", "next view"), chrome.Hint("T", "theme"), chrome.Hint("space", "pause"),
		chrome.Hint("?", "help"), chrome.Hint("q", "quit")}
	switch {
	case m.help:
		body = chrome.Help(style.S.Muted.Render("tuikit demo"), helpGroups, nil, bw, bh)
		hints = []string{chrome.Hint("esc", "close")}
	case m.tab == 1:
		body = widget.Card("Learn", style.S.Muted.Render(format.Percent(m.learn.ScrollPercent()*100)),
			strings.Split(m.learn.View(), "\n"), bw, bh, false)
	default:
		body = m.overview(bw, bh)
	}
	return chrome.Screen{Header: m.header(), Body: body, Footer: chrome.Footer(hints, "", m.w)}.Render(m.w, m.h)
}

func (m model) overview(w, h int) string {
	ws := layout.Split(w, 0.6, 0.4)
	topH := min(h, 12)
	inner := widget.CardInner(ws[0])
	now := m.hist.Latest()
	signal := []string{
		style.S.Big.Render(format.Percent(now*100)) + style.S.Muted.Render("  of full scale"),
		"",
		widget.Bar(now, inner, style.Severity(now)),
		"",
	}
	signal = append(signal, widget.Graph(m.hist.Last(inner), inner, max(1, widget.CardBody(topH)-len(signal)), widget.Heat)...)

	in2 := widget.CardInner(ws[1])
	segs := []widget.Segment{{Frac: 0.45, Color: style.C.Blue}, {Frac: 0.25, Color: style.C.Purple}, {Frac: 0.15, Color: style.C.Yellow}}
	legend := func(c, name string, f float64) string {
		return c + " " + style.S.Muted.Render(layout.Fit(name, 10)) + style.S.Subtle.Render(format.Percent(f*100))
	}
	parts := []string{
		style.S.Big.Render("85%") + style.S.Muted.Render("  allocated"),
		"",
		widget.StackedBar(segs, in2),
		"",
		legend(style.Dot(style.C.Blue), "Apps", 0.45),
		legend(style.Dot(style.C.Purple), "Kernel", 0.25),
		legend(style.Dot(style.C.Yellow), "Cache", 0.15),
	}
	top := layout.Row(
		widget.Card("Signal", style.S.Muted.Render(fmt.Sprintf("%d samples", m.hist.Len())), signal, ws[0], topH, true),
		widget.Card("Breakdown", "", parts, ws[1], topH, false),
	)
	if h-topH-layout.GapY < widget.CardChrome+1 {
		return top
	}
	note := []string{style.S.Subtle.Render("Press T to cycle through the themes: dark, light, colorblind and mono.")}
	return layout.Stack(top, widget.Card("About", "", note, w, h-topH-layout.GapY, false))
}

func main() {
	theme := flag.String("theme", "", "colour theme: "+strings.Join(style.Names(), ", "))
	cards := flag.String("cards", "", "card style: "+strings.Join(style.CardStyles(), ", "))
	flag.Parse()
	if err := style.SetCards(*cards); err != nil {
		fmt.Fprintln(os.Stderr, "demo:", err)
		os.Exit(2)
	}
	if err := style.Configure(*theme); err != nil {
		fmt.Fprintln(os.Stderr, "demo:", err)
		os.Exit(2)
	}
	if _, err := tea.NewProgram(newModel(), tea.WithAltScreen(), tea.WithMouseCellMotion()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "demo:", err)
		os.Exit(1)
	}
}
