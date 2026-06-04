package widget

import (
	tea "github.com/charmbracelet/bubbletea"
)

// Model contains the state for the cinematic dashboard widget.
type Model struct {
	bg     *BackgroundWidget
	state  CinematicPayload
	width  int
	height int
}

// NewModel creates a new cinematic dashboard model.
func NewModel() Model {
	return Model{
		bg: NewPlasmaBackground(80, 24),
	}
}

// Init initializes the model.
func (m Model) Init() tea.Cmd {
	return tea.Batch(
		m.bg.Init(),
		startStdinReader(),
	)
}

// Update handles messages.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "q" || msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.bg, _ = m.bg.Update(msg)
	case stateUpdateMsg:
		m.state = CinematicPayload(msg)
		return m, startStdinReader()
	case stdinClosedMsg:
		// Stdin closed, we could show a message or just keep running
		return m, nil
	case stdinErrorMsg:
		// Log error but keep running
		// In a real app, we might want to show this in the UI
		return m, startStdinReader()
	}

	var cmd tea.Cmd
	m.bg, cmd = m.bg.Update(msg)
	return m, cmd
}
