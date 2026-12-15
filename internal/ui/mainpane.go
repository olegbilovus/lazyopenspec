package ui

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/glamour/v2"
	"charm.land/lipgloss/v2"

	"github.com/olegbilovus/lazyopenspec/internal/diffx"
	"github.com/olegbilovus/lazyopenspec/internal/gitx"
	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

// target is the item shown in the main pane.
type target struct {
	panel  panelID
	change spec.Change
	spec   spec.Spec
	ok     bool
}

func (t target) key() string {
	switch t.panel {
	case panelSpecs:
		return targetKey(t.panel, t.spec.ID)
	default:
		return targetKey(t.panel, t.change.ID)
	}
}

func targetKey(p panelID, id string) string { return fmt.Sprintf("%d:%s", p, id) }

// tab is one file viewable for a target.
type tab struct {
	key     string
	label   string
	path    string
	mod     time.Time
	content string

	problems bool
	deletion bool
	diffPath string
}

func (m Model) target() target {
	snapshot := m.viewSnapshot()
	if snapshot == nil {
		return target{}
	}
	p := m.lastList
	i := m.cursors[p]
	switch p {
	case panelChanges:
		if cs := m.changes(); i < len(cs) {
			return target{panel: p, change: cs[i], ok: true}
		}
	case panelSpecs:
		if i < len(snapshot.Specs) {
			return target{panel: p, spec: snapshot.Specs[i], ok: true}
		}
	case panelArchive:
		if i < len(snapshot.Archive) {
			return target{panel: p, change: snapshot.Archive[i], ok: true}
		}
	}
	return target{}
}

// pendingDeltas lists active-change delta artifacts that target a spec.
func (m Model) pendingDeltas(specID string) []tab {
	snapshot := m.viewSnapshot()
	if snapshot == nil {
		return nil
	}
	var tabs []tab
	capability := m.nativeID(specID)
	for _, c := range snapshot.Changes {
		for _, a := range c.Artifacts {
			if a.Kind == spec.KindDelta && a.Capability() == capability {
				label := "Δ " + m.nativeID(c.ID)
				if m.repositoryView != nil {
					label += " [" + m.fileSession(a.Path).branchLabel() + "]"
				}
				tabs = append(tabs, tab{
					key: "Δ " + c.ID, label: label,
					path: a.Path, mod: a.ModTime, content: a.Content,
				})
			}
		}
	}
	return tabs
}

func (m Model) tabsFor(t target) []tab {
	if !t.ok {
		return nil
	}
	var tabs []tab
	if t.panel == panelSpecs {
		tabs = append([]tab{{key: "spec.md", label: "spec.md", path: t.spec.Path, mod: t.spec.ModTime, content: t.spec.Content}},
			m.pendingDeltas(t.spec.ID)...)
	} else {
		tabs = make([]tab, 0, len(t.change.Artifacts)+1)
		for _, a := range t.change.Artifacts {
			tabs = append(tabs, tab{key: a.Rel, label: a.Label(), path: a.Path, mod: a.ModTime, content: a.Content})
		}
	}
	if t.key() == m.conflictTabFor {
		tabs = append(tabs, m.conflictTab)
	}
	if ps, cs := m.problemsFor(t), m.conflictsByItem[t.key()]; len(ps)+len(cs) > 0 {
		tabs = append(tabs, m.problemsTab(ps, cs))
	}
	return tabs
}

func (m Model) currentTab(t target) (tab, bool) {
	tabs := m.tabsFor(t)
	if len(tabs) == 0 {
		return tab{}, false
	}
	want := m.tabs[t.key()]
	for _, tb := range tabs {
		if tb.key == want {
			return tb, true
		}
	}
	return tabs[0], true
}

func (m *Model) cycleTab(delta int) {
	t := m.target()
	tabs := m.tabsFor(t)
	if len(tabs) == 0 {
		return
	}
	cur, _ := m.currentTab(t)
	i := 0
	for j, tb := range tabs {
		if tb.key == cur.key {
			i = j
		}
	}
	i = (i + delta + len(tabs)) % len(tabs)
	m.tabs[t.key()] = tabs[i].key
}

