package main

import (
	"fmt"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/muesli/termenv"

	"github.com/arthurdaquinosilva/tuikit/frametest"
	"github.com/arthurdaquinosilva/tuikit/style"
)

func TestDemoFillsEverySize(t *testing.T) {
	for _, theme := range style.Names() {
		frametest.WithTheme(t, theme, termenv.TrueColor)
		for _, sz := range frametest.Sizes {
			var m tea.Model = newModel()
			m, _ = m.Update(tea.WindowSizeMsg{Width: sz[0], Height: sz[1]})
			for range 30 {
				m, _ = m.Update(tickMsg{})
			}
			for _, key := range []string{"", "2", "?"} {
				v := m
				if key != "" {
					v, _ = v.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
				}
				frame := v.View()
				frametest.Check(t, fmt.Sprintf("%s/%dx%d/%q", theme, sz[0], sz[1], key), frame, sz[0], sz[1])
				if theme == "mono" {
					frametest.NoColour(t, "demo", frame)
				}
			}
		}
	}
}
