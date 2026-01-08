//go:build gui
// +build gui

package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func (g *GitGUI) buildDiffView() {
	g.diffText = widget.NewMultiLineEntry()
	g.diffText.Wrapping = fyne.TextWrapOff
	g.diffText.Disable()

	backBtn := widget.NewButton("← Back", func() {
		g.switchView("status")
	})

	g.diffView = container.NewBorder(
		backBtn,
		nil, nil, nil,
		container.NewScroll(g.diffText),
	)
}
