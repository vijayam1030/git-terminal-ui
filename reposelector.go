package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type repoSelectorModel struct {
	repositories []string
	cursor       int
	loading      bool
	errorMsg     string
	width        int
	height       int
	searchPaths  []string
}

func initialRepoSelectorModel() repoSelectorModel {
	homeDir, _ := os.UserHomeDir()
	
	return repoSelectorModel{
		repositories: []string{},
		cursor:       0,
		loading:      true,
		width:        80,
		height:       24,
		searchPaths: []string{
			homeDir,
			filepath.Join(homeDir, "Documents"),
			filepath.Join(homeDir, "Projects"),
			"C:\\charry",
			"C:\\projects",
			"C:\\dev",
		},
	}
}

type reposFoundMsg struct {
	repos []string
	err   error
}

func (m repoSelectorModel) Init() tea.Cmd {
	return findRepositories(m.searchPaths)
}

func (m repoSelectorModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q", "esc":
			return m, tea.Quit

		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
			return m, nil

		case "down", "j":
			if m.cursor < len(m.repositories)-1 {
				m.cursor++
			}
			return m, nil

		case "enter":
			if m.cursor >= 0 && m.cursor < len(m.repositories) {
				selectedRepo := m.repositories[m.cursor]
				// Change to the selected repository
				if err := os.Chdir(selectedRepo); err != nil {
					m.errorMsg = fmt.Sprintf("Failed to change directory: %v", err)
					return m, nil
				}
				// Switch to main model
				return initialModel(selectedRepo), tea.Batch(
					fetchStatus,
					fetchBranches,
					fetchLog,
				)
			}
			return m, nil

		case "r":
			m.loading = true
			m.errorMsg = ""
			return m, findRepositories(m.searchPaths)
		}

	case reposFoundMsg:
		m.loading = false
		if msg.err != nil {
			m.errorMsg = msg.err.Error()
		} else {
			m.repositories = msg.repos
			if len(m.repositories) == 0 {
				m.errorMsg = "No Git repositories found in common locations"
			}
		}
		return m, nil
	}

	return m, nil
}

func (m repoSelectorModel) View() string {
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("170")).
		Background(lipgloss.Color("235")).
		Padding(0, 1)

	helpStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241"))

	repoStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("252"))

	selectedStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("170")).
		Bold(true)

	cursorStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("170"))

	errorStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("196")).
		Bold(true)

	var b strings.Builder

	// Header
	b.WriteString(titleStyle.Render(" Git-UE: Select Repository ") + "\n\n")

	if m.loading {
		b.WriteString("Searching for Git repositories...\n")
		b.WriteString(helpStyle.Render("Searching in: " + strings.Join(m.searchPaths, ", ")) + "\n")
	} else if len(m.repositories) == 0 {
		b.WriteString("No repositories found.\n\n")
		b.WriteString("Searched in:\n")
		for _, path := range m.searchPaths {
			b.WriteString("  - " + path + "\n")
		}
		b.WriteString("\nPress 'r' to refresh or 'q' to quit.\n")
	} else {
		b.WriteString(fmt.Sprintf("Found %d Git repositories:\n\n", len(m.repositories)))

		// Calculate visible range
		maxDisplay := m.height - 10
		if maxDisplay < 5 {
			maxDisplay = 5
		}

		start := m.cursor - maxDisplay/2
		if start < 0 {
			start = 0
		}
		end := start + maxDisplay
		if end > len(m.repositories) {
			end = len(m.repositories)
			start = end - maxDisplay
			if start < 0 {
				start = 0
			}
		}

		// Display repositories
		for i := start; i < end; i++ {
			cursor := " "
			style := repoStyle
			if i == m.cursor {
				cursor = cursorStyle.Render(">")
				style = selectedStyle
			}

			repoPath := m.repositories[i]
			// Try to show relative to home or just the last few components
			displayPath := repoPath
			if homeDir, err := os.UserHomeDir(); err == nil {
				if rel, err := filepath.Rel(homeDir, repoPath); err == nil && !strings.HasPrefix(rel, "..") {
					displayPath = "~/" + rel
				}
			}

			b.WriteString(fmt.Sprintf("%s %s\n", cursor, style.Render(displayPath)))
		}

		if len(m.repositories) > maxDisplay {
			b.WriteString(fmt.Sprintf("\n(Showing %d-%d of %d)\n", start+1, end, len(m.repositories)))
		}
	}

	// Footer
	b.WriteString("\n")
	help := "↑/k ↓/j:navigate  ⏎:select  r:refresh  q:quit"
	b.WriteString(helpStyle.Render(help))

	if m.errorMsg != "" {
		b.WriteString("\n" + errorStyle.Render("Error: "+m.errorMsg))
	}

	return b.String()
}

func findRepositories(searchPaths []string) tea.Cmd {
	return func() tea.Msg {
		repos := []string{}
		seen := make(map[string]bool)

		for _, searchPath := range searchPaths {
			if _, err := os.Stat(searchPath); os.IsNotExist(err) {
				continue
			}

			// Walk the directory tree
			filepath.Walk(searchPath, func(path string, info os.FileInfo, err error) error {
				if err != nil {
					return nil // Skip errors
				}

				// Skip if we've gone too deep (max 4 levels)
				rel, _ := filepath.Rel(searchPath, path)
				if strings.Count(rel, string(os.PathSeparator)) > 4 {
					if info.IsDir() {
						return filepath.SkipDir
					}
					return nil
				}

				// Check if this is a .git directory
				if info.IsDir() && info.Name() == ".git" {
					repoPath := filepath.Dir(path)
					if !seen[repoPath] {
						repos = append(repos, repoPath)
						seen[repoPath] = true
					}
					return filepath.SkipDir
				}

				// Skip common non-repo directories
				if info.IsDir() {
					skipDirs := []string{
						"node_modules", "vendor", ".git", "build", "dist",
						"bin", "obj", "target", ".next", ".vscode",
						"AppData", "Application Data", ".cache",
					}
					for _, skip := range skipDirs {
						if info.Name() == skip {
							return filepath.SkipDir
						}
					}
				}

				return nil
			})
		}

		return reposFoundMsg{repos: repos, err: nil}
	}
}
