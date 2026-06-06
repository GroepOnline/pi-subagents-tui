// Package app provides the main Bubble Tea model and update logic
// for the cinematic dashboard sidecar.
package app

import (
	"io"
	"os"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/log"

	"github.com/OnlineChef/pi-subagents-tui/internal/compositor"
	"github.com/OnlineChef/pi-subagents-tui/internal/payload"
	"github.com/OnlineChef/pi-subagents-tui/internal/theme"
)

// SortMode defines how agents are sorted in the view.
type SortMode int

const (
	SortByID SortMode = iota
	SortByStatus
	SortByTokens
	SortByDuration
	SortByProgress
)

func (s SortMode) String() string {
	switch s {
	case SortByStatus:
		return "status"
	case SortByTokens:
		return "tokens"
	case SortByDuration:
		return "duration"
	case SortByProgress:
		return "progress"
	default:
		return "id"
	}
}

// LayoutMode defines how agents are displayed in the view.
type LayoutMode int

const (
	LayoutCard LayoutMode = iota
	LayoutTree
	LayoutCompact
)

func (l LayoutMode) String() string {
	switch l {
	case LayoutTree:
		return "tree"
	case LayoutCompact:
		return "compact"
	default:
		return "card"
	}
}

// Model manages the cinematic dashboard state.
type Model struct {
	Theme  *theme.Theme
	State  payload.CinematicPayload
	Stats  payload.SummaryStats
	Width  int
	Height int

	// Background / compositor
	BG     *compositor.PlasmaBackground
	Comp   *compositor.OverlayCompositor

	// Stdin reader (injectable for testing)
	Reader *StdinReader

	// UI state
	SearchActive bool
	SearchQuery  string
	FilteredIDs  map[string]bool // nil = show all
	SortMode     SortMode
	LayoutMode   LayoutMode
	Cursor       int // Index into sorted agent list
	ShowDetail   bool
	DetailID     string
	HelpVisible  bool

	// Customization toggles
	AnimationsEnabled bool
	animRestart       bool // flag: need to restart ticker after re-enable

	// Logger (writes to file, not stdout)
	Logger *log.Logger
}

// New creates a new cinematic dashboard model with the given logger.
// An optional io.Reader can be provided for stdin; defaults to os.Stdin.
func New(logger *log.Logger, readers ...io.Reader) Model {
	t := theme.Default
	var r io.Reader = os.Stdin
	if len(readers) > 0 && readers[0] != nil {
		r = readers[0]
	}
	return Model{
		Theme:             t,
		BG:                compositor.NewPlasmaBackground(80, 24),
		Comp:              compositor.NewOverlayCompositor(),
		Reader:            NewStdinReader(r),
		SortMode:          SortByID,
		LayoutMode:        LayoutCard,
		AnimationsEnabled: true,
		Logger:            logger,
	}
}

// Init initializes the Bubble Tea model.
func (m Model) Init() tea.Cmd {
	return tea.Batch(
		m.BG.Init(),
		m.Reader.Read(),
	)
}

