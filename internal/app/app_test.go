package app

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	zone "github.com/lrstanley/bubblezone"
	"github.com/pgplex/pgtui/internal/models"
	"strings"
	"testing"
)

func TestHelpScrollAndCloseIsolateBackground(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	zone.NewGlobal()
	a := New(nil)
	a.Update(tea.WindowSizeMsg{Width: 80, Height: 33})
	a.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("?")})
	top := a.View()
	cursor := a.treeView.CursorIndex
	for _, msg := range []tea.Msg{tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")}, tea.KeyMsg{Type: tea.KeyDown}, tea.MouseMsg{Button: tea.MouseButtonWheelDown, Action: tea.MouseActionPress}} {
		a.Update(msg)
	}
	if a.View() == top {
		t.Fatal("down keys and wheel did not scroll help")
	}
	for _, msg := range []tea.Msg{tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("k")}, tea.KeyMsg{Type: tea.KeyUp}, tea.MouseMsg{Button: tea.MouseButtonWheelUp, Action: tea.MouseActionPress}} {
		a.Update(msg)
	}
	if a.View() != top {
		t.Fatal("up keys and wheel did not restore top")
	}
	a.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("c")})
	if a.showConnectionDialog || a.treeView.CursorIndex != cursor {
		t.Fatal("help input changed background")
	}
	for _, key := range []tea.KeyMsg{{Type: tea.KeyRunes, Runes: []rune("?")}, {Type: tea.KeyEsc}, {Type: tea.KeyRunes, Runes: []rune("q")}, {Type: tea.KeyCtrlC}} {
		a.Update(tea.KeyMsg{Type: tea.KeyDown})
		_, cmd := a.Update(key)
		if a.state.ViewMode == models.HelpMode || cmd != nil {
			t.Fatalf("%s did not close help without quitting", key.String())
		}
		a.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("?")})
		if a.View() != top {
			t.Fatalf("%s: reopening did not reset scroll", key.String())
		}
	}
	for i := 0; i < 100; i++ {
		a.Update(tea.KeyMsg{Type: tea.KeyDown})
	}
	if !strings.Contains(a.View(), "Copy definition") {
		t.Fatal("cannot reach last shortcut")
	}
	a.Update(tea.WindowSizeMsg{Width: 80, Height: 100})
	if v := a.View(); !strings.Contains(v, "Global") || !strings.Contains(v, "Copy definition") || lipgloss.Height(v) > 100 {
		t.Fatal("resize did not clamp help")
	}
}
