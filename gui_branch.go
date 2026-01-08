//go:build gui
// +build gui

package main

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func (g *GitGUI) buildBranchView() {
	g.branchList = widget.NewList(
		func() int {
			return len(g.branches)
		},
		func() fyne.CanvasObject {
			return container.NewHBox(
				widget.NewIcon(theme.FolderIcon()),
				widget.NewLabel("Template"),
			)
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			if id < len(g.branches) {
				box := obj.(*fyne.Container)
				icon := box.Objects[0].(*widget.Icon)
				label := box.Objects[1].(*widget.Label)

				branch := g.branches[id]
				if strings.HasPrefix(branch, "* ") {
					icon.SetResource(theme.CheckButtonCheckedIcon())
					label.SetText(strings.TrimPrefix(branch, "* "))
					label.TextStyle = fyne.TextStyle{Bold: true}
				} else {
					icon.SetResource(theme.FolderIcon())
					label.SetText(strings.TrimSpace(branch))
					label.TextStyle = fyne.TextStyle{}
				}
			}
		},
	)

	g.branchList.OnSelected = func(id widget.ListItemID) {
		g.selectedBranch = id
	}

	checkoutBtn := widget.NewButtonWithIcon("Checkout", theme.NavigateNextIcon(), func() {
		if g.selectedBranch < 0 || g.selectedBranch >= len(g.branches) {
			return
		}

		branch := strings.TrimSpace(strings.TrimPrefix(g.branches[g.selectedBranch], "* "))
		branch = strings.TrimPrefix(branch, "remotes/origin/")

		dialog.ShowConfirm(
			"Checkout Branch",
			"Switch to branch: "+branch+"?",
			func(confirm bool) {
				if confirm {
					if _, err := runGitCommand("checkout", branch); err != nil {
						g.showError(err)
					} else {
						g.showInfo("Switched to " + branch)
						g.refreshData()
					}
				}
			},
			g.window,
		)
	})

	newBranchBtn := widget.NewButtonWithIcon("New Branch", theme.ContentAddIcon(), func() {
		g.showNewBranchDialog()
	})

	deleteBranchBtn := widget.NewButtonWithIcon("Delete", theme.DeleteIcon(), func() {
		if g.selectedBranch < 0 || g.selectedBranch >= len(g.branches) {
			return
		}

		branch := strings.TrimSpace(strings.TrimPrefix(g.branches[g.selectedBranch], "* "))
		if strings.HasPrefix(g.branches[g.selectedBranch], "* ") {
			dialog.ShowInformation("Cannot Delete", "Cannot delete the current branch", g.window)
			return
		}

		dialog.ShowConfirm(
			"Delete Branch",
			"Delete branch: "+branch+"?",
			func(confirm bool) {
				if confirm {
					if _, err := runGitCommand("branch", "-d", branch); err != nil {
						g.showError(err)
					} else {
						g.showInfo("Deleted " + branch)
						g.refreshData()
					}
				}
			},
			g.window,
		)
	})

	buttons := container.NewHBox(checkoutBtn, newBranchBtn, deleteBranchBtn)
	title := widget.NewLabelWithStyle("Branches", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})

	g.branchView = container.NewBorder(
		container.NewVBox(title, buttons),
		nil, nil, nil,
		g.branchList,
	)
}

func (g *GitGUI) showNewBranchDialog() {
	nameEntry := widget.NewEntry()
	nameEntry.SetPlaceHolder("branch-name")

	dialog.NewCustomConfirm(
		"Create New Branch",
		"Create",
		"Cancel",
		container.NewVBox(
			widget.NewLabel("Enter new branch name:"),
			nameEntry,
		),
		func(create bool) {
			if create && nameEntry.Text != "" {
				if _, err := runGitCommand("checkout", "-b", nameEntry.Text); err != nil {
					g.showError(err)
				} else {
					g.showInfo("Created and switched to " + nameEntry.Text)
					g.refreshData()
				}
			}
		},
		g.window,
	).Show()
}
