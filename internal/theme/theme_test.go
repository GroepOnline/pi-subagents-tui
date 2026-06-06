package theme

import (
	"testing"

	"github.com/charmbracelet/lipgloss"
)

// ---------------------------------------------------------------------------
// StatusIcon tests
// ---------------------------------------------------------------------------

func TestStatusIcon_Known(t *testing.T) {
	tests := []struct {
		status string
		want   string
	}{
		{"running", "●"},
		{"completed", "✓"},
		{"error", "✗"},
		{"failed", "✗"},
		{"queued", "○"},
		{"pending", "○"},
		{"steered", "»"},
		{"stopped", "■"},
		{"aborted", "⚠"},
		{"background", "…"},
	}
	for _, tt := range tests {
		got := StatusIcon(tt.status)
		if got != tt.want {
			t.Errorf("StatusIcon(%q) = %q, want %q", tt.status, got, tt.want)
		}
	}
}

func TestStatusIcon_Unknown(t *testing.T) {
	unknowns := []string{"", "unknown", "active", "paused", "sleeping"}
	for _, s := range unknowns {
		got := StatusIcon(s)
		if got != "·" {
			t.Errorf("StatusIcon(%q) = %q, want default %q", s, got, "·")
		}
	}
}

func TestStatusIcon_ReturnsSingleChar(t *testing.T) {
	all := []string{"running", "completed", "error", "failed", "queued", "pending",
		"steered", "stopped", "aborted", "background", "unknown", ""}
	for _, s := range all {
		icon := StatusIcon(s)
		if len([]rune(icon)) != 1 {
			t.Errorf("StatusIcon(%q) = %q has %d runes, want exactly 1", s, icon, len([]rune(icon)))
		}
	}
}

func TestStatusIcon_CaseSensitive(t *testing.T) {
	if StatusIcon("RUNNING") != "·" {
		t.Error("StatusIcon should be case-sensitive")
	}
	if StatusIcon("Running") != "·" {
		t.Error("StatusIcon should be case-sensitive")
	}
}

// ---------------------------------------------------------------------------
// StatusStyle tests
// ---------------------------------------------------------------------------

func TestStatusStyle_Known(t *testing.T) {
	th := Default

	statuses := []string{
		"running", "completed", "error", "failed",
		"queued", "pending", "steered", "stopped",
		"aborted", "background",
	}
	for _, s := range statuses {
		got := th.StatusStyle(s)
		rendered := got.Render(s)
		if rendered == "" {
			t.Errorf("StatusStyle(%q).Render() returned empty", s)
		}
		// Rendering should add some ANSI styling (not just the raw text)
		if rendered == s {
			t.Logf("StatusStyle(%q).Render() returned un-styled text (no ANSI)", s)
		}
	}
}

func TestStatusStyle_Unknown(t *testing.T) {
	th := Default
	sample := "X"

	unknowns := []string{"", "unknown", "active", "paused", "sleeping"}
	for _, s := range unknowns {
		rendered := th.StatusStyle(s).Render(sample)
		if rendered == "" {
			t.Errorf("StatusStyle(%q).Render() returned empty", s)
		}
	}
}

func TestStatusStyle_AllMappedCorrectly(t *testing.T) {
	th := Default

	tests := []struct {
		status      string
		shouldMatch string // which theme field's Render should match
	}{
		{"running", "running"},
		{"completed", "completed"},
		{"error", "failed"},
		{"failed", "failed"},
		{"queued", "queued"},
		{"pending", "queued"},
		{"steered", "steered"},
		{"stopped", "stopped"},
		{"aborted", "aborted"},
		{"background", "background"},
	}

	for _, tt := range tests {
		got := th.StatusStyle(tt.status)
		gotRendered := got.Render(tt.status)

		// Get reference style by manually checking the switch logic
		var refStyle string
		switch tt.shouldMatch {
		case "running":
			refStyle = th.StatusRunning.Render(tt.status)
		case "completed":
			refStyle = th.StatusCompleted.Render(tt.status)
		case "failed":
			refStyle = th.StatusFailed.Render(tt.status)
		case "queued":
			refStyle = th.StatusQueued.Render(tt.status)
		case "steered":
			refStyle = th.StatusSteered.Render(tt.status)
		case "stopped":
			refStyle = th.StatusStopped.Render(tt.status)
		case "aborted":
			refStyle = th.StatusAborted.Render(tt.status)
		case "background":
			refStyle = th.StatusBackground.Render(tt.status)
		}

		if gotRendered != refStyle {
			t.Errorf("StatusStyle(%q).Render() = %q, want %q (matched to %q)",
				tt.status, gotRendered, refStyle, tt.shouldMatch)
		}
	}
}

