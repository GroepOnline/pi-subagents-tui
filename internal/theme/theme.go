// Package theme provides a centralized, pre-computed styling system for the cinematic dashboard.
// All lipgloss styles are created at init time to avoid allocations during rendering.
package theme

import (
	"github.com/charmbracelet/lipgloss"
)

// Palette represents a named color scheme.
type Palette struct {
	Name string

	// Core colors
	Background  lipgloss.Color
	Foreground  lipgloss.Color
	Accent      lipgloss.Color
	AccentDim   lipgloss.Color
	Success     lipgloss.Color
	Warning     lipgloss.Color
	Error       lipgloss.Color
	Info        lipgloss.Color
	Muted       lipgloss.Color
	Highlight   lipgloss.Color
	BorderColor lipgloss.Color

	// Agent status colors
	StatusRunning     lipgloss.Color
	StatusCompleted   lipgloss.Color
	StatusFailed      lipgloss.Color
	StatusQueued      lipgloss.Color
	StatusSteered     lipgloss.Color
	StatusStopped     lipgloss.Color
	StatusAborted     lipgloss.Color
	StatusBackground  lipgloss.Color
}

// Theme bundles all pre-computed styles for a palette.
type Theme struct {
	Palette Palette

	// Layout styles
	App        lipgloss.Style
	Title      lipgloss.Style
	Subtitle   lipgloss.Style
	Header     lipgloss.Style
	HeaderText lipgloss.Style

	// Agent card styles
	Card          lipgloss.Style
	CardFocused   lipgloss.Style
	CardCompact   lipgloss.Style
	AgentID       lipgloss.Style
	AgentType     lipgloss.Style
	AgentName     lipgloss.Style

	// Status styles
	StatusRunning    lipgloss.Style
	StatusCompleted  lipgloss.Style
	StatusFailed     lipgloss.Style
	StatusQueued     lipgloss.Style
	StatusSteered    lipgloss.Style
	StatusStopped    lipgloss.Style
	StatusAborted    lipgloss.Style
	StatusBackground lipgloss.Style

	// Info styles
	TokenCount    lipgloss.Style
	ProgressBar   lipgloss.Style
	ProgressFill  lipgloss.Style
	Duration      lipgloss.Style
	Activity      lipgloss.Style
	ModelName     lipgloss.Style
	Tag           lipgloss.Style
	ErrorMessage  lipgloss.Style
	ToolCount     lipgloss.Style
	GroupLabel    lipgloss.Style
	SwarmLabel    lipgloss.Style

	// Tree styles
	TreeBranch lipgloss.Style
	TreeLeaf   lipgloss.Style
	TreeLine   lipgloss.Style

	// Search/filter
	SearchInput lipgloss.Style
	FilterBadge lipgloss.Style

	// Footer
	Footer     lipgloss.Style
	FooterKey  lipgloss.Style
	FooterText lipgloss.Style
}

// CyberPunk is the default cinematic palette with neon-on-dark aesthetics.
var CyberPunk = Palette{
	Name:         "cyberpunk",
	Background:   "#0A0A1A",
	Foreground:   "#E0E0E0",
	Accent:       "#00FFFF",
	AccentDim:    "#006666",
	Success:      "#00FF66",
	Warning:      "#FFAA00",
	Error:        "#FF3355",
	Info:         "#4488FF",
	Muted:        "#555577",
	Highlight:    "#FFD700",
	BorderColor:  "#1A1A3A",

	StatusRunning:    "#00FF66",
	StatusCompleted:  "#00DDAA",
	StatusFailed:     "#FF3355",
	StatusQueued:     "#666688",
	StatusSteered:    "#4488FF",
	StatusStopped:    "#FFAA00",
	StatusAborted:    "#FF6644",
	StatusBackground: "#444466",
}

// Synthwave is a neon-pink-on-dark palette reminiscent of 80s retro-wave aesthetics.
var Synthwave = Palette{
	Name:         "synthwave",
	Background:   "#120018",
	Foreground:   "#FFE0F0",
	Accent:       "#FF00CC",
	AccentDim:    "#660055",
	Success:      "#00FFCC",
	Warning:      "#FFCC00",
	Error:        "#FF2266",
	Info:         "#66AAFF",
	Muted:        "#553366",
	Highlight:    "#FF66FF",
	BorderColor:  "#330044",

	StatusRunning:    "#00FFCC",
	StatusCompleted:  "#33FF99",
	StatusFailed:     "#FF2266",
	StatusQueued:     "#664466",
	StatusSteered:    "#66AAFF",
	StatusStopped:    "#FFCC00",
	StatusAborted:    "#FF8833",
	StatusBackground: "#443355",
}

