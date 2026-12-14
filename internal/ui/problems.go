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
	if m.snap == nil || !t.ok {
		return nil
	}
	switch t.panel {
	case panelSpecs:
		return m.snap.ProblemsFor(spec.SubjectSpec, t.spec.ID)
	case panelChanges:
		return m.snap.ProblemsFor(spec.SubjectChange, t.change.ID)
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
		st = m.theme.remSt
	}
	return segments{{st, fmt.Sprintf("%s%d ", problemMarker(ps), len(ps))}}
}

func (m Model) changeListRight(p panelID, c spec.Change, w int) segments {
	right := m.changeRowRight(c, w)
	if p != panelChanges {
		return right
	}
	return append(m.problemSegments(m.snap.ProblemsFor(spec.SubjectChange, c.ID)), right...)
}

func (m Model) problemChip(ps []spec.Problem) string {
	st := m.theme.modSt
	for _, p := range ps {
		if p.Level == spec.LevelError {
			st = m.theme.remSt
			break
		}
	}
	return st.Render(fmt.Sprintf("%s %d", problemMarker(ps), len(ps)))
}

// problemsTab builds the synthetic tab. Its content is a plain-text digest of
// the problems, so the viewport re-renders exactly when they change.
func problemsTab(ps []spec.Problem) tab {
	var sb strings.Builder
	for _, p := range ps {
		fmt.Fprintf(&sb, "%s|%s|%s\n", p.Level, p.Location(), p.Message)
	}
	return tab{
		key:      problemsTabKey,
		label:    fmt.Sprintf("%s Problems %d", problemMarker(ps), len(ps)),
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

func (m *Model) renderProblems(t target, ps []spec.Problem, w int) string {
	th := m.theme
	if key := t.key(); m.problemFor != key {
		m.problemFor, m.problemCursor = key, 0
	}
	m.problemList = ps
	m.problemRows = nil
	m.problemFirst = make([]int, len(ps))
	if len(ps) == 0 {
		return th.muted.Render("\n  No problems.")
	}
	m.problemCursor = min(max(m.problemCursor, 0), len(ps)-1)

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
	emit(-1, problemPart{" " + plural(errs, "error") + ", " + plural(len(ps)-errs, "warning"), th.muted})
	emit(-1)

	locW := 0
	for _, p := range ps {
		locW = max(locW, ansi.StringWidth(p.Location()))
	}
	locW = min(locW, max(w/3, 12))
	msgW := w - (locW + 5) - 1
	stacked := msgW < 24

	for i, p := range ps {
		m.problemFirst[i] = len(lines)
		marker, mst := "!", th.modSt
		if p.Level == spec.LevelError {
			marker, mst = "✗", th.remSt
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

func (m *Model) moveProblemCursor(delta int) {
	n := len(m.problemsFor(m.target()))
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