// Update handles all messages.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		bg, cmd := m.BG.Update(msg)
		m.BG = bg.(*compositor.PlasmaBackground)
		cmds = append(cmds, cmd)

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			m.Reader.Stop()
			m.BG.Stop()
			m.Comp.Reset()
			return m, tea.Quit
		case "esc":
			if m.SearchActive || m.SearchQuery != "" {
				m.SearchActive = false
				m.SearchQuery = ""
				m.FilteredIDs = nil
			} else if m.ShowDetail {
				m.ShowDetail = false
				m.DetailID = ""
			}
		case "/":
			m.SearchActive = true
			m.SearchQuery = ""
		case "h", "?":
			if m.SearchActive {
				m.SearchQuery += msg.String()
				m.refreshFilter()
			} else {
				m.HelpVisible = !m.HelpVisible
			}
		case "p", "P":
			if m.SearchActive {
				m.SearchQuery += msg.String()
				m.refreshFilter()
			} else {
				m.LayoutMode = (m.LayoutMode + 1) % 3
				if m.Logger != nil {
					m.Logger.Info("layout cycled", "layout", m.LayoutMode.String())
				}
			}
		case "c", "C":
			if m.SearchActive {
				m.SearchQuery += msg.String()
				m.refreshFilter()
			} else if m.LayoutMode == LayoutCompact {
				m.LayoutMode = LayoutCard
			} else {
				m.LayoutMode = LayoutCompact
			}
		case "a", "A":
			if m.SearchActive {
				m.SearchQuery += msg.String()
				m.refreshFilter()
			} else {
				m.AnimationsEnabled = !m.AnimationsEnabled
				if m.AnimationsEnabled {
					m.syncPlasmaTheme()
					m.BG.Reset()
					m.animRestart = true
				} else {
					m.BG.Stop()
				}
				if m.Logger != nil {
					m.Logger.Info("animations toggled", "enabled", m.AnimationsEnabled)
				}
			}
		case "m", "M":
			if m.SearchActive {
				m.SearchQuery += msg.String()
				m.refreshFilter()
			} else {
				m.BG.Mode = compositor.PlasmaMode((int(m.BG.Mode) + 1) % compositor.PlasmaModeCount)
				m.syncPlasmaTheme()
				m.BG.InvalidateCache()
				if m.Logger != nil {
					m.Logger.Info("plasma mode cycled", "mode", m.BG.Mode.String())
				}
			}
		case "+", "=":
			if m.SearchActive {
				m.SearchQuery += msg.String()
				m.refreshFilter()
			} else {
				m.BG.Speed = m.BG.Speed.CycleSpeed()
				m.BG.InvalidateCache()
				if m.Logger != nil {
					m.Logger.Info("plasma speed", "speed", m.BG.Speed.String())
				}
			}
		case "-", "_":
			if m.SearchActive {
				m.SearchQuery += msg.String()
				m.refreshFilter()
			} else {
				// Reverse cycle: Fast→Normal→Slow→Fast
				switch m.BG.Speed {
				case compositor.PlasmaSlow:
					m.BG.Speed = compositor.PlasmaFast
				case compositor.PlasmaNormal:
					m.BG.Speed = compositor.PlasmaSlow
				default:
					m.BG.Speed = compositor.PlasmaNormal
				}
				m.BG.InvalidateCache()
				if m.Logger != nil {
					m.Logger.Info("plasma speed decreased", "speed", m.BG.Speed.String())
				}
			}
		case "up", "k":
			m.moveCursor(-1)
		case "down", "j":
			m.moveCursor(1)
		case "s":
			if m.SearchActive {
				m.SearchQuery += msg.String()
				m.refreshFilter()
			} else {
				m.SortMode = (m.SortMode + 1) % 5
				m.Cursor = 0
			}
		case "t", "T":
			if m.SearchActive {
				m.SearchQuery += msg.String()
				m.refreshFilter()
			} else {
				m.Theme = theme.CycleTheme(m.Theme)
				m.syncPlasmaTheme()
				m.BG.InvalidateCache()
				if m.Logger != nil {
					m.Logger.Info("theme cycled", "theme", m.Theme.Palette.Name)
				}
			}
		case "enter", " ":
			if len(m.State.Agents) > 0 {
				sorted := m.sortedAgents()
				if m.Cursor < len(sorted) {
					m.DetailID = sorted[m.Cursor].ID
					m.ShowDetail = !m.ShowDetail
				}
			}
		case "backspace":
			if len(m.SearchQuery) > 0 {
				m.SearchQuery = m.SearchQuery[:len(m.SearchQuery)-1]
			}
			if m.SearchQuery == "" {
				m.SearchActive = false
			}
			m.refreshFilter()
		default:
			// Handle text input for search
			if m.SearchActive && len(msg.String()) == 1 {
				m.SearchQuery += msg.String()
				m.refreshFilter()
			}
		}

	case stateUpdateMsg:
		m.State = payload.CinematicPayload(msg)
		m.Stats = payload.ComputeStats(m.State.Agents)
		m.refreshFilter()
		m.Cursor = clampCursor(m.Cursor, len(m.sortedAgents()))
		return m, m.Reader.Read()

	case stdinClosedMsg:
		if m.Logger != nil {
			m.Logger.Info("stdin closed, continuing with last state")
		}
		return m, nil

	case stdinErrorMsg:
		if m.Logger != nil {
			m.Logger.Error("stdin parse error", "error", msg.err)
		}
		return m, nil
	}

	// Update background and compositor
	bg, cmd := m.BG.Update(msg)
	m.BG = bg.(*compositor.PlasmaBackground)
	cmds = append(cmds, cmd)

	// Restart ticker if animations were just re-enabled
	if m.animRestart {
		m.animRestart = false
		cmds = append(cmds, m.BG.Init())
	}

	return m, tea.Batch(cmds...)
}

func (m *Model) moveCursor(delta int) {
	maxIdx := len(m.sortedAgents()) - 1
	if maxIdx < 0 {
		m.Cursor = 0
		return
	}
	m.Cursor += delta
	if m.Cursor < 0 {
		m.Cursor = maxIdx
	} else if m.Cursor > maxIdx {
		m.Cursor = 0
	}
}

