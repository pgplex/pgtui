package app

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/jackc/pgx/v5/pgconn"
	zone "github.com/lrstanley/bubblezone"
	"github.com/pgplex/pgtui/internal/app/messages"
	"github.com/pgplex/pgtui/internal/db/connection"
	"github.com/pgplex/pgtui/internal/models"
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

func TestSubmittedURIClearsInput(t *testing.T) {
	a := newConnectionTestApp()
	a.handleConnectionDialog(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("u")})
	a.handleConnectionDialog(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("postgres://alice:example@localhost:5432/mydb")})
	a.handleConnectionDialog(tea.KeyMsg{Type: tea.KeyEnter})
	if a.connectionDialog.ConnectionString() != "" {
		t.Fatal("submitted URI remains in the dialog")
	}
}

func TestEscapeCancelsURIAttempt(t *testing.T) {
	a := newConnectionTestApp()
	a.connectionDialog.EnterConnectionStringMode()
	a.isConnecting = true
	a.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if a.isConnecting || !a.showConnectionDialog {
		t.Fatal("Escape should stop connecting and return to the panel")
	}
}

func newConnectionTestApp() *App {
	th := theme.GetTheme("default")
	return &App{
		connectionDialog:     components.NewConnectionDialog(th),
		passwordDialog:       components.NewPasswordDialog(th),
		errorOverlay:         components.NewErrorOverlay(th),
		showConnectionDialog: true,
	}
}

func TestCancelledResultCannotActivateDuringNewAttempt(t *testing.T) {
	a := newConnectionTestApp()
	a.connectionManager = connection.NewManager()
	a.startConnection(messages.ConnectionStartMsg{})
	first := a.connectionAttempt
	a.Update(tea.KeyMsg{Type: tea.KeyEsc})
	a.startConnection(messages.ConnectionStartMsg{})
	second := a.connectionAttempt
	defer a.endConnectionAttempt()

	a.Update(connectionAttemptResult{attempt: first, conn: &connection.Connection{ID: "cancelled"}})
	if !a.isConnecting || a.state.ActiveConnection != nil {
		t.Fatal("cancelled result affected the replacement attempt")
	}
	if _, err := a.connectionManager.GetActive(); err == nil {
		t.Fatal("cancelled result was activated")
	}

	a.Update(connectionAttemptResult{attempt: second, conn: &connection.Connection{ID: "replacement"}})
	active, err := a.connectionManager.GetActive()
	if err != nil || active.ID != "replacement" {
		t.Fatal("replacement was not activated")
	}
}

func TestStartupURIStartsFallbackDiscoveryOnFailure(t *testing.T) {
	zone.NewGlobal()
	a := newConnectionTestApp()
	a.SetInitialConnection(models.ConnectionConfig{ConnectionString: "postgres://alice@localhost:5432/db"})
	commands := a.Init()().(tea.BatchMsg)
	start, ok := commands[1]().(messages.ConnectionStartMsg)
	if !ok {
		t.Fatal("expected startup connection")
	}
	a.Update(start)
	_, discover := a.Update(connectionAttemptResult{
		attempt: a.connectionAttempt, err: errors.New("example-secret"), request: start,
	})
	if discover == nil || a.discoverStartupFallback() != nil {
		t.Fatal("startup discovery should be scheduled exactly once")
	}
	if strings.Contains(a.errorOverlay.View(), "example-secret") {
		t.Fatal("connection error contains driver details")
	}
}

func TestURIPasswordPromptPreservesOptionsAndRequiresSaveOptIn(t *testing.T) {
	a := newConnectionTestApp()
	const uri = "postgres://alice@localhost:5432/db?sslmode=require"
	cfg := models.ConnectionConfig{ConnectionString: uri, AllowStoredPassword: true}
	req := a.openURI(cfg, false)().(messages.ConnectionStartMsg)
	a.Update(req)
	a.Update(connectionAttemptResult{
		attempt: a.connectionAttempt, request: req, err: &pgconn.PgError{Code: "28P01"},
	})
	if !a.showPasswordDialog {
		t.Fatal("missing password should open the password prompt")
	}
	cmd := a.submitConnectionPassword(components.PasswordSubmitMsg{Password: "example"})
	retry := cmd().(messages.ConnectionStartMsg)
	if retry.Config.ConnectionString != uri || retry.Config.Password != "example" || retry.RememberPassword {
		t.Fatal("retry did not preserve options or opted into saving by default")
	}
}

func TestURIPasswordIsOnlyRememberedOnOptIn(t *testing.T) {
	a := newConnectionTestApp()
	cfg := models.ConnectionConfig{
		ConnectionString:    "postgres://alice@localhost:5432/db",
		AllowStoredPassword: true, Password: "example", PasswordProvided: true,
	}
	if req := a.openURI(cfg, false)().(messages.ConnectionStartMsg); req.RememberPassword {
		t.Fatal("URI password would be saved without opting in")
	}
	if req := a.openURI(cfg, true)().(messages.ConnectionStartMsg); !req.RememberPassword {
		t.Fatal("URI password opt-in was ignored")
	}
}

func TestURIPromptsAfterImplicitPasswordIsRejected(t *testing.T) {
	t.Setenv("PGPASSWORD", "old-example-password")
	cfg, err := connection.ParseConnectionString("postgres://alice@localhost:5432/db")
	if err != nil || cfg.Password != "old-example-password" {
		t.Fatal("expected environment credential in parsed settings")
	}
	a := newConnectionTestApp()
	req := a.openURI(cfg, true)().(messages.ConnectionStartMsg)
	a.Update(req)
	a.Update(connectionAttemptResult{
		attempt: a.connectionAttempt, request: req, err: &pgconn.PgError{Code: "28P01"},
	})
	if !a.showPasswordDialog || req.RememberPassword {
		t.Fatal("implicit password should not be remembered and its rejection should open the prompt")
	}
}

func TestConnectionDialogDoesNotSubmitHiddenSelection(t *testing.T) {
	a := newConnectionTestApp()
	a.state.Width, a.state.Height = 80, 15
	a.connectionDialog.Width, a.connectionDialog.Height = 60, 15
	a.connectionDialog.SetHistoryEntries([]models.ConnectionHistoryEntry{
		{Name: "offscreen", Host: "localhost", Port: 5432, Database: "db", User: "alice"},
	})
	_, cmd := a.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd != nil {
		t.Fatal("pressing Enter submitted a history item that is not visible")
	}
	a.state.Height, a.connectionDialog.Height = 24, 24
	_, cmd = a.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("pressing Enter did not submit a visible history item")
	}
}

func TestExplicitURIPasswordTakesPrecedenceAndDoesNotTriggerFallback(t *testing.T) {
	t.Setenv("PGPASSWORD", "implicit-example")
	cfg, err := connection.ParseConnectionString("postgres://alice:explicit-example@localhost:5432/db")
	if err != nil {
		t.Fatal(err)
	}
	a := newConnectionTestApp()
	req := a.openURI(cfg, false)().(messages.ConnectionStartMsg)
	if req.Config.Password != "explicit-example" || req.PromptOnAuthFailure || req.RememberPassword {
		t.Fatal("explicit URI password was superseded, prompted, or marked for saving")
	}
}
