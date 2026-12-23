package ui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

type filterIndexCache struct {
	snapshot   *spec.Snapshot
	query      string
	sortRecent bool
	expanded   string
	count      int
	reveal     string
	indices    []int
}

// unfilteredView shares immutable data but disables filtering for row rendering.
func (m Model) unfilteredView() Model {
	s := *m.sessionState
	s.filters = [numLists]string{}
	m.sessionState = &s
	return m
}

func (m Model) filteredIndices(p panelID) []int {
	s := m.viewSnapshot()
	n := 0
	if s != nil {
		switch p {
		case panelChanges:
			n = len(s.Changes)
		case panelSpecs:
			n = len(s.Specs) + boolInt(s.Config != nil)
		case panelArchive:
			n = len(s.Archive)
		}
	}
	if p == panelActivity {
		n = len(m.sessionState.activityRows())
	}
	query := strings.ToLower(m.filters[p])
	cache := &m.filterCache[p]
	if query != "" && cache.indices != nil && cache.snapshot == s && cache.query == query && cache.sortRecent == m.sortRecent && cache.expanded == m.expandedActivity && cache.count == n && cache.reveal == m.filterReveal[p] {
		return cache.indices
	}
	indices := make([]int, 0, n)
	raw := m.unfilteredView()
	matches := make([]bool, n)
	for i := 0; i < n; i++ {
		matches[i] = query == "" || (p != panelActivity && raw.idAt(p, i) == m.filterReveal[p] && m.filterReveal[p] != "") || strings.Contains(strings.ToLower(ansi.Strip(raw.renderRow(p, i, 512, false, false))), query)
	}
	if p == panelActivity && query != "" {
		rows := m.sessionState.activityRows()
		for start := 0; start < n; {
			end := start + 1
			for end < n && rows[end].entryIdx == rows[start].entryIdx {
				end++
			}
			groupMatch := matches[start]
			for i := start + 1; i < end; i++ {
				if matches[i] {
					matches[start] = true
				}
			}
			if groupMatch {
				for i := start + 1; i < end; i++ {
					matches[i] = true
				}
			}
			start = end
		}
	}
	for i, match := range matches {
		if match {
			indices = append(indices, i)
		}
	}
	if query != "" {
		*cache = filterIndexCache{snapshot: s, query: query, sortRecent: m.sortRecent, expanded: m.expandedActivity, count: n, reveal: m.filterReveal[p], indices: indices}
	}
	return indices
}

func (m Model) filterChanges(changes []spec.Change) []spec.Change {
	if m.filters[panelChanges] == "" {
		return changes
	}
	indices := m.filteredIndices(panelChanges)
	out := make([]spec.Change, 0, len(indices))
	for _, i := range indices {
		out = append(out, changes[i])
	}
	return out
}
func (m Model) archiveAt(i int) spec.Change {
	if m.filters[panelArchive] == "" {
		return m.viewSnapshot().Archive[i]
	}
	indices := m.filteredIndices(panelArchive)
	if i < 0 || i >= len(indices) {
		return spec.Change{}
	}
	return m.viewSnapshot().Archive[indices[i]]
}
func (m Model) activityRows() []activityRow {
	rows := m.sessionState.activityRows()
	if m.filters[panelActivity] == "" {
		return rows
	}
	indices := m.filteredIndices(panelActivity)
	out := make([]activityRow, 0, len(indices))
	for _, i := range indices {
		out = append(out, rows[i])
	}
	return out
}
func (m Model) activityRowAt(i int) (activityRow, bool) {
	rows := m.activityRows()
	if i < 0 || i >= len(rows) {
		return activityRow{}, false
	}
	return rows[i], true
}
func (m Model) activityRowIDAt(i int) activityRowID {
	row, ok := m.activityRowAt(i)
	if !ok {
		return activityRowID{}
	}
	e := m.activity[row.entryIdx]
	if row.versionIdx < 0 {
		return activityRowID{key: e.key}
	}
	return activityRowID{key: e.key, versionNum: e.versions[row.versionIdx].num}
}
func (m Model) findActivityRow(id activityRowID) int {
	for i := range m.activityRows() {
		if m.activityRowIDAt(i) == id {
			return i
		}
	}
	return -1
}

func (m *Model) editFilter() tea.Cmd {
	p := m.focus
	m.filterBefore = m.filters[p]
	m.filterBeforeID = m.idAt(p, m.cursors[p])
	if m.filters[p] == "" {
		m.filterSaved[p] = m.idAt(p, m.cursors[p])
	}
	m.filterInput = newSessionInput()
	m.filterInput.Placeholder = "filter"
	m.filterInput.SetValue(m.filters[p])
	m.filterEditing = true
	return m.filterInput.Focus()
}
func (m *Model) handleFilterKey(msg tea.KeyPressMsg) tea.Cmd {
	p := m.focus
	switch msg.String() {
	case "enter":
		m.filterEditing = false
		m.filterInput.Blur()
		return nil
	case "esc":
		m.filterEditing = false
		m.filterInput.Blur()
		m.setFilter(p, m.filterBefore)
		if i := m.indexOf(p, m.filterBeforeID); i >= 0 {
			m.cursors[p] = i
			m.clampAll()
		}
		return nil
	}
	var cmd tea.Cmd
	m.filterInput, cmd = m.filterInput.Update(msg)
	m.setFilter(p, m.filterInput.Value())
	return cmd
}
func (m *Model) setFilter(p panelID, query string) {
	selected := m.idAt(p, m.cursors[p])
	m.filters[p] = query
	m.filterReveal[p] = ""
	if query == "" && m.filterSaved[p] != "" {
		selected = m.filterSaved[p]
	}
	if i := m.indexOf(p, selected); i >= 0 {
		m.cursors[p] = i
	}
	m.clampAll()
	if p == panelActivity && m.count(p) > 0 {
		m.activateActivityRow(m.cursors[p])
	}
}
func (m Model) filterMatchCount(p panelID) int {
	if m.filterReveal[p] == "" {
		return m.count(p)
	}
	s := *m.sessionState
	s.filterReveal[p] = ""
	s.filterCache[p] = filterIndexCache{}
	m.sessionState = &s
	return m.count(p)
}
