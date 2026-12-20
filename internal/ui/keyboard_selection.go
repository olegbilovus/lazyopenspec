package ui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/rivo/uniseg"
)

type keyboardSelection struct {
	active, anchored bool
	cursor, anchor   docPos
	column           int
}

// selectableColumns returns grapheme boundaries in display cells, excluding diff chrome.
func (m Model) selectableColumns(line int) []int {
	if line < 0 || line >= len(m.docLines) || rowAt(m.docRows, line).chrome {
		return nil
	}
	plain := strings.TrimRight(ansi.Strip(m.docLines[line]), " ")
	gr := uniseg.NewGraphemes(plain)
	col := 0
	var cols []int
	for gr.Next() {
		width := cellWidth(gr.Str(), m.widthMethod)
		if width > 0 && col >= rowAt(m.docRows, line).start {
			cols = append(cols, col)
		}
		col += width
	}
	return cols
}

func (m *Model) startKeyboardSelection() {
	if m.focus != panelMain || !m.docSelectable {
		return
	}
	start := m.vp.YOffset()
	end := min(start+m.vp.Height(), len(m.docLines))
	for line := start; line < end; line++ {
		if cols := m.selectableColumns(line); len(cols) > 0 {
			m.clearSelection()
			m.keySel = keyboardSelection{active: true, cursor: docPos{line, cols[0]}, column: cols[0]}
			m.refreshViewportSelection()
			return
		}
	}
}

func (m Model) keyboardRange(a, b docPos) selection {
	s := selection{active: true, single: true, anchor: a, head: b}
	_, end := s.normalized()
	plain := ansi.Strip(m.docLines[end.line])
	gr := uniseg.NewGraphemes(plain)
	col := 0
	for gr.Next() {
		w := cellWidth(gr.Str(), m.widthMethod)
		if col == end.col {
			if s.head == end {
				s.head.col += max(w-1, 0)
			} else {
				s.anchor.col += max(w-1, 0)
			}
			break
		}
		col += w
	}
	return s
}

func (m *Model) keyboardSelectionKey(key string) {
	k := &m.keySel
	if key == " " || key == "space" {
		k.anchor, k.anchored = k.cursor, true
	} else if key == "left" || key == "right" {
		m.moveKeyboardHorizontal(key == "right")
		k.column = k.cursor.col
	} else {
		m.moveKeyboardVertical(key == "down")
	}
	if k.anchored {
		m.sel = m.keyboardRange(k.anchor, k.cursor)
	}
	if k.cursor.line < m.vp.YOffset() {
		m.vp.SetYOffset(k.cursor.line)
	} else if k.cursor.line >= m.vp.YOffset()+m.vp.Height() {
		m.vp.SetYOffset(k.cursor.line - m.vp.Height() + 1)
	}
	m.refreshViewportSelection()
}

func (m *Model) moveKeyboardHorizontal(forward bool) {
	k := &m.keySel
	step := -1
	if forward {
		step = 1
	}
	for line := k.cursor.line; line >= 0 && line < len(m.docLines); line += step {
		cols := m.selectableColumns(line)
		if !forward {
			for i := len(cols) - 1; i >= 0; i-- {
				if line != k.cursor.line || cols[i] < k.cursor.col {
					k.cursor = docPos{line, cols[i]}
					return
				}
			}
		} else {
			for _, col := range cols {
				if line != k.cursor.line || col > k.cursor.col {
					k.cursor = docPos{line, col}
					return
				}
			}
		}
	}
}

func (m *Model) moveKeyboardVertical(down bool) {
	k := &m.keySel
	step := -1
	if down {
		step = 1
	}
	for line := k.cursor.line + step; line >= 0 && line < len(m.docLines); line += step {
		cols := m.selectableColumns(line)
		if len(cols) == 0 {
			continue
		}
		best := cols[0]
		for _, col := range cols {
			if col > k.column {
				break
			}
			best = col
		}
		k.cursor = docPos{line, best}
		return
	}
}
