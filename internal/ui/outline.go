package ui

import (
	"fmt"
	"strings"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

type tocItem struct {
	entry       spec.OutlineEntry
	row, target int
	identity    string
}

// withOutline prepends non-copyable viewport chrome and shifts link coordinates.
func (m *Model) withOutline(content, src, identity string, mod time.Time, width int, delta bool) (string, []rowMeta) {
	if m.tocCollapsed == nil {
		m.tocCollapsed = make(map[string]bool)
	}
	entries := spec.ParseOutline(src, delta)
	positions := m.renderer.outlineRows(identity, mod, src, width, m.theme.glamourStyle(), entries, m.widthMethod)
	m.tocKey = identity
	collapsed := m.tocCollapsed[identity]
	var lines []string
	var styles []lipgloss.Style
	title := "▾ Table of contents"
	if collapsed {
		title = "▸ Table of contents"
	}
	lines = append(lines, title)
	styles = append(styles, m.theme.title)
	var items, anchors []tocItem
	counts := make(map[string]int)
	requirements := 0
	for _, e := range entries {
		if e.Kind == "group" {
			if !collapsed {
				lines = append(lines, "  "+strings.ToUpper(e.Name[:1])+strings.ToLower(e.Name[1:]))
				styles = append(styles, m.outlineGroupStyle(e.Operation))
			}
			continue
		}
		if e.Kind == "requirement" || e.Kind == "rename" {
			requirements++
		}
		label := "  " + e.Name
		if e.Kind == "scenario" {
			label = "    " + e.Name
		}
		if e.Kind == "rename" {
			label += " → " + e.Destination
		}
		key := e.Kind + "|" + e.Operation + "|" + e.Name + "|" + e.Destination
		counts[key]++
		key = fmt.Sprintf("%s|%d", key, counts[key])
		target, found := positions[e.Line]
		if !found {
			target = 0
		}
		item := tocItem{entry: e, row: len(lines), target: target, identity: key}
		anchors = append(anchors, item)
		if !collapsed {
			items = append(items, item)
			lines = append(lines, label)
			style := m.theme.bold
			if e.Kind == "scenario" {
				style = m.theme.muted
			}
			styles = append(styles, style)
		}
	}
	if !collapsed && requirements == 0 {
		lines = append(lines, "  No requirements")
		styles = append(styles, m.theme.muted)
	}

	if m.tocFocused && m.tocSelected > 0 && len(m.tocPreviousEntries) >= m.tocSelected {
		old := m.tocPreviousEntries[m.tocSelected-1].identity
		for i, item := range items {
			if item.identity == old {
				m.tocSelected = i + 1
				break
			}
		}
	}
	m.tocSelected = clamp(m.tocSelected, 0, len(items))
	if m.tocFocused {
		selectedRow := 0
		if m.tocSelected > 0 {
			selectedRow = items[m.tocSelected-1].row
		}
		if selectedRow == 0 {
			lines[selectedRow] = ">" + lines[selectedRow]
		} else {
			lines[selectedRow] = ">" + lines[selectedRow][1:]
		}
		styles[selectedRow] = m.theme.sel
	}
	for i := range lines {
		lines[i] = styles[i].Render(truncateWidth(lines[i], width, "", m.widthMethod))
	}
	n := len(lines)
	m.tocEntries, m.tocAnchors, m.tocRows = items, anchors, n
	for i := range m.docLinks {
		m.docLinks[i].line += n
	}
	if m.tocPreviousRows > 0 && m.scroll[m.viewKey] >= m.tocPreviousRows {
		oldOffset := m.scroll[m.viewKey] - m.tocPreviousRows
		newOffset := oldOffset
		// Anchor to the closest preceding surviving entry when edits or reflow
		// change the number of document rows above the reader.
		for i := len(m.tocPreviousAnchors) - 1; i >= 0; i-- {
			old := m.tocPreviousAnchors[i]
			if old.target > oldOffset {
				continue
			}
			found := false
			for _, current := range anchors {
				if current.identity == old.identity {
					newOffset = current.target + oldOffset - old.target
					found = true
					break
				}
			}
			if found {
				break
			}
		}
		m.scroll[m.viewKey] = max(n+newOffset, 0)
	}
	rows := make([]rowMeta, n)
	for i := range rows {
		rows[i].chrome = true
	}
	return strings.Join(lines, "\n") + "\n" + content, rows
}

func (m *Model) outlineGroupStyle(operation string) lipgloss.Style {
	switch operation {
	case "ADDED":
		return m.theme.addSt.Bold(true)
	case "MODIFIED":
		return m.theme.modSt.Bold(true)
	case "REMOVED":
		return m.theme.remSt.Bold(true)
	case "RENAMED":
		return m.theme.renSt.Bold(true)
	default:
		return m.theme.title
	}
}

func (m *Model) moveOutline(delta int) {
	m.tocSelected = clamp(m.tocSelected+delta, 0, len(m.tocEntries))
	row := 0
	if m.tocSelected > 0 {
		row = m.tocEntries[m.tocSelected-1].row
	}
	if row < m.vp.YOffset() {
		m.vp.SetYOffset(row)
	}
	if row >= m.vp.YOffset()+m.vp.Height() {
		m.vp.SetYOffset(row - m.vp.Height() + 1)
	}
	m.mainKey = ""
}

func (m *Model) activateOutline(index int) {
	if index == 0 {
		m.tocCollapsed[m.tocKey] = !m.tocCollapsed[m.tocKey]
		m.tocSelected = 0
		m.mainKey = ""
		return
	}
	if index > len(m.tocEntries) {
		return
	}
	m.vp.SetYOffset(m.tocRows + m.tocEntries[index-1].target)
	m.tocFocused = false
	m.mainKey = ""
}

func (m *Model) clickOutline(row int) {
	if row == 0 {
		m.activateOutline(0)
		return
	}
	for i, item := range m.tocEntries {
		if item.row == row {
			m.activateOutline(i + 1)
			return
		}
	}
}
