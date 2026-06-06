package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/OnlineChef/pi-subagents-tui/internal/app"
	"github.com/OnlineChef/pi-subagents-tui/internal/payload"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: showcase <scenario>")
		fmt.Fprintln(os.Stderr, "Scenarios: dashboard, mixed, idle, swarm, tree, stress")
		fmt.Fprintln(os.Stderr, "  --list      List all available scenarios")
		os.Exit(1)
	}

	if os.Args[1] == "--list" || os.Args[1] == "-l" {
		for name := range DemoPayloads() {
			fmt.Println(name)
		}
		return
	}

	scenario := os.Args[1]
	payloads := DemoPayloads()
	data, ok := payloads[scenario]
	if !ok {
		names := make([]string, 0, len(payloads))
		for k := range payloads {
			names = append(names, k)
		}
		fmt.Fprintf(os.Stderr, "Unknown scenario %q. Choose from: %s\n", scenario, strings.Join(names, ", "))
		os.Exit(1)
	}

	frame := app.FrameForScenario(scenario)
	m := app.ShowcaseModel(data, 80, 24, frame)
	fmt.Println(m.View())
}

// DemoPayloads returns named showcase scenarios with orchestrator-compatible fields.
func DemoPayloads() map[string]payload.CinematicPayload {
	return map[string]payload.CinematicPayload{
		// ── Dashboard: typical agent workflow ──
		"dashboard": {
			Agents: []payload.AgentInfo{
				{
					ID: "planner-1", Type: "Plan", Name: "Planner",
					Status: "running", Tokens: 1240, Turns: 3, MaxTurns: 8, Progress: 35,
					Activity: "Reviewing implementation plan…",
					ModelName: "claude-sonnet-4-20250514",
					Tags:      []string{"thinking"},
					DurationMs: 12300,
					ToolUses: 7,
				},
				{
					ID: "builder-2", Type: "Explore", Name: "Builder",
					Status: "running", Tokens: 3890, Turns: 5, MaxTurns: 12, Progress: 72,
					Activity: "Applying widget lifecycle fixes",
					ToolUses: 14, DurationMs: 45200,
					ModelName: "claude-sonnet-4-20250514",
					ParentID: "planner-1",
				},
				{
					ID: "verifier-3", Type: "Analysis", Name: "Verifier",
					Status: "completed", Tokens: 512, Turns: 2, MaxTurns: 5, Progress: 100,
					Activity: "All checks passed",
					Duration:  "3.2s", DurationMs: 3200, ToolUses: 3,
					ModelName: "claude-sonnet-4-20250514",
					ParentID: "builder-2",
				},
			},
			ShowActivityStream: true,
			ShowTokenUsage:     true,
			ShowTurnProgress:   true,
		},

		// ── Mixed: all agent statuses visible ──
		"mixed": {
			Agents: []payload.AgentInfo{
				{ID: "scout-a", Type: "Explore", Name: "Scout", Status: "running", Tokens: 890, Turns: 2, MaxTurns: 10, Progress: 18, Activity: "Mapping codebase…", ToolUses: 3, DurationMs: 8100, ModelName: "claude-sonnet-4-20250514"},
				{ID: "fixer-b", Type: "general-purpose", Name: "Fixer", Status: "error", Tokens: 2100, Turns: 4, MaxTurns: 8, Progress: 64, Error: "Build failed: lint errors in 3 files", DurationMs: 32500, ToolUses: 12, ModelName: "claude-sonnet-4-20250514"},
				{ID: "ship-c", Type: "Plan", Name: "Release", Status: "steered", Tokens: 340, Turns: 1, MaxTurns: 5, Progress: 100, Tags: []string{"isolated"}, DurationMs: 5000, ModelName: "claude-sonnet-4-20250514"},
				{ID: "queue-d", Type: "Analysis", Name: "Analyzer", Status: "queued", MaxTurns: 6, ModelName: "claude-sonnet-4-20250514"},
				{ID: "bg-e", Type: "Explore", Name: "Background Scanner", Status: "background", Tokens: 150, Turns: 1, MaxTurns: 20, Progress: 5, Activity: "Scanning dependencies…", DurationMs: 15000, ModelName: "claude-haiku-3-5-20241022", Tags: []string{"background"}},
				{ID: "abort-f", Type: "general-purpose", Name: "Aborted Task", Status: "aborted", Tokens: 890, Turns: 3, MaxTurns: 10, Progress: 30, DurationMs: 22000},
			},
			ShowActivityStream: true,
			ShowTokenUsage:     true,
			ShowTurnProgress:   true,
		},

		// ── Idle: no agents, just plasma ──
		"idle": {
			Agents:             nil,
			ShowActivityStream: true,
			ShowTokenUsage:     true,
			ShowTurnProgress:   true,
		},

		// ── Swarm: many agents (stress test) ──
		"swarm": {
			Agents:            buildSwarmAgents(20),
			ShowActivityStream: false,
			ShowTokenUsage:     true,
			ShowTurnProgress:   true,
		},

		// ── Tree: hierarchical parent-child agent tree ──
		"tree": {
			Agents:            buildTreeAgents(),
			ShowActivityStream: true,
			ShowTokenUsage:     true,
			ShowTurnProgress:   true,
		},

		// ── Stress: maximum agents to test rendering ──
		"stress": {
			Agents:            buildSwarmAgents(50),
			ShowActivityStream: false,
			ShowTokenUsage:     false,
			ShowTurnProgress:   false,
		},
	}
}

