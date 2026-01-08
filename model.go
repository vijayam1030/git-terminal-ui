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

type inputMode int

const (
	noInput inputMode = iota
	commitInput
	branchCreateInput
	branchDeleteInput
	mergeInput
	rebaseInput
	cherryPickInput
	tagInput
	stashMessageInput
	resetInput
	discardConfirm
)

type model struct {
	currentView   view
	cursor        int
	status        *GitStatus
	branches      []string
	commits       []Commit
	selectedFiles map[string]bool
	diffContent   string
	width         int
	height        int
	errorMsg      string
	successMsg    string
	loading       bool
	inputMode     inputMode
	inputBuffer   string
	inputPrompt   string
	commitMessage string
	commitMode    bool
	lastRefresh   int64
	repoPath      string

	// Mouse tracking
	mouseX int
	mouseY int

	// Line positions for clickable areas
	headerHeight   int
	viewTabsLine   int
	contentStartY  int
	unstagedStartY int
	stagedStartY   int
	footerStartY   int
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

	case tea.MouseMsg:
		m.mouseX = msg.X
		m.mouseY = msg.Y

		// Handle mouse clicks
		if msg.Type == tea.MouseLeft {
			return m.handleMouseClick(msg.X, msg.Y)
		}

		// Handle mouse wheel scrolling
		if msg.Type == tea.MouseWheelUp {
			if m.cursor > 0 {
				m.cursor--
			}
			return m, nil
		}
		if msg.Type == tea.MouseWheelDown {
			maxCursor := m.getMaxCursor()
			if m.cursor < maxCursor {
				m.cursor++
			}
			return m, nil
		}
		return m, nil

	case tea.KeyMsg:
		if m.inputMode != noInput {
			return m.handleInputMode(msg)
		}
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
			m.errorMsg = fmt.Sprintf("Diff error: %v", msg.err)
			m.currentView = diffView
		} else {
			m.diffContent = msg.content
			m.currentView = diffView
			if m.diffContent == "" {
				m.errorMsg = "Diff content is empty"
			} else {
				m.errorMsg = ""
			}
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
		} else if m.currentView == logView && len(m.commits) > 0 && m.cursor < len(m.commits) {
			return m, fetchCommitDiff(m.commits[m.cursor].Hash)
		}
		return m, nil

	case "up":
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

	// Push/Pull/Fetch
	case "P":
		if m.currentView == statusView && m.status != nil {
			return m, pushBranch()
		}
		return m, nil

	case "p":
		if m.currentView == statusView {
			return m, pushSetUpstream(m.status.Branch)
		}
		return m, nil

	case "F":
		if m.currentView == statusView {
			return m, pull()
		}
		return m, nil

	case "f":
		if m.currentView == statusView {
			return m, fetch()
		}
		return m, nil

	// Branch operations
	case "n":
		if m.currentView == branchView {
			m.inputMode = branchCreateInput
			m.inputBuffer = ""
			m.inputPrompt = "Create branch:"
			return m, nil
		}
		return m, nil

	case "D":
		if m.currentView == branchView && m.cursor >= 0 && m.cursor < len(m.branches) {
			m.inputMode = branchDeleteInput
			m.inputBuffer = ""
			return m, nil
		}
		return m, nil

	case "m":
		if m.currentView == branchView {
			m.inputMode = mergeInput
			m.inputBuffer = ""
			m.inputPrompt = "Merge branch:"
			return m, nil
		}
		return m, nil

	case "R":
		if m.currentView == branchView {
			m.inputMode = rebaseInput
			m.inputBuffer = ""
			m.inputPrompt = "Rebase onto:"
			return m, nil
		}
		return m, nil

	// Stash operations
	case "z":
		if m.currentView == statusView {
			m.inputMode = stashMessageInput
			m.inputBuffer = ""
			m.inputPrompt = "Stash message (optional):"
			return m, nil
		}
		return m, nil

	case "Z":
		if m.currentView == statusView {
			return m, stashPop()
		}
		return m, nil

	// Discard changes
	case "K":
		if m.currentView == statusView && m.status != nil {
			m.inputMode = discardConfirm
			m.inputPrompt = "Discard all changes? (y/n)"
			return m, nil
		}
		return m, nil

	case "k":
		if m.currentView == statusView && m.status != nil {
			file, section := m.getCurrentFile()
			if file != "" && section == "unstaged" {
				return m, discardFile(file)
			}
		}
		return m, nil

	// Amend commit
	case "a":
		if m.currentView == statusView && m.status != nil {
			return m, amendCommit()
		}
		return m, nil

	// Cherry-pick
	case "A":
		if m.currentView == logView && len(m.commits) > 0 && m.cursor < len(m.commits) {
			return m, cherryPick(m.commits[m.cursor].Hash)
		}
		return m, nil

	// Revert commit
	case "v":
		if m.currentView == logView && len(m.commits) > 0 && m.cursor < len(m.commits) {
			return m, revertCommit(m.commits[m.cursor].Hash)
		}
		return m, nil

	// Reset operations
	case "X":
		if m.currentView == logView && len(m.commits) > 0 && m.cursor < len(m.commits) {
			m.inputMode = resetInput
			m.inputPrompt = "Reset: (s)oft, (m)ixed, (h)ard, or ESC"
			return m, nil
		}
		return m, nil

	// Tag
	case "t":
		if m.currentView == logView && len(m.commits) > 0 && m.cursor < len(m.commits) {
			m.inputMode = tagInput
			m.inputBuffer = ""
			m.inputPrompt = "Tag name:"
			return m, nil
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
}

