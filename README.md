# GTD - Golang Todo CLI

A terminal-based todo application with vim-like keybindings, built with Go and Bubbletea.

## Features

- **Vim-like Navigation**: Use `j` and `k` keys to navigate tasks
- **Full-text Search**: Search tasks with FTS5-powered search (type `/` to search)
- **Command Mode**: Execute commands like `:new-task`, `:done`, and `:undone`
- **Detail View**: View full task details by pressing `enter`
- **SQLite Database**: All tasks are persisted in a local SQLite database
- **Modern TUI**: Beautiful terminal interface powered by Bubbletea and Lipgloss

## Installation

### Build from source

```bash
make build
```

The binary will be available at `bin/gtd`.

### Install to GOPATH (Recommended)

To install `gtd` so you can run it from anywhere:

```bash
make install
```

This will install `gtd` to your `$GOPATH/bin` directory (typically `~/go/bin`).

**Important**: Make sure `$GOPATH/bin` is in your PATH. Add this to your `~/.bashrc`, `~/.zshrc`, or equivalent:

```bash
export PATH="$PATH:$(go env GOPATH)/bin"
```

After installation, you can run:
```bash
gtd
```

## Usage

Run the application:

```bash
gtd          # if installed
# or
./bin/gtd    # if built locally
```

## Keyboard Shortcuts

### Normal Mode
- `j` / `k` or `↓` / `↑` - Navigate up/down within current column
- `h` / `l` or `←` / `→` - Switch between Active/Completed columns
- `enter` - View task details
- `/` - Enter search mode
- `:` - Enter command mode
- `?` - Show help
- `q` - Quit application

### Command Mode
Commands are entered by pressing `:` followed by the command name:

- `:new-task` - Create a new task
- `:done` - Mark the selected task as completed
- `:undone` - Mark the selected task as active
- `:truncate-completed-task` - Delete all completed tasks
- `tab` - Auto-complete command
- `enter` - Execute the command
- `esc` - Cancel and return to normal mode

### Search Mode
- Type to search tasks in real-time using full-text search
- `enter` - Apply the filter
- `esc` - Clear search and return to normal mode

### Detail View
- `esc` - Return to list view

### New Task Form
- `tab` - Switch between title and description fields
- `enter` - Move to next field or create task
- `esc` - Cancel and return to list

## Database Location

Tasks are stored in an SQLite database at:
- `~/.local/share/gtd/tasks.db` (Linux/macOS)
- `$XDG_DATA_HOME/gtd/tasks.db` (if XDG_DATA_HOME is set)

## Development

### Build
```bash
make build
```

### Run
```bash
make run
```

### Test
```bash
make test
```

### Clean
```bash
make clean
```

## Architecture

The project follows clean architecture principles:

```
gtd/
├── cmd/gtd/              # Application entry point
├── internal/
│   ├── domain/           # Core business entities and interfaces
│   ├── repository/       # Data access layer (SQLite)
│   ├── usecase/          # Business logic
│   └── ui/               # Terminal UI (Bubbletea)
│       ├── views/        # UI view components
│       └── styles/       # Lipgloss styles
```

## Requirements

- Go 1.21 or higher
- CGO (for SQLite)
- FTS5 support in SQLite

## License

MIT


## Build by Claude Code