const mainChromeRows = 5 // 3 header rows, tab bar, rule

func (m Model) mainInner() (w, h int) {
	g := m.geometry()
	return max(g.main.w-2, 0), max(g.main.h-2, 0)
}

// syncMain refreshes the viewport when the visible content's identity
// changes. Scroll position is kept per target/tab so live edits to the file
// being read don't yank the view back to the top.
func (m *Model) syncMain() tea.Cmd {
	viewport := m.mainViewportRect()
	w, vpH := viewport.w, viewport.h

	if entry, verIdx, ok := m.currentActivityVersion(); ok {
		return m.syncMainActivity(entry, verIdx, w, vpH)
	}

	t := m.target()
	tb, hasTab := m.currentTab(t)
	dirty := m.fileSession(tb.path).git.Dirty[tb.path]

	viewKey := fmt.Sprintf("%s|%s|%t", t.key(), tb.key, m.diffMode)
	state := "loading"
	snapshot := m.viewSnapshot()
	if snapshot != nil {
		state = fmt.Sprint(snapshot.Exists)
	}
	contentKey := fmt.Sprintf("%s|%d|%s|%dx%d|%s|%t|%s|%d", viewKey, tb.mod.UnixNano(), dirty, w, vpH, m.theme.name, m.theme.isDark, state, m.problemCursor)
	if contentKey == m.mainKey && tb.content == m.rawContent && m.vp.Width() == w && m.vp.Height() == vpH {
		return nil
	}
	if m.viewKey != "" {
		m.scroll[m.viewKey] = m.vp.YOffset()
	}
	m.mainKey, m.viewKey, m.rawContent = contentKey, viewKey, tb.content
	m.sel = selection{}

	m.vp.SetWidth(w)
	m.vp.SetHeight(vpH)

	var content string
	var rows []rowMeta
	var selectable bool
	var cmd tea.Cmd
	switch {
	case snapshot != nil && !snapshot.Exists:
		content = m.theme.muted.Render(fmt.Sprintf(
			"\n  No %s/ directory in %s yet.\n  Waiting for one to appear (run `openspec init`).",
			spec.DirName, m.root))
	case !t.ok:
		content = m.theme.muted.Render("\n  Nothing selected.")
	case !hasTab:
		content = m.theme.muted.Render("\n  No artifacts yet. Waiting for proposal.md…")
	case tb.problems:
		content = m.renderProblems(t, m.problemsFor(t), w)
	case tb.deletion:
		path := tb.diffPath
		u := diffx.Unified(path, "/dev/null", tb.content, "", 3)
		content, rows = m.colorDiff(u, path, "shared ancestor", w)
		selectable = true
	case m.diffMode:
		content, rows, selectable, cmd = m.diffContent(tb, dirty, w)
	default:
		content = m.renderer.render(tb.path, tb.mod, tb.content, w, m.theme.glamourStyle())
		selectable = true
	}
	m.docSelectable = selectable
	m.docLines = strings.Split(content, "\n")
	m.docRows = rows
	m.vp.SetContent(content)
	m.vp.SetYOffset(m.scroll[viewKey])
	return cmd
}