func (m model) handleInputMode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "ctrl+c":
		m.inputMode = noInput
		m.inputBuffer = ""
		m.inputPrompt = ""
		return m, nil

	case "enter":
		input := strings.TrimSpace(m.inputBuffer)
		mode := m.inputMode
		m.inputMode = noInput
		m.inputBuffer = ""
		m.inputPrompt = ""

		switch mode {
		case branchCreateInput:
			if input != "" {
				return m, createBranch(input)
			}

		case branchDeleteInput:
			if m.cursor >= 0 && m.cursor < len(m.branches) {
				branchLine := m.branches[m.cursor]
				branch := strings.TrimSpace(strings.TrimPrefix(branchLine, "* "))
				if input == "y" || input == "Y" {
					return m, forceDeleteBranch(branch)
				} else {
					return m, deleteBranch(branch)
				}
			}

		case mergeInput:
			if input != "" {
				return m, mergeBranch(input)
			}

		case rebaseInput:
			if input != "" {
				return m, rebaseBranch(input)
			}

		case stashMessageInput:
			return m, stashChanges(input)

		case discardConfirm:
			if input == "y" || input == "Y" {
				return m, discardAll()
			}

		case resetInput:
			if len(m.commits) > 0 && m.cursor < len(m.commits) {
				hash := m.commits[m.cursor].Hash
				switch input {
				case "s", "S":
					return m, resetSoft(hash)
				case "m", "M":
					return m, resetMixed(hash)
				case "h", "H":
					return m, resetHard(hash)
				}
			}

		case tagInput:
			if input != "" && len(m.commits) > 0 && m.cursor < len(m.commits) {
				return m, createTag(input, m.commits[m.cursor].Hash)
			}
		}
		return m, nil

	case "backspace":
		if len(m.inputBuffer) > 0 {
			m.inputBuffer = m.inputBuffer[:len(m.inputBuffer)-1]
		}
		return m, nil

	default:
		// Special handling for reset input
		if m.inputMode == resetInput {
			switch msg.String() {
			case "s", "S":
				if len(m.commits) > 0 && m.cursor < len(m.commits) {
					m.inputMode = noInput
					return m, resetSoft(m.commits[m.cursor].Hash)
				}
			case "m", "M":
				if len(m.commits) > 0 && m.cursor < len(m.commits) {
					m.inputMode = noInput
					return m, resetMixed(m.commits[m.cursor].Hash)
				}
			case "h", "H":
				if len(m.commits) > 0 && m.cursor < len(m.commits) {
					m.inputMode = noInput
					return m, resetHard(m.commits[m.cursor].Hash)
				}
			}
			return m, nil
		}

		// Special handling for discard confirm
		if m.inputMode == discardConfirm {
			if msg.String() == "y" || msg.String() == "Y" {
				m.inputMode = noInput
				return m, discardAll()
			} else if msg.String() == "n" || msg.String() == "N" {
				m.inputMode = noInput
				return m, nil
			}
			return m, nil
		}

		// Special handling for branch delete confirm
		if m.inputMode == branchDeleteInput {
			if msg.String() == "y" || msg.String() == "Y" {
				if m.cursor >= 0 && m.cursor < len(m.branches) {
					branchLine := m.branches[m.cursor]
					branch := strings.TrimSpace(strings.TrimPrefix(branchLine, "* "))
					m.inputMode = noInput
					return m, forceDeleteBranch(branch)
				}
			} else if msg.String() == "n" || msg.String() == "N" || msg.String() == "d" || msg.String() == "D" {
				if m.cursor >= 0 && m.cursor < len(m.branches) {
					branchLine := m.branches[m.cursor]
					branch := strings.TrimSpace(strings.TrimPrefix(branchLine, "* "))
					m.inputMode = noInput
					return m, deleteBranch(branch)
				}
			}
			return m, nil
		}

		if len(msg.String()) == 1 {
			m.inputBuffer += msg.String()
		}
		return m, nil
	}
}

