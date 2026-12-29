package app

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	zone "github.com/lrstanley/bubblezone"
	"github.com/pgplex/pgtui/internal/app/messages"
	"github.com/pgplex/pgtui/internal/models"
)

func TestFirstRunDiscoveredConnectionKeyboardNavigation(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	zone.NewGlobal()
	a := New(nil)
	a.showConnectionDialog = true
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 32})
	a.Update(messages.DiscoveryCompleteMsg{Instances: []models.DiscoveredInstance{{Host: "localhost", Port: 5432, Available: true}}})
	for _, step := range []struct {
		name string
		keys []tea.KeyMsg
	}{
		{"initial result", nil},
		{"arrow keys", []tea.KeyMsg{{Type: tea.KeyUp}, {Type: tea.KeyDown}}},
		{"filtered result", []tea.KeyMsg{{Type: tea.KeyRunes, Runes: []rune("/")}, {Type: tea.KeyRunes, Runes: []rune("localhost")}, {Type: tea.KeyEnter}, {Type: tea.KeyDown}}},
	} {
		for _, key := range step.keys {
			a.Update(key)
		}
		if got := a.connectionDialog.GetSelectedInstance(); got == nil || got.Host != "localhost" || got.Port != 5432 {
			t.Errorf("%s: no selectable discovered connection: %+v", step.name, got)
		}
	}
}
