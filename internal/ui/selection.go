package ui

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// docPos is a 0-based (line, display-column) coordinate inside the main pane's
// rendered document content.
type docPos struct {
	line int
	col  int
}

// selection tracks an in-app mouse drag selection inside the main viewport.
type selection struct {
	dragging bool
	active   bool
	anchor   docPos
	head     docPos
}

// hasRange reports whether a non-empty selection range is currently highlighted.
func (s selection) hasRange() bool {
	return s.active && s.anchor != s.head
}

// normalized returns the selection endpoints ordered top-left to bottom-right.
func (s selection) normalized() (start, end docPos) {
	if s.anchor.line < s.head.line || (s.anchor.line == s.head.line && s.anchor.col <= s.head.col) {
		return s.anchor, s.head
	}
	return s.head, s.anchor
}

// lineRange returns the half-open display-column range [c0, c1) selected on
// lineIdx for a line of display width lineW.
func (s selection) lineRange(lineIdx, lineW int) (c0, c1 int) {
	if !s.hasRange() || lineW <= 0 {
		return 0, 0
	}
	start, end := s.normalized()
	if lineIdx < start.line || lineIdx > end.line {
		return 0, 0
	}
	switch {
	case start.line == end.line:
		c0 = clamp(start.col, 0, lineW)
		c1 = clamp(end.col+1, c0, lineW)
	case lineIdx == start.line:
		c0 = clamp(start.col, 0, lineW)
		c1 = lineW
	case lineIdx == end.line:
		c0 = 0
		c1 = clamp(end.col+1, 0, lineW)
	default:
		c0 = 0
		c1 = lineW
	}
	return c0, c1
}

// applySelection returns lines joined with "\n" with the selected column ranges
// styled using st. The input slice is not mutated.
func applySelection(lines []string, sel selection, st lipgloss.Style) string {
	if !sel.hasRange() || len(lines) == 0 {
		return strings.Join(lines, "\n")
	}
	start, end := sel.normalized()
	lo := clamp(start.line, 0, len(lines)-1)
	hi := clamp(end.line, 0, len(lines)-1)
	out := make([]string, len(lines))
	copy(out, lines)
	for i := lo; i <= hi; i++ {
		line := lines[i]
		lw := ansi.StringWidth(line)
		c0, c1 := sel.lineRange(i, lw)
		if c1 <= c0 {
			continue
		}
		prefix := ansi.Cut(line, 0, c0)
		mid := ansi.Strip(ansi.Cut(line, c0, c1))
		suffix := ansi.Cut(line, c1, lw)
		out[i] = prefix + st.Render(mid) + suffix
	}
	return strings.Join(out, "\n")
}

// extractSelection returns the plain text (ANSI stripped, trailing spaces
// trimmed per line) covered by sel across lines.
func extractSelection(lines []string, sel selection) string {
	if !sel.hasRange() || len(lines) == 0 {
		return ""
	}
	start, end := sel.normalized()
	if start.line >= len(lines) || end.line < 0 {
		return ""
	}
	lo := clamp(start.line, 0, len(lines)-1)
	hi := clamp(end.line, 0, len(lines)-1)
	parts := make([]string, 0, hi-lo+1)
	for i := lo; i <= hi; i++ {
		plain := ansi.Strip(lines[i])
		lw := ansi.StringWidth(plain)
		c0, c1 := sel.lineRange(i, lw)
		piece := ""
		if c1 > c0 {
			piece = ansi.Cut(plain, c0, c1)
		}
		parts = append(parts, strings.TrimRight(piece, " "))
	}
	return strings.Join(parts, "\n")
}