func (m model) handleMouseClick(x, y int) (tea.Model, tea.Cmd) {
	// Check if clicking in header area for view tabs
	if y >= 1 && y <= 2 {
		// View tabs area - check for Status, Log, Branches clicks
		// Rough positions based on header text
		if x >= 0 && x < 15 {
			// Status tab
			m.currentView = statusView
			m.cursor = 0
			return m, nil
		} else if x >= 15 && x < 30 {
			// Log tab
			m.currentView = logView
			m.cursor = 0
			return m, nil
		} else if x >= 30 && x < 50 {
			// Branches tab
			m.currentView = branchView
			m.cursor = 0
			return m, nil
		}
		return m, nil
	}

	// Handle clicks in content area based on current view
	switch m.currentView {
	case statusView:
		return m.handleStatusViewClick(y)
	case logView:
		return m.handleLogViewClick(y)
	case branchView:
		return m.handleBranchViewClick(y)
	}

	return m, nil
}

func (m model) handleStatusViewClick(y int) (tea.Model, tea.Cmd) {
	if m.status == nil {
		return m, nil
	}

	// Calculate which line was clicked
	// Header takes ~4 lines (title + branch info + empty line)
	contentStart := 4

	// Check unstaged section
	if len(m.status.Unstaged) > 0 {
		sectionStart := contentStart + 1 // +1 for "Unstaged changes:" header
		sectionEnd := sectionStart + len(m.status.Unstaged)

		if y >= sectionStart && y < sectionEnd {
			idx := y - sectionStart
			if idx >= 0 && idx < len(m.status.Unstaged) {
				m.cursor = idx
				// Double-click or direct action: stage the file
				return m, stageFile(m.status.Unstaged[idx])
			}
		}
		contentStart = sectionEnd + 1
	}

	// Check staged section
	if len(m.status.Staged) > 0 {
		sectionStart := contentStart + 1 // +1 for "Staged changes:" header
		sectionEnd := sectionStart + len(m.status.Staged)

		if y >= sectionStart && y < sectionEnd {
			idx := y - sectionStart
			if idx >= 0 && idx < len(m.status.Staged) {
				m.cursor = len(m.status.Unstaged) + idx
				// Double-click or direct action: unstage the file
				return m, unstageFile(m.status.Staged[idx])
			}
		}
	}

	return m, nil
}