func buildSwarmAgents(n int) []payload.AgentInfo {
	statuses := []string{"running", "completed", "queued", "steered", "error", "aborted", "stopped", "background"}
	types := []string{"Explore", "Plan", "Analysis", "general-purpose", "Build"}
	names := []string{"Scout", "Planner", "Analyzer", "Builder", "Verifier", "Fixer", "Searcher", "Patcher",
		"Reviewer", "Tester", "Coder", "Designer", "Debugger", "Optimizer", "Packager", "Deployer",
		"Monitor", "Logger", "Router", "Scanner"}

	agents := make([]payload.AgentInfo, n)
	for i := 0; i < n; i++ {
		agents[i] = payload.AgentInfo{
			ID:         fmt.Sprintf("agent-%03d", i+1),
			Type:        types[i%len(types)],
			Name:        names[i%len(names)],
			Status:      statuses[i%len(statuses)],
			Tokens:      (i + 1) * 150,
			Turns:       (i % 10) + 1,
			MaxTurns:    10 + (i % 5),
			Progress:    (i * 7) % 101,
			DurationMs:  int64(i * 2500),
			ToolUses:    (i % 15) + 1,
			ModelName:   "claude-sonnet-4-20250514",
			Activity:    fmt.Sprintf("Working on task #%d…", i+1),
			GroupID:     fmt.Sprintf("group-%d", (i%3)+1),
		}
		if i%5 == 3 {
			agents[i].Error = fmt.Sprintf("Error in phase %d: timeout", i+1)
		}
		if i%3 == 0 && i > 0 {
			agents[i].ParentID = fmt.Sprintf("agent-%03d", i)
		}
	}
	return agents
}

func buildTreeAgents() []payload.AgentInfo {
	return []payload.AgentInfo{
		{ID: "orchestrator", Type: "Plan", Name: "Orchestrator", Status: "running", Tokens: 5000, Turns: 8, MaxTurns: 20, Progress: 40, Activity: "Coordinating swarm…", DurationMs: 60000, ModelName: "claude-opus-4-20250514", Tags: []string{"root"}},
		{ID: "scout-alpha", Type: "Explore", Name: "Scout Alpha", Status: "completed", Tokens: 2300, Turns: 5, MaxTurns: 5, Progress: 100, Activity: "Codebase mapped", DurationMs: 15000, ModelName: "claude-sonnet-4-20250514", ParentID: "orchestrator", GroupID: "scout-team"},
		{ID: "scout-beta", Type: "Explore", Name: "Scout Beta", Status: "running", Tokens: 1800, Turns: 3, MaxTurns: 5, Progress: 60, Activity: "Mapping dependencies…", DurationMs: 10000, ModelName: "claude-sonnet-4-20250514", ParentID: "orchestrator", GroupID: "scout-team"},
		{ID: "builder-x", Type: "Build", Name: "Builder X", Status: "running", Tokens: 4500, Turns: 6, MaxTurns: 10, Progress: 60, Activity: "Refactoring core module", DurationMs: 30000, ModelName: "claude-opus-4-20250514", ParentID: "scout-alpha", GroupID: "build-team"},
		{ID: "builder-y", Type: "Build", Name: "Builder Y", Status: "queued", MaxTurns: 10, ModelName: "claude-sonnet-4-20250514", ParentID: "scout-alpha", GroupID: "build-team"},
		{ID: "verifier-1", Type: "Analysis", Name: "Verifier", Status: "completed", Tokens: 800, Turns: 3, MaxTurns: 3, Progress: 100, Activity: "All tests pass", DurationMs: 5000, ModelName: "claude-haiku-3-5-20241022", ParentID: "builder-x", GroupID: "build-team"},
		{ID: "deployer", Type: "general-purpose", Name: "Deployer", Status: "steered", Tokens: 400, Turns: 1, MaxTurns: 3, Progress: 100, Activity: "Waiting for approval", DurationMs: 3000, ModelName: "claude-sonnet-4-20250514", ParentID: "verifier-1", Tags: []string{"blocked"}},
		{ID: "researcher", Type: "Explore", Name: "Researcher", Status: "running", Tokens: 3200, Turns: 4, MaxTurns: 8, Progress: 50, Activity: "Searching documentation…", DurationMs: 18000, ModelName: "claude-sonnet-4-20250514", ParentID: "scout-beta"},
		{ID: "error-handler", Type: "Analysis", Name: "Error Handler", Status: "error", Tokens: 600, Turns: 2, MaxTurns: 3, Progress: 66, Error: "API rate limit exceeded - retrying in 10s", DurationMs: 8000, ModelName: "claude-haiku-3-5-20241022", ParentID: "scout-beta"},
		{ID: "background-cleaner", Type: "general-purpose", Name: "Cleaner", Status: "background", Tokens: 100, Turns: 1, MaxTurns: 50, Progress: 2, Activity: "Cleaning temp files…", DurationMs: 2000, ModelName: "claude-haiku-3-5-20241022", Tags: []string{"background", "low-priority"}},
	}
}
