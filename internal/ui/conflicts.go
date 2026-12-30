package ui

import (
	"fmt"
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
	return m.theme.errBold.Render(plural(n, "conflict"))
}

type badgeSpan struct {
	x0, x1 int
}

// listRowRight returns the right-aligned segments, git mark, mark style, and
// [x0, x1) column spans (relative to the row start) of clickable diagnostic
// badges ("⇄N" conflicts and "✗N"/"!N" validation problems) for row i of
// panelChanges or panelSpecs. Shared between renderRow and clickListDiagnostic
// so rendered badges and click targets stay aligned.
func (m Model) listRowRight(p panelID, i, w int) (segments, string, lipgloss.Style, []badgeSpan) {
	th := m.theme
	var (
		probSegs segments
		base     segments
		key      string
		mark     string
		markSt   lipgloss.Style
	)
	switch p {
	case panelChanges:
		c := m.changes()[i]
		probSegs = m.problemSegments(m.viewSnapshot().ProblemsFor(spec.SubjectChange, c.ID))
		base = append(append(segments(nil), probSegs...), m.changeRowRight(c, w)...)
		key = targetKey(p, c.ID)
		mark = m.fileSession(c.Dir).dirtyDirs[c.Dir]
		markSt = th.modSt
		if mark == "+" {
			markSt = th.addSt
		}
	case panelSpecs:
		snapshot := m.viewSnapshot()
		s, ok := m.specAt(i)
		if !ok || s.ID == spec.ConfigID {
			return nil, "", lipgloss.Style{}, nil
		}
		probSegs = m.problemSegments(snapshot.ProblemsFor(spec.SubjectSpec, s.ID))
		base = append(segments(nil), probSegs...)
		if pending := len(m.pendingDeltas(s.ID)); pending > 0 {
			base = append(base, segment{th.modSt, fmt.Sprintf("Δ%d ", pending)})
		}
		base = append(base, segment{th.muted, fmt.Sprintf("%3d req", s.Requirements)})
		key = targetKey(p, s.ID)
		mark = m.fileMark(s.Path)
		markSt = th.modSt
	default:
		return nil, "", lipgloss.Style{}, nil
	}

	var conflictBadge string
	right := base
	if n := len(m.conflictsByItem[key]); n > 0 {
		conflictBadge = "⇄" + strconv.Itoa(n)
		right = append(segments{{th.errBold, conflictBadge + " "}}, base...)
	}
	var probBadge string
	if len(probSegs) > 0 {
		probBadge = strings.TrimSuffix(probSegs[0].s, " ")
	}
	if conflictBadge == "" && probBadge == "" {
		return right, mark, markSt, nil
	}

	markW := 0
	if mark != "" {
		markW = lipgloss.Width(mark) + 1
	}
	const used = 3
	col := max(w-right.Width(), used+2+markW)
	var spans []badgeSpan
	if conflictBadge != "" {
		bw := cellWidth(conflictBadge, m.widthMethod)
		if col < w {
			if x1 := min(col+bw, w); x1 > col {
				spans = append(spans, badgeSpan{x0: col, x1: x1})
			}
		}
		col += bw + 1
	}
	if probBadge != "" {
		bw := cellWidth(probBadge, m.widthMethod)
		if col < w {
			if x1 := min(col+bw, w); x1 > col {
				spans = append(spans, badgeSpan{x0: col, x1: x1})
			}
		}
	}
	return right, mark, markSt, spans
}

func (m *Model) clickListDiagnostic(p panelID, r rect, x int) {
	if p != panelChanges && p != panelSpecs {
		return
	}
	i := m.cursors[p]
	if i < 0 || i >= m.count(p) {
		return
	}
	_, _, _, spans := m.listRowRight(p, i, r.w)
	for _, sp := range spans {
		if sp.x1 > sp.x0 && x >= r.x+sp.x0 && x < r.x+sp.x1 {
			t := m.target()
			m.tabs[t.key()] = problemsTabKey
			m.setFocus(panelMain)
			return
		}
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

func conflictTabLabel(source spec.ConflictSource, srcLabel string) string {
	switch {
	case source.Deleted:
		if source.Capability != "" {
			return fmt.Sprintf("Deleted %s [%s]", source.Capability, srcLabel)
		}
		return fmt.Sprintf("Deleted spec [%s]", srcLabel)
	case source.Change != "":
		if source.Capability != "" {
			return fmt.Sprintf("Δ %s [%s]", source.Capability, srcLabel)
		}
		return fmt.Sprintf("spec.md [%s]", srcLabel)
	default:
		if source.Capability != "" {
			return fmt.Sprintf("%s/spec.md [%s]", source.Capability, srcLabel)
		}
		return fmt.Sprintf("spec.md [%s]", srcLabel)
	}
}

func (m *Model) openConflictTab(previous target, source spec.ConflictSource) bool {
	t := m.target()
	if !t.ok {
		t = previous
	}
	tb := tab{
		key: "!source:" + source.File, label: conflictTabLabel(source, m.sourceLabel(source, 0)), path: source.File,
		deletion: source.Deleted, content: source.Before,
	}
	if source.Deleted {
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
