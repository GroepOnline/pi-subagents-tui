package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/OnlineChef/pi-subagents-tui/internal/app"
)

func main() {
	isSidecar := false
	for _, arg := range os.Args[1:] {
		if arg == "--sidecar" {
			isSidecar = true
			break
		}
	}

	progOpts := []tea.ProgramOption{
		tea.WithOutput(os.Stdout),
	}

	if isSidecar {
		progOpts = append(progOpts, tea.WithInput(nil))
		fmt.Fprintf(os.Stderr, "[sidecar] cinematic-tui started (sidecar mode)\n")
	} else {
		progOpts = append(progOpts, tea.WithAltScreen())
	}

	p := tea.NewProgram(app.New(nil), progOpts...)

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "[sidecar] Fatal error: %v\n", err)
		os.Exit(1)
	}

	if isSidecar {
		fmt.Fprintf(os.Stderr, "[sidecar] cinematic-tui exiting\n")
	}
}
