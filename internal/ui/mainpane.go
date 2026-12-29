package ui

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/olegbilovus/lazyopenspec/internal/diffx"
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
	history  bool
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
		if sp, ok := m.specAt(i); ok {
			return target{panel: p, spec: sp, ok: true}
		}
	case panelArchive:
		if i < m.count(panelArchive) {
			return target{panel: p, change: m.archiveAt(i), ok: true}
		}
	}
	return target{}
}

// pendingDeltas lists active-change delta artifacts that target a spec.
func (m Model) pendingDeltas(specID string) []tab {
	return m.viewIndex.pending[m.nativeID(specID)]
}

func (m Model) tabsFor(t target) []tab {
	if !t.ok {
		return nil
	}
	var tabs []tab
	if t.panel == panelSpecs && t.spec.ID == spec.ConfigID {
		return []tab{{key: t.spec.Title, label: t.spec.Title, path: t.spec.Path, mod: t.spec.ModTime, content: t.spec.Content}}
	}
	if t.panel == panelSpecs {
		tabs = append([]tab{{key: "spec.md", label: "spec.md", path: t.spec.Path, mod: t.spec.ModTime, content: t.spec.Content}},
			m.pendingDeltas(t.spec.ID)...)
		if hs := m.specHistory(t.spec.ID); len(hs) > 0 {
			tabs = append(tabs, m.historyTab(hs))
		}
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

const (
	mainChromeRows   = 5 // 3 header rows, tab bar, rule
	configChromeRows = 3 // 1 header row, tab bar, rule
)

func (m Model) mainInner() (w, h int) {
	g := m.geometry()
	return max(g.main.w-2, 0), max(g.main.h-2, 0)
}

// syncMain refreshes the viewport when the visible content's identity
// changes. Scroll position is kept per target/tab so live edits to the file
// being read don't yank the view back to the top.
func (m *Model) syncMain() tea.Cmd {
	detail := m.detailLayout()
	viewport := detail.viewport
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
	contentKey := fmt.Sprintf("%s|%d|%s|%dx%d|%s|%t|%s|%d|%d|%d|%t", viewKey, tb.mod.UnixNano(), dirty, w, vpH, m.theme.name, m.theme.isDark, state, m.problemCursor, m.historyCursor, m.widthMethod, detail.compact)
	if contentKey == m.mainKey && tb.content == m.rawContent && m.vp.Width() == w && m.vp.Height() == vpH {
		return nil
	}
	m.resetMainViewport(contentKey, viewKey, tb.content, w, vpH)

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
		content = m.renderProblems(t, m.problemsFor(t), w, detail.compact)
	case tb.history:
		content = m.renderHistory(t, m.specHistory(t.spec.ID), w)
	case tb.deletion:
		path := tb.diffPath
		u := diffx.Unified(path, "/dev/null", tb.content, "", 3)
		content, rows = m.colorDiff(u, path, "shared ancestor", w)
		selectable = true
	case m.diffMode:
		content, rows, selectable, cmd = m.diffContent(tb, dirty, w)
	case t.panel == panelSpecs && t.spec.ID == spec.ConfigID:
		content, rows = renderYAML(tb.content, w, m.theme)
		selectable = true
	default:
		content = m.renderer.render(tb.path, tb.mod, tb.content, w, m.theme.glamourStyle())
		m.docLinks, m.docSource = renderedLinkSpans(content, m.widthMethod), tb.path
		content = removeLinkMarkers(content, m.widthMethod)
		selectable = true
	}
	if selectable && !m.diffMode && !tb.problems && !tb.history && !tb.deletion {
		_, delta := deltaCapability(tb.key)
		delta = delta || (t.panel == panelSpecs && strings.HasPrefix(tb.key, "Δ "))
		mainSpec := t.panel == panelSpecs && t.spec.ID != spec.ConfigID && tb.key == "spec.md"
		if delta || mainSpec {
			content, rows = m.withOutline(content, tb.content, tb.path, tb.mod, w, delta)
		}
	}
	m.installMainContent(content, rows, selectable)
	return cmd
}

func (m *Model) syncMainActivity(entry activityEntry, verIdx, w, vpH int) tea.Cmd {
	ver := entry.versions[verIdx]
	oldText, newText, badge, baseStamp := m.activityDiffTexts(entry, verIdx)

	viewKey := fmt.Sprintf("act:%s|v%d|%t|%t", entry.key, ver.num, m.diffMode, m.diffTotal)
	contentKey := fmt.Sprintf("%s|%d|%d|%s|%dx%d|%s|%t|%d", viewKey, ver.time.UnixNano(), len(ver.content), baseStamp, w, vpH, m.theme.name, m.theme.isDark, m.widthMethod)
	if contentKey == m.mainKey && ver.content == m.rawContent && m.vp.Width() == w && m.vp.Height() == vpH {
		return nil
	}
	m.resetMainViewport(contentKey, viewKey, ver.content, w, vpH)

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
			content, rows = renderGitLabDiffWithMethod(diffx.Parse(u), headerPath, badge, w, m.theme, m.widthMethod)
			selectable = true
		}
	} else if entry.event.Item == spec.ItemSpec && entry.event.ID == spec.ConfigID {
		content, rows = renderYAML(ver.content, w, m.theme)
		selectable = true
	} else {
		cachePath := fmt.Sprintf("act:%s:v%d", entry.key, ver.num)
		content = m.renderer.render(cachePath, ver.time, ver.content, w, m.theme.glamourStyle())
		m.docLinks, m.docSource = renderedLinkSpans(content, m.widthMethod), entry.source
		content = removeLinkMarkers(content, m.widthMethod)
		selectable = true
	}
	if !m.diffMode {
		_, delta := deltaCapability(entry.event.Rel)
		mainSpec := entry.event.Item == spec.ItemSpec && entry.event.ID != spec.ConfigID
		if delta || mainSpec {
			content, rows = m.withOutline(content, ver.content, fmt.Sprintf("act:%s:v%d", entry.key, ver.num), ver.time, w, delta)
		}
	}
	m.installMainContent(content, rows, selectable)
	return nil
}

