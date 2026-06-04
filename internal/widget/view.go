package widget

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFFFFF"))

	agentIDStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#00FFFF")).
			Bold(true)

	statusRunningStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#00FF00")).
				Bold(true)

	statusCompletedStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#00FF00")).
				Bold(true)

	statusFailedStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FF4444")).
				Bold(true)

	tokenStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#AAAAAA"))

	progressStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFF00"))

	activityStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#CCCCCC")).
			Italic(true)
)

// View renders the cinematic dashboard.
func (m Model) View() string {
	state := m.state

	bgView := m.bg.View()

	var lines []string
	title := "Pi Cinematic TUI Dashboard"
	if len(state.Agents) > 0 {
		title += " - " + Itoa(len(state.Agents)) + " Active Agents"
	}
	lines = append(lines, "\n\n  "+titleStyle.Render(title))

	for _, a := range state.Agents {
		header := "  [ " + agentIDStyle.Render(a.ID) + " ] " + a.Role + " - "
		switch a.Status {
		case "running":
			header += statusRunningStyle.Render(a.Status)
		case "completed":
			header += statusCompletedStyle.Render(a.Status)
		case "failed":
			header += statusFailedStyle.Render(a.Status)
		default:
			header += a.Status
		}

		line := header

		if state.ShowTokenUsage && a.Tokens > 0 {
			line += " " + tokenStyle.Render("("+Itoa(a.Tokens)+" tokens)")
		}

		if state.ShowTurnProgress && a.Progress > 0 {
			line += " " + progressStyle.Render("["+Itoa(a.Progress)+"%]")
		}

		if state.ShowActivityStream && a.Activity != "" {
			line += "\n    " + activityStyle.Render("\u21b3 "+a.Activity)
		}

		lines = append(lines, line)
	}

	width := m.width
	height := m.height
	if width <= 0 {
		width = m.bg.width
	}
	if height <= 0 {
		height = m.bg.height
	}
	if width <= 0 {
		width = 80
	}
	if height <= 0 {
		height = 24
	}

	return overlayForeground(bgView, strings.Join(lines, "\n"), width, height)
}
