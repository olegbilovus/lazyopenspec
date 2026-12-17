package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

func (m Model) render() string {
	if m.width <= 0 || m.height <= 0 {
		return ""
	}
	g := m.geometry()
	main := m.renderMain(g.main, g.detail())
	var body string
	if m.zoom {
		body = main
	} else if g.compactLists {
		body = m.renderCompactLists(g) + main
	} else {
		panels := make([]string, 0, numLists)
		for p := range panelID(numLists) {
			if r := g.panels[p]; r.h > 0 {
				panels = append(panels, m.renderPanel(p, r))
			}
		}
		side := lipgloss.JoinVertical(lipgloss.Left, panels...)
		if g.portrait {
			body = lipgloss.JoinVertical(lipgloss.Left, side, main)
		} else {
			body = lipgloss.JoinHorizontal(lipgloss.Top, side, main)
		}
	}
	switch {
	case m.showThemes:
		r := m.themeModalRect()
		body = overlayAt(body, m.renderThemesOverlay(r), g.body.w, g.body.h, r.x-g.body.x, r.y-g.body.y, r.w)
	case m.showSessions:
		r := m.sessionModalRect()
		body = overlayAt(body, m.renderSessionsOverlay(r), g.body.w, g.body.h, r.x-g.body.x, r.y-g.body.y, r.w)
	case m.showHelp:
		r := m.helpModalRect()
		body = overlayAt(body, m.renderHelpOverlay(r), g.body.w, g.body.h, r.x-g.body.x, r.y-g.body.y, r.w)
	}

	lines := strings.Split(m.renderHeader()+"\n"+body, "\n")
	if len(lines) > m.height-footerRows {
		lines = lines[:max(m.height-footerRows, 0)]
	}
	for len(lines) < m.height-footerRows {
		lines = append(lines, "")
	}
	lines = append(lines, m.renderFooter())
	for i, l := range lines {
		lines[i] = ansi.Truncate(l, m.width, "")
	}
	return strings.Join(lines, "\n")
}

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

func (m *Model) openHelpOverlay() {
	if m.showThemes {
		m.closeThemesOverlay(true)
	}
	m.closeSessionsOverlay()
	m.showHelp = true
	m.helpOffset = 0
	m.clampHelpOffset()
}

func (m *Model) closeHelpOverlay() {
	m.showHelp = false
}

func (m Model) helpModalWidth() int {
	g := m.geometry()
	mw := min(94, g.body.w)
	if g.body.w > 8 {
		mw = min(94, g.body.w-4)
	}
	return mw
}