// Monokai is a warm dark palette inspired by the classic Monokai editor theme.
var Monokai = Palette{
	Name:         "monokai",
	Background:   "#1E1E1E",
	Foreground:   "#D6D6D6",
	Accent:       "#A6E22E",
	AccentDim:    "#557722",
	Success:      "#A6E22E",
	Warning:      "#E6DB74",
	Error:        "#F92672",
	Info:         "#66D9EF",
	Muted:        "#75715E",
	Highlight:    "#FD971F",
	BorderColor:  "#3E3D32",

	StatusRunning:    "#A6E22E",
	StatusCompleted:  "#98E036",
	StatusFailed:     "#F92672",
	StatusQueued:     "#75715E",
	StatusSteered:    "#66D9EF",
	StatusStopped:    "#E6DB74",
	StatusAborted:    "#FD971F",
	StatusBackground: "#49483E",
}

// Solarized is a calm, low-contrast palette based on Ethan Schoonover's Solarized Dark.
var Solarized = Palette{
	Name:         "solarized",
	Background:   "#002B36",
	Foreground:   "#839496",
	Accent:       "#268BD2",
	AccentDim:    "#003355",
	Success:      "#859900",
	Warning:      "#B58900",
	Error:        "#DC322F",
	Info:         "#2AA198",
	Muted:        "#586E75",
	Highlight:    "#D33682",
	BorderColor:  "#073642",

	StatusRunning:    "#859900",
	StatusCompleted:  "#5C8A00",
	StatusFailed:     "#DC322F",
	StatusQueued:     "#586E75",
	StatusSteered:    "#2AA198",
	StatusStopped:    "#B58900",
	StatusAborted:    "#CB4B16",
	StatusBackground: "#445566",
}

// Grayscale is a monochrome palette with black, white, and grey tones.
// Designed for minimal, distraction-free viewing.
var Grayscale = Palette{
	Name:         "grayscale",
	Background:   "#111111",
	Foreground:   "#EEEEEE",
	Accent:       "#FFFFFF",
	AccentDim:    "#666666",
	Success:      "#AAAAAA",
	Warning:      "#999999",
	Error:        "#FFFFFF",
	Info:         "#BBBBBB",
	Muted:        "#555555",
	Highlight:    "#DDDDDD",
	BorderColor:  "#333333",

	StatusRunning:    "#CCCCCC",
	StatusCompleted:  "#999999",
	StatusFailed:     "#FFFFFF",
	StatusQueued:     "#555555",
	StatusSteered:    "#AAAAAA",
	StatusStopped:    "#777777",
	StatusAborted:    "#888888",
	StatusBackground: "#444444",
}

// Pre-compiled themes.
var (
	Default *Theme

	// BuiltinThemes is the ordered list of themes available for cycling.
	BuiltinThemes []*Theme
)

func init() {
	BuiltinThemes = []*Theme{
		BuildTheme(CyberPunk),
		BuildTheme(Synthwave),
		BuildTheme(Monokai),
		BuildTheme(Solarized),
		BuildTheme(Grayscale),
	}
	Default = BuiltinThemes[0]
}

