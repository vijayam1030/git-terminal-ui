package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	// Check if we're in a git repo
	inGitRepo := checkGitRepo() == nil
	
	var p *tea.Program
	if inGitRepo {
		// Start with normal status view
		p = tea.NewProgram(initialModel(""), tea.WithAltScreen())
	} else {
		// Start with repository selector
		p = tea.NewProgram(initialRepoSelectorModel(), tea.WithAltScreen())
	}
	
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func checkGitRepo() error {
	if _, err := os.Stat(".git"); os.IsNotExist(err) {
		return fmt.Errorf("not a git repository (or any of the parent directories)")
	}
	return nil
}