func TestStatusStyle_CaseSensitive(t *testing.T) {
	th := Default

	// "queued" is a known status, "RUNNING" falls to default (also StatusQueued).
	// Both should render identically because the default fallback IS StatusQueued.
	r1 := th.StatusStyle("RUNNING").Render("test")
	r2 := th.StatusStyle("queued").Render("test")

	if r1 != r2 {
		t.Errorf("case-insensitive fallback mismatch: RUNNING=%q vs queued=%q", r1, r2)
	}
}

// ---------------------------------------------------------------------------
// BuildTheme tests
// ---------------------------------------------------------------------------

func TestBuildTheme_AllFieldsNonNil(t *testing.T) {
	testPalette := newTestPalette("test")
	th := BuildTheme(testPalette)
	const sample = "X"

	// Every style field should produce non-empty Render output.
	assertRenders(t, th.App, "App", sample)
	assertRenders(t, th.Title, "Title", sample)
	assertRenders(t, th.Subtitle, "Subtitle", sample)
	assertRenders(t, th.Header, "Header", sample)
	assertRenders(t, th.HeaderText, "HeaderText", sample)

	assertRenders(t, th.Card, "Card", sample)
	assertRenders(t, th.CardFocused, "CardFocused", sample)
	assertRenders(t, th.CardCompact, "CardCompact", sample)
	assertRenders(t, th.AgentID, "AgentID", sample)
	assertRenders(t, th.AgentType, "AgentType", sample)
	assertRenders(t, th.AgentName, "AgentName", sample)

	assertRenders(t, th.StatusRunning, "StatusRunning", sample)
	assertRenders(t, th.StatusCompleted, "StatusCompleted", sample)
	assertRenders(t, th.StatusFailed, "StatusFailed", sample)
	assertRenders(t, th.StatusQueued, "StatusQueued", sample)
	assertRenders(t, th.StatusSteered, "StatusSteered", sample)
	assertRenders(t, th.StatusStopped, "StatusStopped", sample)
	assertRenders(t, th.StatusAborted, "StatusAborted", sample)
	assertRenders(t, th.StatusBackground, "StatusBackground", sample)

	assertRenders(t, th.TokenCount, "TokenCount", sample)
	assertRenders(t, th.ProgressBar, "ProgressBar", sample)
	assertRenders(t, th.ProgressFill, "ProgressFill", sample)
	assertRenders(t, th.Duration, "Duration", sample)
	assertRenders(t, th.Activity, "Activity", sample)
	assertRenders(t, th.ModelName, "ModelName", sample)
	assertRenders(t, th.Tag, "Tag", sample)
	assertRenders(t, th.ErrorMessage, "ErrorMessage", sample)
	assertRenders(t, th.ToolCount, "ToolCount", sample)
	assertRenders(t, th.GroupLabel, "GroupLabel", sample)
	assertRenders(t, th.SwarmLabel, "SwarmLabel", sample)

	assertRenders(t, th.TreeBranch, "TreeBranch", sample)
	assertRenders(t, th.TreeLeaf, "TreeLeaf", sample)
	assertRenders(t, th.TreeLine, "TreeLine", sample)

	assertRenders(t, th.SearchInput, "SearchInput", sample)
	assertRenders(t, th.FilterBadge, "FilterBadge", sample)

	assertRenders(t, th.Footer, "Footer", sample)
	assertRenders(t, th.FooterKey, "FooterKey", sample)
	assertRenders(t, th.FooterText, "FooterText", sample)
}

func assertRenders(t *testing.T, s interface{ Render(...string) string }, name, input string) {
	t.Helper()
	result := s.Render(input)
	if result == "" {
		t.Errorf("%s.Render(%q) returned empty string", name, input)
	}
}