func (m *Model) syncMainActivity(entry activityEntry, verIdx, w, vpH int) tea.Cmd {
	ver := entry.versions[verIdx]
	oldText, newText, badge, baseStamp := m.activityDiffTexts(entry, verIdx)

	viewKey := fmt.Sprintf("act:%s|v%d|%t|%t", entry.key, ver.num, m.diffMode, m.diffTotal)
	contentKey := fmt.Sprintf("%s|%d|%d|%s|%dx%d|%s|%t", viewKey, ver.time.UnixNano(), len(ver.content), baseStamp, w, vpH, m.theme.name, m.theme.isDark)
	if contentKey == m.mainKey && ver.content == m.rawContent && m.vp.Width() == w && m.vp.Height() == vpH {
		return nil
	}
	if m.viewKey != "" {
		m.scroll[m.viewKey] = m.vp.YOffset()
	}
	m.mainKey, m.viewKey, m.rawContent = contentKey, viewKey, ver.content
	m.sel = selection{}

	m.vp.SetWidth(w)
	m.vp.SetHeight(vpH)

	var content string
	var rows []rowMeta
	var selectable bool
	if m.diffMode {
		headerPath := entry.event.Rel
		if headerPath == "" {
			headerPath = entry.event.ID
		}
		u := diffx.Unified("before", headerPath, oldText, newText, 3)
		if u == "" {
			content = m.theme.muted.Render(fmt.Sprintf("\n  No differences (%s).", badge))
		} else {
			content, rows = renderGitLabDiff(diffx.Parse(u), headerPath, badge, w, m.theme)
			selectable = true
		}
	} else {
		cachePath := fmt.Sprintf("act:%s:v%d", entry.key, ver.num)
		content = m.renderer.render(cachePath, ver.time, ver.content, w, m.theme.glamourStyle())
		selectable = true
	}
	m.docSelectable = selectable
	m.docLines = strings.Split(content, "\n")
	m.docRows = rows
	m.vp.SetContent(content)
	m.vp.SetYOffset(m.scroll[viewKey])
	return nil
}

// activityDiffTexts returns the old/new texts, badge label, and cache stamp
// for diffing version verIdx of an Activity file entry. In Step mode
// (diffTotal=false), vK (K>1) diffs v(K-1) -> vK and v1 projects delta specs
// onto existing main specs. In Total mode (diffTotal=true), delta specs always
// project vK onto the existing main spec, while regular files diff versions[0]
// (oldest retained, normally v1) -> vK.
func (m Model) activityDiffTexts(entry activityEntry, verIdx int) (oldText, newText, badge, stamp string) {
	ver := entry.versions[verIdx]
	trySpecProjection := func() (string, string, string, string, bool) {
		if capID, isDelta := deltaCapability(entry.event.Rel); isDelta && m.snap != nil {
			if sp, found := m.snap.FindSpec(capID); found {
				if projected, ok := spec.ApplyDelta(sp.Content, ver.content); ok {
					return sp.Content, projected,
						fmt.Sprintf("vs specs/%s/spec.md", capID),
						fmt.Sprintf("spec:%s:%d:%d", capID, sp.ModTime.UnixNano(), len(sp.Content)),
						true
				}
			}
		}
		return "", "", "", "", false
	}

	if m.diffTotal {
		if oldT, newT, b, st, ok := trySpecProjection(); ok {
			return oldT, newT, b, st
		}
		if verIdx > 0 {
			base := entry.versions[0]
			return base.content, ver.content,
				fmt.Sprintf("total: v%d → v%d", base.num, ver.num),
				fmt.Sprintf("total:v%d:%d", base.num, len(base.content))
		}
		return "", ver.content, fmt.Sprintf("initial v%d", ver.num), "empty"
	}

	if verIdx > 0 {
		prev := entry.versions[verIdx-1]
		return prev.content, ver.content, fmt.Sprintf("v%d → v%d", prev.num, ver.num), fmt.Sprintf("v%d:%d", prev.num, len(prev.content))
	}
	if oldT, newT, b, st, ok := trySpecProjection(); ok {
		return oldT, newT, b, st
	}
	return "", ver.content, fmt.Sprintf("initial v%d", ver.num), "empty"
}

