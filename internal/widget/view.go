package widget

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(lipgloss.Color("#1A1A2E")).
			Padding(0, 1)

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
		title += " - " + itoa(len(state.Agents)) + " Active Agents"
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
			line += " " + tokenStyle.Render("("+itoa(a.Tokens)+" tokens)")
		}

		if state.ShowTurnProgress && a.Progress > 0 {
			line += " " + progressStyle.Render("["+itoa(a.Progress)+"%]")
		}

		if state.ShowActivityStream && a.Activity != "" {
			line += "\n    " + activityStyle.Render("\u21b3 "+a.Activity)
		}

		lines = append(lines, line)
	}

	return bgView + strings.Join(lines, "")
}
