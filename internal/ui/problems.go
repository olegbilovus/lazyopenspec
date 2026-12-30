package ui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

// problemsTabKey is the reserved tab key of the synthetic Problems tab. It can
// never collide with a file tab: those are relative paths or "Δ <change>".
const problemsTabKey = "!problems"

func (m Model) problemsFor(t target) []spec.Problem {
	snapshot := m.viewSnapshot()
	if snapshot == nil || !t.ok {
		return nil
	}
	switch t.panel {
	case panelSpecs:
		return snapshot.ProblemsFor(spec.SubjectSpec, t.spec.ID)
	case panelChanges:
		return snapshot.ProblemsFor(spec.SubjectChange, t.change.ID)
	}
	return nil
}

func problemMarker(ps []spec.Problem) string {
	for _, p := range ps {
		if p.Level == spec.LevelError {
			return "✗"
		}
	}
	return "!"
}

func (m Model) problemSegments(ps []spec.Problem) segments {
	if len(ps) == 0 {
		return nil
	}
	st := m.theme.modSt
	if problemMarker(ps) == "✗" {
		st = m.theme.errBold
	}
	return segments{{st, fmt.Sprintf("%s%d ", problemMarker(ps), len(ps))}}
}

func (m Model) changeListRight(p panelID, c spec.Change, w int) segments {
	right := m.changeRowRight(c, w)
	if p != panelChanges {
		return right
	}
	return append(m.problemSegments(m.viewSnapshot().ProblemsFor(spec.SubjectChange, c.ID)), right...)
}

func (m Model) problemChip(ps []spec.Problem) string {
	st := m.theme.modSt
	for _, p := range ps {
		if p.Level == spec.LevelError {
			st = m.theme.errBold
			break
		}
	}
	return st.Render(fmt.Sprintf("%s %d", problemMarker(ps), len(ps)))
}

// problemsTab builds the synthetic tab. Its content is a plain-text digest of
// the problems, so the viewport re-renders exactly when they change.
func (m Model) problemsTab(ps []spec.Problem, cs []spec.Conflict) tab {
	var sb strings.Builder
	for _, p := range ps {
		fmt.Fprintf(&sb, "%s|%s|%s\n", p.Level, p.Location(), p.Message)
	}
	for _, c := range cs {
		fmt.Fprintf(&sb, "%s|%s|%s\n", c.Capability, c.Requirement, c.Message)
		for _, source := range c.Sources {
			fmt.Fprintf(&sb, "%s|%s|%s\n", m.sourceLabel(source, 0), m.sourceLocation(source), source.Action)
		}
	}
	marker := problemMarker(ps)
	if len(cs) > 0 {
		marker = "✗"
	}
	label := fmt.Sprintf("%s Problems %d", marker, len(ps)+len(cs))
	return tab{
		key:      problemsTabKey,
		label:    label,
		content:  sb.String(),
		problems: true,
	}
}

func (m Model) onProblemsTab() bool {
	if m.fromActivity {
		return false
	}
	cur, ok := m.currentTab(m.target())
	return ok && cur.problems
}

func plural(n int, word string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, word)
	}
	return fmt.Sprintf("%d %ss", n, word)
}

type problemPart struct {
	text string
	st   lipgloss.Style
}

