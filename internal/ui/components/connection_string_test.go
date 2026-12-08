package components

import (
	tea "github.com/charmbracelet/bubbletea"
	zone "github.com/lrstanley/bubblezone"
	"github.com/pgplex/pgtui/internal/ui/theme"
	"strings"
	"testing"
)

func TestConnectionStringInputMasksAndAcceptsURL(t *testing.T) {
	zone.NewGlobal()
	dialog := NewConnectionDialog(theme.GetTheme("default"))
	dialog.Width, dialog.Height = 80, 30
	dialog.EnterConnectionStringMode()
	dialog.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("postgres://alice:secret@localhost/db")})
	if strings.Contains(dialog.View(), "secret") {
		t.Fatal("connection string password is visible")
	}
	if got := dialog.ConnectionString(); got != "postgres://alice:secret@localhost/db" {
		t.Fatalf("unexpected connection string %q", got)
	}
}
