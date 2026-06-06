// Package compositor provides high-performance terminal compositing:
// plasma background rendering with LUT optimization and foreground overlay.
package compositor

import (
	"math"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
)

// ---------------------------------------------------------------------------
// Builder pool for zero-allocation string construction
// ---------------------------------------------------------------------------

var builderPool = sync.Pool{
	New: func() any { return &strings.Builder{} },
}

func getBuilder() *strings.Builder {
	b := builderPool.Get().(*strings.Builder)
	b.Reset()
	return b
}

func putBuilder(b *strings.Builder) {
	builderPool.Put(b)
}

// ---------------------------------------------------------------------------
// Plasma mode — determines the color palette
// ---------------------------------------------------------------------------

// PlasmaMode selects the color scheme for the plasma background.
type PlasmaMode int

const (
	PlasmaCyber     PlasmaMode = iota // deep blue/purple (classic)
	PlasmaFire                        // red/orange flame
	PlasmaAurora                      // green/teal aurora
	PlasmaOcean                       // blue/cyan ocean
	PlasmaGrayscale                   // monochrome
	PlasmaTheme                       // auto-follow active theme
)

// PlasmaModeCount is the number of selectable plasma modes.
const PlasmaModeCount = 6

func (m PlasmaMode) String() string {
	switch m {
	case PlasmaFire:
		return "fire"
	case PlasmaAurora:
		return "aurora"
	case PlasmaOcean:
		return "ocean"
	case PlasmaGrayscale:
		return "grayscale"
	case PlasmaTheme:
		return "theme"
	default:
		return "cyber"
	}
}

// ---------------------------------------------------------------------------
// Plasma speed — controls animation frame multiplier
// ---------------------------------------------------------------------------

// PlasmaSpeed controls the animation rate.
type PlasmaSpeed float64

const (
	PlasmaSlow   PlasmaSpeed = 0.020
	PlasmaNormal PlasmaSpeed = 0.050
	PlasmaFast   PlasmaSpeed = 0.100
)

// PlasmaSpeedCount is the number of speed levels.
const PlasmaSpeedCount = 3

func (s PlasmaSpeed) String() string {
	switch s {
	case PlasmaSlow:
		return "slow"
	case PlasmaFast:
		return "fast"
	default:
		return "normal"
	}
}

// CycleSpeed returns the next speed level.
func (s PlasmaSpeed) CycleSpeed() PlasmaSpeed {
	switch s {
	case PlasmaSlow:
		return PlasmaNormal
	case PlasmaNormal:
		return PlasmaFast
	default:
		return PlasmaSlow
	}
}

// ---------------------------------------------------------------------------
// PlasmaBackground with LUT optimization, multicolor, and multi-wave
// ---------------------------------------------------------------------------

// PlasmaBackground renders an animated plasma gradient background using a
// pre-computed sine lookup table with bilinear interpolation.
type PlasmaBackground struct {
	Width  int
	Height int
	Frame  int
	Done   chan struct{}

	// Plasma customization
	Mode  PlasmaMode
	Speed PlasmaSpeed

	// Theme-follow colors (used when Mode == PlasmaTheme)
	themeR1, themeG1, themeB1 float64 // dark end
	themeR2, themeG2, themeB2 float64 // bright end

	// LUT: pre-computed sine values [0..LUTSize) => [-1..1]
	lut      []float64
	lutSize  int
	lutScale float64

	// Cached background when nothing changed
	cached        string
	cachedWidth   int
	cachedHeight  int
	cachedFrame   int
	cachedMode    PlasmaMode
	cachedSpeed   PlasmaSpeed
}

const defaultLUTSize = 4096

// NewPlasmaBackground creates a plasma renderer with the given dimensions.
func NewPlasmaBackground(width, height int) *PlasmaBackground {
	p := &PlasmaBackground{
		Width:   width,
		Height:  height,
		Done:    make(chan struct{}),
		lutSize: defaultLUTSize,
		Mode:    PlasmaCyber,
		Speed:   PlasmaNormal,
	}
	p.lut = make([]float64, p.lutSize)
	p.lutScale = 2.0 * math.Pi / float64(p.lutSize)
	for i := 0; i < p.lutSize; i++ {
		p.lut[i] = math.Sin(float64(i) * p.lutScale)
	}
	return p
}