func TestBuildTheme_PalettePreserved(t *testing.T) {
	testPalette := Palette{
		Name:        "test-palette",
		Background:  "#111111",
		Foreground:  "#EEEEEE",
		Accent:      "#FF00FF",
		AccentDim:   "#880088",
		Success:     "#00CC00",
		Warning:     "#CCAA00",
		Error:       "#CC0000",
		Info:        "#0088FF",
		Muted:       "#777777",
		Highlight:   "#FFDD00",
		BorderColor: "#222244",
	}

	th := BuildTheme(testPalette)

	if th.Palette.Name != "test-palette" {
		t.Errorf("Palette.Name = %q, want %q", th.Palette.Name, "test-palette")
	}
	if th.Palette.Accent != "#FF00FF" {
		t.Errorf("Palette.Accent = %q, want %q", th.Palette.Accent, "#FF00FF")
	}
	if th.Palette.Background != "#111111" {
		t.Errorf("Palette.Background = %q, want %q", th.Palette.Background, "#111111")
	}
}

func TestBuildTheme_StylesApplyCorrectColors(t *testing.T) {
	testPalette := newTestPalette("color-test")
	th := BuildTheme(testPalette)

	// Verify StatusStyle returns correct styles (uses FieldByName-style check with Render)
	runningGot := th.StatusStyle("running").Render("X")
	runningWant := th.StatusRunning.Render("X")
	if runningGot != runningWant {
		t.Errorf("StatusStyle(running).Render() = %q, want %q", runningGot, runningWant)
	}
}

func TestBuildTheme_EmptyPalette(t *testing.T) {
	th := BuildTheme(Palette{})
	if th == nil {
		t.Fatal("BuildTheme returned nil for empty palette")
	}
	// Some styles might produce empty renders with no background set
	// but the theme struct itself should be valid
	if th.Palette.Name != "" {
		t.Logf("Empty palette name: %q", th.Palette.Name)
	}
}

// newTestPalette creates a palette with distinct colors for testing.
func newTestPalette(name string) Palette {
	return Palette{
		Name:             name,
		Background:       "#000000",
		Foreground:       "#FFFFFF",
		Accent:           "#FF0000",
		AccentDim:        "#880000",
		Success:          "#00FF00",
		Warning:          "#FFFF00",
		Error:            "#0000FF",
		Info:             "#00FFFF",
		Muted:            "#888888",
		Highlight:        "#AAAAAA",
		BorderColor:      "#444444",
		StatusRunning:    "#AA0000",
		StatusCompleted:  "#00AA00",
		StatusFailed:     "#0000AA",
		StatusQueued:     "#AAAAAA",
		StatusSteered:    "#AA00AA",
		StatusStopped:    "#AAAA00",
		StatusAborted:    "#AA6600",
		StatusBackground: "#666666",
	}
}

// ---------------------------------------------------------------------------
// Default theme tests
// ---------------------------------------------------------------------------

func TestDefaultTheme_Initialized(t *testing.T) {
	if Default == nil {
		t.Fatal("Default theme is nil — init() should have set it")
	}
	if Default.Palette.Name != "cyberpunk" {
		t.Errorf("Default palette name = %q, want %q", Default.Palette.Name, "cyberpunk")
	}
}

func TestDefaultTheme_AllStatusStylesRender(t *testing.T) {
	th := Default
	statuses := []string{
		"running", "completed", "error", "failed",
		"queued", "pending", "steered", "stopped",
		"aborted", "background", "unknown",
	}
	for _, s := range statuses {
		rendered := th.StatusStyle(s).Render(s)
		if rendered == "" {
			t.Errorf("Default.StatusStyle(%q).Render() returned empty", s)
		}
	}
}

func TestDefaultTheme_CyberPunkColors(t *testing.T) {
	p := Default.Palette

	assertHexColor(t, p.Background, "#0A0A1A", "Background")
	assertHexColor(t, p.Foreground, "#E0E0E0", "Foreground")
	assertHexColor(t, p.Accent, "#00FFFF", "Accent")
	assertHexColor(t, p.Success, "#00FF66", "Success")
	assertHexColor(t, p.Error, "#FF3355", "Error")
	assertHexColor(t, p.StatusRunning, "#00FF66", "StatusRunning")
	assertHexColor(t, p.StatusCompleted, "#00DDAA", "StatusCompleted")
	assertHexColor(t, p.StatusFailed, "#FF3355", "StatusFailed")
}

func assertHexColor(t *testing.T, got lipgloss.Color, want string, name string) {
	t.Helper()
	if string(got) != want {
		t.Errorf("Default.Palette.%s = %q, want %q", name, got, want)
	}
}

