package ui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"

	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

func (m *Model) handleKey(msg tea.KeyPressMsg) tea.Cmd {
	if m.showLinks {
		return m.handleLinkPickerKey(msg)
	}
	if m.showThemes {
		return m.handleThemeKey(msg)
	}
	if m.showSessions {
		return m.handleSessionKey(msg)
	}
	if m.showHelp {
		return m.handleHelpKey(msg)
	}
	if m.search.open {
		return m.handleSearchKey(msg)
	}
	if m.filterEditing {
		return m.handleFilterKey(msg)
	}
	key := msg.String()
	if m.tocFocused {
		switch key {
		case "esc", "o":
			m.leaveOutline()
			return nil
		case "O":
			m.toggleOutline()
			return nil
		case "j", "down":
			m.moveOutline(1)
			return nil
		case "k", "up":
			m.moveOutline(-1)
			return nil
		case "enter":
			m.activateOutline(m.tocSelected)
			return nil
		}
	}
	if key == "O" && m.tocKey != "" && !m.keySel.active {
		m.toggleOutline()
		return nil
	}
	if key == "o" && m.tocKey != "" && !m.keySel.active {
		m.focusOutline()
		return nil
	}
	if m.search.highlight != nil {
		switch key {
		case "esc":
			if !m.sel.hasRange() && !m.sel.dragging && !m.keySel.active && m.err == nil && m.focus == panelMain {
				m.clearSearchHighlight()
			}
		case "tab", "shift+tab", "1", "2", "3", "4", "h", "left", "[", "]", "/":
			m.clearSearchHighlight()
		case "j", "k", "up", "down", "g", "G", "home", "end":
			if m.focus != panelMain {
				m.clearSearchHighlight()
			}
		}
	}
	if m.keySel.active {
		switch key {
		case "esc":
			m.clearSelection()
			return nil
		case "up", "down", "left", "right", " ", "space":
			m.keyboardSelectionKey(key)
			return nil
		case "y":
			if m.keySel.anchored {
				return m.copySelection()
			}
			return nil
		}
	}
	switch key {
	case "ctrl+f":
		return m.openSearch()
	case "/":
		if m.focus < numLists {
			return m.editFilter()
		}
	case "q", "ctrl+c":
		return tea.Quit
	case "?":
		m.openHelpOverlay()
	case "V":
		m.startKeyboardSelection()
	case "p":
		if (m.focus == panelChanges || m.focus == panelSpecs || m.focus == panelMain) && !m.fromActivity {
			t := m.target()
			if t.ok && (t.panel == panelChanges || t.panel == panelSpecs) && len(m.problemsFor(t))+len(m.conflictsByItem[t.key()]) > 0 {
				m.tabs[t.key()] = problemsTabKey
				m.setFocus(panelMain)
			}
		}
	case "H":
		if (m.focus == panelSpecs || m.focus == panelMain) && !m.fromActivity {
			t := m.target()
			if t.ok && t.panel == panelSpecs && t.spec.ID != spec.ConfigID && len(m.specHistory(t.spec.ID)) > 0 {
				m.clearSearchHighlight()
				if m.onHistoryTab() {
					m.tabs[t.key()] = "spec.md"
				} else {
					m.tabs[t.key()] = historyTabKey
					m.setFocus(panelMain)
				}
			}
		}
	case "t":
		m.openThemesOverlay()
	case "L":
		if !m.tocFocused && !m.keySel.active {
			m.openLinkPicker()
		}
	case "backspace", "ctrl+o", "alt+left":
		if !m.tocFocused && !m.keySel.active {
			return m.navigateBack()
		}
	case "alt+right":
		if !m.tocFocused && !m.keySel.active {
			return m.navigateForward()
		}
	case "x":
		m.openSessionsOverlay()
	case "tab":
		m.setFocus((m.focus + 1) % (numLists + 1))
	case "shift+tab":
		m.setFocus((m.focus + numLists) % (numLists + 1))
	case "1", "2", "3", "4":
		m.setFocus(panelID(key[0] - '1'))
	case "0":
		m.setFocus(panelMain)
	case "enter", "l", "right":
		if m.focus == panelActivity {
			if row, ok := m.activityRowAt(m.cursors[panelActivity]); ok {
				m.jumpTo(m.activity[row.entryIdx].event)
			}
		} else if m.focus < numLists {
			m.setFocus(panelMain)
		} else if key == "enter" && m.onProblemsTab() {
			m.openProblem(m.problemCursor)
		} else if key == "enter" && m.onHistoryTab() {
			m.openHistoryEntry(m.historyCursor)
		}
	case "esc":
		if m.err != nil {
			m.err = nil
		} else if m.sel.hasRange() || m.sel.dragging {
			m.clearSelection()
		} else if m.focus == panelMain {
			if m.fromActivity {
				m.setFocus(panelActivity)
			} else {
				m.setFocus(m.lastList)
			}
		} else if m.focus < numLists && m.filters[m.focus] != "" {
			m.setFilter(m.focus, "")
		}
	case "h", "left":
		if m.focus == panelMain {
			if m.fromActivity {
				m.setFocus(panelActivity)
			} else {
				m.setFocus(m.lastList)
			}
		}
	case "j", "down":
		m.scrollOrMove(1)
	case "k", "up":
		m.scrollOrMove(-1)
	case "g", "home":
		m.scrollOrMove(-1 << 20)
	case "G", "end":
		m.scrollOrMove(1 << 20)
	case "J", "ctrl+d", "pgdown":
		m.vp.HalfPageDown()
	case "K", "ctrl+u", "pgup":
		m.vp.HalfPageUp()
	case "]":
		m.fromActivity = false
		m.activeActivity = activityRowID{}
		m.cycleTab(1)
	case "[":
		m.fromActivity = false
		m.activeActivity = activityRowID{}
		m.cycleTab(-1)
	case "d":
		m.diffMode = !m.diffMode
	case "D":
		if _, _, ok := m.currentActivityVersion(); ok {
			if !m.diffMode {
				m.diffMode = true
				m.diffTotal = true
			} else {
				m.diffTotal = !m.diffTotal
			}
		} else if m.focus != panelActivity && !m.fromActivity {
			m.cycleDiffBase()
		}
	case "f", "F":
		m.follow = !m.follow
	case "s":
		m.sortRecent = !m.sortRecent
		m.indexViewSnapshot()
		if i := m.indexOf(panelChanges, m.selected[panelChanges]); i >= 0 {
			m.cursors[panelChanges] = i
		}
		m.clampAll()
	case "<", ">":
		if m.portrait() || m.zoom {
			return nil
		}
		pct := m.sidebarPct
		if pct == 0 {
			g := m.geometry()
			pct = clamp(g.main.x*100/max(m.width, 1), minSidebarPct, maxSidebarPct)
		}
		if key == "<" {
			pct -= sidebarStepPct
		} else {
			pct += sidebarStepPct
		}
		m.sidebarPct = clamp(pct, minSidebarPct, maxSidebarPct)
		m.clearSelection()
		m.clampAll()
		return m.setFooterNotice(fmt.Sprintf("Sidebar: %d%%", m.sidebarPct))
	case "=":
		if m.portrait() || m.zoom {
			return nil
		}
		m.sidebarPct = 0
		m.clearSelection()
		m.clampAll()
		return m.setFooterNotice("Sidebar: default")
	case "z":
		m.resizingSplit = false
		m.clearSelection()
		m.zoom = !m.zoom
		m.clampAll()
	case "v":
		m.resizingSplit = false
		m.clearSelection()
		// Context-aware 3-state cycle: flip away from auto's orientation first,
		// then flip back (pinned), then return to auto.
		autoPortrait := m.width <= portraitAutoMaxWidth
		opposite, same := PortraitAlways, PortraitNever
		if autoPortrait {
			opposite, same = PortraitNever, PortraitAlways
		}
		switch m.portraitMode {
		case PortraitAuto, "":
			m.portraitMode = opposite
		case opposite:
			m.portraitMode = same
		default:
			m.portraitMode = PortraitAuto
		}
		m.clampAll()
		notice := "Layout: auto"
		switch m.portraitMode {
		case PortraitAlways:
			notice = "Layout: portrait"
		case PortraitNever:
			notice = "Layout: landscape"
		}
		return m.setFooterNotice(notice)
	case "r":
		var cmds []tea.Cmd
		for _, s := range m.repositoryMembers() {
			s.branchBaselineGen++
			clear(s.branchBaselines)
			clear(s.branchBaselineReq)
			cmds = append(cmds, m.loadCmd(s, true))
			cmds = append(cmds, m.refreshGitFor(s))
		}
		return tea.Batch(cmds...)
	case "c":
		m.activity = nil
		m.expandedActivity = ""
		m.fromActivity = false
		m.activeActivity = activityRowID{}
		m.cursors[panelActivity] = 0
		m.offsets[panelActivity] = 0
		m.clampAll()
	case "e":
		return m.editCmd()
	case "y":
		if m.sel.hasRange() {
			return m.copySelection()
		}
	}
	return nil
}

