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
	stashView
	tagView
	remoteView
	helpView
)

type inputMode int

const (
	normalMode inputMode = iota
	commitInputMode
	branchInputMode
	tagInputMode
	rebaseInputMode
	mergeInputMode
	resetInputMode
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
	loading       bool
	commitMessage string
	commitMode    bool
	lastRefresh   int64
	repoPath      string
	stashes       []string
	tags          []string
	remotes       []string
	inputMode     inputMode
	inputBuffer   string
	inputPrompt   string
	amendMode     bool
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

type stashMsg struct {
	stashes []string
	err     error
}

type tagMsg struct {
	tags []string
	err  error
}

type remoteMsg struct {
	remotes []string
	err     error
}

func (m model) Init() tea.Cmd {
	return tea.Batch(
		fetchStatus,
		fetchBranches,
		fetchLog,
		fetchStashes,
		fetchTags,
		fetchRemotes,
	)
}

func fetchStashes() tea.Msg {
	stashes, err := gitStashList()
	return stashMsg{stashes: stashes, err: err}
}

func fetchTags() tea.Msg {
	tags, err := getGitTags()
	return tagMsg{tags: tags, err: err}
}

func fetchRemotes() tea.Msg {
	remotes, err := getGitRemotes()
	return remoteMsg{remotes: remotes, err: err}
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

	case stashMsg:
		if msg.err != nil {
			m.errorMsg = msg.err.Error()
		} else {
			m.stashes = msg.stashes
		}
		return m, nil

	case tagMsg:
		if msg.err != nil {
			m.errorMsg = msg.err.Error()
		} else {
			m.tags = msg.tags
		}
		return m, nil

	case remoteMsg:
		if msg.err != nil {
			m.errorMsg = msg.err.Error()
		} else {
			m.remotes = msg.remotes
		}
		return m, nil
	}

	return m, nil
}

func (m model) handleNormalMode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Handle input modes
	if m.inputMode != normalMode {
		return m.handleInputMode(msg)
	}

	switch msg.String() {
	case "ctrl+c", "q":
		return m, tea.Quit

	case "r":
		m.loading = true
		return m, tea.Batch(fetchStatus, fetchBranches, fetchLog, fetchStashes, fetchTags, fetchRemotes)

	case "?":
		m.currentView = helpView
		m.cursor = 0
		return m, nil

	// View switching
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

	case "4", "z":
		m.currentView = stashView
		m.cursor = 0
		return m, nil

	case "5", "t":
		m.currentView = tagView
		m.cursor = 0
		return m, nil

	case "6", "y":
		m.currentView = remoteView
		m.cursor = 0
		return m, nil

	// Commit operations
	case "c":
		if m.currentView == statusView && m.status != nil {
			if len(m.status.Staged) > 0 {
				m.inputMode = commitInputMode
				m.inputBuffer = ""
				m.inputPrompt = "Commit message:"
				m.amendMode = false
				return m, nil
			}
			m.errorMsg = "No staged changes to commit"
		}
		return m, nil

	case "C":
		// Amend last commit
		if m.currentView == statusView {
			m.inputMode = commitInputMode
			m.inputBuffer = ""
			m.inputPrompt = "Amend commit message:"
			m.amendMode = true
			return m, nil
		}
		return m, nil

	// Diff view
	case "d":
		if m.currentView == statusView && m.status != nil {
			return m, m.fetchDiffForCursor()
		}
		return m, nil

	// Navigation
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

	case "g":
		m.cursor = 0
		return m, nil

	case "G":
		m.cursor = m.getMaxCursor()
		return m, nil

	// Stage/Unstage operations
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

	case "K":
		// Discard changes
		if m.currentView == statusView && m.status != nil {
			file, section := m.getCurrentFile()
			if file != "" && section == "unstaged" {
				return m, gitDiscardFile(file)
			}
		}
		return m, nil

	// Push/Pull/Fetch operations
	case "P":
		// Push
		m.loading = true
		return m, gitPush()

	case "F":
		// Pull
		m.loading = true
		return m, gitPull()

	case "f":
		// Fetch
		m.loading = true
		return m, gitFetch()

	// Stash operations
	case "Z":
		// Stash changes
		if m.currentView == statusView {
			m.loading = true
			return m, gitStash()
		}
		return m, nil

	case "A":
		// Pop stash (when in stash view)
		if m.currentView == stashView && len(m.stashes) > 0 {
			m.loading = true
			return m, gitStashPop()
		}
		return m, nil

	// Branch operations
	case "n":
		// New branch
		if m.currentView == branchView {
			m.inputMode = branchInputMode
			m.inputBuffer = ""
			m.inputPrompt = "New branch name:"
			return m, nil
		}
		return m, nil

	case "D":
		// Delete branch
		if m.currentView == branchView && m.cursor >= 0 && m.cursor < len(m.branches) {
			branch := strings.TrimSpace(strings.TrimPrefix(m.branches[m.cursor], "* "))
			if !strings.HasPrefix(m.branches[m.cursor], "* ") {
				return m, gitDeleteBranch(branch, false)
			}
			m.errorMsg = "Cannot delete current branch"
		}
		return m, nil

	// Merge/Rebase operations
	case "m":
		// Merge branch
		if m.currentView == branchView {
			m.inputMode = mergeInputMode
			m.inputBuffer = ""
			m.inputPrompt = "Merge branch:"
			return m, nil
		}
		return m, nil

	case "R":
		// Rebase
		if m.currentView == branchView {
			m.inputMode = rebaseInputMode
			m.inputBuffer = ""
			m.inputPrompt = "Rebase onto:"
			return m, nil
		}
		return m, nil

	// Cherry-pick
	case "p":
		if m.currentView == logView && m.cursor >= 0 && m.cursor < len(m.commits) {
			return m, gitCherryPick(m.commits[m.cursor].Hash)
		}
		return m, nil

	// Reset operations
	case "x":
		if m.currentView == logView {
			m.inputMode = resetInputMode
			m.inputBuffer = ""
			m.inputPrompt = "Reset mode (soft/mixed/hard):"
			return m, nil
		}
		return m, nil
	}

	return m, nil
}