// BuildTheme constructs a Theme from a Palette, pre-computing all styles.
func BuildTheme(p Palette) *Theme {
	t := &Theme{Palette: p}

	t.App = lipgloss.NewStyle().
		Background(p.Background).
		Foreground(p.Foreground)

	t.Title = lipgloss.NewStyle().
		Bold(true).
		Foreground(p.Foreground).
		Background(p.Background).
		Padding(0, 1)

	t.Subtitle = lipgloss.NewStyle().
		Foreground(p.Muted).
		Background(p.Background).
		Italic(true)

	t.Header = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder(), true).
		BorderForeground(p.BorderColor).
		Background(p.Background).
		Padding(1, 2)

	t.HeaderText = lipgloss.NewStyle().
		Bold(true).
		Foreground(p.Accent).
		Background(p.Background)

	t.Card = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder(), false, false, false, false).
		BorderForeground(p.BorderColor).
		Background(p.Background).
		Padding(0, 1).
		Margin(0, 1)

	t.CardFocused = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder(), false, false, false, false).
		BorderForeground(p.Accent).
		Background(p.Background).
		Padding(0, 1).
		Margin(0, 1)

	t.CardCompact = lipgloss.NewStyle().
		Background(p.Background).
		Padding(0, 1).
		Margin(0, 1)

	t.AgentID = lipgloss.NewStyle().
		Bold(true).
		Foreground(p.Accent).
		Background(p.Background)

	t.AgentType = lipgloss.NewStyle().
		Foreground(p.Muted).
		Background(p.Background).
		Italic(true)

	t.AgentName = lipgloss.NewStyle().
		Bold(true).
		Foreground(p.Foreground).
		Background(p.Background)

	t.StatusRunning = lipgloss.NewStyle().
		Bold(true).
		Foreground(p.StatusRunning).
		Background(p.Background)

	t.StatusCompleted = lipgloss.NewStyle().
		Bold(true).
		Foreground(p.StatusCompleted).
		Background(p.Background)

	t.StatusFailed = lipgloss.NewStyle().
		Bold(true).
		Foreground(p.StatusFailed).
		Background(p.Background)

	t.StatusQueued = lipgloss.NewStyle().
		Italic(true).
		Foreground(p.StatusQueued).
		Background(p.Background)

	t.StatusSteered = lipgloss.NewStyle().
		Bold(true).
		Foreground(p.StatusSteered).
		Background(p.Background)

	t.StatusStopped = lipgloss.NewStyle().
		Bold(true).
		Foreground(p.StatusStopped).
		Background(p.Background)

	t.StatusAborted = lipgloss.NewStyle().
		Bold(true).
		Foreground(p.StatusAborted).
		Background(p.Background)

	t.StatusBackground = lipgloss.NewStyle().
		Italic(true).
		Foreground(p.StatusBackground).
		Background(p.Background)

	t.TokenCount = lipgloss.NewStyle().
		Foreground(p.Muted).
		Background(p.Background)

	t.ProgressBar = lipgloss.NewStyle().
		Foreground(p.Muted).
		Background(p.Background)

	t.ProgressFill = lipgloss.NewStyle().
		Foreground(p.Accent).
		Background(p.Background)

	t.Duration = lipgloss.NewStyle().
		Foreground(p.Success).
		Background(p.Background)

	t.Activity = lipgloss.NewStyle().
		Foreground(p.Foreground).
		Background(p.Background).
		Italic(true)

	t.ModelName = lipgloss.NewStyle().
		Foreground(p.Info).
		Background(p.Background)

	t.Tag = lipgloss.NewStyle().
		Foreground(p.AccentDim).
		Background(p.Background)

	t.ErrorMessage = lipgloss.NewStyle().
		Foreground(p.Error).
		Background(p.Background).
		Italic(true)

	t.ToolCount = lipgloss.NewStyle().
		Foreground(p.Muted).
		Background(p.Background)

	t.GroupLabel = lipgloss.NewStyle().
		Foreground(p.Muted).
		Background(p.Background)

	t.SwarmLabel = lipgloss.NewStyle().
		Foreground(p.Info).
		Background(p.Background)

	t.TreeBranch = lipgloss.NewStyle().
		Foreground(p.Muted).
		Background(p.Background)

	t.TreeLeaf = lipgloss.NewStyle().
		Foreground(p.AccentDim).
		Background(p.Background)

	t.TreeLine = lipgloss.NewStyle().
		Foreground(p.Muted).
		Background(p.Background)

	t.SearchInput = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder(), false, false, true, false).
		BorderForeground(p.Accent).
		Background(p.Background).
		Padding(0, 1)

	t.FilterBadge = lipgloss.NewStyle().
		Background(p.AccentDim).
		Foreground(p.Foreground).
		Padding(0, 1)

	t.Footer = lipgloss.NewStyle().
		Background(p.Background).
		Foreground(p.Muted).
		Padding(0, 1)

	t.FooterKey = lipgloss.NewStyle().
		Bold(true).
		Foreground(p.Accent).
		Background(p.Background)

	t.FooterText = lipgloss.NewStyle().
		Foreground(p.Muted).
		Background(p.Background)

	return t
}

// CycleTheme returns the next theme in the builtin list, wrapping around.
func CycleTheme(current *Theme) *Theme {
	for i, t := range BuiltinThemes {
		if t == current {
			return BuiltinThemes[(i+1)%len(BuiltinThemes)]
		}
	}
	return BuiltinThemes[0]
}
func (t *Theme) StatusStyle(status string) lipgloss.Style {
	switch status {
	case "running":
		return t.StatusRunning
	case "completed":
		return t.StatusCompleted
	case "error", "failed":
		return t.StatusFailed
	case "queued", "pending":
		return t.StatusQueued
	case "steered":
		return t.StatusSteered
	case "stopped":
		return t.StatusStopped
	case "aborted":
		return t.StatusAborted
	case "background":
		return t.StatusBackground
	default:
		return t.StatusQueued
	}
}

// StatusIcon returns a unicode icon for a given agent status.
func StatusIcon(status string) string {
	switch status {
	case "running":
		return "●"
	case "completed":
		return "✓"
	case "error", "failed":
		return "✗"
	case "queued", "pending":
		return "○"
	case "steered":
		return "»"
	case "stopped":
		return "■"
	case "aborted":
		return "⚠"
	case "background":
		return "…"
	default:
		return "·"
	}
}