func (m Model) helpLines() []string {
	th := m.theme
	innerW := max(m.helpModalWidth()-2, 1)
	rows := [][2]string{
		{"tab / shift+tab", "cycle panels"},
		{"1 2 3 4 / 0", "jump to Changes, Specs, Archive, Activity / main"},
		{"j k / up down", "move selection, or scroll when main is focused"},
		{"g G", "top / bottom"},
		{"enter / l", "focus main pane or jump from Activity"},
		{"enter (Problems)", "open the selected source file or deletion diff"},
		{"p", "open Problems for the selected change or spec"},
		{"esc / h", "back to list (esc also clears selection/errors)"},
		{"J K / ctrl+d ctrl+u", "scroll main pane by half a page"},
		{"[ ]", "previous / next file tab"},
		{"d", "toggle diff (git diff on Specs/Changes; version diff on Activity)"},
		{"D", "toggle step / total diff base in Activity"},
		{"e", "open the current file in $VISUAL / $EDITOR"},
		{"y", "copy selected text in main pane"},
		{"V / arrows", "start keyboard selection and move cursor"},
		{"space / y / esc", "anchor, copy, or cancel keyboard selection"},
		{"drag (main)", "select and auto-copy document text"},
		{"f", "follow mode: jump to whatever the agents touch next"},
		{"s", "sort changes by name / most recently edited"},
		{"z", "zoom main pane"},
		{"v", "toggle vertical stack (portrait) layout"},
		{"t", "open color theme picker (live preview)"},
		{"x", "open session switcher with full directory paths"},
		{"c", "clear activity log"},
		{"r", "force reload"},
		{"q", "quit"},
	}
	lines := make([]string, 0, len(rows)+5)
	lines = append(lines, "")
	for _, r := range rows {
		if innerW < 70 {
			lines = append(lines, "  "+th.key.Render(r[0]))
			for _, part := range strings.Split(ansi.Wordwrap(r[1], max(innerW-4, 1), ""), "\n") {
				lines = append(lines, "    "+th.keyDesc.Render(part))
			}
		} else {
			lines = append(lines, "  "+th.key.Render(fmt.Sprintf("%-22s", r[0]))+th.keyDesc.Render(r[1]))
		}
	}
	lines = append(lines, "")
	legend1 := "  " + th.muted.Render("Legend:   ") +
		th.freshSt.Render("●") + th.muted.Render(" edited <15s   ") +
		th.warmSt.Render("●") + th.muted.Render(" edited <2m   ") +
		th.modSt.Render("M") + th.muted.Render(" uncommitted   ") +
		th.addSt.Render("+") + th.muted.Render(" untracked")
	legend2 := "  " + th.muted.Render("Activity: ") +
		th.addSt.Render("+") + th.muted.Render(" created   ") +
		th.modSt.Render("~") + th.muted.Render(" edited   ") +
		th.title.Render("▸") + th.muted.Render(" progress   ") +
		th.renSt.Render("✓") + th.muted.Render(" archived   ") +
		th.remSt.Render("-") + th.muted.Render(" removed")
	legend3 := "  " + th.muted.Render("Changes:  ") +
		th.muted.Render("P D S T = proposal, design, spec deltas, tasks   ") +
		th.modSt.Render("ΔN") + th.muted.Render(" pending deltas")
	legend4 := "  " + th.muted.Render("Problems: ") +
		th.remSt.Render("✗ N") + th.muted.Render(" validation problems (click to open the Problems tab)   ") +
		th.remSt.Render("✗") + th.muted.Render(" error   ") +
		th.modSt.Render("!") + th.muted.Render(" warning")
	legend5 := "  " + th.remSt.Render("N conflicts / !N") + th.muted.Render(" overlapping changes (click to see both sources)")
	for _, leg := range []string{legend1, legend2, legend3, legend4, legend5} {
		if innerW > 4 && ansi.StringWidth(leg) > innerW {
			wrapped := strings.Split(ansi.Wordwrap(leg, innerW-2, ""), "\n")
			for i, wl := range wrapped {
				if i > 0 {
					wl = "  " + strings.TrimLeft(wl, " ")
				}
				lines = append(lines, wl)
			}
		} else {
			lines = append(lines, leg)
		}
	}
	return lines
}

func (m Model) helpModalRect() rect {
	g := m.geometry()
	mw := m.helpModalWidth()
	desired := len(m.helpLines()) + 4 // 2 borders + blank + hint footer
	maxH := g.body.h
	if g.body.h > 4 {
		maxH = g.body.h - 2
	}
	mh := min(desired, maxH)
	mx := g.body.x + max((g.body.w-mw)/2, 0)
	my := g.body.y + max((g.body.h-mh)/2, 0)
	return rect{x: mx, y: my, w: mw, h: mh}
}

func (m Model) helpVisibleHeight() int {
	r := m.helpModalRect()
	h := max(r.h-2, 0)
	return max(h-2, 1) // reserve blank + hint footer inside box
}

func (m *Model) clampHelpOffset() {
	total := len(m.helpLines())
	vis := m.helpVisibleHeight()
	m.helpOffset = clamp(m.helpOffset, 0, max(total-vis, 0))
}

func (m *Model) handleHelpKey(msg tea.KeyPressMsg) tea.Cmd {
	switch msg.String() {
	case "ctrl+c":
		return tea.Quit
	case "esc", "?", "q":
		m.closeHelpOverlay()
	case "j", "down":
		m.helpOffset++
		m.clampHelpOffset()
	case "k", "up":
		m.helpOffset--
		m.clampHelpOffset()
	case "g", "home":
		m.helpOffset = 0
	case "G", "end":
		m.helpOffset = 1 << 20
		m.clampHelpOffset()
	case "J", "ctrl+d", "pgdown":
		m.helpOffset += max(m.helpVisibleHeight()/2, 1)
		m.clampHelpOffset()
	case "K", "ctrl+u", "pgup":
		m.helpOffset -= max(m.helpVisibleHeight()/2, 1)
		m.clampHelpOffset()
	}
	return nil
}

func (m *Model) handleHelpWheel(delta int) {
	m.helpOffset += delta * scrollStep
	m.clampHelpOffset()
}

func (m *Model) handleHelpClick(mouse tea.Mouse) {
	if !m.helpModalRect().contains(mouse.X, mouse.Y) {
		m.closeHelpOverlay()
	}
}

