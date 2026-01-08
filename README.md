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

All commands are single-key for speed, inspired by Emacs Magit.

#### Global Commands
- `1` or `s` - Switch to Status view
- `2` or `l` - Switch to Log view
- `3` or `b` - Switch to Branch view
- `r` - Refresh all data
- `q` or `Ctrl+C` - Quit

#### Status View (Default)
- `↑`/`k`, `↓`/`j` - Move cursor up/down
- `Enter` or `Space` - Stage/unstage file under cursor
- `S` - Stage all changes
- `U` - Unstage all changes
- `c` - Commit (opens message editor)
- `a` - Amend last commit (no-edit)
- `d` - Show diff for file under cursor
- `k` - Discard changes for file under cursor
- `K` - Discard all unstaged changes (⚠ with confirmation)
- `z` - Stash changes (prompts for optional message)
- `Z` - Pop stashed changes
- `P` - Push to remote
- `p` - Push and set upstream
- `F` - Pull from remote
- `f` - Fetch from remote

#### Log View
- `↑`/`k`, `↓`/`j` - Navigate commits
- `Enter` or `d` - Show diff for selected commit
- `A` - Cherry-pick selected commit
- `v` - Revert selected commit (creates new commit)
- `X` - Reset to selected commit (prompts: soft/mixed/hard)
- `t` - Create tag at selected commit

#### Branch View
- `↑`/`k`, `↓`/`j` - Navigate branches
- `Enter` - Checkout selected branch
- `n` - Create new branch from current HEAD
- `D` - Delete selected branch (prompts for confirmation)
- `m` - Merge branch into current branch
- `R` - Rebase current branch onto another

#### Commit Mode
- Type your commit message
- `Enter` - Commit with message
- `Esc` or `Ctrl+C` - Cancel commit

#### Input Modes
When prompted for input (branch name, merge target, etc.):
- Type your input
- `Enter` - Confirm
- `Esc` or `Ctrl+C` - Cancel

## Magit-Like Features

This tool is inspired by Emacs Magit and provides a complete Git workflow:

### Staging & Committing
- **Interactive staging** - Stage/unstage individual files or all at once
- **Inline commits** - Commit without leaving the interface
- **Amend commits** - Quickly amend the last commit
- **Visual diff** - View changes before staging

### Branch Management
- **Quick checkout** - Switch branches with Enter
- **Create branches** - New branches with `n` key
- **Delete branches** - Safe deletion with confirmation
- **Merge & Rebase** - Interactive merge and rebase operations

### History & Navigation
- **Commit log** - Browse commit history with vim-style navigation
- **Cherry-pick** - Apply commits from other branches
- **Revert commits** - Create inverse commits
- **Reset operations** - Soft, mixed, or hard reset with safety prompts

### Remote Operations
- **Push/Pull** - Quick remote sync with single keys
- **Fetch** - Update remote refs without merging
- **Set upstream** - Automatically configure tracking

### Advanced Features
- **Stash management** - Quick stash/pop with optional messages
- **Discard changes** - Remove unwanted modifications (with warnings)
- **Tag creation** - Tag commits directly from log view
- **Status-first workflow** - Always shows current state

### Safety Features
- **Confirmation prompts** - Destructive operations require confirmation
- **Visual warnings** - ⚠ symbols for dangerous operations
- **Error messages** - Clear feedback on failures
- **Undo-friendly** - Most operations preserve your work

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
