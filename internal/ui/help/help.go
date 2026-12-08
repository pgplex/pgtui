package help

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// KeyBinding represents a keyboard shortcut
type KeyBinding struct {
	Key         string
	Description string
}

// GetGlobalKeys returns global key bindings
func GetGlobalKeys() []KeyBinding {
	return []KeyBinding{
		{"?", "Toggle help"},
		{"q, Ctrl+C", "Quit application"},
		{"Esc/Enter", "Dismiss error"},
		{"Ctrl+K", "Open command palette"},
		{"Ctrl+P", "Quick query"},
		{"Tab", "Switch panel focus"},
		{"c", "Open connection dialog"},
		{"r, F5", "Refresh current view"},
	}
}

// GetConnectionKeys returns connection key bindings
func GetConnectionKeys() []KeyBinding {
	return []KeyBinding{
		{"d", "Disconnect"},
		{"Ctrl+R", "Reconnect"},
		{"Ctrl+D", "Show all connections"},
	}
}

// GetNavigationKeys returns navigation key bindings
func GetNavigationKeys() []KeyBinding {
	return []KeyBinding{
		{"↑/k", "Move up"},
		{"↓/j", "Move down"},
		{"←/h", "Collapse or move left"},
		{"→/l", "Expand or move right"},
		{"Enter", "Select item"},
		{"Backspace", "Go to parent"},
	}
}

// GetDataViewKeys returns data view key bindings
func GetDataViewKeys() []KeyBinding {
	return []KeyBinding{
		{"f", "Open filter builder"},
		{"Ctrl+F", "Quick filter from cell"},
		{"Ctrl+R", "Clear filter"},
		{"J", "Open JSONB viewer (on JSONB cell)"},
		{"s", "Toggle sort on column (ASC/DESC)"},
		{"S", "Toggle NULLS FIRST/LAST"},
		{"h/l", "Move column left/right"},
		{"H/L", "Jump scroll half screen"},
		{"0", "Jump to first column"},
		{"$", "Jump to last column"},
		{"/", "Open search (Tab to toggle mode)"},
		{"n/N", "Next/Previous search match"},
	}
}

// GetStructureViewKeys returns structure view key bindings
func GetStructureViewKeys() []KeyBinding {
	return []KeyBinding{
		{"1/2/3/4", "Switch tabs (Data/Columns/Constraints/Indexes)"},
		{"↑↓ or j/k", "Navigate rows"},
		{"y", "Copy name"},
		{"Y", "Copy definition"},
	}
}

// content generates the scrollable shortcut list.
func content() string {
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("62")).
		Padding(1, 0)

	sectionStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("75")).
		Padding(0, 0, 0, 2)

	keyStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("220")).
		Width(20)

	descStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("252"))

	var b strings.Builder

	// Title
	b.WriteString(titleStyle.Render("pgtui - Keyboard Shortcuts"))
	b.WriteString("\n\n")

	// Global keys
	b.WriteString(sectionStyle.Render("Global"))
	b.WriteString("\n")
	for _, kb := range GetGlobalKeys() {
		b.WriteString("  ")
		b.WriteString(keyStyle.Render(kb.Key))
		b.WriteString(descStyle.Render(kb.Description))
		b.WriteString("\n")
	}
	b.WriteString("\n")

	// Connection keys
	b.WriteString(sectionStyle.Render("Connection"))
	b.WriteString("\n")
	for _, kb := range GetConnectionKeys() {
		b.WriteString("  ")
		b.WriteString(keyStyle.Render(kb.Key))
		b.WriteString(descStyle.Render(kb.Description))
		b.WriteString("\n")
	}
	b.WriteString("\n")

	// Navigation keys
	b.WriteString(sectionStyle.Render("Navigation"))
	b.WriteString("\n")
	for _, kb := range GetNavigationKeys() {
		b.WriteString("  ")
		b.WriteString(keyStyle.Render(kb.Key))
		b.WriteString(descStyle.Render(kb.Description))
		b.WriteString("\n")
	}
	b.WriteString("\n")

	// Data view keys
	b.WriteString(sectionStyle.Render("Data View"))
	b.WriteString("\n")
	for _, kb := range GetDataViewKeys() {
		b.WriteString("  ")
		b.WriteString(keyStyle.Render(kb.Key))
		b.WriteString(descStyle.Render(kb.Description))
		b.WriteString("\n")
	}
	b.WriteString("\n")

	// Structure view keys
	b.WriteString(sectionStyle.Render("Structure View"))
	b.WriteString("\n")
	for _, kb := range GetStructureViewKeys() {
		b.WriteString("  ")
		b.WriteString(keyStyle.Render(kb.Key))
		b.WriteString(descStyle.Render(kb.Description))
		b.WriteString("\n")
	}
	b.WriteString("\n")

	return strings.TrimRight(b.String(), "\n")
}

// Model tracks the visible part of the help screen.
type Model struct {
	width, height int
	offset        int
}

// SetSize updates the available terminal size and clamps the scroll position.
func (m *Model) SetSize(width, height int) {
	m.width, m.height = max(0, width), max(0, height)
	m.clamp()
}

func (m *Model) bodyHeight() int {
	if m.width < 2 || m.height < 3 {
		return m.height
	}
	h := m.height - 2 // border
	if h >= 2 {
		h--
	} // footer
	return h
}

func (m *Model) clamp() {
	limit := max(0, len(strings.Split(content(), "\n"))-m.bodyHeight())
	m.offset = min(max(0, m.offset), limit)
}

// Scroll moves by lines, stopping at either end of the content.
func (m *Model) Scroll(lines int) { m.offset += lines; m.clamp() }

// Reset returns the help screen to the beginning.
func (m *Model) Reset() { m.offset = 0 }

// View renders a clipped body and a fixed footer within the terminal dimensions.
func (m *Model) View() string {
	if m.width == 0 || m.height == 0 {
		return ""
	}
	lines := strings.Split(content(), "\n")
	end := min(len(lines), m.offset+m.bodyHeight())
	body := append([]string(nil), lines[m.offset:end]...)
	innerWidth := m.width
	framed := m.width >= 2 && m.height >= 3
	if framed {
		innerWidth -= 2
	}
	for i := range body {
		body[i] = ansi.Truncate(body[i], innerWidth, "")
	}
	if framed && m.height-2 >= 2 {
		body = append(body, ansi.Truncate("↑/↓ j/k: scroll  ?/esc/q/ctrl+c: close", innerWidth, ""))
	}
	if !framed {
		return strings.Join(body, "\n")
	}
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("62")).Width(innerWidth).Render(strings.Join(body, "\n"))
}

// Render creates a help view positioned at the top.
func Render(width, height int, _ lipgloss.Style) string {
	var m Model
	m.SetSize(width, height)
	return m.View()
}