func (m *Model) setFocus(p panelID) {
	if p != panelMain && m.tocFocused {
		m.tocFocused = false
		m.tocHasReturn = false
		m.mainKey = ""
	}
	if p != m.focus && m.filterEditing {
		m.filterEditing = false
		m.filterInput.Blur()
	}
	if p != m.focus {
		m.clearSelection()
	}
	m.focus = p
	defer m.clampAll() // squashed panel heights depend on focus
	if p < numLists && p != panelActivity {
		m.lastList = p
		m.fromActivity = false
		m.activeActivity = activityRowID{}
	}
	if p == panelActivity {
		if m.cursors[panelActivity] < len(m.activityRows()) {
			m.activateActivityRow(m.cursors[panelActivity])
		}
	}
}

func (m *Model) scrollOrMove(delta int) {
	if m.focus == panelMain {
		if m.onProblemsTab() {
			m.moveProblemCursor(delta)
			return
		}
		if m.onHistoryTab() {
			m.moveHistoryCursor(delta)
			return
		}
		switch {
		case delta <= -1<<20:
			m.vp.GotoTop()
		case delta >= 1<<20:
			m.vp.GotoBottom()
		case delta > 0:
			m.vp.ScrollDown(delta)
		default:
			m.vp.ScrollUp(-delta)
		}
		return
	}
	if m.filterReveal[m.focus] != "" {
		m.filterReveal[m.focus] = ""
		m.filterCache[m.focus] = filterIndexCache{}
		m.clampAll()
	}
	m.cursors[m.focus] += delta
	if m.focus < numLists && m.focus != panelActivity {
		c := clamp(m.cursors[m.focus], 0, max(m.count(m.focus)-1, 0))
		if id := m.idAt(m.focus, c); id != "" {
			m.selected[m.focus] = id
		}
	}
	m.clampAll()
	if m.focus == panelActivity {
		if m.cursors[panelActivity] < len(m.activityRows()) {
			m.activateActivityRow(m.cursors[panelActivity])
		}
		return
	}
	m.lastList = m.focus
	m.fromActivity = false
	m.activeActivity = activityRowID{}
}
