package ui

import (
	"fmt"
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/olegbilovus/lazyopenspec/internal/spec"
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
		left = append(left, th.errBold.Render("✗ "+plural(errors, "error")))
	}
	pathIndex := len(left)
	left = append(left, "")

	var workspaceSeg, shortWorkspaceSeg, worktreeSeg, branchSeg, compactBranchSeg, statsSeg, shortStatsSeg string
	if snapshot != nil && snapshot.Workspace != nil {
		if snapshot.Workspace.Name != "" {
			workspaceSeg = th.renSt.Render("workspace: " + snapshot.Workspace.Name)
			shortWorkspaceSeg = th.renSt.Render("workspace")
		} else {
			workspaceSeg = th.renSt.Render("workspace")
		}
	}
	if m.repositoryView != nil {
		worktreeSeg = th.muted.Render(plural(m.repositoryView.count, "worktree"))
	}
	if m.git.Branch != "" {
		branchText := m.git.Branch
		if n := len(m.git.Dirty); n > 0 {
			branchText += th.modSt.Render(fmt.Sprintf(" +%d uncommitted", n))
		}
		branchSeg = th.renSt.Render(" " + branchText)
		compactBranchSeg = th.renSt.Render(branchText)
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
			shortStatsSeg = th.muted.Render(fmt.Sprintf("%d active, %d ready", active, done))
			stats += fmt.Sprintf(", %d ready to archive", done)
		}
		statsSeg = th.muted.Render(stats)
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

	nonEmpty := func(items ...string) []string {
		out := make([]string, 0, len(items))
		for _, item := range items {
			if item != "" {
				out = append(out, item)
			}
		}
		return out
	}

	candidates := [][]string{
		nonEmpty(workspaceSeg, worktreeSeg, branchSeg, statsSeg),
	}
	if shortStatsSeg != "" {
		candidates = append(candidates, nonEmpty(workspaceSeg, worktreeSeg, branchSeg, shortStatsSeg))
	}
	if statsSeg != "" {
		candidates = append(candidates, nonEmpty(workspaceSeg, worktreeSeg, branchSeg))
	}
	if shortWorkspaceSeg != "" {
		candidates = append(candidates, nonEmpty(shortWorkspaceSeg, worktreeSeg, branchSeg))
	}
	if workspaceSeg != "" || worktreeSeg != "" {
		candidates = append(candidates, nonEmpty(branchSeg))
	}
	if branchSeg != "" {
		candidates = append(candidates, nil)
	}

	tilded := tildePath(shown)
	rightW := lipgloss.Width(rightStr)
	for _, opt := range candidates {
		fullLeft := append(slices.Clone(left), opt...)
		available := m.width - lipgloss.Width(strings.Join(fullLeft, sep)) - rightW - 1
		path := compactPath(tilded, available)
		if available >= lipgloss.Width(path) {
			fullLeft[pathIndex] = th.bold.Render(path)
			return spread(strings.Join(fullLeft, sep), rightStr, m.width), pillX0, pillX1
		}
	}

	compactWS := workspaceSeg
	if shortWorkspaceSeg != "" {
		compactWS = shortWorkspaceSeg
	}
	compactOptional := nonEmpty(compactWS, compactBranchSeg, worktreeSeg, shortStatsSeg)
	if shortStatsSeg == "" {
		compactOptional = nonEmpty(compactWS, compactBranchSeg, worktreeSeg, statsSeg)
	}
	return m.renderCompactStatus(compactPath(tilded, 0), pill, errors, compactOptional, right)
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
		parts = append(parts, m.theme.errBold.Render("✗ "+plural(errors, "error")))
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
			parts = append(parts, m.theme.errBold.Render(fmt.Sprintf("⇄%d", m.conflictCount)))
		}
		if errors > 0 {
			parts = append(parts, m.theme.errBold.Render(fmt.Sprintf("✗%d", errors)))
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
	for _, part := range parts {
		if lipgloss.Width(line)+2+lipgloss.Width(part) <= m.width {
			line += "  " + part
		}
	}
	var keptRight []string
	rightStr := ""
	for _, part := range right {
		cand := part
		if rightStr != "" {
			cand = rightStr + "  " + part
		}
		if lipgloss.Width(line)+2+lipgloss.Width(cand) <= m.width {
			keptRight = append(keptRight, part)
			rightStr = cand
		}
	}
	// If only FOLLOW fit (without the live status which carries a trailing space),
	// keep a 1-cell right margin when space permits.
	if len(keptRight) == 1 && !strings.HasSuffix(rightStr, " ") && lipgloss.Width(line)+2+lipgloss.Width(rightStr)+1 <= m.width {
		rightStr += " "
	}
	rightReserve := 0
	if rightStr != "" {
		rightReserve = 2 + lipgloss.Width(rightStr)
	}
	for _, part := range optional {
		if lipgloss.Width(line)+2+lipgloss.Width(part)+rightReserve <= m.width {
			line += "  " + part
		}
	}
	if rightStr != "" {
		return spread(line, rightStr, m.width), pillX0, pillX1
	}
	return ansi.Truncate(line, m.width, ""), pillX0, pillX1
}

