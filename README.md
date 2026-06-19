# PathManager

A TUI-based directory path manager that lets you bookmark frequently used directories with aliases and quickly copy `cd` commands to your clipboard.

![Go 1.24+](https://img.shields.io/badge/Go-1.24%2B-00ADD8?logo=go)
![Platform](https://img.shields.io/badge/platform-Windows-blue?logo=windows)

## Features

- **Save paths with aliases** — `pm add "myproject"` saves the current directory under a memorable name.
- **Delete saved paths** — `pm del "myproject"` removes an alias.
- **Interactive TUI** — run `pm` without arguments to browse saved paths with a slick terminal UI.
- **Clipboard integration** — select a path and copy a `cd` command directly to your clipboard.
- **Shell-aware** — choose between `cmd`/PowerShell format (`cd D:\path`) or Git Bash format (`cd /d/path`).

## Installation

### Prerequisites

- Go 1.24 or later
- Windows (primary target)

### Build from source

```sh
git clone <repository-url>
cd pathManager

# Build and install to GOPATH/bin
go install

# Or build locally
go build -o pm.exe
```

The binary is named `pm` (`pm.exe` on Windows). Add it to your `PATH` for convenience.

## Usage

```sh
# Open the interactive TUI
pm

# Save current directory with an alias
pm add "myproject"

# Delete a saved alias
pm del "myproject"

# Show help
pm help
```

### TUI Controls

| Key | Action |
|---|---|
| `↑` `↓` / `j` `k` | Navigate through paths |
| `Enter` | Select a path → choose shell type |
| `Enter` (in shell selection) | Copy `cd` command to clipboard |
| `q` / `Esc` / `Ctrl+C` | Quit |

### Data Storage

All saved paths are stored in `~/.config/pathManager/data.json` in JSON format:

```json
{
  "entries": [
    { "alias": "myproject", "path": "D:\\dev\\myproject" }
  ]
}
```

## Dependencies

| Library | Purpose |
|---|---|
| [Bubble Tea](https://github.com/charmbracelet/bubbletea) | TUI framework |
| [Lip Gloss](https://github.com/charmbracelet/lipgloss) | Terminal styling |
| [atotto/clipboard](https://github.com/atotto/clipboard) | Clipboard access |

## License

MIT
