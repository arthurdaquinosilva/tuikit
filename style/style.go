// Package style holds the colour themes and the text styles every tuikit
// screen is drawn with.
//
// Views never name a hex value. They use the palette's roles (C.Text,
// C.Muted, C.Accent…) and hues (C.Green, C.Red…), so switching theme with
// Set re-colours everything. Give hues a meaning and keep it everywhere in
// an app: in pulse, green is user work, red kernel work or danger, cyan
// inbound and purple outbound.
//
// The "mono" theme uses no colour at all, for NO_COLOR (https://no-color.org)
// and monochrome terminals: emphasis comes from bold, faint and reverse
// video, and the segments of stacked bars from distinct glyphs (see Fill).
package style

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// Palette is a theme: hex colours for every role and hue.
type Palette struct {
	// Roles.
	Text, Subtle, Muted, Faint string // text, from most to least prominent
	Border, BorderHi, Accent   string // card borders, the focused card, keys and highlights
	SelectBg, DarkFg, Tile     string // selected-row background, text on bright backgrounds, soft tiles

	// Hues.
	Blue, Cyan, Teal, Green, Yellow, Orange, Red, Purple, Pink string

	// Gradient shades the logo's letters, left to right.
	Gradient []string
}

// Colors are the current theme's colours. Set replaces them.
type Colors struct {
	Text, Subtle, Muted, Faint lipgloss.Color
	Border, BorderHi, Accent   lipgloss.Color
	SelectBg, DarkFg, Tile     lipgloss.Color

	Blue, Cyan, Teal, Green, Yellow, Orange, Red, Purple, Pink lipgloss.Color

	Gradient []lipgloss.Color
}

// Styles are text styles derived from the current colours.
type Styles struct {
	Text, Subtle, Muted, Faint, Border lipgloss.Style
	Bold                               lipgloss.Style // emphasised text, e.g. the active tab
	Title                              lipgloss.Style // card titles and section headings
	Big                                lipgloss.Style // a card's headline number
	Key                                lipgloss.Style // a key in a hint: "q quit"
}

var (
	// C is the current theme's colours.
	C Colors
	// S is the current theme's styles.
	S Styles

	current  string
	mono     bool
	glyphs   map[lipgloss.Color]string
	strong   map[lipgloss.Color]bool
	weak     map[lipgloss.Color]bool
	onChange []func()
)

var palettes = map[string]Palette{
	// Tokyo Night: the default, for dark terminals.
	"dark": {
		Text: "#c0caf5", Subtle: "#a9b1d6", Muted: "#646c94", Faint: "#2c3149",
		Border: "#292e42", BorderHi: "#3d59a1", Accent: "#7aa2f7",
		SelectBg: "#283457", DarkFg: "#1a1b26", Tile: "#222436",
		Blue: "#7aa2f7", Cyan: "#7dcfff", Teal: "#73daca", Green: "#9ece6a",
		Yellow: "#e0af68", Orange: "#ff9e64", Red: "#f7768e", Purple: "#bb9af7", Pink: "#ff007c",
		Gradient: []string{"#7aa2f7", "#8a9ef7", "#9a9af7", "#ab97f7", "#bb9af7"},
	},
	// Tokyo Night Day, for light terminals.
	"light": {
		Text: "#3760bf", Subtle: "#4c5a8a", Muted: "#7a82a8", Faint: "#c4c8da",
		Border: "#c4c8da", BorderHi: "#2e7de9", Accent: "#2e7de9",
		SelectBg: "#b7c1e3", DarkFg: "#e1e2e7", Tile: "#d4d8e8",
		Blue: "#2e7de9", Cyan: "#007197", Teal: "#118c74", Green: "#587539",
		Yellow: "#8c6c3e", Orange: "#b15c00", Red: "#d20f50", Purple: "#9854f1", Pink: "#d20065",
		Gradient: []string{"#2e7de9", "#4f71ec", "#6d66ee", "#835cf0", "#9854f1"},
	},
	// Dark, with the Okabe–Ito palette, which stays distinguishable with
	// every common colour-vision deficiency. Red/green pairs become
	// vermillion/blue, and the traffic light runs blue → yellow → orange →
	// vermillion.
	"colorblind": {
		Text: "#d8dce8", Subtle: "#b4bacb", Muted: "#767d94", Faint: "#30354a",
		Border: "#2c3146", BorderHi: "#5a6b9c", Accent: "#56b4e9",
		SelectBg: "#2e3a5c", DarkFg: "#15161e", Tile: "#232638",
		Blue: "#0072b2", Cyan: "#56b4e9", Teal: "#009e73", Green: "#56b4e9",
		Yellow: "#f0e442", Orange: "#e69f00", Red: "#d55e00", Purple: "#cc79a7", Pink: "#cc79a7",
		Gradient: []string{"#56b4e9", "#56b4e9", "#009e73", "#e69f00", "#cc79a7"},
	},
}

