package ui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
)

func (m *Model) handleWheel(msg tea.MouseWheelMsg) {
	mouse := msg.Mouse()
	delta := 0
	switch mouse.Button {
	case tea.MouseWheelDown:
		delta = 1
	case tea.MouseWheelUp:
		delta = -1
	default:
		return
	}
	if m.search.open {
		m.handleSearchWheel(delta)
		return
	}
	if m.showLinks {
		m.handleLinkPickerWheel(delta)
		return
	}
	if m.showThemes {
		m.handleThemeWheel(delta)
		return
	}
	if m.showSessions {
		m.handleSessionWheel(delta)
		return
	}
	if m.showHelp {
		m.handleHelpWheel(delta)
		return
	}
	g := m.geometry()
	if !m.sel.dragging && g.main.contains(mouse.X, mouse.Y) && mouse.Y == m.detailLayoutFor(g).tabRow {
		m.fromActivity = false
		m.activeActivity = activityRowID{}
		m.cycleTab(delta)
		return
	}
	if g.main.contains(mouse.X, mouse.Y) || m.sel.dragging {
		if delta > 0 {
			m.vp.ScrollDown(scrollStep)
		} else {
			m.vp.ScrollUp(scrollStep)
		}
		if m.sel.dragging {
			pos := m.screenToDocPos(mouse.X, mouse.Y)
			if pos != m.sel.head {
				m.sel.head = pos
				m.refreshViewportSelection()
			}
		}
		return
	}
	for p := range panelID(numLists) {
		if g.panels[p].contains(mouse.X, mouse.Y) {
			m.clearSearchHighlight()
			m.setFocus(p)
			m.scrollOrMove(delta)
			return
		}
	}
}

func (m *Model) handleClick(msg tea.MouseClickMsg) tea.Cmd {
	mouse := msg.Mouse()
	if mouse.Button != tea.MouseLeft {
		return nil
	}
	if m.search.open {
		m.handleSearchClick(mouse)
		return nil
	}
	if m.showHelp {
		m.handleHelpClick(mouse)
		return nil
	}
	if m.showLinks {
		return m.handleLinkPickerClick(mouse)
	}
	if mouse.Y == 0 && len(m.sessions) > 1 {
		_, x0, x1 := m.renderHeaderWithPill()
		if x1 > x0 && mouse.X >= x0 && mouse.X < x1 {
			if m.showSessions {
				m.closeSessionsOverlay()
			} else {
				m.openSessionsOverlay()
			}
			return nil
		}
	}
	if m.showThemes {
		m.handleThemeClick(mouse)
		return nil
	}
	if m.showSessions {
		m.handleSessionClick(mouse)
		return nil
	}
	g := m.geometry()
	if !g.portrait && !m.zoom && g.body.contains(mouse.X, mouse.Y) &&
		(mouse.X == g.main.x-1 || mouse.X == g.main.x) {
		m.clearSelection()
		m.resizingSplit = true
		return nil
	}
	if g.main.contains(mouse.X, mouse.Y) {
		detail := m.detailLayoutFor(g)
		m.clearSelection()
		m.setFocus(panelMain)
		if mouse.Y == detail.metadataRow || mouse.Y == detail.tabRow {
			m.clearSearchHighlight()
			m.clickMainHeader(detail, mouse.Y, mouse.X-detail.viewport.x)
			return nil
		}
		vp := detail.viewport
		if vp.contains(mouse.X, mouse.Y) && m.tocKey != "" {
			row := m.vp.YOffset() + mouse.Y - vp.y
			if row < m.tocRows {
				m.clickOutline(row)
				return nil
			}
		}
		if vp.contains(mouse.X, mouse.Y) && m.onProblemsTab() {
			m.clickProblemRow(mouse.Y)
			return nil
		}
		if vp.contains(mouse.X, mouse.Y) && m.onHistoryTab() {
			m.clickHistoryRow(mouse.Y)
			return nil
		}
		if vp.contains(mouse.X, mouse.Y) && m.tocFocused {
			m.tocFocused = false
			m.tocHasReturn = false
			m.mainKey = ""
		}
		if vp.contains(mouse.X, mouse.Y) && m.docSelectable && len(m.docLines) > 0 {
			pos := m.screenToDocPos(mouse.X, mouse.Y)
			m.sel = selection{dragging: true, active: true, anchor: pos, head: pos}
		}
		return nil
	}
	m.clearSelection()
	for p := range panelID(numLists) {
		if g.sections[p].contains(mouse.X, mouse.Y) {
			m.clearSearchHighlight()
			m.setFocus(p)
			return nil
		}
		r := g.panels[p]
		if !r.contains(mouse.X, mouse.Y) {
			continue
		}
		if mouse.Y == r.y {
			if hit, ok := m.filterBadgeRange(p, r, g.compactLists && g.filterHeader && p == g.activeList); ok {
				if hit.clearX1 > hit.clearX0 && mouse.X >= hit.clearX0 && mouse.X < hit.clearX1 {
					m.clearSearchHighlight()
					m.setFocus(p)
					m.setFilter(p, "")
					return nil
				}
				if hit.queryX1 > hit.queryX0 && mouse.X >= hit.queryX0 && mouse.X < hit.queryX1 {
					m.clearSearchHighlight()
					m.setFocus(p)
					return m.editFilter()
				}
			}
		}
		m.clearSearchHighlight()
		content := g.listContent(p)
		row := mouse.Y - content.y
		item := false
		if row >= 0 && row < content.h {
			if i := m.offsets[p] + row; i < m.count(p) {
				m.cursors[p] = i
				if p != panelActivity {
					m.selected[p] = m.idAt(p, i)
				}
				item = true
			}
		}
		m.clampAll()
		m.setFocus(p)
		if item {
			m.clickListDiagnostic(p, content, mouse.X)
		}
		return nil
	}
	return nil
}