// diffContent returns the rendered git diff for tb, the per-line selection
// metadata for it (nil unless the GitLab-style renderer produced the text),
// whether the content is selectable, and any command needed to load the diff.
func (m *Model) diffContent(tb tab, dirty string, width int) (string, []rowMeta, bool, tea.Cmd) {
	owner := m.fileSession(tb.path)
	if !owner.git.IsRepo {
		return m.theme.muted.Render("\n  Not a git repository; diff unavailable."), nil, false, nil
	}
	if dirty == "" {
		return m.theme.muted.Render("\n  No uncommitted changes to " + m.relPath(tb.path) + "."), nil, false, nil
	}
	key := fmt.Sprintf("%s|%d|%s", tb.path, tb.mod.UnixNano(), dirty)
	prev, havePrev := owner.diffs[tb.path]
	var cmd tea.Cmd
	if (!havePrev || prev.key != key) && !owner.diffReq[key] {
		owner.diffReq[key] = true
		sid := owner.id
		root, path := owner.root, tb.path
		untracked := dirty == "??"
		cmd = func() tea.Msg {
			text, err := gitx.Diff(root, path, untracked)
			return diffMsg{sessionID: sid, path: path, key: key, text: text, err: err}
		}
	}
	switch {
	case !havePrev:
		// Nothing to show yet. A stale diff for the same file is better than a
		// placeholder: it keeps the scroll position while the new one loads.
		return m.theme.muted.Render("\n  Loading diff…"), nil, false, cmd
	case prev.err != nil:
		return m.theme.remSt.Render("\n  git diff failed: " + prev.err.Error()), nil, false, cmd
	default:
		content, rows := m.colorDiff(prev.text, m.relPath(tb.path), "HEAD", width)
		return content, rows, true, cmd
	}
}

// colorDiff renders a raw unified diff. When it parses into hunks it uses the
// GitLab-style renderer and returns its selection metadata; otherwise it prints
// the raw lines (no gutter, so no metadata is needed).
func (m Model) colorDiff(diff, headerPath, sourceBadge string, width int) (string, []rowMeta) {
	parsed := diffx.Parse(diff)
	if len(parsed.Hunks) > 0 {
		return renderGitLabDiff(parsed, headerPath, sourceBadge, width, m.theme)
	}
	t := m.theme
	var sb strings.Builder
	for line := range strings.SplitSeq(strings.TrimRight(diff, "\n"), "\n") {
		switch {
		case strings.HasPrefix(line, "+++"), strings.HasPrefix(line, "---"),
			strings.HasPrefix(line, "diff "), strings.HasPrefix(line, "index "),
			strings.HasPrefix(line, "new file"), strings.HasPrefix(line, "deleted file"):
			line = t.muted.Render(line)
		case strings.HasPrefix(line, "@@"):
			line = t.diffHunk.Render(line)
		case strings.HasPrefix(line, "+"):
			line = t.diffAdd.Render(line)
		case strings.HasPrefix(line, "-"):
			line = t.diffDel.Render(line)
		}
		sb.WriteString(" ")
		sb.WriteString(line)
		sb.WriteString("\n")
	}
	return sb.String(), nil
}

func (m Model) relPath(path string) string {
	if rel, err := filepath.Rel(m.fileSession(path).root, path); err == nil {
		return rel
	}
	return path
}

// renderMain draws the main pane: item header, tab bar, and viewport.
func (m Model) renderMain(r rect, layout detailLayout) string {
	w := layout.viewport.w
	t := m.target()
	focused := m.focus == panelMain

	var title string
	var header []string
	switch {
	case !t.ok:
		title = "lazyopenspec"
		header = []string{"", "", ""}
	case t.panel == panelSpecs:
		title = "Spec " + m.theme.bold.Render(m.nativeID(t.spec.ID))
	case t.change.Archived:
		title = "Archived " + m.theme.bold.Render(t.change.Name)
	default:
		title = "Change " + m.theme.bold.Render(t.change.ID)
	}
	if layout.compact {
		header = header[:0]
		if layout.metadataRow >= 0 {
			line, _ := m.compactDetailMetadata(t, w)
			header = append(header, line)
		}
		if layout.tabRow >= 0 {
			header = append(header, m.tabBar(t, w))
		}
	} else {
		switch {
		case t.ok && t.panel == panelSpecs:
			header = m.specHeader(t.spec, w)
		case t.ok:
			header = m.changeHeader(t.change, w)
		}
		header = append(header, m.tabBar(t, w), m.theme.subtle.Render(strings.Repeat("─", w)))
	}
	body := strings.Join(append(header, m.vp.View()), "\n")

	footer := ""
	if m.vp.TotalLineCount() > m.vp.Height() {
		footer = m.theme.muted.Render(fmt.Sprintf("%3.f%%", m.vp.ScrollPercent()*100))
	}
	return box(m.theme, title, footer, body, r.w, r.h, focused)
}