func (m model) handleInputMode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.inputMode = normalMode
		m.inputBuffer = ""
		return m, nil

	case "ctrl+c":
		m.inputMode = normalMode
		m.inputBuffer = ""
		return m, nil

	case "enter":
		if len(strings.TrimSpace(m.inputBuffer)) > 0 {
			return m.executeInputAction()
		}
		return m, nil

	case "backspace":
		if len(m.inputBuffer) > 0 {
			m.inputBuffer = m.inputBuffer[:len(m.inputBuffer)-1]
		}
		return m, nil

	default:
		if len(msg.String()) == 1 {
			m.inputBuffer += msg.String()
		}
		return m, nil
	}
}

func (m model) executeInputAction() (tea.Model, tea.Cmd) {
	input := strings.TrimSpace(m.inputBuffer)
	m.inputBuffer = ""
	oldMode := m.inputMode
	m.inputMode = normalMode

	switch oldMode {
	case commitInputMode:
		if m.amendMode {
			return m, gitAmendCommit(input)
		}
		return m, doCommit(input)

	case branchInputMode:
		return m, gitCreateBranch(input)

	case tagInputMode:
		return m, gitCreateTag(input, "")

	case rebaseInputMode:
		return m, gitRebase(input)

	case mergeInputMode:
		return m, gitMerge(input)

	case resetInputMode:
		if m.cursor >= 0 && m.cursor < len(m.commits) {
			commitHash := m.commits[m.cursor].Hash
			switch strings.ToLower(input) {
			case "soft":
				return m, gitResetSoft(commitHash)
			case "mixed", "":
				return m, gitResetMixed(commitHash)
			case "hard":
				return m, gitResetHard(commitHash)
			default:
				m.errorMsg = "Invalid reset mode. Use: soft, mixed, or hard"
			}
		}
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

	case stashView:
		if len(m.stashes) > 0 {
			return len(m.stashes) - 1
		}
		return 0

	case tagView:
		if len(m.tags) > 0 {
			return len(m.tags) - 1
		}
		return 0

	case remoteView:
		if len(m.remotes) > 0 {
			return len(m.remotes) - 1
		}
		return 0

	case diffView, helpView:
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
	if m.inputMode != normalMode {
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
	case stashView:
		content = m.renderStashes()
	case tagView:
		content = m.renderTags()
	case remoteView:
		content = m.renderRemotes()
	case helpView:
		content = m.renderHelp()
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
	case stashView:
		currentName = "Stashes"
	case tagView:
		currentName = "Tags"
	case remoteView:
		currentName = "Remotes"
	case helpView:
		currentName = "Help"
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
	switch m.currentView {
	case statusView:
		help = "↑/k ↓/j:move  ⏎/space:stage/unstage  S:stage-all  U:unstage-all  c:commit  C:amend  d:diff  K:discard  P:push  F:pull  f:fetch  Z:stash  ?:help  q:quit"
	case logView:
		help = "↑/k ↓/j:move  p:cherry-pick  x:reset  g:top  G:bottom  1-6:views  r:refresh  ?:help  q:quit"
	case branchView:
		help = "↑/k ↓/j:move  ⏎:checkout  n:new  D:delete  m:merge  R:rebase  1-6:views  r:refresh  ?:help  q:quit"
	case stashView:
		help = "↑/k ↓/j:move  A:apply/pop  1-6:views  r:refresh  ?:help  q:quit"
	case tagView:
		help = "↑/k ↓/j:move  n:new  D:delete  1-6:views  r:refresh  ?:help  q:quit"
	case remoteView:
		help = "↑/k ↓/j:move  1-6:views  r:refresh  ?:help  q:quit"
	case diffView:
		help = "1-6:views  r:refresh  ?:help  q:quit"
	case helpView:
		help = "1-6:views  q:quit"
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

	var title string
	switch m.inputMode {
	case commitInputMode:
		if m.amendMode {
			title = " Amend Commit "
		} else {
			title = " Commit Message "
		}
	case branchInputMode:
		title = " Create Branch "
	case tagInputMode:
		title = " Create Tag "
	case rebaseInputMode:
		title = " Rebase "
	case mergeInputMode:
		title = " Merge "
	case resetInputMode:
		title = " Reset "
	}

	var b strings.Builder
	b.WriteString(titleStyle.Render(title) + "\n\n")
	b.WriteString(promptStyle.Render(m.inputPrompt) + "\n")
	b.WriteString(inputStyle.Render(m.inputBuffer+"_") + "\n\n")
	b.WriteString(helpStyle.Render("⏎:confirm  esc:cancel"))

	return b.String()
}

func (m model) renderStashes() string {
	if len(m.stashes) == 0 {
		return "No stashes found"
	}

	var b strings.Builder
	stashStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("cyan"))
	selectedStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("170")).Bold(true)
	cursorStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("170"))

	for i, stash := range m.stashes {
		cursor := " "
		style := stashStyle

		if i == m.cursor {
			cursor = cursorStyle.Render(">")
			style = selectedStyle
		}

		b.WriteString(fmt.Sprintf("%s %s\n", cursor, style.Render(stash)))
	}

	return b.String()
}

