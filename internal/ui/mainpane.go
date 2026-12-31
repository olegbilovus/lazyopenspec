package ui

import (
	"fmt"
	"path/filepath"
	"slices"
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

	yaml     bool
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
		tabs = make([]tab, 0, len(t.change.Artifacts)+2)
		for _, a := range t.change.Artifacts {
			tabs = append(tabs, tab{key: a.Rel, label: a.Label(), path: a.Path, mod: a.ModTime, content: a.Content})
		}
		if mf := t.change.MetaFile; mf != nil {
			tabs = append(tabs, tab{
				key:     mf.Name,
				label:   mf.Name,
				path:    mf.Path,
				mod:     mf.ModTime,
				content: mf.Content,
				yaml:    true,
			})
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

func (m Model) deltaTargetCapability(t target, tb tab) (string, bool) {
	if !t.ok || tb.key == "" || tb.problems || tb.history || tb.deletion {
		return "", false
	}
	switch t.panel {
	case panelChanges:
		if t.change.Archived {
			return "", false
		}
		return deltaCapability(tb.key)
	case panelSpecs:
		if t.spec.ID != spec.ConfigID && strings.HasPrefix(tb.key, "Δ ") {
			return m.nativeID(t.spec.ID), true
		}
	}
	return "", false
}

func (m Model) targetMainSpec(t target, tb tab) (spec.Spec, bool) {
	capID, ok := m.deltaTargetCapability(t, tb)
	if !ok {
		return spec.Spec{}, false
	}
	owner := m.fileSession(tb.path)
	if owner != nil && owner.snap != nil {
		return owner.snap.FindSpec(capID)
	}
	if snap := m.viewSnapshot(); snap != nil {
		if sp, found := snap.FindSpec(capID); found {
			return sp, true
		}
		for _, sp := range snap.Specs {
			if m.nativeID(sp.ID) == capID {
				return sp, true
			}
		}
	}
	return spec.Spec{}, false
}

func (m Model) availableDiffBases(t target, tb tab) []diffBase {
	if !t.ok || tb.key == "" || tb.problems || tb.history || tb.deletion {
		return nil
	}
	bases := make([]diffBase, 0, 3)
	bases = append(bases, diffBaseHEAD)
	if _, ok := m.targetMainSpec(t, tb); ok {
		bases = append(bases, diffBaseSpec)
	}
	if owner := m.fileSession(tb.path); owner != nil && owner.git.IsRepo {
		bases = append(bases, diffBaseBranch)
	}
	return bases
}

func (m Model) effectiveDiffBase(t target, tb tab) diffBase {
	bases := m.availableDiffBases(t, tb)
	if slices.Contains(bases, m.diffBase) {
		return m.diffBase
	}
	return diffBaseHEAD
}

func (m *Model) cycleDiffBase() bool {
	t := m.target()
	tb, ok := m.currentTab(t)
	if !ok {
		return false
	}
	bases := m.availableDiffBases(t, tb)
	if len(bases) <= 1 {
		return false
	}
	if !m.diffMode {
		m.diffMode = true
		m.diffBase = bases[1]
		return true
	}
	eff := m.effectiveDiffBase(t, tb)
	idx := slices.Index(bases, eff)
	if idx < 0 {
		m.diffBase = bases[0]
		return true
	}
	m.diffBase = bases[(idx+1)%len(bases)]
	return true
}

func (m Model) branchBaselineKey(owner *sessionState, path string) (string, []string) {
	ownerHead := owner.git.Head
	if ownerHead == "" {
		ownerHead = owner.worktree.Head
	}
	var siblingHeads []string
	for _, s := range m.repositoryMembers() {
		if s == owner {
			continue
		}
		h := s.git.Head
		if h == "" {
			h = s.worktree.Head
		}
		if h != "" && h != ownerHead {
			siblingHeads = append(siblingHeads, h)
		}
	}
	slices.Sort(siblingHeads)
	siblingHeads = slices.Compact(siblingHeads)
	return fmt.Sprintf("%s|%s|%s", path, ownerHead, strings.Join(siblingHeads, ",")), siblingHeads
}

func (m Model) diffContentStamp(t target, tb tab, owner *sessionState, effBase diffBase) string {
	switch effBase {
	case diffBaseSpec:
		if capID, ok := m.deltaTargetCapability(t, tb); ok {
			if sp, found := m.targetMainSpec(t, tb); found {
				return fmt.Sprintf("spec:%s:%d:%d", capID, sp.ModTime.UnixNano(), len(sp.Content))
			}
		}
		return "spec:missing"
	case diffBaseBranch:
		if owner == nil || !owner.git.IsRepo {
			return "branch:norepo"
		}
		key, _ := m.branchBaselineKey(owner, tb.path)
		prev, havePrev := owner.branchBaselines[tb.path]
		if !havePrev {
			return fmt.Sprintf("branch:%d:%s:none", owner.branchBaselineGen, key)
		}
		errMsg := ""
		if prev.err != nil {
			errMsg = prev.err.Error()
		}
		return fmt.Sprintf("branch:%d:%s|%s|%s|%s|%t|%t|%t|%s|%d",
			owner.branchBaselineGen, key, prev.key, prev.base.Label, prev.base.Commit, prev.base.OnBase, prev.base.NoCommits, prev.existed, errMsg, len(prev.content))
	default:
		isRepo := owner != nil && owner.git.IsRepo
		return fmt.Sprintf("head:%t", isRepo)
	}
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
	owner := m.fileSession(tb.path)
	dirty := owner.git.Dirty[tb.path]
	effBase := diffBaseHEAD
	if m.diffMode {
		effBase = m.effectiveDiffBase(t, tb)
	}

	viewKey := fmt.Sprintf("%s|%s|%t", t.key(), tb.key, m.diffMode)
	diffStamp := ""
	if m.diffMode {
		viewKey = fmt.Sprintf("%s|%s|true|%d", t.key(), tb.key, effBase)
		diffStamp = m.diffContentStamp(t, tb, owner, effBase)
	}
	state := "loading"
	snapshot := m.viewSnapshot()
	if snapshot != nil {
		state = fmt.Sprint(snapshot.Exists)
	}
	outlineOpts, hasOutline := m.mainOutlineOptions(t, tb)
	diagDigest := ""
	if hasOutline && !m.diffMode {
		diagDigest = outlineDiagnosticDigest(outlineOpts)
	}
	contentKey := fmt.Sprintf("%s|%d|%s|%s|%dx%d|%s|%t|%s|%d|%d|%d|%t|%s", viewKey, tb.mod.UnixNano(), dirty, diffStamp, w, vpH, m.theme.name, m.theme.isDark, state, m.problemCursor, m.historyCursor, m.widthMethod, detail.compact, diagDigest)
	if contentKey == m.mainKey && tb.content == m.rawContent && m.vp.Width() == w && m.vp.Height() == vpH {
		m.applyPendingNavigation()
		return nil
	}
	m.resetMainViewport(contentKey, viewKey, tb.content, w, vpH)

	var content string
	var rows []rowMeta
	var selectable bool
	var cmd tea.Cmd
	switch {
	case snapshot != nil && !snapshot.Exists:
		content = m.theme.mutedItalic.Render(fmt.Sprintf(
			"\n  No %s/ directory in %s yet.\n  Waiting for one to appear (run `openspec init`).",
			spec.DirName, m.root))
	case !t.ok:
		content = m.theme.mutedItalic.Render("\n  Nothing selected.")
	case !hasTab:
		content = m.theme.mutedItalic.Render("\n  No artifacts yet. Waiting for proposal.md…")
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
		switch effBase {
		case diffBaseSpec:
			content, rows, selectable = m.semanticDiffContent(t, tb, w)
		case diffBaseBranch:
			content, rows, selectable, cmd = m.branchDiffContent(tb, w)
		default:
			content, rows, selectable, cmd = m.diffContent(tb, dirty, w)
		}
	case tb.yaml || (t.panel == panelSpecs && t.spec.ID == spec.ConfigID):
		content, rows = renderYAML(tb.content, w, m.theme)
		selectable = true
	default:
		kind := mainMarkdownKind(t, tb)
		content = m.renderer.render(tb.path, tb.mod, tb.content, w, m.theme, kind)
		m.docLinks, m.docLinkItems = extractDocumentLinks(content, m.widthMethod)
		m.docSource = tb.path
		m.docMeta = docRenderMeta{markdown: true, identity: tb.path, mod: tb.mod, width: w, kind: kind}
		content = removeLinkMarkers(content, m.widthMethod)
		selectable = true
	}
	if selectable && !m.diffMode && !tb.problems && !tb.history && !tb.deletion && hasOutline {
		content, rows = m.withOutline(content, tb.content, tb.path, tb.mod, w, outlineOpts)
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
		m.applyPendingNavigation()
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
			content = m.theme.mutedItalic.Render(fmt.Sprintf("\n  No differences (%s).", badge))
		} else {
			content, rows = renderGitLabDiffWithMethod(diffx.Parse(u), headerPath, badge, w, m.theme, m.widthMethod)
			selectable = true
		}
	} else if entry.event.Item == spec.ItemSpec && entry.event.ID == spec.ConfigID {
		content, rows = renderYAML(ver.content, w, m.theme)
		selectable = true
	} else {
		cachePath := fmt.Sprintf("act:%s:v%d", entry.key, ver.num)
		kind := activityMarkdownKind(entry)
		content = m.renderer.render(cachePath, ver.time, ver.content, w, m.theme, kind)
		m.docLinks, m.docLinkItems = extractDocumentLinks(content, m.widthMethod)
		m.docSource = entry.source
		m.docMeta = docRenderMeta{markdown: true, identity: cachePath, mod: ver.time, width: w, kind: kind}
		content = removeLinkMarkers(content, m.widthMethod)
		selectable = true
	}
	if !m.diffMode && selectable {
		if outlineOpts, ok := m.activityOutlineOptions(entry); ok {
			content, rows = m.withOutline(content, ver.content, fmt.Sprintf("act:%s:v%d", entry.key, ver.num), ver.time, w, outlineOpts)
		}
	}
	m.installMainContent(content, rows, selectable)
	return nil
}

// resetMainViewport saves the previous position before preparing the new view.
func (m *Model) resetMainViewport(contentKey, viewKey, rawContent string, w, h int) {
	m.docLinks, m.docLinkItems, m.docSource, m.docMeta = nil, nil, "", docRenderMeta{}
	if m.viewKey != viewKey {
		m.tocFocused = false
		m.tocSelected = 0
		m.tocReturnY = 0
		m.tocHasReturn = false
		m.tocPreviousRows, m.tocPreviousEntries, m.tocPreviousAnchors = 0, nil, nil
	} else {
		m.tocPreviousRows, m.tocPreviousEntries, m.tocPreviousAnchors = m.tocRows, m.tocEntries, m.tocAnchors
	}
	m.tocKey, m.tocDefaultCollapsed, m.tocEntries, m.tocAnchors, m.tocRows = "", false, nil, nil, 0
	if m.viewKey != "" {
		m.scroll[m.viewKey] = m.vp.YOffset()
	}
	m.mainKey, m.viewKey, m.rawContent = contentKey, viewKey, rawContent
	m.sel = selection{}
	m.keySel = keyboardSelection{}
	m.vp.SetWidth(w)
	m.vp.SetHeight(h)
}

func activitySourcePath(baseDir string, e spec.Event) string {
	switch e.Item {
	case spec.ItemChange:
		return filepath.Join(baseDir, "changes", e.ID, filepath.FromSlash(e.Rel))
	case spec.ItemArchive:
		return filepath.Join(baseDir, "changes", "archive", e.ID, filepath.FromSlash(e.Rel))
	case spec.ItemSpec:
		if e.ID == spec.ConfigID {
			if e.Rel == spec.WorkspaceViewFile {
				return filepath.Join(baseDir, spec.WorkspaceDirName, e.Rel)
			}
			return filepath.Join(baseDir, filepath.FromSlash(e.Rel))
		}
		return filepath.Join(baseDir, "specs", e.ID, "spec.md")
	}
	return ""
}

func (m *Model) installMainContent(content string, rows []rowMeta, selectable bool) {
	m.docSelectable = selectable
	m.docLines = strings.Split(content, "\n")
	m.docRows = rows
	m.vp.SetContent(content)
	m.vp.SetYOffset(m.scroll[m.viewKey])
	m.applyPendingNavigation()
	if m.showLinks {
		if len(m.docLinkItems) == 0 {
			m.closeLinkPicker()
		} else {
			m.clampLinkCursor()
		}
	}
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
