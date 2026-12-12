package widget

import (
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

// MenuLines is how many lines item i takes in a Menu: its label, its
// description if any, and a blank line between items.
func MenuLines(items []MenuItem, i int) int {
	n := 1
	if items[i].Desc != "" || items[i].Disabled != "" {
		n++
	}
	if i < len(items)-1 {
		n++
	}
	return n
}

// Menu draws a list of choices as a focused w×h card, the selected one
// highlighted, scrolled so it is in view. An app shows it in place of the
// card the choices are about (the detail beside a list), never floating
// over the screen: see DESIGN.md.
func Menu(title, info string, items []MenuItem, sel int, w, h int) string {
	inner := CardInner(w)
	keyW := 0
	for _, it := range items {
		keyW = max(keyW, layout.Width(it.Key))
	}
	if keyW > 0 {
		keyW += 2
	}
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
		desc, st := it.Desc, style.S.Muted
		if it.Disabled != "" {
			desc, st = it.Disabled, style.S.Faint
		}
		if desc != "" {
			lines = append(lines, layout.Fit(layout.Fit("", keyW+1)+st.Render(desc), inner))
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
