package components

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/pgplex/pgtui/internal/ui/theme"
)

func TestPasswordSubmitCapturesPasswordAndSaveChoiceImmediately(t *testing.T) {
	d := NewPasswordDialog(theme.GetTheme("default"))
	d.AllowSavePassword = true
	d.input.SetValue("first-example")
	_, submit := d.Update(tea.KeyMsg{Type: tea.KeyEnter})

	d.input.SetValue("second-example")
	d.Update(tea.KeyMsg{Type: tea.KeyTab})
	msg := submit().(PasswordSubmitMsg)
	if msg.Password != "first-example" || msg.RememberPassword {
		t.Fatal("submitted credentials or save choice changed after Enter")
	}
}