func (m Model) renderHelpOverlay(r rect) string {
	th := m.theme
	h := max(r.h-2, 0)
	lines := m.helpLines()
	vis := m.helpVisibleHeight()
	off := clamp(m.helpOffset, 0, max(len(lines)-vis, 0))
	end := min(len(lines), off+vis)

	rows := append([]string(nil), lines[off:end]...)
	for len(rows) < vis {
		rows = append(rows, "")
	}
	hint := func(k, d string) string { return th.key.Render(k) + " " + th.keyDesc.Render(d) }
	hints := []string{hint("j/k", "scroll"), hint("esc/?/q", "close")}
	rows = append(rows, "", "  "+strings.Join(hints, "  "))
	if len(rows) > h {
		rows = rows[:h]
	}

	footer := ""
	if len(lines) > vis {
		footer = th.muted.Render(fmt.Sprintf("%d-%d of %d", off+1, end, len(lines)))
	}
	return box(th, th.title.Render("Keys"), footer, strings.Join(rows, "\n"), r.w, r.h, true)
}

func (m Model) renderPanel(p panelID, r rect) string {
	th := m.theme
	focused := m.focus == p
	n := m.count(p)
	title := fmt.Sprintf("[%d] %s", p+1, panelTitles[p])
	if p == panelChanges && m.sortRecent {
		title += " (recent)"
	}
	if focused {
		title = th.title.Render(title)
	} else {
		title = th.muted.Render(title)
	}
	footer := ""
	if n > 0 {
		footer = th.muted.Render(fmt.Sprintf("%d of %d", m.cursors[p]+1, n))
	}

	rows := m.listRows(p, r.w-2, r.h-2)
	return box(th, title, footer, strings.Join(rows, "\n"), r.w, r.h, focused)
}

func (m Model) renderCompactLists(g geometry) string {
	if g.sections[0].h == 0 {
		return ""
	}
	var out strings.Builder
	active := g.activeList
	for p, r := range g.sections {
		label := fmt.Sprintf("[%d] %s", p+1, panelTitles[p])
		if r.w < lipgloss.Width(label) {
			label = fmt.Sprintf("%d %s", p+1, panelTitles[p])
		}
		style := m.theme.muted
		if panelID(p) == active {
			style = m.theme.title
		}
		out.WriteString(fit(style.Render(label), r.w))
	}
	out.WriteByte('\n')
	r := g.panels[active]
	rows := m.listRows(active, r.w, r.h)
	for i := range r.h {
		if i < len(rows) {
			out.WriteString(fit(rows[i], r.w))
		}
		out.WriteByte('\n')
	}
	return out.String()
}

func (m Model) listRows(p panelID, w, h int) []string {
	n := m.count(p)
	var rows []string
	if n == 0 {
		rows = append(rows, " "+m.theme.subtle.Render(emptyText(p, m.viewSnapshot())))
	}
	for i := m.offsets[p]; i < min(n, m.offsets[p]+h); i++ {
		sel := i == m.cursors[p]
		active := sel && (m.focus == p || (m.focus == panelMain &&
			((m.fromActivity && p == panelActivity) || (!m.fromActivity && p == m.lastList))))
		rows = append(rows, m.renderRow(p, i, w, sel, active))
	}
	return rows
}

func emptyText(p panelID, snap *spec.Snapshot) string {
	if snap == nil {
		return "loading…"
	}
	switch p {
	case panelChanges:
		return "no active changes"
	case panelSpecs:
		return "no specs yet"
	case panelArchive:
		return "nothing archived"
	default:
		return "watching for edits…"
	}
}

// painter renders styled cells, adding the selection background when the row
// is selected so inner style resets don't punch holes in the highlight.
type painter struct {
	bg  bool
	th  theme
	w   int
	out strings.Builder
}

func (p *painter) put(st lipgloss.Style, s string) {
	if p.bg {
		st = st.Background(p.th.selBg)
	}
	p.out.WriteString(st.Render(s))
}

func (p *painter) String() string {
	s := ansi.Truncate(p.out.String(), p.w, "…")
	if pad := p.w - lipgloss.Width(s); pad > 0 {
		st := lipgloss.NewStyle()
		if p.bg {
			st = st.Background(p.th.selBg)
		}
		s += st.Render(strings.Repeat(" ", pad))
	}
	return s
}

