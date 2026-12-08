package help

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestHelpFitsTerminalAndShowsFirstSection(t *testing.T) {
	view := Render(80, 33, lipgloss.NewStyle())
	if h := lipgloss.Height(view); h > 33 {
		t.Fatalf("help height = %d, want at most 33", h)
	}
	if !strings.Contains(view, "Global") {
		t.Fatal("first section is not visible")
	}
}

func TestScrollBoundsAndResize(t *testing.T) {
	var m Model
	m.SetSize(80, 33)
	top := m.View()
	m.Scroll(-1000)
	if m.View() != top {
		t.Fatal("scrolling above top changed view")
	}
	m.Scroll(1000)
	bottom := m.View()
	if !strings.Contains(bottom, "Copy definition") {
		t.Fatal("last shortcut not visible")
	}
	m.Scroll(1000)
	if m.View() != bottom {
		t.Fatal("scrolling past bottom changed view")
	}
	m.SetSize(80, 100)
	if v := m.View(); !strings.Contains(v, "Global") || !strings.Contains(v, "Copy definition") {
		t.Fatal("large terminal must show all sections")
	}
	before := m.View()
	m.Scroll(1)
	if m.View() != before {
		t.Fatal("content that fits should not scroll")
	}
	for _, size := range [][2]int{{80, 5}, {3, 3}, {2, 2}, {1, 1}, {0, 0}} {
		m.SetSize(size[0], size[1])
		m.Scroll(1)
		v := m.View()
		if v != "" && (lipgloss.Width(v) > size[0] || lipgloss.Height(v) > size[1]) {
			t.Fatalf("view %dx%d exceeds %v", lipgloss.Width(v), lipgloss.Height(v), size)
		}
	}
	m.SetSize(80, 33)
	m.Scroll(-1000)
	if !strings.Contains(m.View(), "Global") {
		t.Fatal("cannot return to first section")
	}
}

func TestHelpFitsSmallDimensions(t *testing.T) {
	var m Model
	for width := 1; width <= 20; width++ {
		for height := 1; height <= 10; height++ {
			m.SetSize(width, height)
			m.Scroll(1000)
			view := m.View()
			if view != "" && (lipgloss.Width(view) > width || lipgloss.Height(view) > height) {
				t.Fatalf("terminal %dx%d rendered %dx%d", width, height, lipgloss.Width(view), lipgloss.Height(view))
			}
		}
	}
}
