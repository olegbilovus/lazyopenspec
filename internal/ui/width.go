package ui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/ansi/parser"
)

func cellWidth(s string, m ansi.Method) int {
	return m.StringWidth(s)
}

func truncateWidth(s string, length int, tail string, m ansi.Method) string {
	if length <= 0 {
		return ""
	}
	if m == ansi.GraphemeWidth {
		return ansi.Truncate(s, length, tail)
	}
	if m.StringWidth(s) <= length {
		return s
	}
	tw := m.StringWidth(tail)
	limit := length - tw
	if limit < 0 {
		return ""
	}
	var buf strings.Builder
	curWidth := 0
	ignoring := false
	pstate := parser.GroundState
	for i := 0; i < len(s); {
		state, action := parser.Table.Transition(pstate, s[i])
		if state == parser.Utf8State {
			cluster, width := ansi.FirstGraphemeCluster(s[i:], m)
			i += len(cluster)
			curWidth += width
			if ignoring {
				pstate = parser.GroundState
				continue
			}
			if curWidth > limit {
				ignoring = true
				buf.WriteString(tail)
				pstate = parser.GroundState
				continue
			}
			buf.WriteString(cluster)
			pstate = parser.GroundState
			continue
		}
		switch action {
		case parser.PrintAction:
			// Keep ASCII + trailing combining sequence (e.g. "e\u0301", "1️⃣") intact.
			if i+1 < len(s) && s[i] > 0x1f && s[i] < 0x7f && s[i+1] >= 0xc0 {
				cluster, width := ansi.FirstGraphemeCluster(s[i:], m)
				i += len(cluster)
				curWidth += width
				if ignoring {
					pstate = parser.GroundState
					continue
				}
				if curWidth > limit {
					ignoring = true
					buf.WriteString(tail)
					pstate = parser.GroundState
					continue
				}
				buf.WriteString(cluster)
				pstate = parser.GroundState
				continue
			}
			if curWidth >= limit && !ignoring {
				ignoring = true
				buf.WriteString(tail)
			}
			if ignoring {
				i++
				pstate = state
				continue
			}
			curWidth++
			buf.WriteByte(s[i])
			i++
		case parser.ExecuteAction:
			if ignoring {
				i++
				pstate = state
				continue
			}
			buf.WriteByte(s[i])
			i++
		default:
			buf.WriteByte(s[i])
			i++
		}
		pstate = state
	}
	return buf.String()
}

func cutWidth(s string, left, right int, m ansi.Method) string {
	if right <= left {
		return ""
	}
	if m == ansi.GraphemeWidth {
		return ansi.Cut(s, left, right)
	}
	s = truncateWidth(s, right, "", m)
	if left > 0 {
		s = ansi.TruncateLeftWc(s, left, "")
	}
	return s
}

func fitWidth(s string, w int, m ansi.Method) string {
	if w <= 0 {
		return ""
	}
	if cellWidth(s, m) > w {
		// Viewport lines may have trailing padding computed under another width
		// method; drop only trailing padding without adding an ellipsis.
		if cellWidth(strings.TrimRight(ansi.Strip(s), " "), m) <= w {
			s = truncateWidth(s, w, "", m)
		} else {
			s = truncateWidth(s, w, "…", m)
		}
	}
	if pad := w - cellWidth(s, m); pad > 0 {
		s += strings.Repeat(" ", pad)
	}
	return s
}

func joinVertical(blocks ...string) string {
	nonEmpty := make([]string, 0, len(blocks))
	for _, b := range blocks {
		if b != "" {
			nonEmpty = append(nonEmpty, b)
		}
	}
	return strings.Join(nonEmpty, "\n")
}

func joinHorizontal(left, right string, leftW int, m ansi.Method) string {
	if left == "" {
		return right
	}
	if right == "" {
		return left
	}
	leftLines := strings.Split(left, "\n")
	rightLines := strings.Split(right, "\n")
	h := max(len(leftLines), len(rightLines))
	blankLeft := strings.Repeat(" ", max(leftW, 0))
	out := make([]string, h)
	for i := range h {
		l := blankLeft
		if i < len(leftLines) {
			l = leftLines[i]
			if pad := leftW - cellWidth(l, m); pad > 0 {
				l += strings.Repeat(" ", pad)
			}
		}
		r := ""
		if i < len(rightLines) {
			r = rightLines[i]
		}
		out[i] = l + r
	}
	return strings.Join(out, "\n")
}
