package ui

import (
	"fmt"
	"strings"

	"github.com/OnlineChef/pi-subagents-tui/internal/payload"
	"github.com/OnlineChef/pi-subagents-tui/internal/theme"
)

// RenderAgentTree renders a hierarchical view of agents organized by parent-child relationships.
func RenderAgentTree(agents []payload.AgentInfo, s payload.CinematicPayload, t *theme.Theme, cursor int, detailID string, width int) []string {
	tree := payload.BuildAgentTree(agents)
	if tree == nil {
		return nil
	}

	var lines []string
	nodeIdx := 0
	for _, root := range tree {
		lines = append(lines, renderTreeNode(root, s, t, "", &nodeIdx, cursor, detailID, width)...)
	}
	return lines
}

func renderTreeNode(node *payload.AgentNode, s payload.CinematicPayload, t *theme.Theme,
	prefix string, nodeIdx *int, cursor int, detailID string, width int) []string {

	var lines []string

	// Determine tree connectors
	connector := "├──"
	childPrefix := prefix + "│   "
	if node.IsLast && node.Depth > 0 {
		connector = "└──"
		childPrefix = prefix + "    "
	}
	if node.Depth == 0 {
		connector = ""
		childPrefix = ""
	}

	// Build the agent line
	line := t.TreeBranch.Render(prefix + connector)
	statusIcon := theme.StatusIcon(node.Agent.Status)
	statusText := t.StatusStyle(node.Agent.Status).Render(statusIcon + " " + node.Agent.Status)

	agentLine := t.AgentID.Render("["+node.Agent.ID+"]") +
		" " + t.AgentName.Render(node.Agent.Name) +
		"  " + statusText

	if s.ShowTokenUsage && node.Agent.Tokens > 0 {
		agentLine += " " + t.TokenCount.Render(fmt.Sprintf("(%s)", FormatTokens(node.Agent.Tokens)))
	}
	if node.Agent.DurationMs > 0 {
		agentLine += " " + t.Duration.Render(formatDurationMs(node.Agent.DurationMs))
	} else if node.Agent.Duration != "" {
		agentLine += " " + t.Duration.Render(node.Agent.Duration)
	}

	fullLine := line + " " + agentLine
	if *nodeIdx == cursor {
		fullLine = "▶" + fullLine[1:]
	}
	lines = append(lines, fullLine)
	if node.Agent.ID == detailID {
		lines = append(lines, renderDetailLine(node, t, prefix+childPrefix)...)
	}
	*nodeIdx++

	// Render children
	for _, child := range node.Children {
		lines = append(lines, renderTreeNode(child, s, t, childPrefix, nodeIdx, cursor, detailID, width)...)
	}

	return lines
}

func renderDetailLine(node *payload.AgentNode, t *theme.Theme, prefix string) []string {
	var lines []string
	if node.Agent.ModelName != "" {
		lines = append(lines, prefix+t.ModelName.Render("  model: "+node.Agent.ModelName))
	}
	if node.Agent.Activity != "" {
		lines = append(lines, prefix+t.Activity.Render("  ↳ "+node.Agent.Activity))
	}
	if node.Agent.Error != "" {
		lines = append(lines, prefix+t.ErrorMessage.Render("  ✗ "+node.Agent.Error))
	}
	if node.Agent.GroupID != "" || node.Agent.SwarmID != "" {
		var parts []string
		if node.Agent.GroupID != "" {
			parts = append(parts, "group:"+node.Agent.GroupID)
		}
		if node.Agent.SwarmID != "" {
			parts = append(parts, "swarm:"+node.Agent.SwarmID)
		}
		lines = append(lines, prefix+t.GroupLabel.Render("  "+strings.Join(parts, " ")))
	}
	return lines
}

// RenderAgentCompact builds a compact single-line representation for dense views.
func RenderAgentCompact(a payload.AgentInfo, t *theme.Theme, cursor bool) string {
	style := t.CardCompact
	icon := theme.StatusIcon(a.Status)
	statusStyled := t.StatusStyle(a.Status).Render(icon + " " + a.Status)

	line := fmt.Sprintf("%s %s %s %s",
		t.AgentID.Render("["+a.ID+"]"),
		t.AgentName.Render(a.Name),
		statusStyled,
		t.TokenCount.Render(fmt.Sprintf("%s tok", FormatTokens(a.Tokens))),
	)

	if cursor {
		line = "▶" + line[1:]
	}

	return style.Render(line)
}