// fastSin returns a bilinear-interpolated sine from the LUT.
func (p *PlasmaBackground) fastSin(phase float64) float64 {
	// Normalize phase to [0, 2*pi)
	phase = math.Mod(phase, 2.0*math.Pi)
	if phase < 0 {
		phase += 2.0 * math.Pi
	}
	idx := phase / p.lutScale
	i0 := int(idx)
	i1 := (i0 + 1) % p.lutSize
	frac := idx - float64(i0)
	return p.lut[i0] + (p.lut[i1]-p.lut[i0])*frac
}

// Init returns a tick command.
func (p *PlasmaBackground) Init() tea.Cmd {
	return p.tickCmd()
}

// Update handles resize and tick messages.
func (p *PlasmaBackground) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		p.Width = msg.Width
		p.Height = msg.Height
		p.invalidateCache()
	case tickMsg:
		p.Frame++
		return p, p.tickCmd()
	}
	return p, nil
}

// Stop cancels the animation loop.
func (p *PlasmaBackground) Stop() {
	select {
	case <-p.Done:
	default:
		close(p.Done)
	}
}

// Reset restarts the animation loop after a Stop().
func (p *PlasmaBackground) Reset() {
	p.Done = make(chan struct{})
	p.invalidateCache()
}

func (p *PlasmaBackground) invalidateCache() {
	p.cached = ""
}

// InvalidateCache clears the rendered cache so the next View() regenerates.
func (p *PlasmaBackground) InvalidateCache() {
	p.invalidateCache()
}

// SetThemeColors sets custom dark/bright endpoints for PlasmaTheme mode.
// r1,g1,b1 = dark color (v→0), r2,g2,b2 = bright color (v→1)
func (p *PlasmaBackground) SetThemeColors(r1, g1, b1, r2, g2, b2 int) {
	p.themeR1 = float64(r1)
	p.themeG1 = float64(g1)
	p.themeB1 = float64(b1)
	p.themeR2 = float64(r2)
	p.themeG2 = float64(g2)
	p.themeB2 = float64(b2)
}

// plasmaColorRGB returns RGB values for a normalized plasma value [0..1]
// based on the current mode. The Theme mode uses the provided palette.
func (p *PlasmaBackground) plasmaColorRGB(mode PlasmaMode, v float64) (r, g, b int) {
	switch mode {
	case PlasmaFire:
		r = int(clamp(v*400-50, 0, 255))
		g = int(clamp(v*300-30, 0, 180))
		b = int(clamp(v*100-20, 0, 60))
	case PlasmaAurora:
		r = int(clamp(v*100-10, 0, 100))
		g = int(clamp(v*300-20, 0, 255))
		b = int(clamp(v*200-10, 0, 200))
	case PlasmaOcean:
		r = int(clamp(v*60+5, 0, 120))
		g = int(clamp(v*180+10, 0, 220))
		b = int(clamp(v*250+20, 0, 255))
	case PlasmaGrayscale:
		gray := int(clamp(v*200+10, 0, 235))
		r, g, b = gray, gray, gray
	case PlasmaTheme:
		r = int(clamp(p.themeR1+(p.themeR2-p.themeR1)*v, 0, 255))
		g = int(clamp(p.themeG1+(p.themeG2-p.themeG1)*v, 0, 255))
		b = int(clamp(p.themeB1+(p.themeB2-p.themeB1)*v, 0, 255))
	default:
		r = int(clamp(v*60+10, 0, 180))
		g = int(clamp(v*40+5, 0, 100))
		b = int(clamp(v*180+40, 0, 255))
	}
	return
}

func clamp(x, lo, hi float64) float64 {
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}