func (m model) handleLogViewClick(y int) (tea.Model, tea.Cmd) {
	if len(m.commits) == 0 {
		return m, nil
	}

	// Calculate offset for scrolling
	maxDisplay := m.height - 8
	if maxDisplay < 1 {
		maxDisplay = 10
	}

	start := m.cursor - maxDisplay/2
	if start < 0 {
		start = 0
	}

	// Account for header (title line + clickable tabs + "Commits:" header + blank line)
	contentStart := 5 // 3 for main header/tabs + 1 for "Commits:" + 1 blank
	clickedLine := y - contentStart

	if clickedLine >= 0 && clickedLine < maxDisplay {
		newCursor := start + clickedLine
		if newCursor >= 0 && newCursor < len(m.commits) {
			m.cursor = newCursor
			// Show diff for clicked commit
			return m, fetchCommitDiff(m.commits[newCursor].Hash)
		}
	}

	return m, nil
}

func (m model) handleBranchViewClick(y int) (tea.Model, tea.Cmd) {
	if len(m.branches) == 0 {
		return m, nil
	}

	// Account for header (title line + clickable tabs + "Branches:" header + blank line)
	contentStart := 5 // 3 for main header/tabs + 1 for "Branches:" + 1 blank
	clickedLine := y - contentStart

	if clickedLine >= 0 && clickedLine < len(m.branches) {
		m.cursor = clickedLine
		// Direct action: checkout the branch
		return m, checkoutBranch(m.branches[clickedLine])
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

	case logView:
		if len(m.commits) > 0 && m.cursor >= 0 && m.cursor < len(m.commits) {
			return fetchCommitDiff(m.commits[m.cursor].Hash)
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

	return fetchDiff(file, section == "staged")
}

func (m model) View() string {
	if m.inputMode != noInput {
		return m.renderInputMode()
	}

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

	tabStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("252")).
		Background(lipgloss.Color("237")).
		Padding(0, 1).
		MarginRight(1)

	activeTabStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("170")).
		Background(lipgloss.Color("235")).
		Bold(true).
		Padding(0, 1).
		MarginRight(1)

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

	// Create clickable tabs
	var tabs []string
	if m.currentView == statusView {
		tabs = append(tabs, activeTabStyle.Render("[1] Status"))
	} else {
		tabs = append(tabs, tabStyle.Render("[1] Status"))
	}

	if m.currentView == logView {
		tabs = append(tabs, activeTabStyle.Render("[2] Log"))
	} else {
		tabs = append(tabs, tabStyle.Render("[2] Log"))
	}

	if m.currentView == branchView {
		tabs = append(tabs, activeTabStyle.Render("[3] Branches"))
	} else {
		tabs = append(tabs, tabStyle.Render("[3] Branches"))
	}

	if m.currentView == diffView {
		tabs = append(tabs, activeTabStyle.Render("[d] Diff"))
	}

	tabBar := strings.Join(tabs, "")

	return title + "\n" + tabBar + "\n"
}

func (m model) renderFooter() string {
	helpStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241"))

	buttonStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("252")).
		Background(lipgloss.Color("237")).
		Padding(0, 1).
		MarginRight(1)

	var help string
	var actionButtons string

	if m.currentView == statusView {
		help = "↑/k ↓/j:move  ⏎/space:stage/unstage  S:stage-all  U:unstage-all  c:commit  a:amend  z:stash  Z:pop  P:push  F:pull  f:fetch  K:discard-all  k:discard  d:diff  r:refresh  q:quit"

		// Add action buttons
		if m.status != nil {
			buttons := []string{}
			if len(m.status.Unstaged) > 0 {
				buttons = append(buttons, buttonStyle.Render("[S] Stage All"))
				buttons = append(buttons, buttonStyle.Render("[K] Discard All"))
			}
			if len(m.status.Staged) > 0 {
				buttons = append(buttons, buttonStyle.Render("[U] Unstage All"))
				buttons = append(buttons, buttonStyle.Render("[c] Commit"))
				buttons = append(buttons, buttonStyle.Render("[a] Amend"))
			}
			buttons = append(buttons, buttonStyle.Render("[z] Stash"), buttonStyle.Render("[Z] Pop"))
			buttons = append(buttons, buttonStyle.Render("[P] Push"), buttonStyle.Render("[F] Pull"), buttonStyle.Render("[f] Fetch"))
			buttons = append(buttons, buttonStyle.Render("[r] Refresh"))
			actionButtons = "\n" + strings.Join(buttons, " ")
		}
	} else if m.currentView == logView {
		help = "↑/k ↓/j:move  ⏎/d:show-commit  A:cherry-pick  v:revert  X:reset  t:tag  1:status  2:log  3:branches  r:refresh  q:quit"
	} else if m.currentView == branchView {
		help = "↑/k ↓/j:move  ⏎:checkout  n:new  D:delete  m:merge  R:rebase  1:status  2:log  3:branches  r:refresh  q:quit"
	} else if m.currentView == diffView {
		help = "1:status  2:log  3:branches  r:refresh  q:quit"
	}

	errorStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("196")).
		Bold(true)

	result := actionButtons + "\n" + helpStyle.Render(help)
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
		b.WriteString(titleStyle.Render("Unstaged changes:") + " (click to stage)\n")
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
		b.WriteString(titleStyle.Render("Staged changes:") + " (click to unstage)\n")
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
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("208"))
	hashStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("226"))
	authorStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("cyan"))
	messageStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
	selectedStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("170")).Bold(true)
	cursorStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("170"))

	b.WriteString(titleStyle.Render("Commits:") + " (click or press ⏎/d to view)\n\n")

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
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("208"))
	branchStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("green"))
	selectedStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("170")).Bold(true)
	cursorStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("170"))
	currentStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("226")).Bold(true)

	b.WriteString(titleStyle.Render("Branches:") + " (click to checkout)\n\n")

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