func (m *Model) renderProblems(t target, ps []spec.Problem, w int, compact bool) string {
	th := m.theme
	cs := m.conflictsByItem[t.key()]
	if key := t.key(); m.problemFor != key {
		m.problemFor, m.problemCursor = key, 0
	}
	m.problemList = ps
	m.problemRows = nil
	m.problemFirst = make([]int, len(ps)+2*len(cs))
	if len(m.problemFirst) == 0 {
		return th.mutedItalic.Render("\n  No problems.")
	}
	m.problemCursor = min(max(m.problemCursor, 0), len(m.problemFirst)-1)

	errs := 0
	for _, p := range ps {
		if p.Level == spec.LevelError {
			errs++
		}
	}
	var lines []string
	emit := func(idx int, parts ...problemPart) {
		selected := idx >= 0 && idx == m.problemCursor
		var sb strings.Builder
		used := 0
		for _, pt := range parts {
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
		lines = append(lines, sb.String())
		m.problemRows = append(m.problemRows, idx)
	}

	plain := lipgloss.NewStyle()
	if len(cs) > 0 && !(compact && len(ps) == 0) {
		emit(-1, problemPart{" " + plural(len(cs), "conflict"), th.errBold})
		emit(-1)
	}
	m.renderConflictSources(cs, w, emit)
	if len(ps) > 0 {
		emit(-1, problemPart{" " + plural(errs, "error") + ", " + plural(len(ps)-errs, "warning"), th.muted})
		emit(-1)
	}

	locW := 0
	for _, p := range ps {
		locW = max(locW, ansi.StringWidth(p.Location()))
	}
	locW = min(locW, max(w/3, 12))
	msgW := w - (locW + 5) - 1
	stacked := msgW < 24

	for j, p := range ps {
		i := j + 2*len(cs)
		m.problemFirst[i] = len(lines)
		marker, mst := "!", th.modSt
		if p.Level == spec.LevelError {
			marker, mst = "✗", th.errBold
		}
		loc := p.Location()
		if stacked {
			loc = ansi.Truncate(loc, max(w-4, 1), "…")
			emit(i, problemPart{" ", plain}, problemPart{marker, mst}, problemPart{" " + loc, th.bold})
			for _, l := range strings.Split(ansi.Wrap(p.Message, max(w-4, 1), ""), "\n") {
				emit(i, problemPart{"   " + l, plain})
			}
			continue
		}
		loc = ansi.Truncate(loc, locW, "…")
		pad := strings.Repeat(" ", locW-ansi.StringWidth(loc))
		wrapped := strings.Split(ansi.Wrap(p.Message, msgW, ""), "\n")
		emit(i,
			problemPart{" ", plain}, problemPart{marker, mst},
			problemPart{" " + loc + pad + "  ", th.bold}, problemPart{wrapped[0], plain})
		for _, l := range wrapped[1:] {
			emit(i, problemPart{strings.Repeat(" ", locW+5) + l, plain})
		}
	}
	return strings.Join(lines, "\n")
}

func conflictSourceSuffix(source spec.ConflictSource) string {
	suffix := ""
	if source.Change != "" {
		suffix = " / " + source.Change
	}
	return suffix + "  " + source.Action
}

func (m *Model) renderConflictSources(cs []spec.Conflict, w int, emit func(int, ...problemPart)) {
	wrapped := func(idx int, indent, text string, style lipgloss.Style) {
		for _, line := range strings.Split(ansi.Wrap(text, max(w-len(indent), 1), ""), "\n") {
			emit(idx, problemPart{indent + line, style})
		}
	}
	lineBudget := max(w-3, 1)
	for i, c := range cs {
		title := c.Capability
		if c.Requirement != "" {
			title += " > " + c.Requirement
		}
		wrapped(-1, " ", title, m.theme.bold)
		wrapped(-1, " ", c.Message, m.theme.muted)
		compact := false
		for _, source := range c.Sources {
			if ansi.StringWidth(m.sourceFullLabel(source)+conflictSourceSuffix(source)) > lineBudget {
				compact = true
				break
			}
		}
		for j, source := range c.Sources {
			idx := i*2 + j
			m.problemFirst[idx] = len(m.problemRows)
			label := m.sourceFullLabel(source)
			if compact {
				label = m.sourceLabel(source, 0)
			}
			wrapped(idx, "   ", label+conflictSourceSuffix(source), m.theme.bold)
			wrapped(idx, "   ", m.sourceLocation(source), m.theme.muted)
		}
		emit(-1)
	}
}

func (m *Model) moveProblemCursor(delta int) {
	t := m.target()
	n := len(m.problemsFor(t)) + 2*len(m.conflictsByItem[t.key()])
	if n == 0 {
		return
	}
	switch {
	case delta <= -1<<20:
		m.problemCursor = 0
	case delta >= 1<<20:
		m.problemCursor = n - 1
	default:
		m.problemCursor += delta
	}
	m.problemCursor = min(max(m.problemCursor, 0), n-1)
	m.revealProblem()
}

func (m *Model) revealProblem() {
	if m.problemCursor == 0 {
		m.vp.GotoTop()
		return
	}
	if m.problemCursor >= len(m.problemFirst) {
		return
	}
	first := m.problemFirst[m.problemCursor]
	last := first
	for last+1 < len(m.problemRows) && m.problemRows[last+1] == m.problemCursor {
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

func (m *Model) openProblem(idx int) bool {
	t := m.target()
	cs := m.conflictsByItem[t.key()]
	if idx >= 0 && idx < 2*len(cs) {
		return m.openConflictSource(cs[idx/2].Sources[idx%2])
	}
	idx -= 2 * len(cs)
	ps := m.problemsFor(t)
	if idx < 0 || idx >= len(ps) {
		return false
	}
	want := ps[idx].File
	for _, tb := range m.tabsFor(t) {
		if !tb.problems && tb.key == want {
			m.fromActivity = false
			m.activeActivity = activityRowID{}
			m.tabs[t.key()] = tb.key
			return true
		}
	}
	return false
}

func (m *Model) clickProblemRow(y int) {
	line := y - m.mainViewportRect().y + m.vp.YOffset()
	if line < 0 || line >= len(m.problemRows) || m.problemRows[line] < 0 {
		return
	}
	m.problemCursor = m.problemRows[line]
	m.openProblem(m.problemCursor)
}