// headerHit is a clickable display-column range relative to the inner pane.
type headerHit struct {
	x0, x1          int
	tabKey          string // direct tab key to select
	delta           int    // -1 / +1 for overflow arrows ‹ / ›
	cycleSpec       bool   // true for '✓ specs' chip: open first or cycle next delta tab
	toggleDiffTotal bool   // true for right-aligned '[diff: ...]' badge in Activity diff mode
}

func (m Model) compactDetailMetadata(t target, w int) (string, []headerHit) {
	if !t.ok {
		return "", nil
	}
	conflict, hits := m.conflictChip(t.key(), w)
	line := " " + conflict
	if ps := m.problemsFor(t); len(ps) > 0 {
		chip := m.problemChip(ps)
		x0 := lipgloss.Width(line)
		if x0 < w {
			hits = append(hits, headerHit{x0: x0, x1: min(x0+lipgloss.Width(chip), w), tabKey: problemsTabKey})
			line += chip
		}
	}
	return line, hits
}

func (m Model) changeHeaderRow3(c spec.Change, w int) (string, []headerHit) {
	th := m.theme
	chip := func(label string, ok bool) string {
		if ok {
			return th.addSt.Render("✓ " + label)
		}
		return th.subtle.Render("○ " + label)
	}
	type chipDef struct {
		label     string
		ok        bool
		tabKey    string
		cycleSpec bool
	}
	defs := []chipDef{
		{"proposal", c.Has(spec.KindProposal), "proposal.md", false},
		{"design", c.Has(spec.KindDesign), "design.md", false},
		{"specs", c.Has(spec.KindDelta), "", true},
		{"tasks", c.Has(spec.KindTasks), "tasks.md", false},
	}

	prefix, hits := m.conflictChip(targetKey(panelChanges, c.ID), w)
	var parts []string
	col := 1 + lipgloss.Width(prefix)
	for i, d := range defs {
		rendered := chip(d.label, d.ok)
		pw := lipgloss.Width(rendered)
		if d.ok && col < w {
			hits = append(hits, headerHit{
				x0:        col,
				x1:        min(col+pw, w),
				tabKey:    d.tabKey,
				cycleSpec: d.cycleSpec,
			})
		}
		parts = append(parts, rendered)
		col += pw
		if i < len(defs)-1 {
			col += 2 // "  " separator
		}
	}
	if c.Tasks.Total > 0 {
		parts = append(parts, m.progressBar(c.Tasks, 12)+" "+m.taskCount(c.Tasks))
	}
	if d := c.Deltas; d.Total() > 0 {
		parts = append(parts, m.deltaSummary(d))
	}
	if ps := m.problemsFor(target{panel: panelChanges, change: c, ok: !c.Archived}); len(ps) > 0 {
		chip := m.problemChip(ps)
		for _, p := range parts[len(defs):] {
			col += 2 + lipgloss.Width(p)
		}
		col += 2
		if col < w {
			hits = append(hits, headerHit{x0: col, x1: min(col+lipgloss.Width(chip), w), tabKey: problemsTabKey})
		}
		parts = append(parts, chip)
	}
	return " " + prefix + strings.Join(parts, "  "), hits
}

func (m Model) changeHeader(c spec.Change, w int) []string {
	th := m.theme
	right := ""
	if c.Archived {
		right = "archived " + c.ArchivedOn
	} else {
		right = "edited " + ago(m.now, c.ModTime)
	}
	if c.Schema != "" {
		right = c.Schema + "  " + right
	}
	line1 := spread(" "+th.bold.Render(c.Name), th.muted.Render(right)+" ", w)

	summary := c.Summary
	switch {
	case summary != "":
	case c.Has(spec.KindProposal):
		summary = "(proposal is empty so far)"
	default:
		summary = "(no proposal yet)"
	}
	line2 := " " + th.muted.Render(summary)
	if origin := m.originLabel(c.ID, w-1); origin != "" {
		line2 = " " + th.muted.Render(origin+"  "+summary)
	}
	line3, _ := m.changeHeaderRow3(c, w)
	return []string{line1, line2, line3}
}