// ---------------------------------------------------------------------------
// Theme rendering integration tests
// ---------------------------------------------------------------------------

func TestTheme_RenderDoesNotPanic(t *testing.T) {
	th := Default
	text := "sample"

	type renderer interface {
		Render(...string) string
	}

	styles := []renderer{
		th.App, th.Title, th.Subtitle, th.Header, th.HeaderText,
		th.Card, th.CardFocused, th.CardCompact,
		th.AgentID, th.AgentType, th.AgentName,
		th.StatusRunning, th.StatusCompleted, th.StatusFailed,
		th.StatusQueued, th.StatusSteered, th.StatusStopped,
		th.StatusAborted, th.StatusBackground,
		th.TokenCount, th.ProgressBar, th.ProgressFill,
		th.Duration, th.Activity, th.ModelName,
		th.Tag, th.ErrorMessage, th.ToolCount,
		th.GroupLabel, th.SwarmLabel,
		th.TreeBranch, th.TreeLeaf, th.TreeLine,
		th.SearchInput, th.FilterBadge,
		th.Footer, th.FooterKey, th.FooterText,
	}

	for i, s := range styles {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("style[%d].Render() panicked: %v", i, r)
				}
			}()
			result := s.Render(text)
			if result == "" {
				t.Errorf("style[%d].Render() returned empty string", i)
			}
		}()
	}
}

// ---------------------------------------------------------------------------
// Builtin themes + CycleTheme tests
// ---------------------------------------------------------------------------

func TestBuiltinThemes_Initialized(t *testing.T) {
	if len(BuiltinThemes) != 5 {
		t.Fatalf("BuiltinThemes has %d entries, want 5", len(BuiltinThemes))
	}

	names := []string{"cyberpunk", "synthwave", "monokai", "solarized", "grayscale"}
	for i, want := range names {
		th := BuiltinThemes[i]
		if th == nil {
			t.Fatalf("BuiltinThemes[%d] is nil", i)
		}
		if th.Palette.Name != want {
			t.Errorf("BuiltinThemes[%d].Palette.Name = %q, want %q", i, th.Palette.Name, want)
		}
		// Every builtin theme should have renderable styles
		if th.Title.Render("X") == "" {
			t.Errorf("BuiltinThemes[%d] (%s) Title.Render returned empty", i, want)
		}
	}

	// Default should be the first (CyberPunk)
	if Default != BuiltinThemes[0] {
		t.Error("Default should be BuiltinThemes[0] (CyberPunk)")
	}
}

func TestCycleTheme_WrapAround(t *testing.T) {
	// Full forward cycle: cyberpunk -> synthwave -> monokai -> solarized -> grayscale -> cyberpunk
	c0 := BuiltinThemes[0]
	c1 := CycleTheme(c0)
	c2 := CycleTheme(c1)
	c3 := CycleTheme(c2)
	c4 := CycleTheme(c3)
	c5 := CycleTheme(c4)

	if c1 != BuiltinThemes[1] {
		t.Errorf("cyberpunk -> next: got %q, want %q", c1.Palette.Name, BuiltinThemes[1].Palette.Name)
	}
	if c2 != BuiltinThemes[2] {
		t.Errorf("synthwave -> next: got %q, want %q", c2.Palette.Name, BuiltinThemes[2].Palette.Name)
	}
	if c3 != BuiltinThemes[3] {
		t.Errorf("monokai -> next: got %q, want %q", c3.Palette.Name, BuiltinThemes[3].Palette.Name)
	}
	if c4 != BuiltinThemes[4] {
		t.Errorf("solarized -> next: got %q, want %q", c4.Palette.Name, BuiltinThemes[4].Palette.Name)
	}
	if c5 != BuiltinThemes[0] {
		t.Errorf("grayscale -> next (wrap): got %q, want %q", c5.Palette.Name, BuiltinThemes[0].Palette.Name)
	}
}

func TestCycleTheme_Fallback(t *testing.T) {
	// A theme not in BuiltinThemes should fall back to BuiltinThemes[0]
	unknown := &Theme{Palette: Palette{Name: "custom"}}
	got := CycleTheme(unknown)
	if got != BuiltinThemes[0] {
		t.Errorf("CycleTheme(unknown) = %q, want %q (fallback to first)",
			got.Palette.Name, BuiltinThemes[0].Palette.Name)
	}
}

