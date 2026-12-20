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
	single   bool
	anchor   docPos
	head     docPos
}

// hasRange reports whether a non-empty selection range is currently highlighted.
func (s selection) hasRange() bool {
	return s.active && (s.single || s.anchor != s.head)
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
// styled using st. The input slice is not mutated. rows may be nil; otherwise
// chrome rows are never styled and each row's styled range starts no earlier
// than its first selectable column.
func applySelection(lines []string, rows []rowMeta, sel selection, st lipgloss.Style) string {
	return applySelectionWithMethod(lines, rows, sel, st, ansi.WcWidth)
}

func applySelectionWithMethod(lines []string, rows []rowMeta, sel selection, st lipgloss.Style, wm ansi.Method) string {
	if !sel.hasRange() || len(lines) == 0 {
		return strings.Join(lines, "\n")
	}
	start, end := sel.normalized()
	lo := clamp(start.line, 0, len(lines)-1)
	hi := clamp(end.line, 0, len(lines)-1)
	out := make([]string, len(lines))
	copy(out, lines)
	for i := lo; i <= hi; i++ {
		rm := rowAt(rows, i)
		if rm.chrome {
			continue
		}
		line := lines[i]
		lw := cellWidth(line, wm)
		c0, c1 := sel.lineRange(i, lw)
		c0 = max(c0, rm.start)
		if rm.end > 0 {
			c1 = min(c1, rm.end)
		}
		if c1 <= c0 {
			continue
		}
		prefix := cutWidth(line, 0, c0, wm)
		mid := ansi.Strip(cutWidth(line, c0, c1, wm))
		suffix := cutWidth(line, c1, lw, wm)
		out[i] = prefix + st.Render(mid) + suffix
	}
	return strings.Join(out, "\n")
}

// extractSelection returns the plain text (ANSI stripped, trailing spaces
// trimmed per line) covered by sel across lines. rows may be nil; otherwise
// chrome rows contribute nothing, each row's text starts no earlier than its
// first selectable column, and soft-wrap continuation rows are joined to the
// row before them without a newline.
func extractSelection(lines []string, rows []rowMeta, sel selection) string {
	return extractSelectionWithMethod(lines, rows, sel, ansi.WcWidth)
}

func extractSelectionWithMethod(lines []string, rows []rowMeta, sel selection, wm ansi.Method) string {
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
	prev := -1 // index of the last row whose text went into parts
	prevReachedEnd := false
	for i := lo; i <= hi; i++ {
		rm := rowAt(rows, i)
		if rm.chrome {
			continue
		}
		plain := ansi.Strip(lines[i])
		lw := cellWidth(plain, wm)
		c0, c1 := sel.lineRange(i, lw)
		c0 = max(c0, rm.start)
		if rm.start > 0 && c1 <= c0 {
			// Only gutter or sign cells of a diff row were covered.
			continue
		}
		endCol := c1
		if rm.end > 0 {
			endCol = min(endCol, rm.end)
		}
		piece := ""
		if endCol > c0 {
			piece = cutWidth(plain, c0, endCol, wm)
		}
		if rm.cont && prev == i-1 && len(parts) > 0 {
			if rm.wrapSep != "" && prevReachedEnd && c0 <= rm.start {
				parts[len(parts)-1] += rm.wrapSep
			}
			parts[len(parts)-1] += piece
		} else {
			parts = append(parts, piece)
		}
		prev = i
		prevReachedEnd = rm.end == 0 || (c0 < rm.end && c1 >= rm.end)
	}
	for i := range parts {
		parts[i] = strings.TrimRight(parts[i], " ")
	}
	return strings.Join(parts, "\n")
}