func (m Model) specHeaderRow3(s spec.Spec, w int) (string, []headerHit) {
	th := m.theme
	stats := fmt.Sprintf("%d requirements  %d scenarios", s.Requirements, s.Scenarios)
	prefix, hits := m.conflictChip(targetKey(panelSpecs, s.ID), w)
	line3 := " " + prefix + th.muted.Render(stats)
	if pending := m.pendingDeltas(s.ID); len(pending) > 0 {
		prefix := "  " + th.modSt.Render("Δ pending: ")
		col := lipgloss.Width(line3) + lipgloss.Width(prefix)
		var sb strings.Builder
		sb.WriteString(line3)
		sb.WriteString(prefix)
		for i, p := range pending {
			if i > 0 {
				sep := th.modSt.Render(", ")
				sb.WriteString(sep)
				col += lipgloss.Width(sep)
			}
			id := strings.TrimPrefix(p.label, "Δ ")
			rendered := th.modSt.Render(id)
			pw := lipgloss.Width(rendered)
			if col < w {
				hits = append(hits, headerHit{
					x0:     col,
					x1:     min(col+pw, w),
					tabKey: p.key,
				})
			}
			sb.WriteString(rendered)
			col += pw
		}
		line3 = sb.String()
	}
	if ps := m.problemsFor(target{panel: panelSpecs, spec: s, ok: true}); len(ps) > 0 {
		chip := m.problemChip(ps)
		col := lipgloss.Width(line3) + 2
		if col < w {
			hits = append(hits, headerHit{x0: col, x1: min(col+lipgloss.Width(chip), w), tabKey: problemsTabKey})
		}
		line3 += "  " + chip
	}
	return line3, hits
}

func (m Model) specHeader(s spec.Spec, w int) []string {
	th := m.theme
	title := s.Title
	if title == "" {
		title = m.nativeID(s.ID)
	}
	line1 := spread(" "+th.bold.Render(title), th.muted.Render("edited "+ago(m.now, s.ModTime))+" ", w)
	purpose := s.Purpose
	if purpose == "" {
		purpose = "(no purpose)"
	}
	line2 := " " + th.muted.Render(purpose)
	if origin := m.originLabel(s.ID, w-1); origin != "" {
		line2 = " " + th.muted.Render(origin+"  "+purpose)
	}
	line3, _ := m.specHeaderRow3(s, w)
	return []string{line1, line2, line3}
}

