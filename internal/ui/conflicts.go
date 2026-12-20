package ui

import (
	"path/filepath"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

func (m Model) sessionForRoot(root string) *sessionState {
	for _, s := range m.sessions {
		if normRootKey(s.root) == normRootKey(root) {
			return s
		}
	}
	return nil
}

func (m Model) conflictSourceID(source spec.ConflictSource) (panelID, string) {
	s := m.sessionForRoot(source.Root)
	if s == nil {
		return panelSpecs, ""
	}
	if source.Change != "" {
		return panelChanges, m.viewID(itemOrigin{s.id, source.Change, panelChanges})
	}
	return panelSpecs, m.viewID(itemOrigin{s.id, source.Capability, panelSpecs})
}

func (m *Model) indexConflicts() {
	m.conflictCount = 0
	m.conflictsByItem = nil
	conflicts := m.conflictReport().Conflicts
	if len(conflicts) == 0 {
		return
	}
	m.conflictsByItem = make(map[string][]spec.Conflict)
	seen := make(map[[4]string]bool)
	for _, c := range conflicts {
		var keys [2]string
		for i, source := range c.Sources {
			if panel, id := m.conflictSourceID(source); panel == panelChanges && id != "" {
				keys[i] = targetKey(panel, id)
			} else {
				keys[i] = source.File
			}
		}
		pair := [4]string{c.Capability, c.Requirement, min(keys[0], keys[1]), max(keys[0], keys[1])}
		if seen[pair] {
			continue
		}
		seen[pair] = true
		m.conflictCount++
		m.indexConflict(c)
	}
}

func (m *Model) indexConflict(c spec.Conflict) {
	for _, source := range c.Sources {
		if panel, id := m.conflictSourceID(source); panel == panelChanges && id != "" {
			key := targetKey(panel, id)
			m.conflictsByItem[key] = append(m.conflictsByItem[key], c)
		}
	}
	if snapshot := m.viewSnapshot(); snapshot != nil {
		for _, sp := range snapshot.Specs {
			if m.nativeID(sp.ID) == c.Capability {
				key := targetKey(panelSpecs, sp.ID)
				m.conflictsByItem[key] = append(m.conflictsByItem[key], c)
			}
		}
	}
}

func (m Model) conflictLabel(n int) string {
	return m.theme.remSt.Render(plural(n, "conflict"))
}

func conflictMarkerText(n, w int) string {
	if w < 44 {
		return "!" + strconv.Itoa(n)
	}
	return plural(n, "conflict")
}

func (m Model) withConflictMarker(right segments, key string, w int) segments {
	if n := len(m.conflictsByItem[key]); n > 0 {
		mark := "  " + conflictMarkerText(n, w)
		space := max(w-8-ansi.StringWidth(mark), 0)
		var visible segments
		for _, part := range right {
			width := ansi.StringWidth(part.s)
			if width > space {
				break
			}
			visible = append(visible, part)
			space -= width
		}
		return append(visible, segment{m.theme.remSt, mark})
	}
	return right
}

func (m *Model) clickListConflict(p panelID, r rect, x int) {
	if p != panelChanges && p != panelSpecs {
		return
	}
	t := m.target()
	if n := len(m.conflictsByItem[t.key()]); n > 0 && x >= r.x+r.w-ansi.StringWidth(conflictMarkerText(n, r.w)) && x < r.x+r.w {
		m.tabs[t.key()] = problemsTabKey
		m.setFocus(panelMain)
	}
}

func (m Model) conflictChip(key string, w int) (string, []headerHit) {
	if n := len(m.conflictsByItem[key]); n > 0 {
		label := m.conflictLabel(n)
		return label + "  ", []headerHit{{x0: 1, x1: min(1+lipgloss.Width(label), w), tabKey: problemsTabKey}}
	}
	return "", nil
}

func (m Model) sourceLocation(source spec.ConflictSource) string {
	file := source.File
	if rel, err := filepath.Rel(source.Root, file); err == nil {
		file = filepath.ToSlash(rel)
	}
	if source.Line > 0 {
		file += ":" + strconv.Itoa(source.Line)
	}
	return file
}

func (m Model) sourceFullLabel(source spec.ConflictSource) string {
	if s := m.sessionForRoot(source.Root); s != nil {
		return strings.TrimSpace(s.branchLabel() + " " + s.display)
	}
	return source.Root
}

func (m Model) sourceLabel(source spec.ConflictSource, w int) string {
	if s := m.sessionForRoot(source.Root); s != nil {
		branch := s.branchLabel()
		return strings.TrimSpace(branch + " " + compactPath(s.display, max(w-ansi.StringWidth(branch)-1, 0)))
	}
	return compactPath(source.Root, w)
}

func (m *Model) openConflictSource(source spec.ConflictSource) bool {
	current := m.target()
	panel, id := m.conflictSourceID(source)
	if i := m.indexOf(panel, id); i >= 0 {
		m.cursors[panel], m.selected[panel], m.lastList = i, id, panel
		m.clampAll()
	} else if !source.Deleted {
		return false
	}
	if !source.Deleted {
		for _, tab := range m.tabsFor(m.target()) {
			if tab.path == source.File {
				m.tabs[m.target().key()] = tab.key
				return true
			}
		}
	}
	return m.openConflictTab(current, source)
}

func (m *Model) openConflictTab(previous target, source spec.ConflictSource) bool {
	t := m.target()
	if !t.ok {
		t = previous
	}
	tb := tab{
		key: "!source:" + source.File, label: "spec.md [" + m.sourceLabel(source, 0) + "]", path: source.File,
		deletion: source.Deleted, content: source.Before,
	}
	if source.Deleted {
		tb.label = "Deleted spec [" + m.sourceLabel(source, 0) + "]"
		tb.diffPath = m.sourceLocation(source)
	} else if s := m.sessionForRoot(source.Root); s != nil && s.snap != nil {
		var ok bool
		tb, ok = conflictFileTab(tb, source, s.snap)
		if !ok {
			return false
		}
	}
	m.conflictTab, m.conflictTabFor = tb, t.key()
	m.tabs[t.key()] = tb.key
	return true
}

func conflictFileTab(tb tab, source spec.ConflictSource, snap *spec.Snapshot) (tab, bool) {
	if source.Change == "" {
		if sp, ok := snap.FindSpec(source.Capability); ok && sp.Path == source.File {
			tb.content, tb.mod = sp.Content, sp.ModTime
			return tb, true
		}
	} else if change, ok := snap.FindChange(source.Change); ok {
		for _, artifact := range change.Artifacts {
			if artifact.Path == source.File {
				tb.content, tb.mod = artifact.Content, artifact.ModTime
				return tb, true
			}
		}
	}
	return tab{}, false
}
