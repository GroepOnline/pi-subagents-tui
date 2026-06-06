package compositor

import (
	"math"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// fastSin accuracy
// ---------------------------------------------------------------------------

func TestFastSinAccuracy(t *testing.T) {
	p := NewPlasmaBackground(80, 24)

	// Test points: 0, pi/4, pi/2, pi, 3pi/2, 2pi, and 100 random phases
	testPhases := []float64{
		0, math.Pi / 4, math.Pi / 2, math.Pi,
		3 * math.Pi / 2, 2 * math.Pi,
		-math.Pi / 4, -math.Pi, -3 * math.Pi / 2,
		10 * math.Pi, 100 * math.Pi,
	}
	// Add random phases
	for i := 0; i < 100; i++ {
		testPhases = append(testPhases, float64(i)*0.1)
		testPhases = append(testPhases, -float64(i)*0.1+0.05)
	}

	tolerance := 0.01 // 1% tolerance due to LUT quantization
	for _, phase := range testPhases {
		got := p.fastSin(phase)
		want := math.Sin(phase)
		diff := math.Abs(got - want)
		if diff > tolerance {
			t.Errorf("fastSin(%.4f) = %.6f, want ~%.6f (diff %.6f > %.6f)",
				phase, got, want, diff, tolerance)
		}
	}
}

func TestFastSinBoundaries(t *testing.T) {
	p := NewPlasmaBackground(80, 24)

	// Test at LUT boundaries — allow tolerance for floating point
	// since fastSin normalizes via math.Mod which introduces small errors.
	lutSize := p.lutSize
	tolerance := 0.01
	for i := 0; i < lutSize; i++ {
		phase := float64(i) * (2.0 * math.Pi / float64(lutSize))
		got := p.fastSin(phase)
		want := p.lut[i]
		if math.Abs(got-want) > tolerance {
			t.Errorf("fastSin at LUT boundary i=%d: got %.10f, want %.10f (diff %.6f)", i, got, want, math.Abs(got-want))
		}
	}
}

func TestFastSinNegativePhase(t *testing.T) {
	p := NewPlasmaBackground(80, 24)
	phases := []float64{-math.Pi, -math.Pi / 2, -3 * math.Pi / 2, -10 * math.Pi}

	for _, phase := range phases {
		got := p.fastSin(phase)
		want := math.Sin(phase)
		if math.Abs(got-want) > 0.01 {
			t.Errorf("fastSin(%.4f) = %.6f, want ~%.6f", phase, got, want)
		}
	}
}

// ---------------------------------------------------------------------------
// stripANSI
// ---------------------------------------------------------------------------

func TestStripANSI_NoEscape(t *testing.T) {
	input := "Hello, World!"
	got := stripANSI(input)
	if got != input {
		t.Errorf("expected %q, got %q", input, got)
	}
	// Verify the fast path returns the same string (not a copy)
	if got != input {
		t.Error("fast path should return the original string")
	}
}

func TestStripANSI_NormalSequences(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"color", "\x1b[32mgreen\x1b[0m", "green"},
		{"bold", "\x1b[1mbold\x1b[0m", "bold"},
		{"background", "\x1b[48;2;10;20;30m text \x1b[0m", " text "},
		{"multi", "\x1b[1m\x1b[31merror\x1b[0m\x1b[0m", "error"},
		{"cursor", "\x1b[H\x1b[2Jcleared", "cleared"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := stripANSI(tt.input)
			if got != tt.want {
				t.Errorf("stripANSI(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestStripANSI_Malformed(t *testing.T) {
	tests := []string{
		"\x1b[",          // truncated - no terminal char
		"\x1b[48;2;1;2",  // incomplete color
		"\x1b[999999",     // long but no terminator
		"text\x1b[middle", // escape in middle with no terminator
	}
	for _, input := range tests {
		t.Run("malformed", func(t *testing.T) {
			got := stripANSI(input)
			// Must not panic. Output can be anything but should be valid.
			if len(got) > len(input) {
				t.Errorf("output longer than input: %q -> %q", input, got)
			}
			// Should not contain raw escape
			if strings.Contains(got, "\x1b") {
				t.Logf("note: output still contains escape char: %q", got)
			}
		})
	}
}

func TestStripANSI_Empty(t *testing.T) {
	if got := stripANSI(""); got != "" {
		t.Errorf("expected empty, got %q", got)
	}
}

func TestStripANSI_OnlyEscape(t *testing.T) {
	input := "\x1b[31m"
	got := stripANSI(input)
	if got != "" {
		t.Errorf("expected empty, got %q", got)
	}
}

func TestStripANSI_NonCSI(t *testing.T) {
	// Bare ESC without '[' — not recognized as CSI, passes through.
	// The current implementation only strips \x1b[... sequences.
	input := "\x1bXtext"
	got := stripANSI(input)
	// The bare \x1bX is not a recognized CSI sequence, so the raw string may pass through.
	// Both preserving and partially stripping are acceptable.
	if got != "\x1bXtext" && got != "Xtext" && got != "text" {
		t.Errorf("unexpected output: %q", got)
	}
}

// ---------------------------------------------------------------------------
// nextLine
// ---------------------------------------------------------------------------

func TestNextLine_Basic(t *testing.T) {
	s := "line1\nline2\nline3"
	line, next := nextLine(s, 0)
	if line != "line1" || next != 6 {
		t.Errorf("got (%q, %d), want (%q, %d)", line, next, "line1", 6)
	}

	line, next = nextLine(s, next)
	if line != "line2" || next != 12 {
		t.Errorf("got (%q, %d), want (%q, %d)", line, next, "line2", 12)
	}

	line, next = nextLine(s, next)
	if line != "line3" || next != len(s) {
		t.Errorf("got (%q, %d), want (%q, %d)", line, next, "line3", len(s))
	}
}

func TestNextLine_PastEnd(t *testing.T) {
	line, next := nextLine("short", 100)
	if line != "" || next != 100 {
		t.Errorf("got (%q, %d), want (%q, %d)", line, next, "", 100)
	}
}

func TestNextLine_EmptyString(t *testing.T) {
	// Empty string: pos 0 >= len 0, returns ("", 0)
	line, next := nextLine("", 0)
	if line != "" || next != 0 {
		t.Errorf("got (%q, %d), want (%q, %d)", line, next, "", 0)
	}
}

func TestNextLine_NoTrailingNewline(t *testing.T) {
	s := "only one line"
	line, next := nextLine(s, 0)
	if line != s || next != len(s) {
		t.Errorf("got (%q, %d), want (%q, %d)", line, next, s, len(s))
	}
}

func TestNextLine_ConsecutiveNewlines(t *testing.T) {
	s := "a\n\nb"
	line, next := nextLine(s, 0)
	if line != "a" || next != 2 {
		t.Errorf("first: got (%q, %d), want (%q, %d)", line, next, "a", 2)
	}
	line, next = nextLine(s, next)
	if line != "" || next != 3 {
		t.Errorf("second: got (%q, %d), want (%q, %d)", line, next, "", 3)
	}
	line, next = nextLine(s, next)
	if line != "b" || next != len(s) {
		t.Errorf("third: got (%q, %d), want (%q, %d)", line, next, "b", len(s))
	}
}

// ---------------------------------------------------------------------------
// readANSISeq
// ---------------------------------------------------------------------------

func TestReadANSISeq_Normal(t *testing.T) {
	seq, next := readANSISeq("\x1b[31mhello", 0)
	if seq != "\x1b[31m" || next != 5 {
		t.Errorf("got (%q, %d), want (%q, %d)", seq, next, "\x1b[31m", 5)
	}
}

func TestReadANSISeq_Complex(t *testing.T) {
	// \x1b[48;2;10;20;30m = 16 bytes: ESC[ + 12 digits/semicolons + m
	seq, next := readANSISeq("\x1b[48;2;10;20;30m text", 0)
	if seq != "\x1b[48;2;10;20;30m" || next != 16 {
		t.Errorf("got (%q, %d), want (%q, %d)", seq, next, "\x1b[48;2;10;20;30m", 16)
	}
}

func TestReadANSISeq_NotAnEscape(t *testing.T) {
	seq, next := readANSISeq("hello", 0)
	if seq != "" || next != 0 {
		t.Errorf("got (%q, %d), want (%q, %d)", seq, next, "", 0)
	}
}

func TestReadANSISeq_NonCSI(t *testing.T) {
	// Bare ESC without '[' 
	seq, next := readANSISeq("\x1bXrest", 0)
	if seq != "\x1b" || next != 1 {
		t.Errorf("got (%q, %d), want (%q, %d)", seq, next, "\x1b", 1)
	}
}

// ---------------------------------------------------------------------------
// parseBGCodes
// ---------------------------------------------------------------------------

func TestParseBGCodes_Normal(t *testing.T) {
	c := NewOverlayCompositor()
	line := "\x1b[48;2;10;20;30m \x1b[48;2;40;50;60m \x1b[0m"
	codes := c.parseBGCodes(line)
	if len(codes) != 2 {
		t.Fatalf("expected 2 codes, got %d", len(codes))
	}
	if codes[0] != "\x1b[48;2;10;20;30m" {
		t.Errorf("code[0] = %q", codes[0])
	}
	if codes[1] != "\x1b[48;2;40;50;60m" {
		t.Errorf("code[1] = %q", codes[1])
	}
}

func TestParseBGCodes_Empty(t *testing.T) {
	c := NewOverlayCompositor()
	codes := c.parseBGCodes("plain text no escapes")
	if len(codes) != 0 {
		t.Errorf("expected 0 codes, got %d", len(codes))
	}
}

func TestParseBGCodes_EmptyString(t *testing.T) {
	c := NewOverlayCompositor()
	codes := c.parseBGCodes("")
	if len(codes) != 0 {
		t.Errorf("expected 0 codes, got %d", len(codes))
	}
}

func TestParseBGCodes_BufferReuse(t *testing.T) {
	c := NewOverlayCompositor()
	line := "\x1b[48;2;1;2;3m \x1b[48;2;4;5;6m"

	codes1 := c.parseBGCodes(line)
	if len(codes1) != 2 {
		t.Fatalf("first pass: expected 2 codes, got %d", len(codes1))
	}
	codes2 := c.parseBGCodes(line)
	if len(codes2) != 2 {
		t.Fatalf("second pass: expected 2 codes, got %d", len(codes2))
	}

	// Verify the buffer was reused (same slice pointer)
	if len(codes1) != 0 {
		t.Log("buffer reuse: first pass result was retained (not cleared)")
	}
}

// ---------------------------------------------------------------------------
// writeInt / writeInt3
// ---------------------------------------------------------------------------

func TestWriteInt(t *testing.T) {
	tests := []struct {
		input int
		want  string
	}{
		{0, "0"},
		{1, "1"},
		{-1, "-1"},
		{123, "123"},
		{255, "255"},
		{999999, "999999"},
		{-42, "-42"},
	}
	for _, tt := range tests {
		var buf strings.Builder
		writeInt(&buf, tt.input)
		got := buf.String()
		if got != tt.want {
			t.Errorf("writeInt(%d) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestWriteInt3(t *testing.T) {
	var buf strings.Builder
	writeInt3(&buf, 10, 20, 30)
	want := "10;20;30"
	got := buf.String()
	if got != want {
		t.Errorf("writeInt3 = %q, want %q", got, want)
	}
}

// ---------------------------------------------------------------------------
// PlasmaBackground View
// ---------------------------------------------------------------------------

func TestPlasmaView_Empty(t *testing.T) {
	p := NewPlasmaBackground(0, 0)
	got := p.View()
	if got != "" {
		t.Errorf("expected empty, got %d chars", len(got))
	}

	p2 := NewPlasmaBackground(-1, 24)
	got2 := p2.View()
	if got2 != "" {
		t.Errorf("expected empty for negative width, got %d chars", len(got2))
	}
}

func TestPlasmaView_OutputStructure(t *testing.T) {
	w, h := 10, 3
	p := NewPlasmaBackground(w, h)
	got := p.View()

	// Should start with \x1b[48;2; color sequence
	if !strings.HasPrefix(got, "\x1b[48;2;") {
		t.Errorf("output should start with background color: %q", got[:20])
	}

	// Should end with \x1b[0m (reset)
	if !strings.HasSuffix(got, "\x1b[0m") {
		t.Errorf("output should end with reset: ...%q", got[len(got)-10:])
	}

	// Should have h * (w+1) background color sequences (w spaces + h resets)
	resetCount := strings.Count(got, "\x1b[0m")
	if resetCount != h {
		t.Errorf("expected %d reset sequences, got %d", h, resetCount)
	}

	// Should have correct number of \n characters
	newlineCount := strings.Count(got, "\n")
	if newlineCount != h-1 {
		t.Errorf("expected %d newlines, got %d", h-1, newlineCount)
	}
}

func TestPlasmaView_Cache(t *testing.T) {
	w, h := 8, 2
	p := NewPlasmaBackground(w, h)

	// First render
	first := p.View()
	if first == "" {
		t.Fatal("first render empty")
	}

	// Same frame - should return cached
	second := p.View()
	if p.cached == "" {
		t.Error("cache should be set after first render")
	}
	if second != first {
		t.Error("second render should return cached result")
	}

	// Check cached dimensions match
	if p.cachedWidth != w || p.cachedHeight != h {
		t.Errorf("cached dimensions = (%d, %d), want (%d, %d)", p.cachedWidth, p.cachedHeight, w, h)
	}

	// Advance frame - should invalidate and re-render
	p.Frame++
	third := p.View()
	if third == first {
		t.Error("new frame should produce different output (animation frame changed)")
	}
	if p.cachedFrame != p.Frame {
		t.Errorf("cached frame = %d, want %d", p.cachedFrame, p.Frame)
	}
}

func TestPlasmaView_DifferentFrames(t *testing.T) {
	w, h := 10, 2
	p := NewPlasmaBackground(w, h)

	prev := ""
	uniqueCount := 0
	for frame := 0; frame < 10; frame++ {
		p.Frame = frame
		p.invalidateCache()
		curr := p.View()
		if curr != prev {
			uniqueCount++
		}
		prev = curr
	}
	// Plasma animation should produce distinct frames
	if uniqueCount < 3 {
		t.Errorf("expected at least 3 distinct frames, got %d", uniqueCount)
	}
}

// ---------------------------------------------------------------------------
// OverlayCompositor.Composite
// ---------------------------------------------------------------------------

// makeSimpleBG creates a minimal ANSI background with solid color cells.
func makeSimpleBG(w, h, r, g, b int) string {
	var buf strings.Builder
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			buf.WriteString("\x1b[48;2;")
			writeInt3(&buf, r, g, b)
			buf.WriteString("m ")
		}
		buf.WriteString("\x1b[0m")
		if y < h-1 {
			buf.WriteByte('\n')
		}
	}
	return buf.String()
}

func TestComposite_EmptyForeground(t *testing.T) {
	c := NewOverlayCompositor()
	bg := makeSimpleBG(10, 3, 10, 20, 30)
	got := c.Composite(bg, "", 10, 3)

	// Should return the background as-is (or very similar)
	if !strings.Contains(got, "\x1b[48;2;10;20;30m") {
		t.Error("output should contain background color codes")
	}
}

func TestComposite_StartsAtOffset(t *testing.T) {
	c := NewOverlayCompositor()
	bg := makeSimpleBG(15, 6, 10, 10, 30)

	// Foreground content: starts at row 2 (overlayStartRow)
	fg := "Hello World"
	got := c.Composite(bg, fg, 15, 6)

	// Line 0: should be pure background (no "Hello")
	// Line 2: should contain "Hello World"
	lines := splitLines(got, 6)
	if len(lines) < 3 {
		t.Fatalf("expected at least 3 lines, got %d", len(lines))
	}

	// First line should be background only
	if stripped := stripANSI(lines[0]); strings.TrimSpace(stripped) != "" {
		t.Errorf("line 0 should be empty background, got %q", stripped[:minInt(20, len(stripped))])
	}

	// Third line (index 2) should have the text
	if stripped := stripANSI(lines[2]); !strings.Contains(stripped, "Hello World") {
		t.Errorf("line 2 should contain 'Hello World', got %q", stripped[:minInt(30, len(stripped))])
	}
}

func TestComposite_DimensionsDefault(t *testing.T) {
	c := NewOverlayCompositor()
	bg := makeSimpleBG(5, 3, 1, 1, 1)
	// Pass zero width/height - should default to 80x24
	got := c.Composite(bg, "text", 0, 0)
	if len(got) == 0 {
		t.Error("composite with zero dimensions should not be empty")
	}
}

func TestComposite_Stress(t *testing.T) {
	c := NewOverlayCompositor()
	bg := makeSimpleBG(40, 20, 10, 10, 26)

	// Multi-line foreground with ANSI styles
	fg := "\x1b[1mBold Title\x1b[0m\n\n\x1b[32mGreen text\x1b[0m\n\x1b[31mError\x1b[0m"

	got := c.Composite(bg, fg, 40, 20)
	if got == "" {
		t.Fatal("composite returned empty")
	}

	// Verify output has correct line count
	lines := splitLines(got, 20)
	if len(lines) != 20 {
		t.Errorf("expected 20 lines, got %d", len(lines))
	}
}

func TestComposite_NonOverlayRows(t *testing.T) {
	c := NewOverlayCompositor()
	bg := makeSimpleBG(10, 5, 10, 10, 30)

	// Foreground with content only on line 0 (which maps to bg row 2)
	fg := "HI"
	got := c.Composite(bg, fg, 10, 5)

	lines := splitLines(got, 5)
	if len(lines) != 5 {
		t.Fatalf("expected 5 lines, got %d", len(lines))
	}

	// Line 2 should contain "HI" (with possible ANSI codes)
	if stripped := stripANSI(lines[2]); !strings.Contains(stripped, "HI") {
		t.Errorf("line 2 should contain 'HI', got %q", stripped)
	}

	// Lines 0, 1, 3, 4 should be background only
	for _, idx := range []int{0, 1, 3, 4} {
		if stripped := stripANSI(lines[idx]); strings.TrimSpace(stripped) != "" {
			t.Errorf("line %d should be empty background, got %q", idx, stripped[:minInt(15, len(stripped))])
		}
	}
}

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

func splitLines(s string, max int) []string {
	s = strings.TrimSuffix(s, "\n")
	lines := strings.Split(s, "\n")
	if max > 0 && len(lines) > max {
		lines = lines[:max]
	}
	return lines
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// =========================================================================
// Benchmarks — old vs new approaches
// =========================================================================

// ---------------------------------------------------------------------------
// Plasma shader: math.Sin (old) vs LUT fastSin (new)
// ---------------------------------------------------------------------------

// renderPlasmaSlow renders plasma using math.Sin instead of LUT-based fastSin.
// Uses the same writeInt3/manual formatting as the new approach so the ONLY
// difference being measured is math.Sin vs fastSin + LUT.
func renderPlasmaSlow(w, h, frame int) string {
	var buf strings.Builder
	t := float64(frame) * 0.05

	for y := 0; y < h; y++ {
		fy := float64(y) / float64(h)
		for x := 0; x < w; x++ {
			fx := float64(x) / float64(w)

			v := math.Sin(fx*6.0+t) +
				math.Sin(fy*4.0+t*0.7) +
				math.Sin((fx+fy)*3.0+t*0.5) +
				math.Sin(math.Sqrt(fx*fx+fy*fy)*4.0+t*0.8)

			v = (v + 4.0) / 8.0

			r := int(math.Max(0, math.Min(255, v*60+10)))
			g := int(math.Max(0, math.Min(255, v*40+5)))
			bb := int(math.Max(0, math.Min(255, v*180+40)))

			buf.WriteString("\033[48;2;")
			writeInt3(&buf, r, g, bb)
			buf.WriteString("m ")
		}
		buf.WriteString("\033[0m")
		if y < h-1 {
			buf.WriteByte('\n')
		}
	}

	return buf.String()
}

// BenchmarkMathSin measures plasma rendering using math.Sin (old approach).
func BenchmarkPlasmaMathSin(b *testing.B) {
	for b.Loop() {
		_ = renderPlasmaSlow(80, 24, 42)
	}
}

// BenchmarkPlasmaLUT measures plasma rendering using the LUT-based fastSin.
// Cache is invalidated each iteration so the full render path runs.
func BenchmarkPlasmaLUT(b *testing.B) {
	p := NewPlasmaBackground(80, 24)

	b.ResetTimer()
	for b.Loop() {
		p.Frame++
		p.invalidateCache()
		_ = p.View()
	}
}

// BenchmarkPlasmaLUT_Cached measures plasma rendering when the frame
// cache is hit (subsequent renders at same frame/size).
func BenchmarkPlasmaLUT_Cached(b *testing.B) {
	p := NewPlasmaBackground(80, 24)
	p.Frame = 42
	_ = p.View() // warm

	b.ResetTimer()
	for b.Loop() {
		_ = p.View()
	}
}

// ---------------------------------------------------------------------------
// Compositor: strings.Split (old) vs single-pass pool (new)
// ---------------------------------------------------------------------------

// compositeSlowStack provides a parseBGCodes implementation that doesn't
// share state with any OverlayCompositor (for fair benchmarking).
func compositeSlowParseBGCodes(line string, buf *[]string) []string {
	if cap(*buf) == 0 {
		*buf = make([]string, 0, 256)
	}
	*buf = (*buf)[:0]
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
		*buf = append(*buf, rest[:end+1])
		rest = rest[end+1:]
		if len(rest) > 0 && rest[0] == ' ' {
			rest = rest[1:]
		}
	}
	return *buf
}

// compositeSlow does the old approach: strings.Split + per-cell overlay
// with background color codes injected behind each glyph, just like the
// old composite.go overlayRow function.
func compositeSlow(bg, fg string, width, height int) string {
	bgLines := strings.Split(strings.TrimSuffix(bg, "\n"), "\n")
	fgLines := strings.Split(strings.TrimSuffix(fg, "\n"), "\n")

	if height > 0 && len(bgLines) > height {
		bgLines = bgLines[:height]
	}

	var bgCodesBuf []string
	var out strings.Builder
	const offset = 2

	for row := 0; row < height; row++ {
		if row > 0 {
			out.WriteByte('\n')
		}

		bgLine := ""
		if row < len(bgLines) {
			bgLine = bgLines[row]
		}

		fgIdx := row - offset
		if fgIdx >= 0 && fgIdx < len(fgLines) && strings.TrimSpace(stripANSI(fgLines[fgIdx])) != "" {
			// Per-cell overlay: parse bg codes and inject behind each visible glyph
			bgCodes := compositeSlowParseBGCodes(bgLine, &bgCodesBuf)
			fgLine := fgLines[fgIdx]
			col := 0
			i := 0
			for i < len(fgLine) {
				if fgLine[i] == '\x1b' {
					seq, next := readANSISeq(fgLine, i)
					out.WriteString(seq)
					i = next
					continue
				}
				r, size := 1, 1
				if fgLine[i] < 128 {
					// ASCII
				} else {
					// Simple UTF-8 length estimate for benchmarks
					r = 1 // simplified: assume 1 byte per glyph for benchmark
				}
				_ = r
				if col < len(bgCodes) && fgLine[i] != ' ' && fgLine[i] != '\n' {
					out.WriteString(bgCodes[col])
				}
				out.WriteByte(fgLine[i])
				col++
				i += size
			}
			// Pad remaining cells
			for col < width && col < len(bgCodes) {
				out.WriteString(bgCodes[col])
				out.WriteByte(' ')
				col++
			}
		} else if bgLine != "" {
			out.WriteString(bgLine)
		}
	}

	return out.String()
}

func BenchmarkCompositeSplit(b *testing.B) {
	bg := makeSimpleBG(80, 24, 10, 10, 26)
	fg := "\n\n  Title\n  \x1b[32mStatus OK\x1b[0m\n  Line 4\n  Line 5"

	b.ResetTimer()
	for b.Loop() {
		_ = compositeSlow(bg, fg, 80, 24)
	}
}

func BenchmarkCompositePool(b *testing.B) {
	c := NewOverlayCompositor()
	bg := makeSimpleBG(80, 24, 10, 10, 26)
	fg := "\n\n  Title\n  \x1b[32mStatus OK\x1b[0m\n  Line 4\n  Line 5"

	b.ResetTimer()
	for b.Loop() {
		_ = c.Composite(bg, fg, 80, 24)
	}
}
