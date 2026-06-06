package ui

import (
	"strings"
	"testing"

	"github.com/OnlineChef/pi-subagents-tui/internal/payload"
	"github.com/OnlineChef/pi-subagents-tui/internal/theme"
)

// ---------------------------------------------------------------------------
// Test helpers
// ---------------------------------------------------------------------------

// allThemes returns all 4 builtin themes for cross-theme testing.
func allThemes() []*theme.Theme {
	return theme.BuiltinThemes
}

// fullAgent returns an AgentInfo with all fields populated.
func fullAgent() payload.AgentInfo {
	return payload.AgentInfo{
		ID:          "agent-1",
		Type:        "Explore",
		Role:        "explorer",
		Name:        "Explorer",
		Description: "Explores the codebase",
		Status:      "running",
		Tokens:      1234,
		Turns:       4,
		MaxTurns:    10,
		Progress:    40,
		Activity:    "Mapping dependencies...",
		Duration:    "",
		DurationMs:  8400,
		ToolUses:    7,
		Error:       "",
		ParentID:    "planner-1",
		ModelName:   "claude-sonnet-4-20250514",
		Tags:        []string{"thinking", "isolated"},
		GroupID:     "research-group",
		SwarmID:     "swarm-1",
	}
}

// minimalAgent returns an AgentInfo with only required fields.
func minimalAgent() payload.AgentInfo {
	return payload.AgentInfo{
		ID:     "min-1",
		Name:   "Minimal",
		Status: "queued",
	}
}

// agentWithError returns an AgentInfo with error status.
func agentWithError() payload.AgentInfo {
	return payload.AgentInfo{
		ID:     "err-1",
		Name:   "Failed Agent",
		Status: "error",
		Error:  "Build failed: lint errors",
		Tokens: 500,
	}
}

// defaultPayload returns a CinematicPayload with all display flags enabled.
func defaultPayload() payload.CinematicPayload {
	return payload.CinematicPayload{
		ShowActivityStream: true,
		ShowTokenUsage:     true,
		ShowTurnProgress:   true,
	}
}

// noFlagsPayload returns a CinematicPayload with all display flags disabled.
func noFlagsPayload() payload.CinematicPayload {
	return payload.CinematicPayload{}
}

// assertNotEmpty fails if s is empty.
func assertNotEmpty(t *testing.T, s string, label string) {
	t.Helper()
	if s == "" {
		t.Errorf("%s returned empty string", label)
	}
}

// assertContains fails if s does not contain substr.
func assertContains(t *testing.T, s, substr, label string) {
	t.Helper()
	if !strings.Contains(s, substr) {
		t.Errorf("%s = %q, want to contain %q", label, s, substr)
	}
}

// assertNotContains fails if s contains substr.
func assertNotContains(t *testing.T, s, substr, label string) {
	t.Helper()
	if strings.Contains(s, substr) {
		t.Errorf("%s = %q, should not contain %q", label, s, substr)
	}
}

// ---------------------------------------------------------------------------
// RenderAgentCard tests
// ---------------------------------------------------------------------------

func TestRenderAgentCard_FullAgent(t *testing.T) {
	a := fullAgent()
	s := defaultPayload()

	for _, th := range allThemes() {
		result := RenderAgentCard(a, s, th, false, 80)
		assertNotEmpty(t, result, th.Palette.Name+" RenderAgentCard(full)")
		assertContains(t, result, a.ID, th.Palette.Name+" card should contain agent ID")
		assertContains(t, result, a.Name, th.Palette.Name+" card should contain agent name")
		assertContains(t, result, a.Type, th.Palette.Name+" card should contain agent type")
		assertContains(t, result, a.Status, th.Palette.Name+" card should contain status")
		assertContains(t, result, a.Activity, th.Palette.Name+" card should contain activity")
		assertContains(t, result, a.ModelName, th.Palette.Name+" card should contain model name")
	}
}

