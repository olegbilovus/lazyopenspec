package ui

import (
	"fmt"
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
	m.filterInput.CursorEnd()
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
	if query == "" && p != panelActivity {
		if id := m.idAt(p, m.cursors[p]); id != "" {
			m.selected[p] = id
		}
	}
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

type filterBadgeHit struct {
	queryX0, queryX1 int
	clearX0, clearX1 int
}

type panelTitleLayout struct {
	prefix    string // base title + " " + queryBadge (or plain truncated text when fallback is true)
	clearText string // " ×" when visible and not truncated away
	fallback  bool   // true when ultra-narrow fallback truncated the full plain title
	hit       filterBadgeHit
}

func (m Model) panelBaseTitle(p panelID) string {
	base := fmt.Sprintf("[%d] %s", p+1, panelTitles[p])
	if p == panelChanges && m.sortRecent {
		base += " (recent)"
	}
	return base
}

// panelTitleLayoutFor computes the exact visible text and screen X hit-boxes
// for a list panel's committed filter badge ("/query (N) ×"), keeping rendered
// titles and mouse hit-testing strictly synchronized across widths.
func (m Model) panelTitleLayoutFor(p panelID, startX, maxW int, compact bool) (panelTitleLayout, bool) {
	if m.filters[p] == "" || (m.filterEditing && m.focus == p) || maxW <= 0 {
		return panelTitleLayout{}, false
	}
	base := ""
	sep := ""
	if !compact {
		base = m.panelBaseTitle(p)
		sep = " "
	}
	countSuffix := fmt.Sprintf(" (%d)", m.filterMatchCount(p))
	const clearText = " ×"
	queryText := "/" + m.filters[p] + countSuffix

	baseW := cellWidth(base, m.widthMethod)
	sepW := cellWidth(sep, m.widthMethod)
	clearW := cellWidth(clearText, m.widthMethod)

	fullPlain := base + sep + queryText + clearText
	if cellWidth(fullPlain, m.widthMethod) <= maxW {
		q0 := baseW + sepW
		q1 := q0 + cellWidth(queryText, m.widthMethod)
		return panelTitleLayout{
			prefix:    base + sep + queryText,
			clearText: clearText,
			hit: filterBadgeHit{
				queryX0: startX + q0,
				queryX1: startX + q1,
				clearX0: startX + q1,
				clearX1: startX + q1 + clearW,
			},
		}, true
	}

	// Narrow width: shorten the query portion first so "(N) ×" stays visible
	// and clickable whenever space permits.
	fixedW := baseW + sepW + cellWidth("/", m.widthMethod) + cellWidth(countSuffix, m.widthMethod) + clearW
	if fixedW+1 <= maxW {
		shortQuery := truncateWidth(m.filters[p], maxW-fixedW, "…", m.widthMethod)
		queryText = "/" + shortQuery + countSuffix
		q0 := baseW + sepW
		q1 := q0 + cellWidth(queryText, m.widthMethod)
		return panelTitleLayout{
			prefix:    base + sep + queryText,
			clearText: clearText,
			hit: filterBadgeHit{
				queryX0: startX + q0,
				queryX1: startX + q1,
				clearX0: startX + q1,
				clearX1: startX + q1 + clearW,
			},
		}, true
	}

	// Ultra-narrow fallback: truncate full plain string and expose only the
	// actually visible portion of the query badge (clear button is not visible).
	truncated := truncateWidth(fullPlain, maxW, "…", m.widthMethod)
	truncW := cellWidth(truncated, m.widthMethod)
	q0 := baseW + sepW
	q1 := min(q0+cellWidth(queryText, m.widthMethod), truncW)
	var hit filterBadgeHit
	if q1 > q0 {
		hit.queryX0 = startX + q0
		hit.queryX1 = startX + q1
	}
	return panelTitleLayout{
		prefix:   truncated,
		fallback: true,
		hit:      hit,
	}, true
}

func (m Model) filterBadgeRange(p panelID, r rect, compact bool) (filterBadgeHit, bool) {
	if compact {
		if r.w <= 0 || r.h <= 0 {
			return filterBadgeHit{}, false
		}
		layout, ok := m.panelTitleLayoutFor(p, r.x, r.w, true)
		return layout.hit, ok
	}
	if r.w < 2 || r.h < 1 {
		return filterBadgeHit{}, false
	}
	maxLabelW := max(r.w-4, 0)
	layout, ok := m.panelTitleLayoutFor(p, r.x+2, maxLabelW, false)
	return layout.hit, ok
}