// View renders the plasma background. Caches output when nothing changed.
func (p *PlasmaBackground) View() string {
	if p.Width <= 0 || p.Height <= 0 {
		return ""
	}
	if p.cached != "" &&
		p.Width == p.cachedWidth && p.Height == p.cachedHeight &&
		p.Frame == p.cachedFrame && p.Mode == p.cachedMode && p.Speed == p.cachedSpeed {
		return p.cached
	}

	buf := getBuilder()
	defer putBuilder(buf)

	t := float64(p.Frame) * float64(p.Speed)

	for y := 0; y < p.Height; y++ {
		fy := float64(y) / float64(p.Height)
		for x := 0; x < p.Width; x++ {
			fx := float64(x) / float64(p.Width)

			// 6-wave plasma with rich interference patterns
			v := p.fastSin(fx*6.0+t) +
				p.fastSin(fy*4.0+t*0.7) +
				p.fastSin((fx+fy)*3.0+t*0.5) +
				p.fastSin(math.Sqrt(fx*fx+fy*fy)*4.0+t*0.8) +
				p.fastSin(fx*8.5-t*1.1)*0.6 +
				p.fastSin(fy*7.0+t*0.35)*0.6

			v = (v + 5.2) / 10.4 // normalize 6-wave sum to [0..1]

			r, g, bb := p.plasmaColorRGB(p.Mode, v)

			buf.WriteString("\033[48;2;")
			writeInt3(buf, r, g, bb)
			buf.WriteString("m ")
		}
		buf.WriteString("\033[0m")
		if y < p.Height-1 {
			buf.WriteByte('\n')
		}
	}

	p.cached = buf.String()
	p.cachedWidth = p.Width
	p.cachedHeight = p.Height
	p.cachedFrame = p.Frame
	p.cachedMode = p.Mode
	p.cachedSpeed = p.Speed
	return p.cached
}

func writeInt3(buf *strings.Builder, a, b, c int) {
	writeInt(buf, a)
	buf.WriteByte(';')
	writeInt(buf, b)
	buf.WriteByte(';')
	writeInt(buf, c)
}

var digits = [10]byte{'0', '1', '2', '3', '4', '5', '6', '7', '8', '9'}

func writeInt(buf *strings.Builder, n int) {
	if n == 0 {
		buf.WriteByte('0')
		return
	}
	if n < 0 {
		buf.WriteByte('-')
		n = -n
	}
	var tmp [16]byte
	i := len(tmp)
	for n > 0 {
		i--
		tmp[i] = digits[n%10]
		n /= 10
	}
	buf.Write(tmp[i:])
}

// tickMsg is sent on every animation frame.
type tickMsg struct{}

func (p *PlasmaBackground) tickCmd() tea.Cmd {
	return func() tea.Msg {
		timer := time.NewTimer(16 * time.Millisecond)
		defer timer.Stop()
		select {
		case <-timer.C:
			return tickMsg{}
		case <-p.Done:
			return nil
		}
	}
}

// ---------------------------------------------------------------------------
// OverlayCompositor with sync.Pool optimization
// ---------------------------------------------------------------------------

const overlayStartRow = 2

// OverlayCompositor composites styled foreground text onto the plasma background.
type OverlayCompositor struct {
	bgCodeBuf []string // reusable buffer for parsed bg codes
}

// NewOverlayCompositor creates a new compositor.
func NewOverlayCompositor() *OverlayCompositor {
	return &OverlayCompositor{}
}

// Reset releases cached resources.
func (c *OverlayCompositor) Reset() {
	c.bgCodeBuf = nil
}

