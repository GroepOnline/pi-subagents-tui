package widget

import (
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
)

const overlayStartRow = 2

// overlayForeground composites styled text lines onto plasma background rows.
func overlayForeground(bg, fg string, width, height int) string {
	bgLines := splitTerminalLines(bg, height)
	fgLines := splitTerminalLines(fg, height)

	out := make([]string, height)
	for row := 0; row < height; row++ {
		bgLine := ""
		if row < len(bgLines) {
			bgLine = bgLines[row]
		}
		fgIdx := row - overlayStartRow
		if fgIdx >= 0 && fgIdx < len(fgLines) && strings.TrimSpace(ansi.Strip(fgLines[fgIdx])) != "" {
			out[row] = overlayRow(bgLine, fgLines[fgIdx], width)
			continue
		}
		out[row] = bgLine
	}
	return strings.Join(out, "\n")
}

func splitTerminalLines(s string, max int) []string {
	s = strings.TrimSuffix(s, "\n")
	if s == "" {
		return nil
	}
	lines := strings.Split(s, "\n")
	if max > 0 && len(lines) > max {
		lines = lines[:max]
	}
	return lines
}

func overlayRow(bgLine, fgLine string, width int) string {
	if strings.TrimSpace(ansi.Strip(fgLine)) == "" {
		return bgLine
	}
	if bgLine == "" {
		return fgLine
	}

	bgCodes := parsePlasmaBGCodes(bgLine)
	var b strings.Builder
	col := 0
	for i := 0; i < len(fgLine); {
		if fgLine[i] == '\x1b' {
			seq, next := readANSI(fgLine, i)
			b.WriteString(seq)
			i = next
			continue
		}
		r, size := utf8.DecodeRuneInString(fgLine[i:])
		if col < len(bgCodes) && r != ' ' && r != '\n' {
			b.WriteString(bgCodes[col])
		}
		b.WriteString(fgLine[i : i+size])
		if r != '\n' {
			col++
		}
		i += size
	}
	for col < width && col < len(bgCodes) {
		b.WriteString(bgCodes[col])
		b.WriteByte(' ')
		col++
	}
	return b.String()
}

func readANSI(s string, i int) (string, int) {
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

func parsePlasmaBGCodes(line string) []string {
	var codes []string
	rest := line
	for strings.Contains(rest, "\033[48;2;") {
		idx := strings.Index(rest, "\033[48;2;")
		rest = rest[idx:]
		end := strings.Index(rest, "m")
		if end < 0 {
			break
		}
		codes = append(codes, rest[:end+1])
		rest = rest[end+1:]
		if len(rest) > 0 && rest[0] == ' ' {
			rest = rest[1:]
		}
	}
	return codes
}