func TestRenderAgentCard_MinimalAgent(t *testing.T) {
	a := minimalAgent()
	s := defaultPayload()

	for _, th := range allThemes() {
		result := RenderAgentCard(a, s, th, false, 80)
		assertNotEmpty(t, result, th.Palette.Name+" RenderAgentCard(minimal)")
		assertContains(t, result, a.ID, th.Palette.Name+" minimal card should contain agent ID")
		assertContains(t, result, a.Status, th.Palette.Name+" minimal card should contain status")
	}
}

func TestRenderAgentCard_CursorFocused(t *testing.T) {
	a := fullAgent()
	s := defaultPayload()
	th := theme.Default

	unfocused := RenderAgentCard(a, s, th, false, 80)
	focused := RenderAgentCard(a, s, th, true, 80)

	assertNotEmpty(t, unfocused, "RenderAgentCard(unfocused)")
	assertNotEmpty(t, focused, "RenderAgentCard(focused)")

	// Both should contain the same content regardless of focus state
	assertContains(t, unfocused, a.ID, "unfocused card should contain agent ID")
	assertContains(t, focused, a.ID, "focused card should contain agent ID")
}

func TestRenderAgentCard_ErrorStatus(t *testing.T) {
	a := agentWithError()
	s := defaultPayload()

	for _, th := range allThemes() {
		result := RenderAgentCard(a, s, th, false, 80)
		assertNotEmpty(t, result, th.Palette.Name+" RenderAgentCard(error)")
		assertContains(t, result, "error", th.Palette.Name+" should contain error status")
		assertContains(t, result, a.Error, th.Palette.Name+" should contain error message")
	}
}

func TestRenderAgentCard_NoDisplayFlags(t *testing.T) {
	a := fullAgent()
	s := noFlagsPayload()

	for _, th := range allThemes() {
		result := RenderAgentCard(a, s, th, false, 80)
		assertNotEmpty(t, result, th.Palette.Name+" RenderAgentCard(no flags)")

		// Activity should not appear when flag is off
		if a.Activity != "" {
			assertNotContains(t, result, a.Activity, th.Palette.Name+" card should not contain activity when flag off")
		}
	}
}

func TestRenderAgentCard_Tags(t *testing.T) {
	a := fullAgent()
	s := defaultPayload()

	for _, th := range allThemes() {
		result := RenderAgentCard(a, s, th, false, 80)
		assertContains(t, result, "thinking", th.Palette.Name+" card should contain tag")
		assertContains(t, result, "isolated", th.Palette.Name+" card should contain tag")
	}
}

func TestRenderAgentCard_ToolUses(t *testing.T) {
	a := fullAgent()
	s := defaultPayload()

	for _, th := range allThemes() {
		result := RenderAgentCard(a, s, th, false, 80)
		assertContains(t, result, "7 tools", th.Palette.Name+" card should show tool count")
	}
}

func TestRenderAgentCard_ProgressBar(t *testing.T) {
	a := fullAgent()
	s := defaultPayload()

	for _, th := range allThemes() {
		result := RenderAgentCard(a, s, th, false, 80)
		assertContains(t, result, "40%", th.Palette.Name+" card should show progress percentage")
		assertContains(t, result, "4/10 turns", th.Palette.Name+" card should show turn progress")
	}
}

func TestRenderAgentCard_GroupSwarm(t *testing.T) {
	a := fullAgent()
	s := defaultPayload()

	for _, th := range allThemes() {
		result := RenderAgentCard(a, s, th, false, 80)
		assertContains(t, result, "group:research-group", th.Palette.Name+" card should show group")
		assertContains(t, result, "swarm:swarm-1", th.Palette.Name+" card should show swarm")
	}
}

func TestRenderAgentCard_DurationMs(t *testing.T) {
	a := fullAgent() // DurationMs: 8400
	s := defaultPayload()

	for _, th := range allThemes() {
		result := RenderAgentCard(a, s, th, false, 80)
		// 8400ms = 8.4s
		assertContains(t, result, "8.4s", th.Palette.Name+" card should show formatted duration")
	}
}

func TestRenderAgentCard_NarrowWidth(t *testing.T) {
	a := fullAgent()
	s := defaultPayload()
	th := theme.Default

	result := RenderAgentCard(a, s, th, false, 40)
	assertNotEmpty(t, result, "RenderAgentCard(narrow)")
}