func (m Model) renderRow(p panelID, i, w int, sel, active bool) string {
	th := m.theme
	pt := &painter{bg: sel, th: th, w: w}
	nameSt := lipgloss.NewStyle().Foreground(th.text)
	if active {
		nameSt = nameSt.Bold(true).Foreground(th.accent)
	}
	cursor := " "
	if active {
		cursor = "▌"
	}
	pt.put(lipgloss.NewStyle().Foreground(th.accent), cursor)

	switch p {
	case panelChanges, panelArchive:
		var c spec.Change
		if p == panelChanges {
			c = m.changes()[i]
		} else {
			c = m.snap.Archive[i]
		}
		label, used := m.nativeID(c.ID), 3
		if p == panelArchive {
			label = c.Name
			if c.ArchivedOn != "" {
				pt.put(th.muted, c.ArchivedOn[5:]+" ")
				used += 6
			}
		}
		pt.put(m.freshStyle(c.ModTime), m.freshDot(c.ModTime))
		if origin := m.fileSession(c.Dir).branchLabel(); p == panelChanges && m.repositoryView != nil && origin != "" {
			label += " [" + origin + "]"
		}
		right := m.changeListRight(p, c, w)
		right = m.withConflictMarker(right, targetKey(p, c.ID), w)
		mark := m.fileSession(c.Dir).dirtyDirs[c.Dir]
		markStyle := m.theme.modSt
		if mark == "+" {
			markStyle = m.theme.addSt
		}
		putLabeled(pt, w, used, label, nameSt, mark, markStyle, right)

	case panelSpecs:
		snapshot := m.viewSnapshot()
		s := snapshot.Specs[i]
		pt.put(m.freshStyle(s.ModTime), m.freshDot(s.ModTime))
		right := m.problemSegments(snapshot.ProblemsFor(spec.SubjectSpec, s.ID))
		if pending := len(m.pendingDeltas(s.ID)); pending > 0 {
			right = append(right, segment{th.modSt, fmt.Sprintf("Δ%d ", pending)})
		}
		right = append(right, segment{th.muted, fmt.Sprintf("%3d req", s.Requirements)})
		right = m.withConflictMarker(right, targetKey(p, s.ID), w)
		label := m.nativeID(s.ID)
		if origin := m.fileSession(s.Path).branchLabel(); m.repositoryView != nil && origin != "" {
			label += " [" + origin + "]"
		}
		putLabeled(pt, w, 3, label, nameSt, m.fileMark(s.Path), th.modSt, right)

	case panelActivity:
		row, ok := m.activityRowAt(i)
		if !ok {
			return pt.String()
		}
		entry := m.activity[row.entryIdx]
		if row.versionIdx >= 0 {
			ver := entry.versions[row.versionIdx]
			ts := th.muted
			if m.renderBefore(ver.time.Add(freshWindow)) {
				ts = th.freshSt
			}
			pt.put(th.subtle, "  ↳ ")
			verLabel := fmt.Sprintf("v%-2d", ver.num)
			verSt := th.title
			if !active {
				verSt = th.renSt
			}
			pt.put(verSt, verLabel+" ")
			pt.put(ts, ver.time.Format("15:04:05")+" ")
			detail := ver.detail
			if row.versionIdx == len(entry.versions)-1 {
				if detail != "" {
					detail += " · latest"
				} else {
					detail = "latest"
				}
			}
			pt.put(th.muted, detail)
			break
		}
		e := entry.event
		ts := th.muted
		if m.renderBefore(e.Time.Add(freshWindow)) {
			ts = th.freshSt
		}
		pt.put(ts, e.Time.Format("15:04:05")+" ")
		icon, st := eventIcon(th, e.Kind)
		pt.put(st, icon+" ")
		idW := clamp(w/3, 8, 24)
		id := e.ID
		if e.Item == spec.ItemArchive {
			id = spec.ArchiveName(id)
		}
		pt.put(nameSt, fmt.Sprintf("%-*s", idW, ansi.Truncate(id, idW, "…"))+" ")
		detail := e.Detail
		if n := len(entry.versions); n > 0 {
			arrow := "▸"
			if entry.key == m.expandedActivity {
				arrow = "▾"
			}
			badge := fmt.Sprintf(" (%d) %s", n, arrow)
			detailW := max(w-1-9-2-idW-1-lipgloss.Width(badge), 0)
			pt.put(th.muted, ansi.Truncate(detail, detailW, "…"))
			pt.put(th.renSt, badge)
		} else {
			pt.put(th.muted, detail)
		}
	}
	return pt.String()
}

// putLabeled writes a left-aligned label and right-aligned segments, with an
// optional git mark just before the segments. used is the width already
// written on the row.
func putLabeled(pt *painter, w, used int, label string, nameSt lipgloss.Style, mark string, markSt lipgloss.Style, right segments) {
	if mark != "" {
		mark += " "
	}
	rightW := right.Width() + lipgloss.Width(mark)
	label = ansi.Truncate(label, max(w-used-rightW-1, 1), "…")
	pt.put(nameSt, label)
	pt.put(lipgloss.NewStyle(), strings.Repeat(" ", max(w-used-lipgloss.Width(label)-rightW, 1)))
	if mark != "" {
		pt.put(markSt, mark)
	}
	for _, seg := range right {
		pt.put(seg.st, seg.s)
	}
}