func (m Model) renderFooter() string {
	th := m.theme
	if m.err != nil {
		return ansi.Truncate(th.errBold.Render(" error: "+m.err.Error()), m.width, "…")
	}
	hint := func(k, d string) string { return th.key.Render(k) + " " + th.keyDesc.Render(d) }
	var hints []string
	switch m.focus {
	case panelMain:
		hints = []string{hint("j/k", "scroll"), hint("[ ]", "tab"), hint("d", "diff")}
		if len(m.navBack) > 0 {
			hints = append([]string{hint("backspace", "back")}, hints...)
		}
		if len(m.docLinkItems) > 0 && !m.diffMode && !m.onProblemsTab() && !m.onHistoryTab() {
			hints = append([]string{hint("L", "links")}, hints...)
		}
		if m.tocKey != "" {
			hints = append([]string{hint("o", "contents"), hint("O", "toggle")}, hints...)
		}
		if m.docSelectable {
			hints = append([]string{hint("V", "select")}, hints...)
		}
		if m.onProblemsTab() {
			hints = []string{hint("enter", "open file"), hint("j/k", "select"), hint("[ ]", "tab")}
			if len(m.navBack) > 0 {
				hints = append(hints, hint("backspace", "back"))
			}
		}
		if m.onHistoryTab() {
			hints = []string{hint("enter", "open archive"), hint("j/k", "select"), hint("[ ]", "tab"), hint("H", "spec")}
			if len(m.navBack) > 0 {
				hints = append(hints, hint("backspace", "back"))
			}
		}
		if m.fromActivity && m.diffMode {
			if m.diffTotal {
				hints = append(hints, hint("D", "step"))
			} else {
				hints = append(hints, hint("D", "total"))
			}
		} else if !m.fromActivity {
			if label, ok := m.nextDiffBaseHint(); ok {
				hints = append(hints, hint("D", label))
			}
		}
		if m.canEdit && !m.onHistoryTab() {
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
		if m.diffMode {
			if label, ok := m.nextDiffBaseHint(); ok {
				hints = append(hints, hint("D", label))
			}
		}
		if m.tocKey != "" {
			hints = append(hints, hint("o", "contents"), hint("O", "toggle"))
		}
		if m.canEdit {
			hints = append(hints, hint("e", "edit"))
		}
		if m.focus == panelChanges {
			hints = append(hints, hint("s", "sort"))
		}
		if len(m.navBack) > 0 {
			hints = append(hints, hint("backspace", "back"))
		}
	}
	if m.tocFocused {
		hints = []string{hint("j/k", "move"), hint("enter", "open/toggle"), hint("O", "toggle"), hint("esc", "leave")}
	}
	if m.filterEditing {
		hints = []string{hint("enter", "keep"), hint("esc", "cancel")}
	} else if m.focus < numLists {
		prefix := []string{hint("/", "filter")}
		if m.filters[m.focus] != "" {
			prefix = append(prefix, hint("esc", "clear"))
		}
		prefix = append(prefix, hint("ctrl+f", "search"))
		hints = append(prefix, hints...)
	} else if !m.keySel.active && !m.tocFocused {
		if m.onProblemsTab() || m.onHistoryTab() {
			hints = append(hints, hint("ctrl+f", "search"))
		} else {
			hints = append([]string{hint("ctrl+f", "search")}, hints...)
		}
	}
	if !m.keySel.active && !m.tocFocused && (m.focus == panelSpecs || (m.focus == panelMain && !m.fromActivity && !m.onHistoryTab())) {
		t := m.target()
		if t.ok && t.panel == panelSpecs && t.spec.ID != spec.ConfigID && len(m.specHistory(t.spec.ID)) > 0 {
			label := "history"
			if m.onHistoryTab() {
				label = "spec"
			}
			if m.focus == panelMain && m.onProblemsTab() {
				hints = append(hints, hint("H", label))
			} else {
				hints = append([]string{hint("H", label)}, hints...)
			}
		}
	}
	if !m.keySel.active && !m.tocFocused && (m.focus == panelChanges || m.focus == panelSpecs || (m.focus == panelMain && !m.fromActivity && !m.onProblemsTab())) {
		t := m.target()
		if t.ok && (t.panel == panelChanges || t.panel == panelSpecs) && len(m.problemsFor(t))+len(m.conflictsByItem[t.key()]) > 0 {
			if m.focus == panelMain && m.onHistoryTab() {
				hints = append(hints, hint("p", "problems"))
			} else {
				hints = append([]string{hint("p", "problems")}, hints...)
			}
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

func (m Model) nextDiffBaseHint() (string, bool) {
	if _, _, ok := m.currentActivityVersion(); ok {
		return "", false
	}
	t := m.target()
	tb, ok := m.currentTab(t)
	if !ok {
		return "", false
	}
	bases := m.availableDiffBases(t, tb)
	if len(bases) <= 1 {
		return "", false
	}
	var next diffBase
	if !m.diffMode {
		next = bases[1]
	} else {
		eff := m.effectiveDiffBase(t, tb)
		idx := slices.Index(bases, eff)
		if idx < 0 {
			next = bases[0]
		} else {
			next = bases[(idx+1)%len(bases)]
		}
	}
	switch next {
	case diffBaseSpec:
		return "main spec", true
	case diffBaseBranch:
		return "base", true
	default:
		return "HEAD", true
	}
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

func fitModalHints(full, priority []string, anchor string, width int) string {
	if width <= 0 {
		return ""
	}
	if len(full) > 0 {
		line := "  " + strings.Join(full, "  ")
		if lipgloss.Width(line) <= width {
			return line
		}
	}
	anchorW := lipgloss.Width(anchor)
	if anchor != "" && anchorW > width {
		return ""
	}
	if anchor != "" && 2+anchorW > width {
		return anchor
	}
	var kept []string
	used := 2 + anchorW
	for _, h := range priority {
		if h == "" {
			continue
		}
		sep := 2
		if anchor == "" && len(kept) == 0 {
			sep = 0
		}
		cells := lipgloss.Width(h) + sep
		if used+cells <= width {
			kept = append(kept, h)
			used += cells
		}
	}
	if anchor != "" {
		kept = append(kept, anchor)
	}
	if len(kept) == 0 {
		return ""
	}
	return "  " + strings.Join(kept, "  ")
}