func (m model) renderInputMode() string {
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

	// Different title based on mode
	title := " Input "
	helpText := "⏎:confirm  esc:cancel"

	switch m.inputMode {
	case branchCreateInput:
		title = " Create Branch "
	case branchDeleteInput:
		title = " Delete Branch "
		if m.cursor >= 0 && m.cursor < len(m.branches) {
			branchLine := m.branches[m.cursor]
			branch := strings.TrimSpace(strings.TrimPrefix(branchLine, "* "))
			b.WriteString(titleStyle.Render(title) + "\n\n")
			b.WriteString(promptStyle.Render(fmt.Sprintf("Delete branch '%s'?", branch)) + "\n")
			b.WriteString(promptStyle.Render("(d) Delete  (Y) Force Delete  (n) Cancel") + "\n")
			return b.String()
		}
	case mergeInput:
		title = " Merge Branch "
	case rebaseInput:
		title = " Rebase "
	case stashMessageInput:
		title = " Stash Changes "
	case discardConfirm:
		title = " Discard Changes "
		b.WriteString(titleStyle.Render(title) + "\n\n")
		b.WriteString(promptStyle.Render("⚠ Discard ALL unstaged changes?") + "\n")
		b.WriteString(promptStyle.Render("This cannot be undone!") + "\n\n")
		b.WriteString(promptStyle.Render("(y) Yes  (n) No") + "\n")
		return b.String()
	case resetInput:
		title = " Reset "
		if m.cursor >= 0 && m.cursor < len(m.commits) {
			commit := m.commits[m.cursor]
			b.WriteString(titleStyle.Render(title) + "\n\n")
			b.WriteString(promptStyle.Render(fmt.Sprintf("Reset to: %s", commit.ShortHash)) + "\n")
			b.WriteString(promptStyle.Render(commit.Message) + "\n\n")
			b.WriteString(promptStyle.Render("(s) Soft - keep changes staged") + "\n")
			b.WriteString(promptStyle.Render("(m) Mixed - keep changes unstaged") + "\n")
			b.WriteString(promptStyle.Render("(h) Hard - ⚠ DISCARD ALL CHANGES") + "\n\n")
			b.WriteString(helpStyle.Render("esc:cancel"))
			return b.String()
		}
	case tagInput:
		title = " Create Tag "
	}

	b.WriteString(titleStyle.Render(title) + "\n\n")
	b.WriteString(promptStyle.Render(m.inputPrompt) + "\n")
	b.WriteString(inputStyle.Render(m.inputBuffer+"_") + "\n\n")
	b.WriteString(helpStyle.Render(helpText))

	return b.String()
}