type segment struct {
	st lipgloss.Style
	s  string
}

// changeRowRight is the "PDST ▰▰▱ 3/5" block on a change row.
func (m Model) changeRowRight(c spec.Change, w int) segments {
	th := m.theme
	var segs segments
	for _, k := range []struct {
		kind   spec.ArtifactKind
		letter string
	}{{spec.KindProposal, "P"}, {spec.KindDesign, "D"}, {spec.KindDelta, "S"}, {spec.KindTasks, "T"}} {
		st := th.subtle
		if c.Has(k.kind) {
			st = th.title
		}
		segs = append(segs, segment{st, k.letter})
	}
	if w >= 36 {
		segs = append(segs, segment{lipgloss.NewStyle(), " "})
		bar := 5
		filled := 0
		if c.Tasks.Total > 0 {
			filled = c.Tasks.Done * bar / c.Tasks.Total
		}
		fill := th.title
		if c.Tasks.Complete() {
			fill = th.addSt
		}
		segs = append(segs, segment{fill, strings.Repeat("▰", filled)}, segment{th.subtle, strings.Repeat("▱", bar-filled)})
	}
	count := ""
	if c.Tasks.Total > 0 {
		count = fmt.Sprintf("%d/%d", c.Tasks.Done, c.Tasks.Total)
	}
	st := th.muted
	if c.Tasks.Complete() {
		st = th.addSt
	}
	segs = append(segs, segment{st, fmt.Sprintf(" %5s", count)})
	return segs
}

type segments []segment

func (s segments) Width() int {
	n := 0
	for _, seg := range s {
		n += lipgloss.Width(seg.s)
	}
	return n
}

func eventIcon(th theme, k spec.EventKind) (string, lipgloss.Style) {
	switch k {
	case spec.EventCreated:
		return "+", th.addSt
	case spec.EventProgress:
		return "▸", th.title
	case spec.EventArchived:
		return "✓", th.renSt
	case spec.EventRemoved:
		return "-", th.remSt
	default:
		return "~", th.modSt
	}
}

func (m Model) freshDot(t time.Time) string {
	if m.renderBefore(t.Add(warmWindow)) {
		return "● "
	}
	return "  "
}

func (m Model) freshStyle(t time.Time) lipgloss.Style {
	if m.renderBefore(t.Add(freshWindow)) {
		return m.theme.freshSt
	}
	return m.theme.warmSt
}

func (m Model) fileMark(path string) string {
	switch code, ok := m.fileSession(path).git.Dirty[path]; {
	case !ok:
		return ""
	case code == "??":
		return "+"
	default:
		return "M"
	}
}

// spread places left and right on one line of width w.
func spread(left, right string, w int) string {
	gap := w - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		return ansi.Truncate(left, max(w-lipgloss.Width(right)-1, 0), "…") + " " + right
	}
	return left + strings.Repeat(" ", gap) + right
}

func (m Model) renderBefore(t time.Time) bool {
	if !m.now.Before(t) {
		return false
	}
	if timing := m.frameTiming; timing != nil && (timing.next.IsZero() || t.Before(timing.next)) {
		timing.next = t
	}
	return true
}

func (m Model) ageLabel(t time.Time) string {
	if t.IsZero() {
		return "never"
	}
	d := m.now.Sub(t)
	switch {
	case d < 2*time.Second:
		m.renderBefore(t.Add(2 * time.Second))
		return "just now"
	case d < time.Minute:
		m.renderBefore(t.Add(d.Truncate(time.Second) + time.Second))
		return fmt.Sprintf("%ds ago", d/time.Second)
	case d < time.Hour:
		m.renderBefore(t.Add(d.Truncate(time.Minute) + time.Minute))
		return fmt.Sprintf("%dm ago", d/time.Minute)
	case d < 48*time.Hour:
		m.renderBefore(t.Add(d.Truncate(time.Hour) + time.Hour))
		return fmt.Sprintf("%dh ago", d/time.Hour)
	default:
		return t.Format("2006-01-02")
	}
}

func tildePath(p string) string {
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		if rel, err := filepath.Rel(home, p); err == nil && !strings.HasPrefix(rel, "..") {
			return filepath.Join("~", rel)
		}
	}
	return p
}
