package main

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type view int

const (
	statusView view = iota
	logView
	branchView
	diffView
)

type model struct {
	currentView     view
	cursor          int
	status          *GitStatus
	branches        []string
	commits         []Commit
	selectedFiles   map[string]bool
	diffContent     string
	width           int
	height          int
	errorMsg        string
	loading         bool
	commitMessage   string
	commitMode      bool
	lastRefresh     int64
	repoPath        string
}

func initialModel(repoPath string) model {
	return model{
		currentView:   statusView,
		cursor:        0,
		selectedFiles: make(map[string]bool),
		width:         80,
		height:        24,
		repoPath:      repoPath,
	}
}

type statusMsg struct {
	status *GitStatus
	err    error
}

type branchMsg struct {
	branches []string
	err      error
}

type logMsg struct {
	commits []Commit
	err     error
}

type diffMsg struct {
	content string
	err     error
}

func (m model) Init() tea.Cmd {
	return tea.Batch(
		fetchStatus,
		fetchBranches,
		fetchLog,
	)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		if m.commitMode {
			return m.handleCommitMode(msg)
		}
		return m.handleNormalMode(msg)

	case statusMsg:
		m.loading = false
		if msg.err != nil {
			m.errorMsg = msg.err.Error()
		} else {
			m.status = msg.status
			m.errorMsg = ""
		}
		return m, nil

	case branchMsg:
		if msg.err != nil {
			m.errorMsg = msg.err.Error()
		} else {
			m.branches = msg.branches
		}
		return m, nil

	case logMsg:
		if msg.err != nil {
			m.errorMsg = msg.err.Error()
		} else {
			m.commits = msg.commits
		}
		return m, nil

	case diffMsg:
		if msg.err != nil {
			m.errorMsg = msg.err.Error()
		} else {
			m.diffContent = msg.content
		}
		return m, nil
	}

	return m, nil
}

func (m model) handleNormalMode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		return m, tea.Quit

	case "r":
		m.loading = true
		return m, tea.Batch(fetchStatus, fetchBranches, fetchLog)

	case "c":
		if m.currentView == statusView && m.status != nil {
			if len(m.status.Staged) > 0 {
				m.commitMode = true
				m.commitMessage = ""
				return m, nil
			}
			m.errorMsg = "No staged changes to commit"
		}
		return m, nil

	case "1", "s":
		m.currentView = statusView
		m.cursor = 0
		return m, nil

	case "2", "l":
		m.currentView = logView
		m.cursor = 0
		return m, nil

	case "3", "b":
		m.currentView = branchView
		m.cursor = 0
		return m, nil

	case "d":
		if m.currentView == statusView && m.status != nil {
			return m, m.fetchDiffForCursor()
		}
		return m, nil

	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
		return m, nil

	case "down", "j":
		m.cursor++
		maxCursor := m.getMaxCursor()
		if m.cursor > maxCursor {
			m.cursor = maxCursor
		}
		return m, nil

	case "enter", " ":
		return m, m.handleAction()

	case "S":
		if m.currentView == statusView && m.status != nil {
			return m, stageAll
		}
		return m, nil

	case "U":
		if m.currentView == statusView && m.status != nil {
			return m, unstageAll
		}
		return m, nil
	}

	return m, nil
}

func (m model) handleCommitMode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.commitMode = false
		m.commitMessage = ""
		return m, nil

	case "ctrl+c":
		m.commitMode = false
		m.commitMessage = ""
		return m, nil

	case "enter":
		if len(strings.TrimSpace(m.commitMessage)) > 0 {
			m.commitMode = false
			message := m.commitMessage
			m.commitMessage = ""
			return m, doCommit(message)
		}
		return m, nil

	case "backspace":
		if len(m.commitMessage) > 0 {
			m.commitMessage = m.commitMessage[:len(m.commitMessage)-1]
		}
		return m, nil

	default:
		if len(msg.String()) == 1 {
			m.commitMessage += msg.String()
		}
		return m, nil
	}

	return m, nil
}

func (m model) handleAction() tea.Cmd {
	switch m.currentView {
	case statusView:
		if m.status == nil {
			return nil
		}
		file, section := m.getCurrentFile()
		if file == "" {
			return nil
		}

		if section == "unstaged" {
			return stageFile(file)
		} else if section == "staged" {
			return unstageFile(file)
		}

	case branchView:
		if m.cursor >= 0 && m.cursor < len(m.branches) {
			return checkoutBranch(m.branches[m.cursor])
		}
	}

	return nil
}

