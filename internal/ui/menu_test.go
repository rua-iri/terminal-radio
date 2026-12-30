package ui

import (
	"testing"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
)

func TestMenuQuitKeyCaseInsensitive(t *testing.T) {
	for _, key := range []rune{'q', 'Q'} {
		l := list.New([]list.Item{item("Station 1")}, itemDelegate{}, 20, listHeight)
		m := menuModel{list: l}

		updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{key}})
		got := updated.(menuModel)
		if !got.quitting {
			t.Errorf("key %q did not set quitting=true", key)
		}
		if cmd == nil {
			t.Errorf("key %q returned nil cmd, want tea.Quit", key)
		}
	}
}