func (m *Model) refreshFilter() {
	if m.SearchQuery == "" {
		m.FilteredIDs = nil
		return
	}
	q := strings.ToLower(m.SearchQuery)
	m.FilteredIDs = make(map[string]bool, len(m.State.Agents))
	for _, a := range m.State.Agents {
		if matchesQuery(a, q) {
			m.FilteredIDs[a.ID] = true
		}
	}
}

func matchesQuery(a payload.AgentInfo, q string) bool {
	if strings.Contains(strings.ToLower(a.ID), q) {
		return true
	}
	if strings.Contains(strings.ToLower(a.Name), q) {
		return true
	}
	if strings.Contains(strings.ToLower(a.Role), q) {
		return true
	}
	if strings.Contains(strings.ToLower(a.Type), q) {
		return true
	}
	if strings.Contains(strings.ToLower(a.Status), q) {
		return true
	}
	if strings.Contains(strings.ToLower(a.Activity), q) {
		return true
	}
	for _, tag := range a.Tags {
		if strings.Contains(strings.ToLower(tag), q) {
			return true
		}
	}
	return false
}

func clampCursor(cursor, length int) int {
	if length == 0 {
		return 0
	}
	if cursor >= length {
		return length - 1
	}
	if cursor < 0 {
		return 0
	}
	return cursor
}

// sortedAgents returns agents sorted by the current SortMode, respecting filters.
func (m Model) sortedAgents() []payload.AgentInfo {
	agents := make([]payload.AgentInfo, 0, len(m.State.Agents))
	for _, a := range m.State.Agents {
		if m.FilteredIDs != nil && !m.FilteredIDs[a.ID] {
			continue
		}
		agents = append(agents, a)
	}

	sort.Slice(agents, func(i, j int) bool {
		return m.less(agents[i], agents[j])
	})
	return agents
}

func statusOrder(s string) int {
	switch s {
	case "running":
		return 0
	case "queued", "pending":
		return 1
	case "steered":
		return 2
	case "completed":
		return 3
	case "background":
		return 4
	case "aborted":
		return 5
	case "stopped":
		return 6
	case "error", "failed":
		return 7
	default:
		return 8
	}
}

func (m Model) less(a, b payload.AgentInfo) bool {
	switch m.SortMode {
	case SortByStatus:
		ao, bo := statusOrder(a.Status), statusOrder(b.Status)
		if ao != bo {
			return ao < bo
		}
		return a.ID < b.ID
	case SortByTokens:
		if a.Tokens != b.Tokens {
			return a.Tokens > b.Tokens
		}
		return a.ID < b.ID
	case SortByDuration:
		if a.DurationMs != b.DurationMs {
			return a.DurationMs > b.DurationMs
		}
		return a.ID < b.ID
	case SortByProgress:
		if a.Progress != b.Progress {
			return a.Progress > b.Progress
		}
		return a.ID < b.ID
	default:
		return a.ID < b.ID
	}
}

// syncPlasmaTheme maps the active theme to a plasma mode when in PlasmaTheme mode.
func (m *Model) syncPlasmaTheme() {
	if m.BG.Mode != compositor.PlasmaTheme {
		return
	}
	switch m.Theme.Palette.Name {
	case "cyberpunk":
		m.BG.SetThemeColors(10, 5, 40, 180, 100, 255) // deep blue → purple → cyan
	case "synthwave":
		m.BG.SetThemeColors(18, 0, 24, 255, 100, 200) // dark purple → neon pink → magenta
	case "monokai":
		m.BG.SetThemeColors(30, 30, 30, 166, 226, 46) // dark → green accent
	case "solarized":
		m.BG.SetThemeColors(0, 43, 54, 38, 139, 210) // dark teal → blue accent
	case "grayscale":
		m.BG.SetThemeColors(17, 17, 17, 238, 238, 238) // dark → light grey
	}
}

// View renders the complete cinematic dashboard.
func (m Model) View() string {
	var bgView string
	if m.AnimationsEnabled {
		bgView = m.BG.View()
	}
	if bgView == "" {
		// Build a minimal solid-dark background with correct row structure
		w := m.Width
		if w <= 0 {
			w = 80
		}
		h := m.Height
		if h <= 0 {
			h = 24
		}
		var buf strings.Builder
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				buf.WriteString("\033[48;2;10;10;26m ")
			}
			buf.WriteString("\033[0m")
			if y < h-1 {
				buf.WriteByte('\n')
			}
		}
		bgView = buf.String()
	}

	formatted := m.renderDashboard()
	return m.Comp.Composite(bgView, formatted, m.Width, m.Height)
}
