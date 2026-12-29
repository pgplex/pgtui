package components

import (
	"testing"

	"github.com/pgplex/pgtui/internal/models"
	"github.com/pgplex/pgtui/internal/ui/theme"
)

func TestConnectionDialogSelectsDiscoveredWithoutHistory(t *testing.T) {
	dialog := NewConnectionDialog(theme.DefaultTheme())
	dialog.SetDiscoveredInstances([]models.DiscoveredInstance{{Host: "localhost", Port: 5432}, {Host: "localhost", Port: 5433}})
	if got := dialog.GetSelectedInstance(); got == nil || got.Port != 5432 {
		t.Fatalf("first discovery should select a visible connection, got %+v", got)
	}
	dialog.MoveSelection(1)
	if got := dialog.GetSelectedInstance(); got == nil || got.Port != 5433 {
		t.Fatalf("down should move to next discovery, got %+v", got)
	}
	dialog.MoveSelection(-1)
	dialog.MoveSelection(-1)
	if got := dialog.GetSelectedInstance(); got == nil || got.Port != 5432 {
		t.Fatalf("up past the first discovery should not enter empty history, got %+v", got)
	}
	dialog.SwitchSection()
	if got := dialog.GetSelectedInstance(); got == nil || got.Port != 5432 {
		t.Fatalf("Tab should not enter empty history, got %+v", got)
	}
}

func TestConnectionDialogMovesAcrossFilteredSections(t *testing.T) {
	dialog := NewConnectionDialog(theme.DefaultTheme())
	dialog.SetHistoryEntries([]models.ConnectionHistoryEntry{{Name: "production", Host: "remote"}, {Name: "local first", Host: "localhost"}, {Name: "local second", Host: "localhost"}})
	dialog.SetDiscoveredInstances([]models.DiscoveredInstance{{Host: "localhost", Port: 5432}})
	dialog.EnterSearchMode()
	dialog.searchInput.SetValue("localhost")
	dialog.ExitSearchMode(false)
	dialog.MoveSelection(1)
	dialog.MoveSelection(1)
	if dialog.GetSelectedInstance() == nil {
		t.Fatal("down should move to discovery")
	}
	dialog.MoveSelection(-1)
	if got := dialog.GetSelectedHistory(); got == nil || got.Name != "local second" {
		t.Fatalf("up should select the last matching history result: %+v", got)
	}
	dialog.EnterSearchMode()
	dialog.searchInput.SetValue("not found")
	dialog.ExitSearchMode(false)
	if dialog.GetSelectedHistory() != nil || dialog.GetSelectedInstance() != nil {
		t.Fatal("empty filter must not create selection")
	}
	dialog.EnterSearchMode()
	dialog.ExitSearchMode(true)
	if got := dialog.GetSelectedHistory(); got == nil || got.Name != "production" {
		t.Fatalf("clearing search should reset the history cursor: %+v", got)
	}
}

func TestConnectionDialogSkipsEmptyDiscovery(t *testing.T) {
	dialog := NewConnectionDialog(theme.DefaultTheme())
	dialog.SetHistoryEntries([]models.ConnectionHistoryEntry{{Name: "recent", Host: "remote"}})
	dialog.MoveSelection(1)
	if dialog.GetSelectedHistory() == nil {
		t.Fatal("down should not leave the only visible recent connection")
	}
	dialog.SwitchSection()
	if dialog.GetSelectedHistory() == nil {
		t.Fatal("Tab should not enter an empty discovered section")
	}
}

func TestConnectionDialogRefreshKeepsCursorOnVisibleRow(t *testing.T) {
	dialog := NewConnectionDialog(theme.DefaultTheme())
	dialog.SetHistoryEntries([]models.ConnectionHistoryEntry{{Name: "recent"}})
	dialog.SetDiscoveredInstances([]models.DiscoveredInstance{{Port: 5432}, {Port: 5433}, {Port: 5434}, {Port: 5435}})
	if dialog.GetSelectedHistory() == nil {
		t.Fatal("discovery should not steal a valid history selection")
	}
	dialog.SwitchSection()
	for i := 0; i < 4; i++ {
		dialog.MoveSelection(1)
	}
	if got := dialog.GetSelectedInstance(); got == nil || got.Port != 5434 {
		t.Fatalf("cursor should not move beyond the three displayed rows: %+v", got)
	}
	dialog.SetDiscoveredInstances([]models.DiscoveredInstance{{Port: 5432}})
	if got := dialog.GetSelectedInstance(); got == nil || got.Port != 5432 {
		t.Fatalf("refresh should reset out-of-range cursor: %+v", got)
	}
	dialog.SetDiscoveredInstances(nil)
	if dialog.GetSelectedHistory() == nil {
		t.Fatal("removing discovery should select remaining history")
	}
}
