# Git-UE (Git Ultra-fast Edition)

A blazing-fast terminal UI for Git with Magit-like features, built in Go.

## Features

- **Fast TUI**: Instant response times with compiled Go binary
- **Status View**: See unstaged and staged changes at a glance
- **Quick Staging**: Stage/unstage files with a single keystroke
- **Commit Interface**: Inline commit message editor
- **Log View**: Browse commit history with colors
- **Branch Management**: View and switch branches easily
- **Diff Viewer**: See file changes with syntax highlighting

## Installation

### Prerequisites
- Go 1.21 or higher
- Git installed and in PATH

### Build

```bash
# Install dependencies
go mod download

# Build the binary
go build -o git-ue.exe

# Or for optimized build
go build -ldflags="-s -w" -o git-ue.exe
```

## Usage

Navigate to any Git repository and run:

```bash
git-ue
```

### Keybindings

#### Status View (Default)
- `↑/k`, `↓/j` - Move cursor up/down
- `Enter` or `Space` - Stage/unstage file under cursor
- `S` - Stage all changes
- `U` - Unstage all changes
- `c` - Open commit message editor (only if staged changes exist)
- `d` - Show diff for file under cursor
- `r` - Refresh all data
- `1/s` - Switch to status view
- `2/l` - Switch to log view
- `3/b` - Switch to branch view
- `q` or `Ctrl+C` - Quit

#### Log View
- `↑/k`, `↓/j` - Navigate commits
- `1`, `2`, `3` - Switch views
- `r` - Refresh
- `q` - Quit

#### Branch View
- `↑/k`, `↓/j` - Navigate branches
- `Enter` - Checkout selected branch
- `1`, `2`, `3` - Switch views
- `r` - Refresh
- `q` - Quit

#### Commit Mode
- Type your commit message
- `Enter` - Commit with message
- `Esc` or `Ctrl+C` - Cancel commit

## Magit-Like Features

This tool is inspired by Emacs Magit and includes:

1. **Single-key commands** - Most operations are one keystroke
2. **Visual staging** - Clear separation of staged/unstaged changes
3. **Inline commits** - Commit without leaving the interface
4. **Fast navigation** - Vim-like keybindings (j/k)
5. **Branch switching** - Quick checkout with enter
6. **Status-first workflow** - Always return to status after actions

## Performance

Built in Go for maximum performance:
- Instant startup (~1-5ms)
- Real-time Git command execution
- Minimal memory footprint
- Native binary, no runtime dependencies

## Why Go Instead of Rust?

While Rust is excellent, Go offers:
- Faster compilation times (seconds vs minutes)
- Simpler dependency management
- Excellent TUI libraries (Bubble Tea, Lip Gloss)
- Near-native performance for CLI tools
- Easier to maintain and extend

## License

MIT License - Feel free to use and modify as needed.