func (m model) getCurrentFile() (string, string) {
	if m.status == nil {
		return "", ""
	}

	idx := m.cursor
	if idx < len(m.status.Unstaged) {
		return m.status.Unstaged[idx], "unstaged"
	}
	idx -= len(m.status.Unstaged)

	if idx >= 0 && idx < len(m.status.Staged) {
		return m.status.Staged[idx], "staged"
	}

	return "", ""
}

func (m model) getMaxCursor() int {
	switch m.currentView {
	case statusView:
		if m.status == nil {
			return 0
		}
		total := len(m.status.Unstaged) + len(m.status.Staged)
		if total > 0 {
			return total - 1
		}
		return 0

	case logView:
		if len(m.commits) > 0 {
			return len(m.commits) - 1
		}
		return 0

	case branchView:
		if len(m.branches) > 0 {
			return len(m.branches) - 1
		}
		return 0

	case diffView:
		return 0
	}

	return 0
}

func (m model) fetchDiffForCursor() tea.Cmd {
	file, section := m.getCurrentFile()
	if file == "" {
		return nil
	}

	m.currentView = diffView
	return fetchDiff(file, section == "staged")
}

func (m model) View() string {
	if m.commitMode {
		return m.renderCommitMode()
	}

	var content string
	switch m.currentView {
	case statusView:
		content = m.renderStatus()
	case logView:
		content = m.renderLog()
	case branchView:
		content = m.renderBranches()
	case diffView:
		content = m.renderDiff()
	}

	header := m.renderHeader()
	footer := m.renderFooter()

	return lipgloss.JoinVertical(lipgloss.Left, header, content, footer)
}

func (m model) renderHeader() string {
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("170")).
		Background(lipgloss.Color("235")).
		Padding(0, 1)

	viewNames := []string{"Status (1)", "Log (2)", "Branches (3)"}
	if m.currentView == diffView {
		viewNames = append(viewNames, "Diff (d)")
	}

	currentName := ""
	switch m.currentView {
	case statusView:
		currentName = "Status"
	case logView:
		currentName = "Log"
	case branchView:
		currentName = "Branches"
	case diffView:
		currentName = "Diff"
	}

	title := titleStyle.Render(fmt.Sprintf(" Git-UE: %s ", currentName))
	
	if m.loading {
		title += " [Loading...]"
	}

	return title + "\n"
}

func (m model) renderFooter() string {
	helpStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241"))

	var help string
	if m.currentView == statusView {
		help = "↑/k ↓/j:move  ⏎/space:stage/unstage  S:stage-all  U:unstage-all  c:commit  d:diff  r:refresh  q:quit"
	} else if m.currentView == logView {
		help = "↑/k ↓/j:move  1:status  2:log  3:branches  r:refresh  q:quit"
	} else if m.currentView == branchView {
		help = "↑/k ↓/j:move  ⏎:checkout  1:status  2:log  3:branches  r:refresh  q:quit"
	} else if m.currentView == diffView {
		help = "1:status  2:log  3:branches  r:refresh  q:quit"
	}

	errorStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("196")).
		Bold(true)

	result := "\n" + helpStyle.Render(help)
	if m.errorMsg != "" {
		result += "\n" + errorStyle.Render("Error: "+m.errorMsg)
	}

	return result
}

func (m model) renderStatus() string {
	if m.status == nil {
		return "Loading status..."
	}

	var b strings.Builder

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("208"))
	fileStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
	selectedStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("170")).Bold(true)
	cursorStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("170"))

	b.WriteString(titleStyle.Render("Branch: ") + m.status.Branch + "\n")
	b.WriteString(titleStyle.Render(fmt.Sprintf("Ahead: %d, Behind: %d", m.status.Ahead, m.status.Behind)) + "\n\n")

	if len(m.status.Unstaged) > 0 {
		b.WriteString(titleStyle.Render("Unstaged changes:") + "\n")
		for i, file := range m.status.Unstaged {
			cursor := " "
			style := fileStyle
			if i == m.cursor {
				cursor = cursorStyle.Render(">")
				style = selectedStyle
			}
			b.WriteString(fmt.Sprintf("%s %s\n", cursor, style.Render(file)))
		}
		b.WriteString("\n")
	}

	stagedOffset := len(m.status.Unstaged)
	if len(m.status.Staged) > 0 {
		b.WriteString(titleStyle.Render("Staged changes:") + "\n")
		for i, file := range m.status.Staged {
			cursor := " "
			style := fileStyle
			if stagedOffset+i == m.cursor {
				cursor = cursorStyle.Render(">")
				style = selectedStyle
			}
			b.WriteString(fmt.Sprintf("%s %s\n", cursor, style.Render(file)))
		}
		b.WriteString("\n")
	}

	if len(m.status.Unstaged) == 0 && len(m.status.Staged) == 0 {
		b.WriteString(fileStyle.Render("Working directory clean\n"))
	}

	return b.String()
}