func (m Model) tabBarLayout(t target, w int) (string, []headerHit) {
	th := m.theme
	tabs := m.tabsFor(t)
	cur, _ := m.currentTab(t)
	var parts []string
	active := 0
	for i, tb := range tabs {
		// Style each piece separately: underlined styles re-wrap every rune
		// and would mangle an already-styled substring.
		st := th.tabInactive
		if tb.key == cur.key {
			st = th.tabActive
			active = i
		}
		part := st.Render(tb.label)
		if m.now.Sub(tb.mod) < freshWindow {
			part = th.freshSt.Render("● ") + part
		}
		if mark := m.gitMark(tb.path); mark != "" {
			part += " " + mark
		}
		parts = append(parts, part)
	}
	right := ""
	clickableDiffBadge := false
	if entry, verIdx, ok := m.currentActivityVersion(); ok {
		ver := entry.versions[verIdx]
		if m.diffMode {
			_, _, badge, _ := m.activityDiffTexts(entry, verIdx)
			right = th.modSt.Render("[diff: "+badge+"]") + " "
			clickableDiffBadge = true
		} else {
			label := fmt.Sprintf("[v%d of %d]", ver.num, len(entry.versions))
			if verIdx == len(entry.versions)-1 {
				label = fmt.Sprintf("[v%d of %d · latest]", ver.num, len(entry.versions))
			}
			right = th.renSt.Render(label) + " "
		}
	} else if m.diffMode {
		right = th.modSt.Render("[diff vs HEAD]") + " "
	}
	rightW := lipgloss.Width(right)
	maxW := max(w-rightW-1, 0)
	left, lo, hi := m.tabWindowRange(parts, active, maxW)

	var hits []headerHit
	if len(parts) > 0 && maxW > 0 {
		col := 1 // leading space
		if lo > 0 {
			hits = append(hits, headerHit{x0: 0, x1: min(col+2, maxW), delta: -1})
			col += 2 // "‹ "
		}
		for i := lo; i < hi; i++ {
			pw := lipgloss.Width(parts[i])
			if col < maxW {
				hits = append(hits, headerHit{
					x0:     col,
					x1:     min(col+pw, maxW),
					tabKey: tabs[i].key,
				})
			}
			col += pw
			if i < hi-1 {
				col += 3 // " │ "
			}
		}
		if hi < len(parts) && col < maxW {
			hits = append(hits, headerHit{x0: col, x1: min(col+2, maxW), delta: 1})
		}
	}
	if clickableDiffBadge && rightW > 1 {
		x0 := max(w-rightW, 0)
		x1 := max(w-1, x0)
		if x1 > x0 {
			hits = append(hits, headerHit{x0: x0, x1: x1, toggleDiffTotal: true})
		}
	}
	return spread(left, right, w), hits
}

func (m Model) tabBar(t target, w int) string {
	rendered, _ := m.tabBarLayout(t, w)
	return rendered
}

// tabWindow joins as many tabs as fit in w cells, always including the active
// one, and marks tabs hidden off either edge with an arrow.
func (m Model) tabWindow(parts []string, active, w int) string {
	s, _, _ := m.tabWindowRange(parts, active, w)
	return s
}

func (m Model) tabWindowRange(parts []string, active, w int) (string, int, int) {
	sep := m.theme.subtle.Render(" │ ")
	join := func(lo, hi int) string {
		s := " "
		if lo > 0 {
			s += m.theme.muted.Render("‹ ")
		}
		s += strings.Join(parts[lo:hi], sep)
		if hi < len(parts) {
			s += m.theme.muted.Render(" ›")
		}
		return s
	}
	if len(parts) == 0 {
		return " ", 0, 0
	}
	lo, hi := active, active+1
	for grew := true; grew; {
		grew = false
		if hi < len(parts) && lipgloss.Width(join(lo, hi+1)) <= w {
			hi, grew = hi+1, true
		}
		if lo > 0 && lipgloss.Width(join(lo-1, hi)) <= w {
			lo, grew = lo-1, true
		}
	}
	return join(lo, hi), lo, hi
}

// selectSpecDeltaTab opens the first delta spec tab on t, or cycles to the next
// delta spec tab when already viewing one.
func (m *Model) selectSpecDeltaTab(t target) bool {
	if !t.ok || t.panel == panelSpecs {
		return false
	}
	var deltas []tab
	for _, tb := range m.tabsFor(t) {
		if _, isDelta := deltaCapability(tb.key); isDelta {
			deltas = append(deltas, tb)
		}
	}
	if len(deltas) == 0 {
		return false
	}
	cur, _ := m.currentTab(t)
	next := deltas[0].key
	for i, d := range deltas {
		if d.key == cur.key {
			next = deltas[(i+1)%len(deltas)].key
			break
		}
	}
	m.tabs[t.key()] = next
	return true
}

