> [!NOTE]
> pgplex: The Postgres Toolchain for Humans and Agents - [pgconsole](https://github.com/pgplex/pgconsole) · [pgschema](https://github.com/pgplex/pgschema) · **pgtui** · [pgparser](https://github.com/pgplex/pgparser)
> 
> Brought to you by [Bytebase](https://www.bytebase.com/), open-source database governance platform.


# pgtui

![](https://raw.githubusercontent.com/pgplex/website/refs/heads/main/public/banner-pgtui.png)

<p align="center">
  <strong>A simple terminal UI for PostgreSQL, written in Go with the <a href="https://github.com/charmbracelet/bubbletea">Bubble Tea</a> framework.</strong>
</p>

<p align="center">
  <a href="https://github.com/pgplex/pgtui/releases"><img src="https://img.shields.io/github/v/release/pgplex/pgtui?style=flat-square" alt="Release"></a>
  <a href="https://github.com/pgplex/pgtui/actions"><img src="https://img.shields.io/github/actions/workflow/status/pgplex/pgtui/ci.yml?branch=main&style=flat-square" alt="Build Status"></a>
  <a href="https://github.com/pgplex/pgtui/blob/main/LICENSE"><img src="https://img.shields.io/github/license/pgplex/pgtui?style=flat-square" alt="License"></a>
  <a href="https://goreportcard.com/report/github.com/pgplex/pgtui"><img src="https://goreportcard.com/badge/github.com/pgplex/pgtui?style=flat-square" alt="Go Report Card"></a>
</p>

<p align="center">
  <a href="#features">Features</a> •
  <a href="#installation">Installation</a> •
  <a href="#quick-start">Quick Start</a> •
  <a href="#keybindings">Keybindings</a> •
  <a href="#configuration">Configuration</a> •
  <a href="#documentation">Docs</a>
</p>

---

> **Status: Beta** — Core features are stable and ready for daily use. See [Roadmap](docs/ROADMAP.md) for planned features.

## Why pgtui?

If you're anything like me, you love PostgreSQL but hate context-switching between your terminal and a heavy GUI client just to peek at some data. You want something that:

- **Stays in your terminal** — no Electron, no browser tabs, just your good old terminal
- **Respects your muscle memory** — Vim-style navigation because your fingers already know the way
- **Gets out of your way** — connect, browse, filter, done

That's pgtui. Inspired by [lazygit](https://github.com/jesseduffield/lazygit), built for developers who live in the terminal.

<p align="center">
  <img src="assets/demo.gif" alt="pgtui demo" width="800">
</p>

## Features

### Database Navigation

Browse your databases, schemas, and tables with a familiar tree structure. Expand, collapse, and jump around with keyboard shortcuts you already know.

![Navigation](assets/navigation.gif)

### Quick Search

Filter table rows instantly with `/`. Type your search term and watch results update in real-time — simple, fast, and familiar.

![Filtering](assets/filtering.gif)

### JSONB Viewer

Native JSONB support with formatted display, tree navigation, and ready-to-use query snippets.

![JSONB Viewer](assets/jsonb.gif)

### Command Palette

Quick access to everything via `Ctrl+K`. Search commands, jump to tables, or access recent queries — all without leaving the keyboard.

![Command Palette](assets/command-palette.gif)

### SQL Editor

Write and execute SQL directly. Results appear in tabs, so you can run multiple queries and compare results.

![SQL Editor](assets/sql-editor.gif)

### And More...

- **Query Favorites** — Save and organize frequently used queries
- **Auto-Discovery** — Automatically find local PostgreSQL instances
- **Mouse Support** — Click, scroll, double-click when you want to
- **Connection History** — Quick reconnect to recent databases
- **Vim Motions** — `gg`, `G`, `Ctrl+D`, `Ctrl+U`, relative line numbers

## Installation

### Homebrew (macOS/Linux)

```bash
brew install pgplex/pgtui/pgtui
```

### Go Install

```bash
go install github.com/pgplex/pgtui/cmd/pgtui@latest
```

### Download Binary

Download the latest release from the [Releases page](https://github.com/pgplex/pgtui/releases).

### Build from Source

```bash
git clone https://github.com/pgplex/pgtui.git
cd pgtui
make build
./bin/pgtui
```

### Requirements

- Go 1.24+ (for building from source)
- PostgreSQL 12+ (for connecting)

## Quick Start

1. **Launch pgtui**
   ```bash
   pgtui
   ```

2. **Connect to a database**
   - Press `c` to open the connection dialog
   - Select a discovered instance or enter connection details manually
   - Press `u` to paste a PostgreSQL URI. It is masked by default. Press `Ctrl+R` to show or hide it, or `Tab` to opt in to saving its password.
   - Press `Enter` to connect

   **Recommended CLI usage** is a URI without a password:

   ```bash
   pgtui 'postgres://user@host:5432/database?sslmode=verify-full'
   ```

   pgtui can reuse a saved password for the same endpoint and transport policy
   (verified TLS with matching trust roots for TCP, or the same Unix socket).
   If the server rejects an implicit credential, pgtui prompts for a password.

   **For generated URIs with passwords**, pipe the URI to pgtui so the password
   stays out of the command line:

   ```bash
   your-uri-generator | pgtui --uri-stdin
   ```

   A full URI is still accepted as a positional argument for compatibility, but
   the password may be visible in the shell history or process arguments.
   A password supplied in a URI takes precedence over saved credentials and is
   not saved from the CLI. In the connection dialog, use `Tab` to opt in to
   saving it after a successful connection.

3. **Navigate your data**
   - Use `hjkl` or arrow keys to move around
   - Press `Enter` to expand nodes or select tables
   - Press `Tab` to switch between panels

4. **Search and explore**
   - Press `/` to search and filter rows
   - Press `v` on a JSONB cell to open the viewer
   - Press `Ctrl+K` to open the command palette

5. **Get help**
   - Press `?` to see all keyboard shortcuts

## Keybindings

### Global

| Key | Action |
|-----|--------|
| `Ctrl+K` | Open command palette |
| `Ctrl+E` | Open SQL editor |
| `Tab` | Switch panels |
| `?` | Show help |
| `q` | Quit |

### Navigation

| Key | Action |
|-----|--------|
| `h` `j` `k` `l` | Move left/down/up/right |
| `g` / `G` | Jump to top/bottom |
| `Ctrl+D` / `Ctrl+U` | Page down/up |
| `Enter` | Select / Expand |
| `Esc` | Close dialog / Cancel |

### Data View

| Key | Action |
|-----|--------|
| `/` | Search and filter rows |
| `Esc` | Clear search |
| `v` | Open JSONB viewer (on JSONB cell) |
| `p` | Toggle preview pane |
| `s` | Sort by column |
| `[` / `]` | Previous/Next tab |

### SQL Editor

| Key | Action |
|-----|--------|
| `Ctrl+S` | Execute query |
| `Ctrl+O` | Open in external editor |
| `Esc` | Close editor |

## Configuration

pgtui stores configuration in `~/.config/pgtui/`:

| File | Purpose |
|------|---------|
| `config.yaml` | UI and behavior settings |
| `connection_history.yaml` | Recent connections (auto-saved) |
| `favorites.yaml` | Saved SQL queries |

### Example Config (`config.yaml`)

```yaml
ui:
  theme: "default"
  mouse_enabled: true
  panel_width_ratio: 25

general:
  default_limit: 100

performance:
  query_timeout: 30000
```

## Documentation

- [User Guide](docs/USER_GUIDE.md) — Complete usage guide
- [Roadmap](docs/ROADMAP.md) — Planned features

## Contributing

Contributions are welcome! Whether it's bug reports, feature requests, or pull requests — all are appreciated.

```bash
# Setup
git clone https://github.com/pgplex/pgtui.git
cd pgtui
make deps

# Development
make build    # Build binary
make test     # Run tests
make lint     # Run linter
make fmt      # Format code
```

Please read [DEVELOPMENT.md](docs/DEVELOPMENT.md) before submitting a PR.

## Star History

<a href="https://star-history.com/#pgplex/pgtui&Date">
 <picture>
   <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/svg?repos=pgplex/pgtui&type=Date&theme=dark" />
   <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/svg?repos=pgplex/pgtui&type=Date" />
   <img alt="Star History Chart" src="https://api.star-history.com/svg?repos=pgplex/pgtui&type=Date" />
 </picture>
</a>

## Acknowledgments

pgtui wouldn't exist without these amazing projects:

- [lazygit](https://github.com/jesseduffield/lazygit) — The inspiration for this project
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) — The TUI framework
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) — Terminal styling
- [pgx](https://github.com/jackc/pgx) — PostgreSQL driver for Go
- [Bubblezone](https://github.com/lrstanley/bubblezone) — Mouse support

## Sponsor

[Bytebase](https://www.bytebase.com?utm_sourcepgtui) - open source, web-based database DevSecOps platform.

<a href="https://www.bytebase.com?utm_sourcepgtui"><img src="https://raw.githubusercontent.com/pgplex/pgschema/main/docs/images/bytebase.webp" /></a>
