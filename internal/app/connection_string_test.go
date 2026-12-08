package app

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/pgplex/pgtui/internal/app/messages"
	"github.com/pgplex/pgtui/internal/ui/components"
	"github.com/pgplex/pgtui/internal/ui/theme"
)

func TestConnectionStringShortcutStartsConnection(t *testing.T) {
	a := &App{connectionDialog: components.NewConnectionDialog(theme.GetTheme("default"))}
	a.handleConnectionDialog(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("u")})
	a.handleConnectionDialog(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("postgres://alice:secret@localhost:5432/mydb?sslmode=require")})
	_, cmd := a.handleConnectionDialog(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("expected connection command")
	}
	msg, ok := cmd().(messages.ConnectionStartMsg)
	if !ok {
		t.Fatal("expected connection start message")
	}
	if msg.Config.User != "alice" || msg.Config.Database != "mydb" || msg.Config.ConnectionString == "" {
		t.Fatal("connection string was not passed to connection")
	}
}

func TestConnectionStringEscapeReturnsToPanel(t *testing.T) {
	a := &App{connectionDialog: components.NewConnectionDialog(theme.GetTheme("default")), showConnectionDialog: true}
	a.handleConnectionDialog(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("u")})
	a.handleConnectionDialog(tea.KeyMsg{Type: tea.KeyEsc})
	if a.connectionDialog.ConnectionStringMode || !a.showConnectionDialog {
		t.Fatal("escape should return to connection panel")
	}
}