func (m model) renderLog() string {
	if len(m.commits) == 0 {
		return "No commits found"
	}

	var b strings.Builder
	hashStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("226"))
	authorStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("cyan"))
	messageStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
	selectedStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("170")).Bold(true)
	cursorStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("170"))

	maxDisplay := m.height - 8
	if maxDisplay < 1 {
		maxDisplay = 10
	}

	start := m.cursor - maxDisplay/2
	if start < 0 {
		start = 0
	}
	end := start + maxDisplay
	if end > len(m.commits) {
		end = len(m.commits)
		start = end - maxDisplay
		if start < 0 {
			start = 0
		}
	}

	for i := start; i < end; i++ {
		commit := m.commits[i]
		cursor := " "
		if i == m.cursor {
			cursor = cursorStyle.Render(">")
			b.WriteString(fmt.Sprintf("%s %s %s %s\n",
				cursor,
				selectedStyle.Render(commit.ShortHash),
				selectedStyle.Render(commit.Author),
				selectedStyle.Render(commit.Message)))
		} else {
			b.WriteString(fmt.Sprintf("%s %s %s %s\n",
				cursor,
				hashStyle.Render(commit.ShortHash),
				authorStyle.Render(commit.Author),
				messageStyle.Render(commit.Message)))
		}
	}

	return b.String()
}

func (m model) renderBranches() string {
	if len(m.branches) == 0 {
		return "No branches found"
	}

	var b strings.Builder
	branchStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("green"))
	selectedStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("170")).Bold(true)
	cursorStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("170"))
	currentStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("226")).Bold(true)

	for i, branch := range m.branches {
		cursor := " "
		style := branchStyle
		
		isCurrent := strings.HasPrefix(branch, "* ")
		displayBranch := branch
		if isCurrent {
			displayBranch = strings.TrimPrefix(branch, "* ")
			style = currentStyle
		}

		if i == m.cursor {
			cursor = cursorStyle.Render(">")
			style = selectedStyle
		}

		marker := " "
		if isCurrent {
			marker = "*"
		}

		b.WriteString(fmt.Sprintf("%s %s %s\n", cursor, marker, style.Render(displayBranch)))
	}

	return b.String()
}

func (m model) renderDiff() string {
	if m.diffContent == "" {
		return "No diff content"
	}

	addStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("green"))
	delStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("red"))
	headerStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("cyan"))
	normalStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("252"))

	var b strings.Builder
	lines := strings.Split(m.diffContent, "\n")

	maxDisplay := m.height - 8
	if maxDisplay < 1 {
		maxDisplay = 20
	}

	displayLines := lines
	if len(lines) > maxDisplay {
		displayLines = lines[:maxDisplay]
		displayLines = append(displayLines, "... (truncated)")
	}

	for _, line := range displayLines {
		if strings.HasPrefix(line, "+") {
			b.WriteString(addStyle.Render(line) + "\n")
		} else if strings.HasPrefix(line, "-") {
			b.WriteString(delStyle.Render(line) + "\n")
		} else if strings.HasPrefix(line, "@@") || strings.HasPrefix(line, "diff") || strings.HasPrefix(line, "index") {
			b.WriteString(headerStyle.Render(line) + "\n")
		} else {
			b.WriteString(normalStyle.Render(line) + "\n")
		}
	}

	return b.String()
}

func (m model) renderCommitMode() string {
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("170")).
		Background(lipgloss.Color("235")).
		Padding(0, 1)

	promptStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("252"))

	inputStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("226")).
		Bold(true)

	helpStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241"))

	var b strings.Builder
	b.WriteString(titleStyle.Render(" Commit Message ") + "\n\n")
	b.WriteString(promptStyle.Render("Enter commit message:") + "\n")
	b.WriteString(inputStyle.Render(m.commitMessage+"_") + "\n\n")
	b.WriteString(helpStyle.Render("⏎:commit  esc:cancel"))

	return b.String()
}