func init() { _ = Set("dark") }

// Names lists the available themes, "mono" included, sorted.
func Names() []string {
	names := []string{"mono"}
	for n := range palettes {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// Current returns the name of the theme in use.
func Current() string { return current }

// Mono reports whether the mono theme is in use.
func Mono() bool { return mono }

// Register adds or replaces a theme. It does not switch to it.
func Register(name string, p Palette) { palettes[name] = p }

// OnChange registers f to run after every change of theme or card style, and
// once now. Apps use it to recompute colours of their own derived from C.
func OnChange(f func()) {
	onChange = append(onChange, f)
	f()
}

// Set selects the theme for every later frame.
func Set(name string) error {
	if name == "mono" {
		applyMono()
	} else {
		p, ok := palettes[name]
		if !ok {
			return fmt.Errorf("unknown theme %q (available: %s)", name, strings.Join(Names(), ", "))
		}
		mono = false
		applyPalette(p)
		current = name
	}
	for _, f := range onChange {
		f()
	}
	return nil
}

// The card styles: "bordered" draws a card as a faint rounded border, and
// "filled" as a background barely off the terminal's, without a border, with
// wider gaps beside cards and a blank row above the footer.
const (
	Bordered = "bordered"
	Filled   = "filled"
)

var cards = Bordered

// CardStyles lists the card styles, the default first.
func CardStyles() []string { return []string{Bordered, Filled} }

// Cards is the card style in use.
func Cards() string { return cards }

// IsFilled reports whether cards are filled. Mono draws them bordered
// anyway, as it has no background to show, but keeps their geometry.
func IsFilled() bool { return cards == Filled }

// SetCards selects the card style for every later frame, and runs what
// OnChange registered, as the sizes of cards, gaps and the frame follow it.
// "" means bordered.
func SetCards(name string) error {
	switch name {
	case "":
		name = Bordered
	case Bordered, Filled:
	default:
		return fmt.Errorf("unknown card style %q (available: %s)", name, strings.Join(CardStyles(), ", "))
	}
	cards = name
	for _, f := range onChange {
		f()
	}
	return nil
}

// Configure picks the colour profile and theme for the terminal. theme ""
// means automatic: mono when NO_COLOR is set, otherwise dark. NO_COLOR
// forbids colour, not emphasis, so mono keeps bold, faint and reverse video,
// which needs at least the basic ANSI profile.
func Configure(theme string) error {
	if theme == "" {
		theme = "dark"
		if os.Getenv("NO_COLOR") != "" {
			theme = "mono"
		}
	}
	if err := Set(theme); err != nil {
		return err
	}
	if mono && lipgloss.ColorProfile() == termenv.Ascii {
		lipgloss.SetColorProfile(termenv.ANSI)
	}
	return nil
}

func applyPalette(p Palette) {
	c := func(s string) lipgloss.Color { return lipgloss.Color(s) }
	C = Colors{
		Text: c(p.Text), Subtle: c(p.Subtle), Muted: c(p.Muted), Faint: c(p.Faint),
		Border: c(p.Border), BorderHi: c(p.BorderHi), Accent: c(p.Accent),
		SelectBg: c(p.SelectBg), DarkFg: c(p.DarkFg), Tile: c(p.Tile),
		Blue: c(p.Blue), Cyan: c(p.Cyan), Teal: c(p.Teal), Green: c(p.Green), Yellow: c(p.Yellow),
		Orange: c(p.Orange), Red: c(p.Red), Purple: c(p.Purple), Pink: c(p.Pink),
	}
	for _, s := range p.Gradient {
		C.Gradient = append(C.Gradient, c(s))
	}
	if len(C.Gradient) == 0 {
		C.Gradient = []lipgloss.Color{C.Accent}
	}
	derive()
}

// applyMono gives every colour a distinct token that no terminal can parse,
// so it renders as no colour at all, while views can still tell colours
// apart: FG maps alarm colours to bold and muted ones to faint, and Fill
// maps each bar colour to its own glyph.
func applyMono() {
	t := func(s string) lipgloss.Color { return lipgloss.Color("mono:" + s) }
	C = Colors{
		Text: t("text"), Subtle: t("subtle"), Muted: t("muted"), Faint: t("faint"),
		Border: t("border"), BorderHi: t("borderhi"), Accent: t("accent"),
		SelectBg: t("selectbg"), DarkFg: t("darkfg"), Tile: t("tile"),
		Blue: t("blue"), Cyan: t("cyan"), Teal: t("teal"), Green: t("green"), Yellow: t("yellow"),
		Orange: t("orange"), Red: t("red"), Purple: t("purple"), Pink: t("pink"),
	}
	C.Gradient = []lipgloss.Color{C.Text}
	// Only colours that share stacked bars need glyphs; status dots in
	// other colours stay "●".
	glyphs = map[lipgloss.Color]string{
		C.Blue: "█", C.Purple: "▓", C.Yellow: "▒", C.Teal: "░", C.Orange: "▚", C.Cyan: "▞",
	}
	strong = map[lipgloss.Color]bool{C.Red: true, C.Orange: true, C.Accent: true}
	weak = map[lipgloss.Color]bool{C.Muted: true, C.Faint: true, C.Border: true}
	mono, current = true, "mono"
	derive()
}

func derive() {
	S = Styles{
		Text: FG(C.Text), Subtle: FG(C.Subtle), Muted: FG(C.Muted), Faint: FG(C.Faint), Border: FG(C.Border),
		Bold: FG(C.Text).Bold(true), Title: FG(C.Text).Bold(true), Big: FG(C.Text).Bold(true),
		Key: FG(C.Accent).Bold(true),
	}
}

// FG is a style with foreground c. In mono, where colours carry no
// information, alarm colours become bold and muted ones faint.
func FG(c lipgloss.Color) lipgloss.Style {
	s := lipgloss.NewStyle().Foreground(c)
	if mono {
		switch {
		case strong[c]:
			s = s.Bold(true)
		case weak[c]:
			s = s.Faint(true)
		}
	}
	return s
}

// Bar glyphs: bars are thin heavy rules, with a half cell for precision.
const (
	BarFull = "━"
	BarHalf = "╸"
)

// Fill renders n cells of a bar segment of colour c: the thin rule in colour
// themes, a glyph unique to the colour in mono.
func Fill(c lipgloss.Color, n int) string {
	if n <= 0 {
		return ""
	}
	if mono {
		if g, ok := glyphs[c]; ok {
			return strings.Repeat(g, n)
		}
	}
	return FG(c).Render(strings.Repeat(BarFull, n))
}

// Dot is a small legend marker; in mono it shows the bar glyph of its
// colour, so a legend still matches its bar.
func Dot(c lipgloss.Color) string {
	if mono {
		if g, ok := glyphs[c]; ok {
			return g
		}
		if weak[c] {
			return "·"
		}
	}
	return FG(c).Render("●")
}

// Selected highlights the table row under the cursor.
func Selected() lipgloss.Style {
	if mono {
		return lipgloss.NewStyle().Reverse(true).Bold(true)
	}
	return lipgloss.NewStyle().Background(C.SelectBg).Foreground(C.Text).Bold(true)
}

// Alert is the banner of a question that needs an answer ("Kill?").
func Alert() lipgloss.Style {
	if mono {
		return lipgloss.NewStyle().Reverse(true).Bold(true)
	}
	return lipgloss.NewStyle().Background(C.Red).Foreground(C.DarkFg).Bold(true)
}

// Tile is the soft background behind small cells and tiles.
func Tile() lipgloss.Style {
	if mono {
		return lipgloss.NewStyle()
	}
	return lipgloss.NewStyle().Background(C.Tile)
}

// Severity maps a fraction of capacity to a traffic-light colour.
func Severity(frac float64) lipgloss.Color {
	switch {
	case frac >= 0.90:
		return C.Red
	case frac >= 0.75:
		return C.Orange
	case frac >= 0.50:
		return C.Yellow
	}
	return C.Green
}