// ---------------------------------------------------------------------------
// RenderAgentTree tests
// ---------------------------------------------------------------------------

func TestRenderAgentTree_SingleRoot(t *testing.T) {
	agents := []payload.AgentInfo{
		{ID: "root-1", Name: "Root", Status: "running", Tokens: 100},
	}
	s := defaultPayload()

	for _, th := range allThemes() {
		lines := RenderAgentTree(agents, s, th, 0, "", 80)
		if len(lines) == 0 {
			t.Errorf("%s: RenderAgentTree returned empty lines", th.Palette.Name)
		}
		assertContains(t, lines[0], "root-1", th.Palette.Name+" tree should show root agent")
		assertContains(t, lines[0], "Root", th.Palette.Name+" tree should show agent name")
	}
}

func TestRenderAgentTree_ParentChild(t *testing.T) {
	agents := []payload.AgentInfo{
		{ID: "planner", Name: "Planner", Status: "running", Tokens: 500},
		{ID: "builder", Name: "Builder", Status: "running", Tokens: 300, ParentID: "planner"},
		{ID: "verifier", Name: "Verifier", Status: "queued", Tokens: 50, ParentID: "planner"},
	}
	s := defaultPayload()

	for _, th := range allThemes() {
		lines := RenderAgentTree(agents, s, th, -1, "", 80)
		if len(lines) < 3 {
			t.Errorf("%s: RenderAgentTree(parent-child) got %d lines, want at least 3", th.Palette.Name, len(lines))
		}
		// First line should be root
		assertContains(t, lines[0], "planner", th.Palette.Name+" tree should show root")
		// Children should appear after root
		allText := strings.Join(lines, "\n")
		assertContains(t, allText, "builder", th.Palette.Name+" tree should show child")
		assertContains(t, allText, "verifier", th.Palette.Name+" tree should show child")
	}
}

func TestRenderAgentTree_MultipleRoots(t *testing.T) {
	agents := []payload.AgentInfo{
		{ID: "a", Name: "Agent A", Status: "running", Tokens: 100},
		{ID: "b", Name: "Agent B", Status: "completed", Tokens: 200},
		{ID: "c", Name: "Agent C", Status: "running", Tokens: 300},
	}
	s := defaultPayload()

	for _, th := range allThemes() {
		lines := RenderAgentTree(agents, s, th, -1, "", 80)
		if len(lines) < 3 {
			t.Errorf("%s: RenderAgentTree(multi-root) got %d lines, want at least 3", th.Palette.Name, len(lines))
		}
	}
}

func TestRenderAgentTree_EmptyList(t *testing.T) {
	lines := RenderAgentTree(nil, defaultPayload(), theme.Default, -1, "", 80)
	if lines != nil {
		t.Errorf("RenderAgentTree(nil) = %v, want nil", lines)
	}
}

func TestRenderAgentTree_Cursor(t *testing.T) {
	agents := []payload.AgentInfo{
		{ID: "a", Name: "Agent A", Status: "running", Tokens: 100},
		{ID: "b", Name: "Agent B", Status: "running", Tokens: 200},
	}
	s := defaultPayload()

	lines := RenderAgentTree(agents, s, theme.Default, 0, "", 80)
	if len(lines) == 0 {
		t.Fatal("RenderAgentTree returned empty")
	}

	// First line with cursor(=0) should have the cursor indicator
	if !strings.HasPrefix(lines[0], "▶") {
		t.Errorf("first line should have cursor prefix, got: %q", lines[0])
	}
}

func TestRenderAgentTree_DetailExpanded(t *testing.T) {
	agents := []payload.AgentInfo{
		{
			ID:        "detail-me",
			Name:      "Detail Agent",
			Status:    "running",
			Tokens:    500,
			ModelName: "gpt-4",
			Activity:  "Doing work...",
			GroupID:   "g1",
		},
	}
	s := defaultPayload()

	lines := RenderAgentTree(agents, s, theme.Default, -1, "detail-me", 80)
	if len(lines) < 2 {
		t.Fatalf("RenderAgentTree with detail got %d lines, want at least 2", len(lines))
	}
	allText := strings.Join(lines, "\n")
	assertContains(t, allText, "gpt-4", "detail should show model name")
	assertContains(t, allText, "Doing work...", "detail should show activity")
	assertContains(t, allText, "group:g1", "detail should show group")
}

