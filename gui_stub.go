//go:build !gui
// +build !gui

package main

import "fmt"

// RunGUI is a stub function for TUI-only builds
func RunGUI() {
	fmt.Println("GUI mode is not available in this build.")
	fmt.Println("To use GUI mode, rebuild with: go build -tags gui")
	fmt.Println("Using TUI mode instead...")
	runCLI()
}
