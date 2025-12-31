package main

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type GitGUI struct {
	app            fyne.App
	window         fyne.Window
	currentRepo    string
	currentView    string
	
	// Data
	status         *GitStatus
	commits        []Commit
	branches       []string
	
	// UI Components
	statusView     *fyne.Container
	logView        *fyne.Container
	branchView     *fyne.Container
	diffView       *fyne.Container
	
	unstagedList   *widget.List
	stagedList     *widget.List
	commitList     *widget.List
	branchList     *widget.List
	diffText       *widget.Entry
	
	unstagedFiles  []string
	stagedFiles    []string
	
	statusLabel    *widget.Label
	branchLabel    *widget.Label
}

func RunGUI() {
	myApp := app.New()
	myApp.Settings().SetTheme(theme.DarkTheme())
	
	gui := &GitGUI{
		app:         myApp,
		currentView: "status",
	}
	
	gui.window = myApp.NewWindow("Git-UE - Ultra-fast Git UI")
	gui.window.Resize(fyne.NewSize(1200, 800))
	
	// Check if in a git repo
	if checkGitRepo() == nil {
		gui.currentRepo = "."
		gui.buildMainUI()
	} else {
		gui.buildRepoSelector()
	}
	
	gui.window.ShowAndRun()
}

func (g *GitGUI) buildMainUI() {
	// Create toolbar
	toolbar := g.createToolbar()
	
	// Create views
	g.buildStatusView()
	g.buildLogView()
	g.buildBranchView()
	g.buildDiffView()
	
	// Main content container
	content := container.NewStack()
	content.Objects = []fyne.CanvasObject{g.statusView}
	
	// Layout
	mainContent := container.NewBorder(toolbar, nil, nil, nil, content)
	g.window.SetContent(mainContent)
	
	// Initial data load
	g.refreshData()
	
	// Switch to status view
	g.switchView("status")
}

func (g *GitGUI) createToolbar() *fyne.Container {
	statusBtn := widget.NewButton("Status", func() {
		g.switchView("status")
	})
	
	logBtn := widget.NewButton("Log", func() {
		g.switchView("log")
	})
	
	branchBtn := widget.NewButton("Branches", func() {
		g.switchView("branch")
	})
	
	refreshBtn := widget.NewButtonWithIcon("Refresh", theme.ViewRefreshIcon(), func() {
		g.refreshData()
	})
	
	g.statusLabel = widget.NewLabel("Ready")
	g.branchLabel = widget.NewLabel("")
	
	leftButtons := container.NewHBox(statusBtn, logBtn, branchBtn, widget.NewSeparator(), refreshBtn)
	rightLabels := container.NewHBox(g.branchLabel, widget.NewLabel("|"), g.statusLabel)
	
	return container.NewBorder(nil, nil, leftButtons, rightLabels, layout.NewSpacer())
}

func (g *GitGUI) switchView(viewName string) {
	g.currentView = viewName
	
	var content fyne.CanvasObject
	switch viewName {
	case "status":
		content = g.statusView
	case "log":
		content = g.logView
	case "branch":
		content = g.branchView
	case "diff":
		content = g.diffView
	default:
		content = g.statusView
	}
	
	// Update main content
	mainContent := g.window.Content().(*fyne.Container)
	if border, ok := mainContent.Objects[0].(*fyne.Container); ok {
		border.Objects[0] = content
		border.Refresh()
	}
}

func (g *GitGUI) refreshData() {
	g.statusLabel.SetText("Loading...")
	
	// Fetch status
	if status, err := getGitStatus(); err == nil {
		g.status = status
		g.unstagedFiles = status.Unstaged
		g.stagedFiles = status.Staged
		g.branchLabel.SetText(fmt.Sprintf("Branch: %s (↑%d ↓%d)", status.Branch, status.Ahead, status.Behind))
		
		if g.unstagedList != nil {
			g.unstagedList.Refresh()
		}
		if g.stagedList != nil {
			g.stagedList.Refresh()
		}
	}
	
	// Fetch commits
	if commits, err := getGitLog(50); err == nil {
		g.commits = commits
		if g.commitList != nil {
			g.commitList.Refresh()
		}
	}
	
	// Fetch branches
	if branches, err := getGitBranches(); err == nil {
		g.branches = branches
		if g.branchList != nil {
			g.branchList.Refresh()
		}
	}
	
	g.statusLabel.SetText("Ready")
}

func (g *GitGUI) showError(err error) {
	dialog.ShowError(err, g.window)
	g.statusLabel.SetText(fmt.Sprintf("Error: %v", err))
}

func (g *GitGUI) showInfo(message string) {
	dialog.ShowInformation("Success", message, g.window)
	g.statusLabel.SetText(message)
}
