package ui

import (
	"fmt"
	"strings"

	"github.com/OnlineChef/pi-subagents-tui/internal/payload"
	"github.com/OnlineChef/pi-subagents-tui/internal/theme"
)

// RenderAgentCard builds a styled, multi-line card for a single agent.
// Includes: header (ID, type, name), status, progress bar, metrics, activity, error.
func RenderAgentCard(a payload.AgentInfo, s payload.CinematicPayload, t *theme.Theme, cursor bool, width int) string {
	cardStyle := t.Card
	if cursor {
		cardStyle = t.CardFocused
	}

	var parts []string

	// ── Line 1: ID, type, name, status icon ──
	header := t.AgentID.Render("[" + a.ID + "]")
	if a.Type != "" {
		header += " " + t.AgentType.Render(a.Type)
	}
	if a.Name != "" {
		header += " " + t.AgentName.Render(a.Name)
	}
	// Status pill
	statusIcon := theme.StatusIcon(a.Status)
	statusText := statusIcon + " " + a.Status
	header += "  " + t.StatusStyle(a.Status).Render(statusText)
	parts = append(parts, header)

	// ── Line 2: Model, duration, tags ──
	var meta []string
	if a.ModelName != "" {
		meta = append(meta, t.ModelName.Render(a.ModelName))
	}
	dur := a.Duration
	if dur == "" && a.DurationMs > 0 {
		dur = formatDurationMs(a.DurationMs)
	}
	if dur != "" {
		meta = append(meta, t.Duration.Render(dur))
	}
	for _, tag := range a.Tags {
		meta = append(meta, t.Tag.Render("["+tag+"]"))
	}
	if a.ToolUses > 0 {
		meta = append(meta, t.ToolCount.Render(fmt.Sprintf("%d tools", a.ToolUses)))
	}
	if len(meta) > 0 {
		parts = append(parts, "  "+strings.Join(meta, "  "))
	}

	// ── Line 3: Progress bar ──
	if s.ShowTurnProgress && (a.Progress > 0 || a.MaxTurns > 0) {
		progress := a.Progress
		if progress == 0 && a.MaxTurns > 0 && a.Turns > 0 {
			progress = a.Turns * 100 / a.MaxTurns
		}
		if progress > 100 {
			progress = 100
		}

		barWidth := 30
		if width > 0 && width < 80 {
			barWidth = 15
		}
		filled := progress * barWidth / 100
		if filled > barWidth {
			filled = barWidth
		}

		bar := strings.Repeat("█", filled) + strings.Repeat("░", barWidth-filled)
		progLine := t.ProgressBar.Render("▐") + t.ProgressFill.Render(bar) + t.ProgressBar.Render("▌")
		if s.ShowTurnProgress && a.Turns > 0 {
			turnInfo := fmt.Sprintf("%d/%d turns", a.Turns, a.MaxTurns)
			progLine += " " + t.TokenCount.Render(fmt.Sprintf("%d%%", progress)) + "  " + t.TokenCount.Render(turnInfo)
		}
		parts = append(parts, "  "+progLine)
	}

	// ── Line 4: Token count ──
	if s.ShowTokenUsage && a.Tokens > 0 {
		parts = append(parts, "  "+t.TokenCount.Render(fmt.Sprintf("%s tokens", FormatTokens(a.Tokens))))
	}

	// ── Line 5: Activity ──
	if s.ShowActivityStream && a.Activity != "" {
		parts = append(parts, "  "+t.Activity.Render("↳ "+a.Activity))
	}

	// ── Line 6: Error ──
	if a.Error != "" {
		parts = append(parts, "  "+t.ErrorMessage.Render("✗ "+a.Error))
	}

	// ── Line 7: Group/Swarm ──
	if a.GroupID != "" || a.SwarmID != "" {
		var groupParts []string
		if a.GroupID != "" {
			groupParts = append(groupParts, "group:"+a.GroupID)
		}
		if a.SwarmID != "" {
			groupParts = append(groupParts, "swarm:"+a.SwarmID)
		}
		parts = append(parts, "  "+t.GroupLabel.Render(strings.Join(groupParts, " ")))
	}

	content := strings.Join(parts, "\n")
	w := width - 4
	if w > width-2 {
		w = width - 2
	}
	if w < 30 {
		w = 30
	}
	return cardStyle.Width(w).Render(content)
}

// RenderAgentDetail builds an expanded detail view for a single agent.
func RenderAgentDetail(a payload.AgentInfo, t *theme.Theme) string {
	lines := []string{
		t.HeaderText.Render(" Agent Detail: " + a.Name + " "),
		"",
		fmt.Sprintf("  ID:          %s", a.ID),
		fmt.Sprintf("  Type:        %s", a.Type),
		fmt.Sprintf("  Role:        %s", a.Role),
		fmt.Sprintf("  Status:      %s", t.StatusStyle(a.Status).Render(a.Status)),
		fmt.Sprintf("  Description: %s", a.Description),
	}

	if a.ModelName != "" {
		lines = append(lines, fmt.Sprintf("  Model:       %s", a.ModelName))
	}
	if a.DurationMs > 0 {
		lines = append(lines, fmt.Sprintf("  Duration:    %s", formatDurationMs(a.DurationMs)))
	} else if a.Duration != "" {
		lines = append(lines, fmt.Sprintf("  Duration:    %s", a.Duration))
	}
	lines = append(lines,
		fmt.Sprintf("  Tokens:      %d", a.Tokens),
		fmt.Sprintf("  Turns:       %d/%d", a.Turns, a.MaxTurns),
		fmt.Sprintf("  Progress:    %d%%", a.Progress),
		fmt.Sprintf("  Tool Uses:   %d", a.ToolUses),
	)
	if a.Error != "" {
		lines = append(lines, fmt.Sprintf("  Error:       %s", a.Error))
	}
	if a.ParentID != "" {
		lines = append(lines, fmt.Sprintf("  Parent:      %s", a.ParentID))
	}
	if a.GroupID != "" {
		lines = append(lines, fmt.Sprintf("  Group:       %s", a.GroupID))
	}
	if a.SwarmID != "" {
		lines = append(lines, fmt.Sprintf("  Swarm:       %s", a.SwarmID))
	}
	if len(a.Tags) > 0 {
		lines = append(lines, "  Tags:        "+strings.Join(a.Tags, ", "))
	}
	if a.Activity != "" {
		lines = append(lines, "  Activity:    "+a.Activity)
	}

	return t.Header.Render(strings.Join(lines, "\n"))
}

// RenderIdleDashboard renders the idle state with animated ASCII art.
func RenderIdleDashboard(t *theme.Theme, width int) string {
	art := `
    ██████╗ ██╗     ███████╗███╗   ███╗███████╗███╗   ██╗████████╗
    ██╔══██╗██║     ██╔════╝████╗ ████║██╔════╝████╗  ██║╚══██╔══╝
    ██████╔╝██║     █████╗  ██╔████╔██║█████╗  ██╔██╗ ██║   ██║
    ██╔═══╝ ██║     ██╔══╝  ██║╚██╔╝██║██╔══╝  ██║╚██╗██║   ██║
    ██║     ███████╗███████╗██║ ╚═╝ ██║███████╗██║ ╚████║   ██║
    ╚═╝     ╚══════╝╚══════╝╚═╝     ╚═╝╚══════╝╚═╝  ╚═══╝   ╚═╝
`
	msg := t.Title.Render("Waiting for agents...")
	hint := t.Subtitle.Render("The dashboard updates automatically when agents are dispatched.")

	return t.Header.Width(width).Render(art + "\n  " + msg + "\n  " + hint)
}