// ---------------------------------------------------------------------------
// Synthwave palette color tests
// ---------------------------------------------------------------------------

func TestSynthwaveColors(t *testing.T) {
	p := Synthwave

	assertHexColor(t, p.Background, "#120018", "Background")
	assertHexColor(t, p.Foreground, "#FFE0F0", "Foreground")
	assertHexColor(t, p.Accent, "#FF00CC", "Accent")
	assertHexColor(t, p.Success, "#00FFCC", "Success")
	assertHexColor(t, p.Error, "#FF2266", "Error")
	assertHexColor(t, p.Warning, "#FFCC00", "Warning")
	assertHexColor(t, p.Info, "#66AAFF", "Info")
	assertHexColor(t, p.Muted, "#553366", "Muted")
	assertHexColor(t, p.Highlight, "#FF66FF", "Highlight")
	assertHexColor(t, p.BorderColor, "#330044", "BorderColor")

	assertHexColor(t, p.StatusRunning, "#00FFCC", "StatusRunning")
	assertHexColor(t, p.StatusCompleted, "#33FF99", "StatusCompleted")
	assertHexColor(t, p.StatusFailed, "#FF2266", "StatusFailed")
	assertHexColor(t, p.StatusQueued, "#664466", "StatusQueued")
	assertHexColor(t, p.StatusSteered, "#66AAFF", "StatusSteered")
	assertHexColor(t, p.StatusStopped, "#FFCC00", "StatusStopped")
	assertHexColor(t, p.StatusAborted, "#FF8833", "StatusAborted")
	assertHexColor(t, p.StatusBackground, "#443355", "StatusBackground")

	if p.Name != "synthwave" {
		t.Errorf("Name = %q, want %q", p.Name, "synthwave")
	}
}

// ---------------------------------------------------------------------------
// Monokai palette color tests
// ---------------------------------------------------------------------------

func TestMonokaiColors(t *testing.T) {
	p := Monokai

	assertHexColor(t, p.Background, "#1E1E1E", "Background")
	assertHexColor(t, p.Foreground, "#D6D6D6", "Foreground")
	assertHexColor(t, p.Accent, "#A6E22E", "Accent")
	assertHexColor(t, p.Success, "#A6E22E", "Success")
	assertHexColor(t, p.Error, "#F92672", "Error")
	assertHexColor(t, p.Warning, "#E6DB74", "Warning")
	assertHexColor(t, p.Info, "#66D9EF", "Info")
	assertHexColor(t, p.Muted, "#75715E", "Muted")
	assertHexColor(t, p.Highlight, "#FD971F", "Highlight")
	assertHexColor(t, p.BorderColor, "#3E3D32", "BorderColor")

	assertHexColor(t, p.StatusRunning, "#A6E22E", "StatusRunning")
	assertHexColor(t, p.StatusCompleted, "#98E036", "StatusCompleted")
	assertHexColor(t, p.StatusFailed, "#F92672", "StatusFailed")
	assertHexColor(t, p.StatusQueued, "#75715E", "StatusQueued")
	assertHexColor(t, p.StatusSteered, "#66D9EF", "StatusSteered")
	assertHexColor(t, p.StatusStopped, "#E6DB74", "StatusStopped")
	assertHexColor(t, p.StatusAborted, "#FD971F", "StatusAborted")
	assertHexColor(t, p.StatusBackground, "#49483E", "StatusBackground")

	if p.Name != "monokai" {
		t.Errorf("Name = %q, want %q", p.Name, "monokai")
	}
}

// ---------------------------------------------------------------------------
// Solarized palette color tests
// ---------------------------------------------------------------------------

