# Git-UE (Git Ultra-fast Edition)

A blazing-fast terminal UI for Git with comprehensive Magit-like features, built in Go.

## Features

Git-UE is a powerful, keyboard-driven Git interface inspired by Emacs Magit, providing a complete workflow for Git operations.

### Core Views

- **Status View (1/s)**: Working directory status with unstaged and staged files
- **Log View (2/l)**: Commit history with author, date, and messages
- **Branch View (3/b)**: Local and remote branch management
- **Stash View (4/z)**: Stash management and operations
- **Tag View (5/t)**: Git tag browsing and management
- **Remote View (6/y)**: Remote repository information
- **Diff View (d)**: Detailed file change diffs
- **Help View (?)**: Complete keybinding reference

### Key Features

**Staging & Committing**
- Single-key staging/unstaging
- Inline commit message editor
- Amend last commit
- Stage/unstage all files
- Discard changes

**Branch Operations**
- Create, delete, and checkout branches
- Merge branches
- Rebase operations
- View local and remote branches

**Advanced Git Operations**
- Cherry-pick commits
- Reset (soft/mixed/hard)
- Stash and stash pop
- Push, pull, and fetch
- Tag management

**User Experience**
- Instant startup and response
- Vim-like navigation (j/k)
- Color-coded interface
- Context-sensitive help
- Error messages and feedback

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

Or run from outside a repository to see a list of available repositories.

## Keybindings Reference

### Universal Commands
- `q` or `Ctrl+C` - Quit
- `r` - Refresh all data
- `?` - Show help screen
- `1-6` - Switch between views
- `↑/k`, `↓/j` - Move cursor up/down
- `g`, `G` - Jump to top/bottom

### Status View
- `Enter` or `Space` - Stage/unstage file under cursor
- `S` - Stage all changes
- `U` - Unstage all changes
- `c` - Commit staged changes
- `C` - Amend last commit
- `d` - Show diff for file under cursor
- `K` - Discard changes in file under cursor
- `Z` - Stash all changes
- `P` - Push to remote
- `F` - Pull from remote (fetch + merge)
- `f` - Fetch from remote

### Log View
- `p` - Cherry-pick commit under cursor
- `x` - Reset to commit (prompts for soft/mixed/hard)
- Navigate commits with `↑/k`, `↓/j`

### Branch View
- `Enter` - Checkout branch under cursor
- `n` - Create new branch
- `D` - Delete branch under cursor
- `m` - Merge branch into current
- `R` - Rebase current branch onto selected

### Stash View
- `A` - Apply/pop stash under cursor

### Tag View
- `n` - Create new tag
- `D` - Delete tag under cursor

### Input Modes
When prompted for input (commit, branch name, etc.):
- Type your message
- `Enter` - Confirm action
- `Esc` or `Ctrl+C` - Cancel

## Complete Feature List

### Magit-Inspired Operations

**Status & Staging**
- ✅ Stage/unstage individual files
- ✅ Stage/unstage all files
- ✅ Discard file changes
- ✅ View file diffs

**Committing**
- ✅ Commit with message
- ✅ Amend last commit
- ✅ Inline commit editor

**Branching**
- ✅ Create branches
- ✅ Delete branches
- ✅ Checkout branches
- ✅ View local and remote branches

**Merging & Rebasing**
- ✅ Merge branches
- ✅ Rebase onto branch
- ✅ Rebase continue/abort (via git commands)
- ✅ Merge abort (via git commands)

**History & Navigation**
- ✅ View commit log
- ✅ Cherry-pick commits
- ✅ Reset to commit (soft/mixed/hard)

**Remote Operations**
- ✅ Push to remote
- ✅ Pull from remote
- ✅ Fetch from remote
- ✅ View remotes

**Stashing**
- ✅ Stash changes
- ✅ Pop/apply stash
- ✅ List stashes

**Tags**
- ✅ Create tags
- ✅ Delete tags
- ✅ List tags

## Why Git-UE?

**Speed**: Built in Go for instant response and minimal resource usage
- Startup in 1-5ms
- Native binary, no runtime dependencies
- Optimized Git command execution

**Power**: Complete Git workflow in one interface
- All common Git operations available
- Advanced features like rebase and cherry-pick
- Multiple view modes for different tasks

**Usability**: Keyboard-driven efficiency
- Single-key commands
- Vim-like navigation
- Context-sensitive help
- Clear visual feedback

## Inspired By

This project is heavily inspired by [Magit](https://magit.vc/), the legendary Git interface for Emacs. Git-UE aims to bring the same level of power and elegance to a standalone terminal application.

## Performance

Built in Go for maximum performance:
- Instant startup (~1-5ms)
- Real-time Git command execution
- Minimal memory footprint
- Native binary, no runtime dependencies
- Faster compilation times than Rust alternatives

## License

MIT License - Feel free to use and modify as needed.
