package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/OnlineChef/pi-subagents-fork/cinematic-renderer/internal/widget"
)

func main() {
	p := tea.NewProgram(widget.NewModel())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running program: %v\n", err)
		os.Exit(1)
	}
}
