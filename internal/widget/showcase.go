package widget

// ShowcaseModel builds a model for static rendering (docs, CI, showcase captures).
func ShowcaseModel(payload CinematicPayload, width, height, frame int) Model {
	m := NewModel()
	m.width = width
	m.height = height
	m.bg.width = width
	m.bg.height = height
	m.bg.frame = frame
	m.state = payload
	return m
}

// FrameForScenario picks distinct plasma frames so showcase PNGs differ visually.
func FrameForScenario(scenario string) int {
	switch scenario {
	case "mixed":
		return 120
	case "idle":
		return 12
	default:
		return 48
	}
}

// DemoPayloads returns named showcase scenarios.
func DemoPayloads() map[string]CinematicPayload {
	return map[string]CinematicPayload{
		"dashboard": {
			Agents: []AgentInfo{
				{
					ID: "planner-1", Role: "planner", Name: "Planner",
					Status: "running", Tokens: 1240, Progress: 35,
					Activity: "Reviewing implementation plan…",
				},
				{
					ID: "builder-2", Role: "builder", Name: "Builder",
					Status: "running", Tokens: 3890, Progress: 72,
					Activity: "Applying widget lifecycle fixes",
				},
				{
					ID: "verifier-3", Role: "verifier", Name: "Verifier",
					Status: "completed", Tokens: 512, Progress: 100,
					Activity: "All checks passed",
				},
			},
			ShowActivityStream: true,
			ShowTokenUsage:     true,
			ShowTurnProgress:   true,
		},
		"mixed": {
			Agents: []AgentInfo{
				{ID: "scout-a", Role: "explorer", Name: "Scout", Status: "running", Tokens: 890, Progress: 18, Activity: "Mapping codebase…"},
				{ID: "fixer-b", Role: "debugger", Name: "Fixer", Status: "failed", Tokens: 2100, Progress: 64, Activity: "Build failed: lint errors"},
				{ID: "ship-c", Role: "release", Name: "Release", Status: "completed", Tokens: 340, Progress: 100},
			},
			ShowActivityStream: true,
			ShowTokenUsage:     true,
			ShowTurnProgress:   true,
		},
		"idle": {
			Agents:             nil,
			ShowActivityStream: true,
			ShowTokenUsage:     true,
			ShowTurnProgress:   true,
		},
	}
}