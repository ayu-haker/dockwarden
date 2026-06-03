package main

import (
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/opencode/dockwarden/cmd"
	"github.com/opencode/dockwarden/tui"
)

func main() {
	if len(os.Args) > 1 {
		cmd.Execute()
		return
	}

	p := tea.NewProgram(tui.InitialModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		os.Exit(1)
	}
}
