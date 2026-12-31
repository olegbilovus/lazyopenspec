package ui

import (
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

// applySnapshotFor swaps in a freshly loaded snapshot for session s, records
// activity, updates unread counters for background sessions, and preserves
// list selection on the active session.
func (m *Model) applySnapshotFor(s *sessionState, next *spec.Snapshot) []tea.Cmd {
	isActive := s == m.sessionState
	prev := s.snap
	wasTop := s.cursors[panelActivity] == 0 && s.offsets[panelActivity] == 0
	prevActRow := s.activityRowIDAt(s.cursors[panelActivity])
	if isActive {
		prevActRow = m.activityRowIDAt(s.cursors[panelActivity])
	}

	s.snap = next
	if isActive || m.group != "" && s.group == m.group {
		m.rebuildRepositoryView()
	}
	m.now = time.Now()
	if prev == nil {
		s.seedActiveChanges(next)
	}
	events := spec.Diff(prev, next, m.now)
	relinked := s.recordActivity(prev, next, events, &prevActRow)
	s.filterCache = [numLists]filterIndexCache{}
	if len(events) > 0 {
		s.lastSeen = m.now
		lastEv := events[len(events)-1]
		s.lastActivityAt = m.now
		s.lastActivityDetail = lastEv.Detail
		if !isActive {
			s.unreadCount += len(events)
		}
	}
	if !wasTop && prevActRow.key != "" {
		idx := s.findActivityRow(prevActRow)
		if isActive {
			idx = m.findActivityRow(prevActRow)
		}
		if idx >= 0 {
			s.cursors[panelActivity] = idx
		}
	}
	if isActive {
		if prev == nil {
			m.focusWorktreeItems()
		}
		for p := range panelID(numLists) {
			if p == panelActivity {
				continue
			}
			if i := m.indexOf(p, m.selected[p]); i >= 0 {
				m.cursors[p] = i
			}
		}
		if m.follow && !m.search.open && m.search.highlight == nil && len(events) > 0 {
			m.followEvent(events[len(events)-1])
		}
		m.clampAll()
		if (relinked || len(events) > 0) && m.focus == panelActivity && !m.follow {
			if m.cursors[panelActivity] < len(m.activityRows()) {
				m.activateActivityRow(m.cursors[panelActivity])
			}
		}
	} else if m.group != "" && s.group == m.group {
		m.clampAll()
	}
	cmds := []tea.Cmd{m.refreshGitFor(s)}
	if next != nil && next.Workspace != nil {
		cmds = append(cmds, m.reconcileWorkspaceLinks(s, next.Workspace)...)
	}
	return cmds
}

// followEvent moves the selection to the item an event refers to.
func (m *Model) followEvent(e spec.Event) {
	var p panelID
	switch e.Item {
	case spec.ItemChange:
		p = panelChanges
	case spec.ItemSpec:
		p = panelSpecs
	case spec.ItemArchive:
		p = panelArchive
	}
	e.ID = m.viewID(itemOrigin{m.id, e.ID, p})
	i := m.indexOf(p, e.ID)
	if i < 0 && m.unfilteredView().indexOf(p, e.ID) >= 0 {
		m.filterReveal[p] = e.ID
		m.filterCache[p] = filterIndexCache{}
		i = m.indexOf(p, e.ID)
	}
	if i < 0 {
		return
	}
	m.fromActivity = false
	m.activeActivity = activityRowID{}
	m.cursors[p] = i
	m.selected[p] = e.ID
	m.lastList = p
	if m.focus != panelMain {
		m.focus = p
	}
	if e.Rel != "" {
		m.tabs[targetKey(p, e.ID)] = e.Rel
	}
}

func (m Model) changes() []spec.Change {
	snapshot := m.viewSnapshot()
	if snapshot == nil {
		return nil
	}
	if m.sortRecent {
		return m.filterChanges(m.viewIndex.recent)
	}
	return m.filterChanges(snapshot.Changes)
}

func (m Model) count(p panelID) int {
	snapshot := m.viewSnapshot()
	if snapshot == nil && p != panelActivity {
		return 0
	}
	switch p {
	case panelChanges:
		return len(m.changes())
	case panelSpecs:
		if m.filters[p] == "" {
			return len(snapshot.Specs) + boolInt(snapshot.Config != nil)
		}
		return len(m.filteredIndices(panelSpecs))
	case panelArchive:
		if m.filters[p] == "" {
			return len(snapshot.Archive)
		}
		return len(m.filteredIndices(panelArchive))
	case panelActivity:
		return len(m.activityRows())
	}
	return 0
}

// idAt returns the item ID at index i of list p.
func (m Model) idAt(p panelID, i int) string {
	if i < 0 || i >= m.count(p) {
		return ""
	}
	switch p {
	case panelChanges:
		return m.changes()[i].ID
	case panelSpecs:
		sp, _ := m.specAt(i)
		return sp.ID
	case panelArchive:
		return m.archiveAt(i).ID
	case panelActivity:
		id := m.activityRowIDAt(i)
		if id.key == "" {
			return ""
		}
		return fmt.Sprintf("%s#%d", id.key, id.versionNum)
	}
	return ""
}

func (m Model) indexOf(p panelID, id string) int {
	if id == "" {
		return -1
	}
	for i := range m.count(p) {
		if m.idAt(p, i) == id {
			return i
		}
	}
	return -1
}

func (m *Model) clampAll() {
	g := m.geometry()
	for p := range panelID(numLists) {
		n := m.count(p)
		h := g.listContent(p).h
		c := clamp(m.cursors[p], 0, max(n-1, 0))
		off := m.offsets[p]
		if c < off {
			off = c
		}
		if h > 0 && c >= off+h {
			off = c - h + 1
		}
		off = clamp(off, 0, max(n-h, 0))
		m.cursors[p], m.offsets[p] = c, off
		if m.snap != nil || p == panelActivity || m.selected[p] != "" {
			m.selected[p] = m.idAt(p, c)
		}
	}
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// specAt maps a list position to the config or a capability spec.
func (m Model) specAt(i int) (spec.Spec, bool) {
	s := m.viewSnapshot()
	if s == nil || i < 0 {
		return spec.Spec{}, false
	}
	if m.filters[panelSpecs] != "" {
		indices := m.filteredIndices(panelSpecs)
		if i >= len(indices) {
			return spec.Spec{}, false
		}
		i = indices[i]
	}
	if s.Config != nil {
		if i == 0 {
			c := s.Config
			return spec.Spec{ID: spec.ConfigID, Path: c.Path, Title: c.Name, Content: c.Content, ModTime: c.ModTime}, true
		}
		i--
	}
	if i >= len(s.Specs) {
		return spec.Spec{}, false
	}
	return s.Specs[i], true
}
