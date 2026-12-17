package ui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func (m Model) renderHeader() string {
	line, _, _ := m.renderHeaderWithPill()
	return line
}

func (m Model) renderHeaderWithPill() (string, int, int) {
	th := m.theme
	sep := th.subtle.Render("  │  ")
	shown := m.display
	if shown == "" {
		shown = m.root
	}
	snapshot := m.viewSnapshot()
	appPart := th.title.Render(" lazyopenspec")
	pillX0, pillX1 := 0, 0
	pill := ""
	if len(m.sessions) > 1 {
		otherUnread := m.otherUnreadCount()
		if otherUnread > 0 {
			pill = th.freshSt.Render(fmt.Sprintf("[%d/%d · +%d new]", m.active+1, len(m.sessions), otherUnread))
		} else {
			pill = th.renSt.Render(fmt.Sprintf("[%d/%d]", m.active+1, len(m.sessions)))
		}
		pillX0 = lipgloss.Width(appPart) + 1
		pillX1 = pillX0 + lipgloss.Width(pill)
		appPart += " " + pill
	}
	left := []string{appPart}
	if m.conflictCount > 0 {
		left = append(left, m.conflictLabel(m.conflictCount))
	}
	// Errors come first so a long path or narrow terminal never hides them.
	errors := 0
	if snapshot != nil {
		errors = snapshot.ErrorCount()
	}
	if errors > 0 {
		left = append(left, th.remSt.Render("✗ "+plural(errors, "error")))
	}
	pathIndex := len(left)
	left = append(left, "")
	if m.repositoryView != nil {
		left = append(left, th.muted.Render(plural(m.repositoryView.count, "worktree")))
	}
	if m.git.Branch != "" {
		branch := " " + m.git.Branch
		if n := len(m.git.Dirty); n > 0 {
			branch += th.modSt.Render(fmt.Sprintf(" +%d uncommitted", n))
		}
		left = append(left, th.renSt.Render(branch))
	}
	if snapshot != nil && snapshot.Exists {
		active, done := 0, 0
		for _, c := range snapshot.Changes {
			active++
			if c.Tasks.Complete() && !snapshot.ChangeHasErrors(c.ID) {
				done++
			}
		}
		stats := fmt.Sprintf("%d active", active)
		if done > 0 {
			stats += fmt.Sprintf(", %d ready to archive", done)
		}
		left = append(left, th.muted.Render(stats))
	}

	var right []string
	if m.follow {
		right = append(right, th.key.Render("FOLLOW"))
	}
	live := th.subtle.Render("●")
	switch {
	case m.loading:
		live = th.modSt.Render("●")
	case !m.lastSeen.IsZero() && m.renderBefore(m.lastSeen.Add(freshWindow)):
		live = th.freshSt.Render("●")
	}
	status := "watching"
	if !m.lastSeen.IsZero() {
		status = "last edit " + m.ageLabel(m.lastSeen)
	}
	right = append(right, live+" "+th.muted.Render(status)+" ")
	rightStr := strings.Join(right, sep)
	available := m.width - lipgloss.Width(strings.Join(left, sep)) - lipgloss.Width(rightStr) - 1
	path := compactPath(tildePath(shown), available)
	if available < lipgloss.Width(path) {
		return m.renderCompactStatus(path, pill, errors, left[pathIndex+1:], right)
	}
	left[pathIndex] = th.bold.Render(path)
	return spread(strings.Join(left, sep), rightStr, m.width), pillX0, pillX1
}

func (m Model) renderCompactStatus(name, pill string, errors int, optional, right []string) (string, int, int) {
	parts := make([]string, 0, 3)
	if pill != "" {
		parts = append(parts, pill)
	}
	if m.conflictCount > 0 {
		parts = append(parts, m.conflictLabel(m.conflictCount))
	}
	if errors > 0 {
		parts = append(parts, m.theme.remSt.Render("✗ "+plural(errors, "error")))
	}
	remaining := m.width - 1 - lipgloss.Width(strings.Join(parts, "  "))
	if len(parts) > 0 {
		remaining -= 2
	}
	if remaining < min(8, lipgloss.Width(name)) {
		parts = parts[:0]
		if pill != "" {
			pill = m.theme.renSt.Render(fmt.Sprintf("[%d/%d]", m.active+1, len(m.sessions)))
			parts = append(parts, pill)
		}
		if m.conflictCount > 0 {
			parts = append(parts, m.theme.remSt.Render(fmt.Sprintf("!%d", m.conflictCount)))
		}
		if errors > 0 {
			parts = append(parts, m.theme.remSt.Render(fmt.Sprintf("✗%d", errors)))
		}
		remaining = m.width - 3 - lipgloss.Width(strings.Join(parts, "  "))
	}
	line := " " + ansi.Truncate(m.theme.bold.Render(name), max(1, remaining), "…")
	pillX0, pillX1 := 0, 0
	if pill != "" {
		pillX0 = lipgloss.Width(line) + 2
		pillX1 = pillX0 + lipgloss.Width(pill)
		if pillX1 > m.width {
			pillX0, pillX1 = 0, 0
		}
	}
	for _, group := range [][]string{parts, right, optional} {
		for _, part := range group {
			if lipgloss.Width(line)+2+lipgloss.Width(part) <= m.width {
				line += "  " + part
			}
		}
	}
	return ansi.Truncate(line, m.width, ""), pillX0, pillX1
}