func TestRenderAgentTree_DurationMs(t *testing.T) {
	agents := []payload.AgentInfo{
		{ID: "dur", Name: "Duration", Status: "completed", DurationMs: 1500},
	}
	s := defaultPayload()

	for _, th := range allThemes() {
		lines := RenderAgentTree(agents, s, th, -1, "", 80)
		if len(lines) == 0 {
			t.Fatalf("%s: RenderAgentTree returned empty", th.Palette.Name)
		}
		assertContains(t, lines[0], "1.5s", th.Palette.Name+" tree should show formatted duration")
	}
}

// ---------------------------------------------------------------------------
// RenderAgentCompact tests
// ---------------------------------------------------------------------------

func TestRenderAgentCompact_Basic(t *testing.T) {
	a := payload.AgentInfo{
		ID:     "c-1",
		Name:   "Compact",
		Status: "running",
		Tokens: 500,
	}

	for _, th := range allThemes() {
		result := RenderAgentCompact(a, th, false)
		assertNotEmpty(t, result, th.Palette.Name+" RenderAgentCompact")
		assertContains(t, result, "c-1", th.Palette.Name+" compact should contain ID")
		assertContains(t, result, "Compact", th.Palette.Name+" compact should contain name")
	}
}

func TestRenderAgentCompact_Cursor(t *testing.T) {
	a := payload.AgentInfo{ID: "c-1", Name: "Compact", Status: "running", Tokens: 500}

	unfocused := RenderAgentCompact(a, theme.Default, false)
	focused := RenderAgentCompact(a, theme.Default, true)

	// CardCompact adds padding, so ▶ may not be at position 0.
	// Check that cursor character appears in focused but not in unfocused.
	assertContains(t, focused, "▶", "focused compact should contain cursor")
	assertNotContains(t, unfocused, "▶", "unfocused compact should not contain cursor")
}

// ---------------------------------------------------------------------------
// RenderAgentDetail tests
// ---------------------------------------------------------------------------

func TestRenderAgentDetail_FullAgent(t *testing.T) {
	a := fullAgent()

	for _, th := range allThemes() {
		result := RenderAgentDetail(a, th)
		assertNotEmpty(t, result, th.Palette.Name+" RenderAgentDetail")
		assertContains(t, result, a.Name, th.Palette.Name+" detail should contain name")
		assertContains(t, result, a.ID, th.Palette.Name+" detail should contain ID")
		assertContains(t, result, a.Type, th.Palette.Name+" detail should contain type")
		assertContains(t, result, a.Status, th.Palette.Name+" detail should contain status")
		assertContains(t, result, a.ModelName, th.Palette.Name+" detail should contain model")
		assertContains(t, result, a.ParentID, th.Palette.Name+" detail should contain parent")
	}
}

func TestRenderAgentDetail_MinimalAgent(t *testing.T) {
	a := minimalAgent()

	for _, th := range allThemes() {
		result := RenderAgentDetail(a, th)
		assertNotEmpty(t, result, th.Palette.Name+" RenderAgentDetail(minimal)")
		assertContains(t, result, a.ID, th.Palette.Name+" detail should contain ID")
	}
}

// ---------------------------------------------------------------------------
// RenderHeader tests
// ---------------------------------------------------------------------------

