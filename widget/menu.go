package widget

import (
	"github.com/arthurdaquinosilva/tuikit/format"
	"github.com/arthurdaquinosilva/tuikit/layout"
	"github.com/arthurdaquinosilva/tuikit/style"
)

// MenuItem is one choice in a Menu.
type MenuItem struct {
	Key   string // pressed to choose it directly: "s", "D"; may be empty
	Label string // what it does: "Soft reset"
	Desc  string // what that means, muted, on the line below: the command it runs
	// Danger marks a choice that loses work (a hard reset, a forced
	// delete): its label is drawn in the alert colour.
	Danger bool
	// Disabled, when set, says why the choice cannot be made now; the item
	// is faint and the reason replaces Desc.
	Disabled string
}

// MenuLines is how many lines item i takes in a Menu w wide: its label,
// its description wrapped to the card, and a blank line between items.
func MenuLines(items []MenuItem, i, w int) int {
	n := 1 + len(menuDesc(items, i, w))
	if i < len(items)-1 {
		n++
	}
	return n
}

// menuKeyW is the width of the menu's key column, gap included.
func menuKeyW(items []MenuItem) int {
	keyW := 0
	for _, it := range items {
		keyW = max(keyW, layout.Width(it.Key))
	}
	if keyW > 0 {
		keyW += 2
	}
	return keyW
}

// menuDesc is item i's description (or why it is disabled) wrapped to fit
// below its label in a menu w wide: a description is read in full, so it
// wraps rather than being cut.
func menuDesc(items []MenuItem, i, w int) []string {
	desc := items[i].Desc
	if items[i].Disabled != "" {
		desc = items[i].Disabled
	}
	if desc == "" {
		return nil
	}
	return format.Wrap(desc, max(1, CardInner(w)-menuKeyW(items)-1))
}

// Menu draws a list of choices as a focused w×h card, the selected one
// highlighted, scrolled so it is in view. An app shows it in place of the
// card the choices are about (the detail beside a list), never floating
// over the screen: see DESIGN.md.
func Menu(title, info string, items []MenuItem, sel int, w, h int) string {
	inner := CardInner(w)
	keyW := menuKeyW(items)
	var lines []string
	selTop, selBottom := 0, 0
	for i, it := range items {
		if i == sel {
			selTop = len(lines)
		}
		key := layout.Fit(style.S.Key.Render(it.Key), keyW)
		label := it.Label
		switch {
		case it.Disabled != "":
			key, label = layout.Fit(style.S.Faint.Render(it.Key), keyW), style.S.Faint.Render(label)
		case i == sel:
			label = style.Selected().Render(" " + label + " ")
		case it.Danger:
			label = style.FG(style.C.Red).Render(label)
		default:
			label = style.S.Text.Render(label)
		}
		if i != sel || it.Disabled != "" {
			label = " " + label
		}
		lines = append(lines, key+layout.Fit(label, max(0, inner-keyW)))
		st := style.S.Muted
		if it.Disabled != "" {
			st = style.S.Faint
		}
		for _, d := range menuDesc(items, i, w) {
			lines = append(lines, layout.Fit(layout.Fit("", keyW+1)+st.Render(d), inner))
		}
		if i == sel {
			selBottom = len(lines)
		}
		if i < len(items)-1 {
			lines = append(lines, "")
		}
	}
	rows := CardBody(h)
	top := 0
	if selBottom > rows {
		top = selBottom - rows
	}
	if selTop < top {
		top = selTop
	}
	top = max(0, min(top, len(lines)-rows))
	return Card(title, info, lines[top:], w, h, true)
}
