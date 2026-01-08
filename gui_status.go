//go:build gui
// +build gui

package main

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func (g *GitGUI) buildStatusView() {
	// Unstaged files section
	unstagedLabel := widget.NewLabelWithStyle("Unstaged Changes", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})

	g.unstagedList = widget.NewList(
		func() int {
			return len(g.unstagedFiles)
		},
		func() fyne.CanvasObject {
			return container.NewHBox(
				widget.NewIcon(theme.DocumentIcon()),
				widget.NewLabel("Template"),
			)
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			if id < len(g.unstagedFiles) {
				box := obj.(*fyne.Container)
				label := box.Objects[1].(*widget.Label)
				label.SetText(g.unstagedFiles[id])
			}
		},
	)

	g.unstagedList.OnSelected = func(id widget.ListItemID) {
		g.selectedUnstaged = id
		if id < len(g.unstagedFiles) {
			g.showFileDiff(g.unstagedFiles[id], false)
		}
	}

	stageBtn := widget.NewButtonWithIcon("Stage", theme.MediaPlayIcon(), func() {
		if g.selectedUnstaged < 0 || g.selectedUnstaged >= len(g.unstagedFiles) {
			return
		}
		file := g.unstagedFiles[g.selectedUnstaged]
		if _, err := runGitCommand("add", file); err != nil {
			g.showError(err)
		} else {
			g.refreshData()
		}
	})

	stageAllBtn := widget.NewButton("Stage All", func() {
		if _, err := runGitCommand("add", "-A"); err != nil {
			g.showError(err)
		} else {
			g.showInfo("All changes staged")
			g.refreshData()
		}
	})

	unstagedButtons := container.NewHBox(stageBtn, stageAllBtn)
	unstagedSection := container.NewBorder(
		container.NewVBox(unstagedLabel, unstagedButtons),
		nil, nil, nil,
		g.unstagedList,
	)

	// Staged files section
	stagedLabel := widget.NewLabelWithStyle("Staged Changes", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})

	g.stagedList = widget.NewList(
		func() int {
			return len(g.stagedFiles)
		},
		func() fyne.CanvasObject {
			return container.NewHBox(
				widget.NewIcon(theme.ConfirmIcon()),
				widget.NewLabel("Template"),
			)
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			if id < len(g.stagedFiles) {
				box := obj.(*fyne.Container)
				label := box.Objects[1].(*widget.Label)
				label.SetText(g.stagedFiles[id])
			}
		},
	)

	g.stagedList.OnSelected = func(id widget.ListItemID) {
		g.selectedStaged = id
		if id < len(g.stagedFiles) {
			g.showFileDiff(g.stagedFiles[id], true)
		}
	}

	unstageBtn := widget.NewButtonWithIcon("Unstage", theme.MediaPauseIcon(), func() {
		if g.selectedStaged < 0 || g.selectedStaged >= len(g.stagedFiles) {
			return
		}
		file := g.stagedFiles[g.selectedStaged]
		if _, err := runGitCommand("reset", "HEAD", file); err != nil {
			g.showError(err)
		} else {
			g.refreshData()
		}
	})

	unstageAllBtn := widget.NewButton("Unstage All", func() {
		if _, err := runGitCommand("reset", "HEAD"); err != nil {
			g.showError(err)
		} else {
			g.showInfo("All changes unstaged")
			g.refreshData()
		}
	})

	commitBtn := widget.NewButtonWithIcon("Commit", theme.MailSendIcon(), func() {
		g.showCommitDialog()
	})

	stagedButtons := container.NewHBox(unstageBtn, unstageAllBtn, widget.NewSeparator(), commitBtn)
	stagedSection := container.NewBorder(
		container.NewVBox(stagedLabel, stagedButtons),
		nil, nil, nil,
		g.stagedList,
	)

	// Split view
	split := container.NewHSplit(unstagedSection, stagedSection)
	split.Offset = 0.5

	g.statusView = container.NewPadded(split)
}

func (g *GitGUI) showCommitDialog() {
	if len(g.stagedFiles) == 0 {
		dialog.ShowInformation("No Staged Changes", "Stage some changes before committing.", g.window)
		return
	}

	messageEntry := widget.NewMultiLineEntry()
	messageEntry.SetPlaceHolder("Enter commit message...")
	messageEntry.Resize(fyne.NewSize(500, 100))

	commitDialog := dialog.NewCustomConfirm(
		"Commit Changes",
		"Commit",
		"Cancel",
		container.NewVBox(
			widget.NewLabel(fmt.Sprintf("Committing %d file(s)", len(g.stagedFiles))),
			messageEntry,
		),
		func(commit bool) {
			if commit && messageEntry.Text != "" {
				if _, err := runGitCommand("commit", "-m", messageEntry.Text); err != nil {
					g.showError(err)
				} else {
					g.showInfo("Committed successfully")
					g.refreshData()
				}
			}
		},
		g.window,
	)

	commitDialog.Resize(fyne.NewSize(600, 300))
	commitDialog.Show()
}

func (g *GitGUI) showFileDiff(file string, staged bool) {
	args := []string{"diff"}
	if staged {
		args = append(args, "--cached")
	}
	args = append(args, file)

	if out, err := runGitCommand(args...); err == nil {
		g.diffText.SetText(out)
		g.switchView("diff")
	}
}
