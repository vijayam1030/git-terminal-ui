package main

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	// Check for GUI mode flag (CLI is now default)
	useGUI := false
	for _, arg := range os.Args[1:] {
		if arg == "--gui" || arg == "-g" {
			useGUI = true
			break
		}
		if arg == "--help" || arg == "-h" {
			printHelp()
			return
		}
	}

	// Launch GUI if requested, otherwise use CLI
	if useGUI {
		RunGUI()
		return
	}

	// Default to CLI mode
	runCLI()
}

func runCLI() {
	// Check if we're in a git repo
	inGitRepo := checkGitRepo() == nil

	var p *tea.Program
	if inGitRepo {
		// Start with normal status view with mouse support
		p = tea.NewProgram(initialModel(""), tea.WithAltScreen(), tea.WithMouseCellMotion())
	} else {
		// Start with repository selector
		p = tea.NewProgram(initialRepoSelectorModel(), tea.WithAltScreen(), tea.WithMouseCellMotion())
	}

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func printHelp() {
	help := `Git-UE - Ultra-fast Git UI

Usage:
  git-ue           Launch in CLI mode (terminal UI) - DEFAULT
  git-ue --gui     Launch in GUI mode (graphical window)
  git-ue -g        Same as --gui
  git-ue --help    Show this help message

Magit-like Features:
  • Stage/unstage files with single click/keystroke
  • Visual status view showing changes
  • Inline commit with message editor
  • Browse commit history
  • Switch branches easily
  • View diffs with syntax highlighting
  • Repository selector

CLI Keybindings:
  1/s    - Status view
  2/l    - Log view  
  3/b    - Branch view
  d      - Show diff
  Space  - Stage/unstage file
  S      - Stage all
  U      - Unstage all
  c      - Commit
  r      - Refresh
  q      - Quit

GUI Features:
  • Click to select files
  • Buttons for all operations
  • Split-pane views
  • Commit dialog
  • Branch management
  • Repository browser
`
	fmt.Println(strings.TrimSpace(help))
}

func checkGitRepo() error {
	if _, err := os.Stat(".git"); os.IsNotExist(err) {
		return fmt.Errorf("not a git repository (or any of the parent directories)")
	}
	return nil
}
