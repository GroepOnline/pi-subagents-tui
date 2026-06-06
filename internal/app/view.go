package app

import (
	"strings"

	"github.com/OnlineChef/pi-subagents-tui/internal/payload"
	"github.com/OnlineChef/pi-subagents-tui/internal/ui"
)

// renderDashboard produces the full foreground content (title, header, agents, footer).
func (m Model) renderDashboard() string {
	var parts []string
	t := m.Theme

	// ── Title ──
	title := "Pi Cinematic Dashboard"
	if len(m.State.Agents) > 0 {
		title += " — " + itoa(len(m.State.Agents)) + " Agents"
	}
	parts = append(parts, "", "  "+t.Title.Render(title), "")

	// ── Summary Header ──
	if len(m.State.Agents) > 0 {
		header := ui.RenderHeader(m.Stats, t, m.Width)
		if header != "" {
			parts = append(parts, header, "")
		}
	} else {
		idle := ui.RenderIdleDashboard(t, m.Width)
		parts = append(parts, idle)
	}

	// ── Agent List ──
	if len(m.State.Agents) > 0 {
		sorted := m.sortedAgents()

		switch m.LayoutMode {
		case LayoutCompact:
			for i, a := range sorted {
				isCursor := i == m.Cursor
				line := ui.RenderAgentCompact(a, t, isCursor)
				parts = append(parts, line)
			}
		case LayoutTree:
			// Always show tree view in tree mode
			treeLines := ui.RenderAgentTree(sorted, m.State, t, m.Cursor, m.DetailID, m.Width)
			parts = append(parts, treeLines...)
		default: // LayoutCard
			// Check if we have hierarchical data
			hasHierarchy := false
			for _, a := range sorted {
				if a.ParentID != "" {
					hasHierarchy = true
					break
				}
			}

			if hasHierarchy {
				treeLines := ui.RenderAgentTree(sorted, m.State, t, m.Cursor, m.DetailID, m.Width)
				parts = append(parts, treeLines...)
			} else {
				for i, a := range sorted {
					isCursor := i == m.Cursor
					card := ui.RenderAgentCard(a, m.State, t, isCursor, m.Width)
					parts = append(parts, card, "")
				}
			}
		}
	}

	// ── Detail Pane ──
	if m.ShowDetail && m.DetailID != "" {
		for _, a := range m.State.Agents {
			if a.ID == m.DetailID {
				detail := ui.RenderAgentDetail(a, t)
				parts = append(parts, "", detail)
				break
			}
		}
	}

	// ── Help Overlay ──
	if m.HelpVisible {
		help := ui.RenderHelpOverlay(t)
		parts = append(parts, "", help)
	}

	// ── Footer ──
	footer := ui.RenderFooter(t, m.SortMode.String(), m.LayoutMode.String(), m.Width)
	parts = append(parts, "", footer)

	return strings.Join(parts, "\n")
}

// itoa converts int to string without strconv import.
func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	neg := false
	if i < 0 {
		neg = true
		i = -i
	}
	var buf [20]byte
	pos := len(buf)
	for i > 0 {
		pos--
		buf[pos] = byte('0' + i%10)
		i /= 10
	}
	if neg {
		pos--
		buf[pos] = '-'
	}
	return string(buf[pos:])
}

// ShowcaseModel builds a static model for renders (docs, CI, screenshots).
func ShowcaseModel(data payload.CinematicPayload, width, height, frame int) Model {
	m := New(nil)
	m.Width = width
	m.Height = height
	m.BG.Width = width
	m.BG.Height = height
	m.BG.Frame = frame
	m.State = data
	m.Stats = payload.ComputeStats(data.Agents)
	return m
}

// FrameForScenario picks distinct plasma frames per scenario.
func FrameForScenario(scenario string) int {
	switch scenario {
	case "mixed":
		return 120
	case "idle":
		return 12
	case "swarm":
		return 200
	case "tree":
		return 75
	default:
		return 48
	}
}
