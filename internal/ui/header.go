// Package ui provides the visual rendering components for the cinematic dashboard.
package ui

import (
	"fmt"
	"strings"

	"github.com/OnlineChef/pi-subagents-tui/internal/payload"
	"github.com/OnlineChef/pi-subagents-tui/internal/theme"
)

// RenderHeader builds the summary statistics header bar.
func RenderHeader(stats payload.SummaryStats, t *theme.Theme, width int) string {
	if width < 40 {
		return ""
	}

	// Build stat blocks
	blocks := []string{
		fmt.Sprintf("Agents: %d", stats.TotalAgents),
		fmt.Sprintf("Active: %d", stats.ActiveAgents),
		fmt.Sprintf("Done: %d", stats.CompletedCount),
	}

	if stats.FailedCount > 0 {
		blocks = append(blocks, fmt.Sprintf("Failed: %d", stats.FailedCount))
	}
	if stats.TotalTokens > 0 {
		blocks = append(blocks, fmt.Sprintf("Tokens: %s", FormatTokens(stats.TotalTokens)))
	}
	if stats.SuccessRate > 0 {
		blocks = append(blocks, fmt.Sprintf("Success: %.0f%%", stats.SuccessRate))
	}
	if stats.TotalDurationMs > 0 {
		blocks = append(blocks, fmt.Sprintf("Time: %s", formatDurationMs(stats.TotalDurationMs)))
	}

	statsLine := strings.Join(blocks, " │ ")
	padded := t.Header.Width(width - 4).Render(statsLine)
	return padded
}

// FormatTokens formats a token count into human-readable form.
func FormatTokens(tokens int) string {
	if tokens < 1000 {
		return fmt.Sprintf("%d", tokens)
	}
	if tokens < 1000000 {
		return fmt.Sprintf("%.1fk", float64(tokens)/1000.0)
	}
	return fmt.Sprintf("%.1fM", float64(tokens)/1000000.0)
}

// formatDurationMs formats milliseconds into a short string.
func formatDurationMs(ms int64) string {
	if ms < 1000 {
		return fmt.Sprintf("%dms", ms)
	}
	sec := float64(ms) / 1000.0
	if sec < 60 {
		return fmt.Sprintf("%.1fs", sec)
	}
	min := int(sec / 60)
	remain := int(sec) % 60
	return fmt.Sprintf("%dm%ds", min, remain)
}

// RenderFooter builds the keyboard help footer bar with the active theme name.
func RenderFooter(t *theme.Theme, sortMode string, layoutMode string, width int) string {
	themeBadge := t.FilterBadge.Render(" " + t.Palette.Name + " ")
	keys := []string{
		"↑↓ navigate",
		"/ search",
		"s sort:" + sortMode,
		"T theme",
		"M plasma",
		"± speed",
		"layout:" + layoutMode,
		"A anim",
		"h help",
		"q quit",
	}
	line := themeBadge + " " + strings.Join(keys, " │ ")
	if width > 0 {
		return t.Footer.Width(width).Render(line)
	}
	return t.Footer.Render(line)
}

// RenderHelpOverlay builds a help popup.
func RenderHelpOverlay(t *theme.Theme) string {
	lines := []string{
		t.HeaderText.Render(" Keyboard Shortcuts "),
		"",
		"  ↑/↓ or j/k   Navigate agent list",
		"  /             Search/filter agents",
		"  s             Cycle sort mode (id/status/tokens/duration/progress)",
		"  P             Cycle layout (card/tree/compact)",
		"  C             Toggle compact mode",
		"  M             Cycle plasma mode (cyber/fire/aurora/ocean/grayscale/theme)",
		"  +/-           Adjust plasma speed (slow/normal/fast)",
		"  A             Toggle background animation",
		"  Enter/Space   Toggle agent detail view",
		"  h/?           Toggle this help",
		"  Esc           Clear search / close detail",
		"  T             Cycle theme (cyberpunk/synthwave/monokai/solarized/grayscale)",
		"  q/Ctrl+c      Quit cinematic dashboard",
	}
	return t.Header.Render(strings.Join(lines, "\n"))
}