func (m model) renderTags() string {
	if len(m.tags) == 0 {
		return "No tags found"
	}

	var b strings.Builder
	tagStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("226"))
	selectedStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("170")).Bold(true)
	cursorStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("170"))

	for i, tag := range m.tags {
		cursor := " "
		style := tagStyle

		if i == m.cursor {
			cursor = cursorStyle.Render(">")
			style = selectedStyle
		}

		b.WriteString(fmt.Sprintf("%s %s\n", cursor, style.Render(tag)))
	}

	return b.String()
}

func (m model) renderRemotes() string {
	if len(m.remotes) == 0 {
		return "No remotes found"
	}

	var b strings.Builder
	remoteStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("magenta"))
	selectedStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("170")).Bold(true)
	cursorStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("170"))

	for i, remote := range m.remotes {
		cursor := " "
		style := remoteStyle

		if i == m.cursor {
			cursor = cursorStyle.Render(">")
			style = selectedStyle
		}

		b.WriteString(fmt.Sprintf("%s %s\n", cursor, style.Render(remote)))
	}

	return b.String()
}

func (m model) renderHelp() string {
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("170"))
	keyStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("cyan")).Bold(true)
	descStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("252"))

	var b strings.Builder

	b.WriteString(titleStyle.Render("Git-UE Keybindings") + "\n\n")

	sections := []struct {
		title string
		keys  []struct{ key, desc string }
	}{
		{
			"Navigation",
			[]struct{ key, desc string }{
				{"↑/k, ↓/j", "Move cursor up/down"},
				{"g, G", "Jump to top/bottom"},
				{"1-6", "Switch views: Status/Log/Branch/Stash/Tag/Remote"},
				{"?", "Show this help"},
				{"q", "Quit"},
			},
		},
		{
			"Status View",
			[]struct{ key, desc string }{
				{"⏎/Space", "Stage/unstage file"},
				{"S, U", "Stage/unstage all"},
				{"c", "Commit staged changes"},
				{"C", "Amend last commit"},
				{"d", "Show diff of file"},
				{"K", "Discard changes"},
				{"r", "Refresh"},
			},
		},
		{
			"Branch View",
			[]struct{ key, desc string }{
				{"⏎", "Checkout branch"},
				{"n", "Create new branch"},
				{"D", "Delete branch"},
				{"m", "Merge branch"},
				{"R", "Rebase onto branch"},
			},
		},
		{
			"Log View",
			[]struct{ key, desc string }{
				{"p", "Cherry-pick commit"},
				{"x", "Reset to commit (soft/mixed/hard)"},
			},
		},
		{
			"Remote Operations",
			[]struct{ key, desc string }{
				{"P", "Push to remote"},
				{"F", "Pull from remote"},
				{"f", "Fetch from remote"},
			},
		},
		{
			"Stash Operations",
			[]struct{ key, desc string }{
				{"Z", "Stash changes"},
				{"A", "Apply/pop stash (in stash view)"},
			},
		},
	}

	for _, section := range sections {
		b.WriteString(titleStyle.Render(section.title+":") + "\n")
		for _, item := range section.keys {
			b.WriteString(fmt.Sprintf("  %s  %s\n",
				keyStyle.Render(item.key),
				descStyle.Render(item.desc)))
		}
		b.WriteString("\n")
	}

	return b.String()
}