// resetMainViewport saves the previous position before preparing the new view.
func (m *Model) resetMainViewport(contentKey, viewKey, rawContent string, w, h int) {
	m.docLinks, m.docSource = nil, ""
	if m.viewKey != viewKey {
		m.tocFocused = false
		m.tocSelected = 0
		m.tocPreviousRows, m.tocPreviousEntries, m.tocPreviousAnchors = 0, nil, nil
	} else {
		m.tocPreviousRows, m.tocPreviousEntries, m.tocPreviousAnchors = m.tocRows, m.tocEntries, m.tocAnchors
	}
	m.tocKey, m.tocEntries, m.tocAnchors, m.tocRows = "", nil, nil, 0
	if m.viewKey != "" {
		m.scroll[m.viewKey] = m.vp.YOffset()
	}
	m.mainKey, m.viewKey, m.rawContent = contentKey, viewKey, rawContent
	m.sel = selection{}
	m.keySel = keyboardSelection{}
	m.vp.SetWidth(w)
	m.vp.SetHeight(h)
}

func activitySourcePath(root string, e spec.Event) string {
	base := filepath.Join(root, spec.DirName)
	switch e.Item {
	case spec.ItemChange:
		return filepath.Join(base, "changes", e.ID, filepath.FromSlash(e.Rel))
	case spec.ItemArchive:
		return filepath.Join(base, "changes", "archive", e.ID, filepath.FromSlash(e.Rel))
	case spec.ItemSpec:
		return filepath.Join(base, "specs", e.ID, "spec.md")
	}
	return ""
}

func (m *Model) installMainContent(content string, rows []rowMeta, selectable bool) {
	m.docSelectable = selectable
	m.docLines = strings.Split(content, "\n")
	m.docRows = rows
	m.vp.SetContent(content)
	m.vp.SetYOffset(m.scroll[m.viewKey])
	if m.search.highlight != nil {
		m.refreshViewportSelection()
		if m.search.scrollPending {
			if sel, ok := m.searchRange(); ok {
				m.vp.SetYOffset(sel.anchor.line)
			}
			m.search.scrollPending = false
		}
	}
}