func (m Model) renderFooter() string {
	th := m.theme
	if m.err != nil {
		return ansi.Truncate(th.remSt.Render(" error: "+m.err.Error()), m.width, "…")
	}
	hint := func(k, d string) string { return th.key.Render(k) + " " + th.keyDesc.Render(d) }
	var hints []string
	switch m.focus {
	case panelMain:
		hints = []string{hint("j/k", "scroll"), hint("[ ]", "tab"), hint("d", "diff")}
		if m.docSelectable {
			hints = append([]string{hint("V", "select")}, hints...)
		}
		if m.onProblemsTab() {
			hints = []string{hint("enter", "open file"), hint("j/k", "select"), hint("[ ]", "tab")}
		}
		if m.fromActivity && m.diffMode {
			if m.diffTotal {
				hints = append(hints, hint("D", "step"))
			} else {
				hints = append(hints, hint("D", "total"))
			}
		}
		if m.canEdit {
			hints = append(hints, hint("e", "edit"))
		}
		if m.keySel.active {
			hints = []string{hint("space", "anchor"), hint("arrows", "move"), hint("y", "copy"), hint("esc", "clear")}
		} else if m.sel.hasRange() {
			hints = append([]string{hint("y", "copy"), hint("esc", "clear")}, hints...)
		} else {
			hints = append(hints, hint("esc", "back"))
		}
	case panelActivity:
		hints = []string{hint("j/k", "move"), hint("enter", "jump"), hint("d", "diff")}
		if m.diffMode && m.diffTotal {
			hints = append(hints, hint("D", "step"))
		} else {
			hints = append(hints, hint("D", "total"))
		}
		hints = append(hints, hint("c", "clear"))
	default:
		hints = []string{hint("j/k", "move"), hint("enter", "read"), hint("[ ]", "tab"), hint("d", "diff")}
		if m.canEdit {
			hints = append(hints, hint("e", "edit"))
		}
		if m.focus == panelChanges {
			hints = append(hints, hint("s", "sort"))
		}
	}
	if !m.keySel.active && (m.focus == panelChanges || m.focus == panelSpecs || (m.focus == panelMain && !m.fromActivity && !m.onProblemsTab())) {
		t := m.target()
		if t.ok && (t.panel == panelChanges || t.panel == panelSpecs) && len(m.problemsFor(t))+len(m.conflictsByItem[t.key()]) > 0 {
			hints = append([]string{hint("p", "problems")}, hints...)
		}
	}
	help := hint("?", "help")
	hints = append(hints, hint("x", "sessions"), hint("f", "follow"), hint("z", "zoom"), hint("q", "quit"))
	var feedback string
	if m.copyNotice != "" && (m.copyUntil.IsZero() || m.now.Before(m.copyUntil)) {
		feedback = ansi.Truncate(th.addSt.Render(m.copyNotice)+" ", m.width, "…")
		if lipgloss.Width(feedback) >= m.width {
			return feedback
		}
	}
	budget := m.width - lipgloss.Width(feedback)
	if feedback != "" {
		budget--
	}
	left := joinFooterHints(hints, help, max(budget, 0))
	if feedback != "" {
		return spread(left, feedback, m.width)
	}
	return left
}

func joinFooterHints(hints []string, help string, width int) string {
	if lipgloss.Width(help) > width {
		return ""
	}
	left := " "
	used := 1 + lipgloss.Width(help)
	for _, h := range hints {
		cells := lipgloss.Width(h) + 2
		if used+cells <= width {
			left += h + "  "
			used += cells
		}
	}
	if used > width {
		return help
	}
	return left + help
}