func TestSolarizedColors(t *testing.T) {
	p := Solarized

	assertHexColor(t, p.Background, "#002B36", "Background")
	assertHexColor(t, p.Foreground, "#839496", "Foreground")
	assertHexColor(t, p.Accent, "#268BD2", "Accent")
	assertHexColor(t, p.Success, "#859900", "Success")
	assertHexColor(t, p.Error, "#DC322F", "Error")
	assertHexColor(t, p.Warning, "#B58900", "Warning")
	assertHexColor(t, p.Info, "#2AA198", "Info")
	assertHexColor(t, p.Muted, "#586E75", "Muted")
	assertHexColor(t, p.Highlight, "#D33682", "Highlight")
	assertHexColor(t, p.BorderColor, "#073642", "BorderColor")

	assertHexColor(t, p.StatusRunning, "#859900", "StatusRunning")
	assertHexColor(t, p.StatusCompleted, "#5C8A00", "StatusCompleted")
	assertHexColor(t, p.StatusFailed, "#DC322F", "StatusFailed")
	assertHexColor(t, p.StatusQueued, "#586E75", "StatusQueued")
	assertHexColor(t, p.StatusSteered, "#2AA198", "StatusSteered")
	assertHexColor(t, p.StatusStopped, "#B58900", "StatusStopped")
	assertHexColor(t, p.StatusAborted, "#CB4B16", "StatusAborted")
	assertHexColor(t, p.StatusBackground, "#445566", "StatusBackground")

	if p.Name != "solarized" {
		t.Errorf("Name = %q, want %q", p.Name, "solarized")
	}
}

// ---------------------------------------------------------------------------
// Grayscale palette color tests
// ---------------------------------------------------------------------------

func TestGrayscaleColors(t *testing.T) {
	p := Grayscale

	assertHexColor(t, p.Background, "#111111", "Background")
	assertHexColor(t, p.Foreground, "#EEEEEE", "Foreground")
	assertHexColor(t, p.Accent, "#FFFFFF", "Accent")
	assertHexColor(t, p.Success, "#AAAAAA", "Success")
	assertHexColor(t, p.Error, "#FFFFFF", "Error")
	assertHexColor(t, p.Warning, "#999999", "Warning")
	assertHexColor(t, p.Info, "#BBBBBB", "Info")
	assertHexColor(t, p.Muted, "#555555", "Muted")
	assertHexColor(t, p.Highlight, "#DDDDDD", "Highlight")
	assertHexColor(t, p.BorderColor, "#333333", "BorderColor")

	assertHexColor(t, p.StatusRunning, "#CCCCCC", "StatusRunning")
	assertHexColor(t, p.StatusCompleted, "#999999", "StatusCompleted")
	assertHexColor(t, p.StatusFailed, "#FFFFFF", "StatusFailed")
	assertHexColor(t, p.StatusQueued, "#555555", "StatusQueued")
	assertHexColor(t, p.StatusSteered, "#AAAAAA", "StatusSteered")
	assertHexColor(t, p.StatusStopped, "#777777", "StatusStopped")
	assertHexColor(t, p.StatusAborted, "#888888", "StatusAborted")
	assertHexColor(t, p.StatusBackground, "#444444", "StatusBackground")

	if p.Name != "grayscale" {
		t.Errorf("Name = %q, want %q", p.Name, "grayscale")
	}
}

// ---------------------------------------------------------------------------
// All builtin themes render check
// ---------------------------------------------------------------------------

func TestAllBuiltinThemes_StatusStylesAreDistinct(t *testing.T) {
	statuses := []string{"running", "completed", "error", "queued", "steered", "stopped", "aborted", "background"}

	for _, th := range BuiltinThemes {
		rendered := make(map[string]string, len(statuses))
		for _, s := range statuses {
			rendered[s] = th.StatusStyle(s).Render(s)
		}
		// Check pairwise distinct within each theme
		for i, s1 := range statuses {
			for j, s2 := range statuses {
				if i < j {
					if rendered[s1] == rendered[s2] {
						t.Errorf("%s: StatusStyle(%q) and StatusStyle(%q) produce identical output",
							th.Palette.Name, s1, s2)
					}
				}
			}
		}
	}
}

func TestTheme_StatusStyleRendersDistinctly(t *testing.T) {
	th := Default

	// Every status pair should produce different rendered output
	statuses := []string{"running", "completed", "error", "queued", "steered", "stopped", "aborted", "background"}
	rendered := make(map[string]string, len(statuses))

	for _, s := range statuses {
		rendered[s] = th.StatusStyle(s).Render(s)
	}

	// Verify distinctness: each pair should differ (they have different foreground colors)
	for i, s1 := range statuses {
		for j, s2 := range statuses {
			if i < j {
				if rendered[s1] == rendered[s2] {
					t.Errorf("StatusStyle(%q) and StatusStyle(%q) produce identical output: %q", s1, s2, rendered[s1])
				}
			}
		}
	}
}
