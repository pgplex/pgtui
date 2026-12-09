package components

import (
	tea "github.com/charmbracelet/bubbletea"
	zone "github.com/lrstanley/bubblezone"
	"github.com/pgplex/pgtui/internal/models"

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

func TestEmptyDiscoveryFinishesSearching(t *testing.T) {
	zone.NewGlobal()
	c := NewConnectionDialog(theme.GetTheme("default"))
	c.Width, c.Height = 60, 24
	c.SetDiscoveredInstances(nil)
	if strings.Contains(c.View(), "Searching...") {
		t.Fatal("completed discovery still reports searching")
	}
}

func TestConnectionDialogFitsTerminalWithFullLists(t *testing.T) {
	zone.NewGlobal()
	c := NewConnectionDialog(theme.GetTheme("default"))
	c.Width, c.Height = 60, 24
	c.SetHistoryEntries(make([]models.ConnectionHistoryEntry, 5))
	c.SetDiscoveredInstances(make([]models.DiscoveredInstance, 3))
	view := c.View()
	if got := strings.Count(view, "\n") + 1; got > c.Height {
		t.Fatalf("dialog renders %d rows in a %d-row terminal", got, c.Height)
	}
	if !strings.Contains(view, "Connection string") || !strings.Contains(view, "Enter: Connect") {
		t.Fatal("URI field or controls are missing")
	}
}

func TestConnectionDialogScrollsToSelectedHistory(t *testing.T) {
	zone.NewGlobal()
	c := NewConnectionDialog(theme.GetTheme("default"))
	c.Width, c.Height = 60, 16
	c.SetHistoryEntries([]models.ConnectionHistoryEntry{
		{Name: "first"}, {Name: "second"}, {Name: "third"}, {Name: "fourth"},
		{Name: "fifth"}, {Name: "sixth"},
	})
	c.SetDiscoveredInstances([]models.DiscoveredInstance{{Host: "localhost", Port: 5432}})
	for range 5 {
		c.MoveSelection(1)
	}
	if got := c.GetSelectedHistory(); got == nil || got.Name != "sixth" {
		t.Fatal("could not navigate to an entry outside the initial viewport")
	}
	view := c.View()
	if !strings.Contains(view, "sixth") || !strings.Contains(view, "Connection string") ||
		strings.Count(view, "\n")+1 > c.Height {
		t.Fatal("selected item and URI field should both fit in the viewport")
	}
}
