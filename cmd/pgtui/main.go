package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	zone "github.com/lrstanley/bubblezone"
	"github.com/pgplex/pgtui/internal/app"
	"github.com/pgplex/pgtui/internal/config"
	"github.com/pgplex/pgtui/internal/db/connection"
	"github.com/pgplex/pgtui/internal/models"
)

func startupConnection(args []string, input io.Reader) (*models.ConnectionConfig, error) {
	switch len(args) {
	case 0:
		return nil, nil
	case 1:
		var config models.ConnectionConfig
		var err error
		if args[0] == "--uri-stdin" {
			reader := bufio.NewScanner(input)
			reader.Buffer(make([]byte, 4096), 64*1024)
			if !reader.Scan() {
				return nil, errors.New("could not read a PostgreSQL URI from stdin")
			}
			config, err = connection.ParseConnectionString(reader.Text())
		} else {
			config, err = connection.ParseArgumentConnectionString(args[0])
		}
		if err != nil {
			return nil, err
		}
		return &config, nil
	default:
		return nil, errors.New("Usage: pgtui [connection-string | --uri-stdin]")
	}
}

func main() {
	fromStdin := len(os.Args) == 2 && os.Args[1] == "--uri-stdin"
	if fromStdin {
		stat, err := os.Stdin.Stat()
		if err != nil || stat.Mode()&os.ModeCharDevice != 0 {
			fmt.Fprintln(os.Stderr, "pipe a PostgreSQL URI to --uri-stdin, or paste it inside pgtui")
			os.Exit(2)
		}
	}
	initialConfig, err := startupConnection(os.Args[1:], os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	cfg, err := config.Load()
	if err != nil {
		log.Printf("Warning: Could not load config: %v (using defaults)\n", err)
		cfg = config.GetDefaults()
	}

	// Initialize bubblezone for mouse support
	zone.NewGlobal()

	app := app.New(cfg)
	if initialConfig != nil {
		app.SetInitialConnection(*initialConfig)
	}

	opts := []tea.ProgramOption{tea.WithAltScreen()}
	if fromStdin {
		opts = append(opts, tea.WithInputTTY())
	}
	if cfg.UI.MouseEnabled {
		opts = append(opts, tea.WithMouseCellMotion())
	}

	p := tea.NewProgram(app, opts...)
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running program: %v\n", err)
		os.Exit(1)
	}
}
