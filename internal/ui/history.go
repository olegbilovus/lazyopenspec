package ui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

// historyTabKey is the reserved tab key of the synthetic History tab. It can
// never collide with a file tab: those are relative paths or "Δ <change>".
const historyTabKey = "!history"

// historyTab builds the synthetic History tab. Its content is a plain-text
// digest of the archived entries so the viewport re-renders whenever archive
// history changes.
func (m Model) historyTab(hs []specHistoryEntry) tab {
	var sb strings.Builder
	for _, e := range hs {
		fmt.Fprintf(&sb, "%s|%s|%s|%s|%d|%d|%d|%d|%s\n",
			e.changeID, e.name, e.archivedOn, e.rel,
			e.deltas.Added, e.deltas.Modified, e.deltas.Removed, e.deltas.Renamed,
			e.summary)
	}
	return tab{
		key:     historyTabKey,
		label:   fmt.Sprintf("History %d", len(hs)),
		content: sb.String(),
		history: true,
	}
}

func (m Model) onHistoryTab() bool {
	if m.fromActivity {
		return false
	}
	cur, ok := m.currentTab(m.target())
	return ok && cur.history
}

type historyPart struct {
	text string
	st   lipgloss.Style
}

func (m Model) historyDeltaParts(d spec.DeltaStats) []historyPart {
	th := m.theme
	var parts []historyPart
	add := func(text string, st lipgloss.Style) {
		if len(parts) > 0 {
			parts = append(parts, historyPart{" ", th.muted})
		}
		parts = append(parts, historyPart{text, st})
	}
	if d.Added > 0 {
		add(fmt.Sprintf("+%d", d.Added), th.addSt)
	}
	if d.Modified > 0 {
		add(fmt.Sprintf("~%d", d.Modified), th.modSt)
	}
	if d.Removed > 0 {
		add(fmt.Sprintf("-%d", d.Removed), th.remSt)
	}
	if d.Renamed > 0 {
		add(fmt.Sprintf("→%d", d.Renamed), th.renSt)
	}
	return parts
}

func historyPartsWidth(parts []historyPart) int {
	total := 0
	for _, pt := range parts {
		total += ansi.StringWidth(pt.text)
	}
	return total
}

func (m *Model) renderHistory(t target, hs []specHistoryEntry, w int) string {
	th := m.theme
	if key := t.key(); m.historyFor != key {
		m.historyFor, m.historyCursor, m.historySelectedID = key, 0, ""
	}
	m.historyRows = nil
	m.historyFirst = make([]int, len(hs))
	if len(hs) == 0 {
		m.historySelectedID = ""
		return th.mutedItalic.Render("\n  No archived history.")
	}
	if m.historySelectedID != "" {
		found := -1
		for i, e := range hs {
			if e.changeID == m.historySelectedID {
				found = i
				break
			}
		}
		if found >= 0 {
			m.historyCursor = found
		}
	}
	m.historyCursor = min(max(m.historyCursor, 0), len(hs)-1)
	m.historySelectedID = hs[m.historyCursor].changeID

	if w <= 0 {
		return ""
	}

	var lines []string
	emit := func(idx int, parts ...historyPart) {
		selected := idx >= 0 && idx == m.historyCursor
		var sb strings.Builder
		used := 0
		for _, pt := range parts {
			if pt.text == "" {
				continue
			}
			used += ansi.StringWidth(pt.text)
			if selected {
				sb.WriteString(th.sel.Render(pt.text))
			} else {
				sb.WriteString(pt.st.Render(pt.text))
			}
		}
		if selected && used < w {
			sb.WriteString(th.sel.Render(strings.Repeat(" ", w-used)))
		}
		line := sb.String()
		if used > w {
			line = ansi.Truncate(line, w, "…")
		}
		lines = append(lines, line)
		m.historyRows = append(m.historyRows, idx)
	}

	plain := lipgloss.NewStyle()
	emit(-1, historyPart{ansi.Truncate(" "+plural(len(hs), "archived change"), w, "…"), th.muted})
	emit(-1)

	for i, e := range hs {
		m.historyFirst[i] = len(lines)
		stats := m.historyDeltaParts(e.deltas)

		var single []historyPart
		single = append(single, historyPart{" ", plain})
		if e.archivedOn != "" {
			single = append(single, historyPart{e.archivedOn + "  ", th.muted})
		}
		single = append(single, historyPart{e.name, th.bold})
		if len(stats) > 0 {
			single = append(single, historyPart{"  ", plain})
			single = append(single, stats...)
		}

		if historyPartsWidth(single) <= w {
			emit(i, single...)
		} else {
			if e.archivedOn != "" || len(stats) > 0 {
				var meta []historyPart
				meta = append(meta, historyPart{" ", plain})
				if e.archivedOn != "" {
					meta = append(meta, historyPart{e.archivedOn, th.muted})
				}
				if len(stats) > 0 {
					if e.archivedOn != "" {
						meta = append(meta, historyPart{"  ", plain})
					}
					meta = append(meta, stats...)
				}
				if historyPartsWidth(meta) <= w {
					emit(i, meta...)
				} else {
					if e.archivedOn != "" {
						emit(i, historyPart{" ", plain}, historyPart{ansi.Truncate(e.archivedOn, max(w-1, 1), "…"), th.muted})
					}
					if len(stats) > 0 {
						row := append([]historyPart{{" ", plain}}, stats...)
						emit(i, row...)
					}
				}
			}
			for _, l := range strings.Split(ansi.Wrap(e.name, max(w-2, 1), ""), "\n") {
				emit(i, historyPart{" " + l, th.bold})
			}
		}

		if e.summary != "" {
			for _, l := range strings.Split(ansi.Wrap(e.summary, max(w-4, 1), ""), "\n") {
				emit(i, historyPart{"   " + l, th.muted})
			}
		}
		if i < len(hs)-1 {
			emit(-1)
		}
	}
	return strings.Join(lines, "\n")
}

