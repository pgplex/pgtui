package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/pgplex/pgtui/internal/app/messages"
	"github.com/pgplex/pgtui/internal/db/connection"
	"github.com/pgplex/pgtui/internal/models"
	"github.com/pgplex/pgtui/internal/ui/components"
)

type connectionAttemptResult struct {
	attempt uint64
	conn    *connection.Connection
	err     error
	request messages.ConnectionStartMsg
}

func (a *App) performConnection(config models.ConnectionConfig) (tea.Model, tea.Cmd) {
	return a, connectionRequest(config, true)
}

func connectionRequest(config models.ConnectionConfig, remember bool) tea.Cmd {
	return func() tea.Msg {
		return messages.ConnectionStartMsg{Config: config, RememberPassword: remember}
	}
}

func (a *App) openURI(config models.ConnectionConfig, remember bool) tea.Cmd {
	prompt := !config.PasswordProvided
	if prompt && config.Password == "" && config.AllowStoredPassword && a.connectionHistory != nil {
		for _, profile := range a.connectionHistory.GetAll() {
			if connection.CanReuseSavedPassword(config, profile) {
				config.Password = a.connectionHistory.GetConnectionConfigWithPassword(&profile).Config.Password
				config.PasswordFromStore = config.Password != ""
				break
			}
		}
	}
	return func() tea.Msg {
		return messages.ConnectionStartMsg{Config: config, RememberPassword: remember && config.AllowStoredPassword && config.PasswordProvided, PromptOnAuthFailure: prompt}
	}
}

func (a *App) startConnection(msg messages.ConnectionStartMsg) tea.Cmd {
	if a.isConnecting || !a.showConnectionDialog {
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.connectionAttempt++
	attempt := a.connectionAttempt
	a.cancelConnection = cancel
	a.isConnecting = true
	a.connectingStart = time.Now()
	a.connectingConfig = msg.Config
	a.connectingConfig.Password = ""
	a.connectingConfig.ConnectionString = ""
	return tea.Batch(func() tea.Msg {
		conn, err := connection.Prepare(ctx, msg.Config)
		request := msg
		if err == nil {
			request.Config.ConnectionString = ""
			if !request.RememberPassword {
				request.Config.Password = ""
			}
		}
		return connectionAttemptResult{attempt: attempt, conn: conn, err: err, request: request}
	}, a.executeSpinner.Tick)
}

func (a *App) endConnectionAttempt() {
	if a.cancelConnection != nil {
		a.cancelConnection()
		a.cancelConnection = nil
	}
	a.isConnecting = false
	a.connectingConfig = models.ConnectionConfig{}
}

func (a *App) finishConnection(msg connectionAttemptResult) tea.Cmd {
	if !a.isConnecting || msg.attempt != a.connectionAttempt {
		if msg.conn != nil && msg.conn.Pool != nil {
			return func() tea.Msg { msg.conn.Pool.Close(); return nil }
		}
		return nil
	}
	a.endConnectionAttempt()
	if msg.err != nil {
		cfg := msg.request.Config
		var pgErr *pgconn.PgError
		if msg.request.PromptOnAuthFailure && errors.As(msg.err, &pgErr) && pgErr.Code == "28P01" {
			cfg.Password = ""
			cfg.PasswordFromStore = false
			return a.promptForConnectionPassword(cfg)
		}
		detail := "Check the connection settings and try again."
		switch {
		case errors.Is(msg.err, context.DeadlineExceeded):
			detail = "The connection attempt timed out."
		case errors.As(msg.err, &pgErr) && pgErr.Code == "28P01":
			detail = "Password authentication failed."
		}
		a.ShowError("Connection Failed", fmt.Sprintf("Could not connect to %s\n\n%s", cfg.DisplayTarget(), detail))
		return a.discoverStartupFallback()
	}

	a.startupFallback = false
	conn := msg.conn
	previous := a.connectionManager.Activate(conn)
	a.state.ActiveConnection = &models.Connection{
		ID: conn.ID, Config: conn.Config, Connected: conn.Connected,
		ConnectedAt: conn.ConnectedAt, LastPing: conn.LastPing,
	}
	if a.connectionHistory != nil {
		if cfg := msg.request.Config; msg.request.RememberPassword && cfg.Password != "" {
			if err := a.connectionHistory.SavePassword(cfg.Host, cfg.Port, cfg.Database, cfg.User, cfg.Password); err != nil {
				log.Print("Warning: Failed to save connection password")
			}
		}
		if err := a.connectionHistory.Add(conn.Config); err != nil {
			log.Print("Warning: Failed to save connection history")
		} else {
			a.connectionDialog.SetHistoryEntries(a.connectionHistory.GetRecent(10))
		}
	}
	a.showConnectionDialog = false
	load := func() tea.Msg { return messages.LoadTreeMsg{} }
	if previous == nil {
		return load
	}
	return tea.Batch(load, func() tea.Msg { previous.Close(); return nil })
}

func (a *App) promptForConnectionPassword(config models.ConnectionConfig) tea.Cmd {
	a.pendingConnection = &config
	a.passwordDialog.SetConnectionInfo(config.Host, config.Port, config.Database, config.User)
	a.passwordDialog.AllowSavePassword = config.ConnectionString != "" && config.AllowStoredPassword
	a.showPasswordDialog = true
	a.showConnectionDialog = false
	return a.passwordDialog.Init()
}

func (a *App) submitConnectionPassword(msg components.PasswordSubmitMsg) tea.Cmd {
	a.showPasswordDialog = false
	a.showConnectionDialog = true
	a.passwordDialog.ClearPassword()
	if a.pendingConnection == nil {
		return nil
	}
	cfg := *a.pendingConnection
	a.pendingConnection = nil
	cfg.Password = msg.Password
	cfg.PasswordProvided = true
	return connectionRequest(cfg, cfg.ConnectionString == "" || (cfg.AllowStoredPassword && msg.RememberPassword))
}

func (a *App) discoverStartupFallback() tea.Cmd {
	if !a.startupFallback {
		return nil
	}
	a.startupFallback = false
	return a.triggerDiscovery()
}