func TestRenderHeader_FullStats(t *testing.T) {
	stats := payload.SummaryStats{
		TotalAgents:    10,
		ActiveAgents:   4,
		CompletedCount: 5,
		FailedCount:    1,
		TotalTokens:    50000,
		SuccessRate:    83.3,
		TotalDurationMs: 120000,
	}

	for _, th := range allThemes() {
		result := RenderHeader(stats, th, 80)
		assertNotEmpty(t, result, th.Palette.Name+" RenderHeader(full)")
		assertContains(t, result, "Agents: 10", th.Palette.Name+" header should show total agents")
		assertContains(t, result, "Active: 4", th.Palette.Name+" header should show active")
		assertContains(t, result, "Done: 5", th.Palette.Name+" header should show completed")
		assertContains(t, result, "Failed: 1", th.Palette.Name+" header should show failed")
		assertContains(t, result, "50.0k", th.Palette.Name+" header should show formatted tokens")
		assertContains(t, result, "83%", th.Palette.Name+" header should show success rate")
		assertContains(t, result, "2m0s", th.Palette.Name+" header should show formatted time")
	}
}

func TestRenderHeader_NoFailures(t *testing.T) {
	stats := payload.SummaryStats{
		TotalAgents:   5,
		ActiveAgents:  3,
		CompletedCount: 2,
		FailedCount:   0,
	}

	for _, th := range allThemes() {
		result := RenderHeader(stats, th, 80)
		assertNotEmpty(t, result, th.Palette.Name+" RenderHeader(no failures)")
		assertNotContains(t, result, "Failed", th.Palette.Name+" header should not show Failed when count is 0")
		assertNotContains(t, result, "Success", th.Palette.Name+" header should not show SuccessRate when 0")
	}
}

func TestRenderHeader_EmptyStats(t *testing.T) {
	stats := payload.SummaryStats{}

	for _, th := range allThemes() {
		result := RenderHeader(stats, th, 80)
		assertNotEmpty(t, result, th.Palette.Name+" RenderHeader(empty)")
		assertContains(t, result, "Agents: 0", th.Palette.Name+" header should show zero total")
		assertNotContains(t, result, "Failed", th.Palette.Name+" header should not show Failed when 0")
	}
}

func TestRenderHeader_NarrowWidth(t *testing.T) {
	stats := payload.SummaryStats{TotalAgents: 5}

	for _, th := range allThemes() {
		result := RenderHeader(stats, th, 30)
		if result != "" {
			t.Errorf("%s: RenderHeader(narrow) = %q, want empty string for width < 40",
				th.Palette.Name, result)
		}
	}
}

func TestRenderHeader_LargeTokens(t *testing.T) {
	stats := payload.SummaryStats{
		TotalAgents: 2,
		TotalTokens: 2000000,
	}

	for _, th := range allThemes() {
		result := RenderHeader(stats, th, 80)
		assertContains(t, result, "2.0M", th.Palette.Name+" header should format millions")
	}
}

// ---------------------------------------------------------------------------
// RenderFooter tests
// ---------------------------------------------------------------------------

func TestRenderFooter_Basic(t *testing.T) {
	for _, th := range allThemes() {
		result := RenderFooter(th, "id", "card", 160)
		assertNotEmpty(t, result, th.Palette.Name+" RenderFooter")
		assertContains(t, result, "navigate", th.Palette.Name+" footer should contain navigate")
		assertContains(t, result, "search", th.Palette.Name+" footer should contain search")
		assertContains(t, result, "sort:id", th.Palette.Name+" footer should contain sort mode")
		assertContains(t, result, "plasma", th.Palette.Name+" footer should contain plasma")
		assertContains(t, result, "layout:card", th.Palette.Name+" footer should contain layout mode")
		assertContains(t, result, "help", th.Palette.Name+" footer should contain help")
		assertContains(t, result, "quit", th.Palette.Name+" footer should contain quit")
	}
}

func TestRenderFooter_ThemeNameInOutput(t *testing.T) {
	for _, th := range allThemes() {
		result := RenderFooter(th, "id", "card", 160)
		assertContains(t, result, th.Palette.Name,
			th.Palette.Name+" footer should contain theme name badge")
	}
}

func TestRenderFooter_DifferentSortModes(t *testing.T) {
	modes := []string{"id", "status", "tokens", "duration", "progress"}
	th := theme.Default

	for _, mode := range modes {
		result := RenderFooter(th, mode, "card", 160)
		assertContains(t, result, "sort:"+mode, "footer should contain sort:"+mode)
	}
}

