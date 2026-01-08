//go:build gui
// +build gui

package main

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func (g *GitGUI) buildLogView() {
	g.commitList = widget.NewList(
		func() int {
			return len(g.commits)
		},
		func() fyne.CanvasObject {
			return container.NewVBox(
				widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
				widget.NewLabel(""),
			)
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			if id < len(g.commits) {
				commit := g.commits[id]
				box := obj.(*fyne.Container)
				hashLabel := box.Objects[0].(*widget.Label)
				detailLabel := box.Objects[1].(*widget.Label)

				hashLabel.SetText(fmt.Sprintf("%s - %s", commit.ShortHash, commit.Message))
				detailLabel.SetText(fmt.Sprintf("by %s, %s", commit.Author, commit.Date))
			}
		},
	)

	g.commitList.OnSelected = func(id widget.ListItemID) {
		if id < len(g.commits) {
			commit := g.commits[id]
			g.showCommitDiff(commit.Hash)
		}
	}

	title := widget.NewLabelWithStyle("Commit History", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})

	g.logView = container.NewBorder(
		container.NewPadded(title),
		nil, nil, nil,
		g.commitList,
	)
}

func (g *GitGUI) showCommitDiff(hash string) {
	if out, err := runGitCommand("show", hash); err == nil {
		g.diffText.SetText(out)
		g.switchView("diff")
	}
}