func (m *Model) moveHistoryCursor(delta int) {
	t := m.target()
	if !t.ok || t.panel != panelSpecs {
		return
	}
	hs := m.specHistory(t.spec.ID)
	n := len(hs)
	if n == 0 {
		return
	}
	if key := t.key(); m.historyFor != key {
		m.historyFor, m.historyCursor, m.historySelectedID = key, 0, hs[0].changeID
	}
	switch {
	case delta <= -1<<20:
		m.historyCursor = 0
	case delta >= 1<<20:
		m.historyCursor = n - 1
	default:
		m.historyCursor += delta
	}
	m.historyCursor = min(max(m.historyCursor, 0), n-1)
	m.historySelectedID = hs[m.historyCursor].changeID
	m.revealHistory()
}

func (m *Model) revealHistory() {
	if m.historyCursor == 0 {
		m.vp.GotoTop()
		return
	}
	if m.historyCursor >= len(m.historyFirst) {
		return
	}
	first := m.historyFirst[m.historyCursor]
	last := first
	for last+1 < len(m.historyRows) && m.historyRows[last+1] == m.historyCursor {
		last++
	}
	off, h := m.vp.YOffset(), m.vp.Height()
	switch {
	case first < off:
		m.vp.SetYOffset(first)
	case last >= off+h:
		m.vp.SetYOffset(last - h + 1)
	}
}

func (m *Model) openHistoryEntry(idx int) bool {
	t := m.target()
	if !t.ok || t.panel != panelSpecs {
		return false
	}
	hs := m.specHistory(t.spec.ID)
	if idx < 0 || idx >= len(hs) {
		return false
	}
	entry := hs[idx]
	m.clearSearchHighlight()
	if m.unfilteredView().indexOf(panelArchive, entry.changeID) < 0 {
		return false
	}
	if m.indexOf(panelArchive, entry.changeID) < 0 {
		m.filterReveal[panelArchive] = entry.changeID
		m.filterCache[panelArchive] = filterIndexCache{}
	}
	i := m.indexOf(panelArchive, entry.changeID)
	if i < 0 {
		return false
	}
	m.cursors[panelArchive] = i
	m.selected[panelArchive] = entry.changeID
	m.lastList = panelArchive
	m.fromActivity = false
	m.activeActivity = activityRowID{}
	m.diffMode = false
	m.tabs[targetKey(panelArchive, entry.changeID)] = entry.rel
	m.setFocus(panelMain)
	return true
}

func (m *Model) clickHistoryRow(y int) {
	line := y - m.mainViewportRect().y + m.vp.YOffset()
	if line < 0 || line >= len(m.historyRows) || m.historyRows[line] < 0 {
		return
	}
	m.historyCursor = m.historyRows[line]
	if t := m.target(); t.ok && t.panel == panelSpecs {
		if hs := m.specHistory(t.spec.ID); m.historyCursor < len(hs) {
			m.historySelectedID = hs[m.historyCursor].changeID
		}
	}
	m.openHistoryEntry(m.historyCursor)
}