func (m *Model) handleMotion(msg tea.MouseMotionMsg) {
	if m.resizingSplit {
		if m.portrait() || m.zoom || m.search.open || m.showHelp || m.showSessions || m.showThemes || m.showLinks {
			m.resizingSplit = false
			return
		}
		mouse := msg.Mouse()
		if mouse.Button != tea.MouseLeft && mouse.Button != tea.MouseNone {
			return
		}
		m.sidebarPct = clamp(mouse.X*100/max(m.width, 1), minSidebarPct, maxSidebarPct)
		m.clampAll()
		return
	}
	if !m.sel.dragging || m.search.open || m.showHelp || m.showSessions || m.showThemes || m.showLinks || len(m.docLines) == 0 {
		return
	}
	mouse := msg.Mouse()
	if mouse.Button != tea.MouseLeft && mouse.Button != tea.MouseNone {
		return
	}
	vp := m.mainViewportRect()
	if vp.w <= 0 || vp.h <= 0 {
		return
	}
	if mouse.Y < vp.y {
		m.vp.ScrollUp(1)
	} else if mouse.Y >= vp.y+vp.h {
		m.vp.ScrollDown(1)
	}
	pos := m.screenToDocPos(mouse.X, mouse.Y)
	if pos != m.sel.head {
		m.sel.head = pos
		m.refreshViewportSelection()
	}
}

func (m *Model) handleRelease(msg tea.MouseReleaseMsg) tea.Cmd {
	if m.resizingSplit {
		m.resizingSplit = false
		if m.sidebarPct > 0 {
			return m.setFooterNotice(fmt.Sprintf("Sidebar: %d%%", m.sidebarPct))
		}
		return nil
	}
	if !m.sel.dragging {
		return nil
	}
	mouse := msg.Mouse()
	m.sel.dragging = false
	if !m.showHelp && len(m.docLines) > 0 {
		m.sel.head = m.screenToDocPos(mouse.X, mouse.Y)
	}
	if m.selectedText() == "" {
		// Nothing copyable under the drag (a plain click, or a drag that only
		// covered gutter, chrome, or blank cells): leave no invisible selection.
		m.clearSelection()
		return nil
	}
	m.refreshViewportSelection()
	return m.copySelection()
}

// selectedText returns the plain text the active selection would copy.
func (m Model) selectedText() string {
	return extractSelectionWithMethod(m.docLines, m.docRows, m.sel, m.widthMethod)
}

func (m *Model) copySelection() tea.Cmd {
	text := m.selectedText()
	if text == "" {
		return nil
	}
	copyFn := m.copyClipboard
	if copyFn == nil {
		copyFn = copyToClipboardCmd
	}
	return tea.Batch(copyFn(text), m.setFooterNotice(copyFeedback(text)))
}

func (m Model) screenToDocPos(x, y int) docPos {
	vp := m.mainViewportRect()
	row := clamp(y-vp.y, 0, max(vp.h-1, 0))
	line := clamp(m.vp.YOffset()+row, 0, max(len(m.docLines)-1, 0))
	col := clamp(x-vp.x, 0, max(vp.w-1, 0))
	return docPos{line: line, col: col}
}

func (m *Model) clearSelection() {
	hadHighlight := m.sel.hasRange() || m.keySel.active
	m.sel = selection{}
	m.keySel = keyboardSelection{}
	if hadHighlight && len(m.docLines) > 0 {
		m.refreshViewportSelection()
	}
}

func (m *Model) refreshViewportSelection() {
	yoff := m.vp.YOffset()
	sel := m.sel
	if m.keySel.active && !m.keySel.anchored {
		sel = m.keyboardRange(m.keySel.cursor, m.keySel.cursor)
	}
	m.vp.SetContent(applySelectionWithMethod(m.highlightedDoc(), m.docRows, sel, m.theme.docSel, m.widthMethod))
	m.vp.SetYOffset(yoff)
}
