//go:build gui
// +build gui

package main

import (
	"os"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func (g *GitGUI) buildRepoSelector() {
	title := widget.NewLabelWithStyle("Select Git Repository", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})

	repoList := []string{}
	var listWidget *widget.List

	listWidget = widget.NewList(
		func() int {
			return len(repoList)
		},
		func() fyne.CanvasObject {
			return container.NewHBox(
				widget.NewIcon(theme.FolderIcon()),
				widget.NewLabel("Template"),
			)
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			if id < len(repoList) {
				box := obj.(*fyne.Container)
				label := box.Objects[1].(*widget.Label)

				path := repoList[id]
				if homeDir, err := os.UserHomeDir(); err == nil {
					if rel, err := filepath.Rel(homeDir, path); err == nil {
						path = "~/" + rel
					}
				}
				label.SetText(path)
			}
		},
	)

	statusLabel := widget.NewLabel("Searching for repositories...")

	// Search for repos
	go func() {
		homeDir, _ := os.UserHomeDir()
		searchPaths := []string{
			homeDir,
			filepath.Join(homeDir, "Documents"),
			filepath.Join(homeDir, "Projects"),
			"C:\\charry",
			"C:\\projects",
			"C:\\dev",
		}

		msg := findReposSync(searchPaths)
		repoList = msg.repos
		listWidget.Refresh()

		if len(repoList) == 0 {
			statusLabel.SetText("No repositories found")
		} else {
			statusLabel.SetText("Select a repository to open")
		}
	}()

	var selectedRepoIdx int = -1
	listWidget.OnSelected = func(id widget.ListItemID) {
		selectedRepoIdx = id
	}

	openBtn := widget.NewButtonWithIcon("Open", theme.FolderOpenIcon(), func() {
		if selectedRepoIdx >= 0 && selectedRepoIdx < len(repoList) {
			selectedRepo := repoList[selectedRepoIdx]
			if err := os.Chdir(selectedRepo); err != nil {
				dialog.ShowError(err, g.window)
			} else {
				g.currentRepo = selectedRepo
				g.buildMainUI()
			}
		}
	})

	browseBtn := widget.NewButton("Browse...", func() {
		dialog.ShowFolderOpen(func(dir fyne.ListableURI, err error) {
			if err != nil || dir == nil {
				return
			}

			path := dir.Path()
			// Check if it's a git repo
			if _, err := os.Stat(filepath.Join(path, ".git")); err == nil {
				if err := os.Chdir(path); err != nil {
					dialog.ShowError(err, g.window)
				} else {
					g.currentRepo = path
					g.buildMainUI()
				}
			} else {
				dialog.ShowInformation("Not a Git Repository", "The selected folder is not a Git repository.", g.window)
			}
		}, g.window)
	})

	buttons := container.NewHBox(openBtn, browseBtn)

	content := container.NewBorder(
		container.NewVBox(title, statusLabel),
		buttons,
		nil, nil,
		listWidget,
	)

	g.window.SetContent(container.NewPadded(content))
}

func findReposSync(searchPaths []string) reposFoundMsg {
	repos := []string{}
	seen := make(map[string]bool)

	for _, searchPath := range searchPaths {
		if _, err := os.Stat(searchPath); os.IsNotExist(err) {
			continue
		}

		filepath.Walk(searchPath, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return nil
			}

			rel, _ := filepath.Rel(searchPath, path)
			if len(filepath.SplitList(rel)) > 4 {
				if info.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}

			if info.IsDir() && info.Name() == ".git" {
				repoPath := filepath.Dir(path)
				if !seen[repoPath] {
					repos = append(repos, repoPath)
					seen[repoPath] = true
				}
				return filepath.SkipDir
			}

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