func (m *Model) clickMainHeader(layout detailLayout, y, relX int) bool {
	t := m.target()
	if !t.ok || relX < 0 {
		return false
	}
	w := layout.viewport.w
	if w <= 0 || relX >= w {
		return false
	}
	var hits []headerHit
	switch y {
	case layout.metadataRow:
		if layout.compact {
			_, hits = m.compactDetailMetadata(t, w)
		} else if t.panel == panelSpecs {
			_, hits = m.specHeaderRow3(t.spec, w)
		} else {
			_, hits = m.changeHeaderRow3(t.change, w)
		}
	case layout.tabRow:
		_, hits = m.tabBarLayout(t, w)
	default:
		return false
	}
	for _, h := range hits {
		if relX < h.x0 || relX >= h.x1 {
			continue
		}
		if h.toggleDiffTotal {
			m.diffTotal = !m.diffTotal
			return true
		}
		m.fromActivity = false
		m.activeActivity = activityRowID{}
		switch {
		case h.tabKey != "":
			m.tabs[t.key()] = h.tabKey
		case h.cycleSpec:
			m.selectSpecDeltaTab(t)
		case h.delta != 0:
			m.cycleTab(h.delta)
		}
		return true
	}
	return false
}

func (m Model) gitMark(path string) string {
	code, ok := m.fileSession(path).git.Dirty[path]
	if !ok {
		return ""
	}
	switch strings.TrimSpace(code) {
	case "??", "A":
		return m.theme.addSt.Render("+")
	case "D":
		return m.theme.remSt.Render("-")
	default:
		return m.theme.modSt.Render("M")
	}
}

func (m Model) progressBar(ts spec.TaskStats, width int) string {
	if ts.Total == 0 || width <= 0 {
		return m.theme.subtle.Render(strings.Repeat("▱", max(width, 0)))
	}
	filled := ts.Done * width / ts.Total
	st := m.theme.title
	if ts.Complete() {
		st = m.theme.addSt
	}
	return st.Render(strings.Repeat("▰", filled)) + m.theme.subtle.Render(strings.Repeat("▱", width-filled))
}

func (m Model) taskCount(ts spec.TaskStats) string {
	s := fmt.Sprintf("%d/%d", ts.Done, ts.Total)
	if ts.Complete() {
		return m.theme.addSt.Render(s)
	}
	return m.theme.muted.Render(s)
}

func (m Model) deltaSummary(d spec.DeltaStats) string {
	th := m.theme
	var parts []string
	if d.Added > 0 {
		parts = append(parts, th.addSt.Render(fmt.Sprintf("+%d", d.Added)))
	}
	if d.Modified > 0 {
		parts = append(parts, th.modSt.Render(fmt.Sprintf("~%d", d.Modified)))
	}
	if d.Removed > 0 {
		parts = append(parts, th.remSt.Render(fmt.Sprintf("-%d", d.Removed)))
	}
	if d.Renamed > 0 {
		parts = append(parts, th.renSt.Render(fmt.Sprintf("→%d", d.Renamed)))
	}
	return th.muted.Render("Δ ") + strings.Join(parts, " ")
}

// mdRenderer caches glamour renderers per style/width and rendered output
// per file version, so redraws and repeat visits are cheap.
type mdRenderer struct {
	renderers map[string]*glamour.TermRenderer
	cache     map[string]string
}

func newMDRenderer() *mdRenderer {
	return &mdRenderer{renderers: map[string]*glamour.TermRenderer{}, cache: map[string]string{}}
}

func (r *mdRenderer) render(path string, mod time.Time, src string, width int, style string) string {
	key := fmt.Sprintf("%s|%d|%d|%s", path, mod.UnixNano(), width, style)
	if out, ok := r.cache[key]; ok {
		return out
	}
	rkey := fmt.Sprintf("%s|%d", style, width)
	tr, ok := r.renderers[rkey]
	if !ok {
		var err error
		tr, err = glamour.NewTermRenderer(
			glamour.WithStandardStyle(style),
			glamour.WithWordWrap(max(width-4, 20)),
		)
		if err != nil {
			return src
		}
		if len(r.renderers) >= 4 { // one per width; drop old sizes after resizes
			clear(r.renderers)
		}
		r.renderers[rkey] = tr
	}
	out, err := tr.Render(src)
	if err != nil {
		out = src
	}
	if len(r.cache) > 256 {
		clear(r.cache)
	}
	r.cache[key] = out
	return out
}