// Composite layers the foreground text on top of the plasma background.
// This single-pass algorithm avoids strings.Split and minimizes allocations.
func (c *OverlayCompositor) Composite(bg, fg string, width, height int) string {
	if width <= 0 {
		width = 80
	}
	if height <= 0 {
		height = 24
	}

	buf := getBuilder()
	defer putBuilder(buf)

	// Parse background into lines, then for each row decide whether to overlay.
	bgRemain := strings.TrimSuffix(bg, "\n")
	fgRemain := strings.TrimSuffix(fg, "\n")

	row := 0
	bgPos := 0
	fgPos := 0

	for row < height {
		if row > 0 {
			buf.WriteByte('\n')
		}

		// Get background line
		bgLine, bgNext := nextLine(bgRemain, bgPos)
		bgPos = bgNext

		// Get foreground line (offset by overlayStartRow)
		fgRow := row - overlayStartRow
		var fgLine string
		if fgRow >= 0 && fgPos < len(fgRemain) {
			var fgNext int
			fgLine, fgNext = nextLine(fgRemain, fgPos)
			fgPos = fgNext
		}

		if fgLine != "" && strings.TrimSpace(stripANSI(fgLine)) != "" {
			c.compositeRow(buf, bgLine, fgLine, width)
		} else if bgLine != "" {
			buf.WriteString(bgLine)
		}
		row++
	}

	return buf.String()
}

// nextLine extracts the next line from s starting at position pos.
func nextLine(s string, pos int) (string, int) {
	if pos >= len(s) {
		return "", pos
	}
	start := pos
	for pos < len(s) && s[pos] != '\n' {
		pos++
	}
	if pos > start {
		return s[start:pos], min(pos+1, len(s))
	}
	return "", min(pos+1, len(s))
}

// stripANSI removes ANSI escape sequences for checking if a line is empty.
func stripANSI(s string) string {
	if !strings.Contains(s, "\x1b") {
		return s
	}
	var buf strings.Builder
	buf.Grow(len(s))
	i := 0
	for i < len(s) {
		if s[i] == '\x1b' && i+1 < len(s) && s[i+1] == '[' {
			j := i + 2
			for j < len(s) {
				c := s[j]
				if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') {
					i = j + 1
					break
				}
				j++
			}
			if j == len(s) {
				i++
			}
		} else {
			buf.WriteByte(s[i])
			i++
		}
	}
	return buf.String()
}

// compositeRow writes a single row with foreground glyphs overlaid on background colors.
func (c *OverlayCompositor) compositeRow(buf *strings.Builder, bgLine, fgLine string, width int) {
	bgCodes := c.parseBGCodes(bgLine)
	col := 0
	i := 0

	for i < len(fgLine) {
		if fgLine[i] == '\x1b' {
			seq, next := readANSISeq(fgLine, i)
			buf.WriteString(seq)
			i = next
			continue
		}
		r, size := utf8.DecodeRuneInString(fgLine[i:])
		if col < len(bgCodes) && r != ' ' && r != '\n' {
			buf.WriteString(bgCodes[col])
		}
		buf.WriteString(fgLine[i : i+size])
		if r != '\n' {
			col++
		}
		i += size
	}

	// Pad remaining cells with background color
	for col < width && col < len(bgCodes) {
		buf.WriteString(bgCodes[col])
		buf.WriteByte(' ')
		col++
	}
}

func readANSISeq(s string, i int) (string, int) {
	if i >= len(s) || s[i] != '\x1b' {
		return "", i
	}
	if i+1 < len(s) && s[i+1] == '[' {
		j := i + 2
		for j < len(s) {
			c := s[j]
			if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') {
				return s[i : j+1], j + 1
			}
			j++
		}
	}
	return s[i : i+1], i + 1
}

// parseBGCodes extracts background color sequences from a plasma line.
func (c *OverlayCompositor) parseBGCodes(line string) []string {
	if cap(c.bgCodeBuf) == 0 {
		c.bgCodeBuf = make([]string, 0, 256)
	}
	c.bgCodeBuf = c.bgCodeBuf[:0]
	rest := line
	for {
		idx := strings.Index(rest, "\033[48;2;")
		if idx < 0 {
			break
		}
		rest = rest[idx:]
		end := strings.Index(rest, "m")
		if end < 0 {
			break
		}
		c.bgCodeBuf = append(c.bgCodeBuf, rest[:end+1])
		rest = rest[end+1:]
		if len(rest) > 0 && rest[0] == ' ' {
			rest = rest[1:]
		}
	}
	return c.bgCodeBuf
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