func TestRenderFooter_ZeroWidth(t *testing.T) {
	for _, th := range allThemes() {
		result := RenderFooter(th, "id", "card", 0)
		assertNotEmpty(t, result, th.Palette.Name+" RenderFooter(zero width)")
	}
}

// ---------------------------------------------------------------------------
// RenderHelpOverlay tests
// ---------------------------------------------------------------------------

func TestRenderHelpOverlay_Basic(t *testing.T) {
	for _, th := range allThemes() {
		result := RenderHelpOverlay(th)
		assertNotEmpty(t, result, th.Palette.Name+" RenderHelpOverlay")
		assertContains(t, result, "Keyboard Shortcuts", th.Palette.Name+" help should have title")
		assertContains(t, result, "Navigate", th.Palette.Name+" help should contain navigate")
		assertContains(t, result, "Search", th.Palette.Name+" help should contain search")
		assertContains(t, result, "layout", th.Palette.Name+" help should contain layout cycling")
		assertContains(t, result, "compact", th.Palette.Name+" help should contain compact toggle")
		assertContains(t, result, "animation", th.Palette.Name+" help should contain animation toggle")
		assertContains(t, result, "Cycle theme", th.Palette.Name+" help should contain theme cycling")
		assertContains(t, result, "Quit", th.Palette.Name+" help should contain quit")
	}
}

// ---------------------------------------------------------------------------
// RenderIdleDashboard tests
// ---------------------------------------------------------------------------

func TestRenderIdleDashboard_Basic(t *testing.T) {
	for _, th := range allThemes() {
		result := RenderIdleDashboard(th, 80)
		assertNotEmpty(t, result, th.Palette.Name+" RenderIdleDashboard")
		assertContains(t, result, "Waiting for agents", th.Palette.Name+" idle should show waiting message")
		assertContains(t, result, "dashboard updates automatically", th.Palette.Name+" idle should show hint")
	}
}

// ---------------------------------------------------------------------------
// FormatTokens tests
// ---------------------------------------------------------------------------

func TestFormatTokens(t *testing.T) {
	tests := []struct {
		input int
		want  string
	}{
		{0, "0"},
		{500, "500"},
		{999, "999"},
		{1000, "1.0k"},
		{1500, "1.5k"},
		{999999, "1000.0k"},
		{1000000, "1.0M"},
		{1500000, "1.5M"},
		{2500000, "2.5M"},
	}
	for _, tt := range tests {
		got := FormatTokens(tt.input)
		if got != tt.want {
			t.Errorf("FormatTokens(%d) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

// ---------------------------------------------------------------------------
// Cross-theme consistency tests
// ---------------------------------------------------------------------------

func TestRenderAgentCard_AllThemesRender(t *testing.T) {
	a := fullAgent()
	s := defaultPayload()

	results := make(map[string]string, len(allThemes()))
	for _, th := range allThemes() {
		results[th.Palette.Name] = RenderAgentCard(a, s, th, false, 80)
		assertNotEmpty(t, results[th.Palette.Name], th.Palette.Name+" card should render")
		assertContains(t, results[th.Palette.Name], a.ID, th.Palette.Name+" card should contain ID")
		assertContains(t, results[th.Palette.Name], a.Name, th.Palette.Name+" card should contain name")
	}
}

func TestRenderFooter_ThemesDiffer(t *testing.T) {
	results := make(map[string]string, len(allThemes()))
	for _, th := range allThemes() {
		results[th.Palette.Name] = RenderFooter(th, "id", "card", 160)
	}

	// Each theme's footer should differ (different theme name badge color)
	if results["cyberpunk"] == results["monokai"] {
		t.Error("cyberpunk and monokai footers should differ")
	}
}

func TestRenderHeader_AllThemesRender(t *testing.T) {
	stats := payload.SummaryStats{TotalAgents: 5, ActiveAgents: 2}

	for _, th := range allThemes() {
		result := RenderHeader(stats, th, 80)
		assertNotEmpty(t, result, th.Palette.Name+" header should render")
		assertContains(t, result, "Agents: 5", th.Palette.Name+" header should show total")
		assertContains(t, result, "Active: 2", th.Palette.Name+" header should show active")
	}
}
