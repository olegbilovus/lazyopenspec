package ui

import (
	"bytes"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"

	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

const maxNavHistory = 64

type linkKind int

const (
	linkWeb linkKind = iota
	linkAnchor
	linkLocal
)

type resolvedLink struct {
	kind     linkKind
	target   string
	fragment string
}

type openSpecTarget struct {
	panel   panelID
	itemID  string
	tabKey  string
	kindTag string // "spec", "change", "archive", "config"
}

type docRenderMeta struct {
	markdown bool
	identity string
	mod      time.Time
	width    int
	kind     markdownDocKind
}

type navLocation struct {
	fromActivity   bool
	activeActivity activityRowID
	panel          panelID
	itemID         string
	tabKey         string
	diffMode       bool
	diffBase       diffBase
	diffTotal      bool
	scrollY        int
}

// linkSpan describes a half-open range of cells in rendered document content.
type linkSpan struct {
	line, start, end int
	target           string
}

// docLink describes one logical rendered Markdown hyperlink for the Link Picker.
type docLink struct {
	label  string
	target string
	line   int
}

type headingAnchor struct {
	id   string
	line int // 1-based source line number
}

func (m *Model) handleLinkClick(msg tea.MouseClickMsg) (bool, tea.Cmd) {
	mouse := msg.Mouse()
	if mouse.Button != tea.MouseLeft || m.search.open || mouse.Mod&tea.ModCtrl == 0 || m.showHelp || m.showThemes || m.showSessions || m.showLinks || !m.mainViewportRect().contains(mouse.X, mouse.Y) {
		return false, nil
	}
	pos := m.screenToDocPos(mouse.X, mouse.Y)
	for _, span := range m.docLinks {
		if span.line == pos.line && pos.col >= span.start && pos.col < span.end {
			return true, m.openMarkdownLink(span.target)
		}
	}
	return false, nil
}

func (m *Model) openMarkdownLink(destination string) tea.Cmd {
	m.err = nil
	res, err := resolveLinkTarget(m.docSource, destination)
	if err != nil {
		m.err = err
		return nil
	}
	switch res.kind {
	case linkWeb:
		name, args := browserArgs(res.target)
		if m.linkBrowser != nil {
			return m.linkBrowser(name, args)
		}
		return func() tea.Msg {
			err := exec.Command(name, args...).Run()
			if err != nil {
				err = fmt.Errorf("open browser: %w", err)
			}
			return editorDoneMsg{err}
		}

	case linkAnchor:
		m.scrollToSameDocAnchor(res.fragment)
		return nil

	case linkLocal:
		if dst, ok := m.resolveOpenSpecTarget(res.target); ok {
			return m.navigateToOpenSpec(dst, res.fragment)
		}
		fields, ok := resolveEditor()
		if !ok {
			m.err = fmt.Errorf("editor executable not found")
			return nil
		}
		if m.linkEditor != nil {
			return m.linkEditor(append(fields, res.target))
		}
		cmd := exec.Command(fields[0], append(fields[1:], res.target)...)
		return tea.ExecProcess(cmd, func(err error) tea.Msg { return editorDoneMsg{err} })
	}
	return nil
}

// resolveLinkTarget classifies a destination without invoking a shell or handler.
func resolveLinkTarget(source, destination string) (resolvedLink, error) {
	pathText, volume := destination, ""
	if runtime.GOOS == "windows" && filepath.IsAbs(destination) {
		volume = filepath.VolumeName(destination)
		pathText = filepath.ToSlash(destination[len(volume):])
	}
	u, err := url.Parse(pathText)
	if err != nil {
		return resolvedLink{}, fmt.Errorf("invalid link: %w", err)
	}
	if u.Scheme == "http" || u.Scheme == "https" {
		if u.Host == "" {
			return resolvedLink{}, fmt.Errorf("invalid web link: missing host")
		}
		return resolvedLink{kind: linkWeb, target: destination}, nil
	}
	if u.Scheme != "" || u.Host != "" || u.RawQuery != "" {
		return resolvedLink{}, fmt.Errorf("unsupported link: %s", destination)
	}
	if u.Fragment != "" && (u.Path == "" || u.Path == "." || u.Path == "./") {
		return resolvedLink{kind: linkAnchor, fragment: u.Fragment}, nil
	}
	if u.Path == "" {
		return resolvedLink{}, fmt.Errorf("unsupported link: %s", destination)
	}
	path := volume + filepath.FromSlash(u.Path)
	if !filepath.IsAbs(path) {
		path = filepath.Join(filepath.Dir(source), path)
	} else {
		path = filepath.Clean(path)
	}
	info, err := os.Stat(path)
	if err != nil {
		return resolvedLink{}, fmt.Errorf("open link %q: %w", path, err)
	}
	if !info.Mode().IsRegular() {
		return resolvedLink{}, fmt.Errorf("link target is not a regular file: %s", path)
	}
	return resolvedLink{kind: linkLocal, target: path, fragment: u.Fragment}, nil
}

func canonicalPathKey(path string) string {
	if path == "" {
		return ""
	}
	clean := filepath.Clean(path)
	if abs, err := filepath.Abs(clean); err == nil {
		clean = filepath.Clean(abs)
	}
	if resolved, err := filepath.EvalSymlinks(clean); err == nil {
		clean = filepath.Clean(resolved)
	}
	return normRootKey(clean)
}

func (m Model) resolveOpenSpecTarget(absPath string) (openSpecTarget, bool) {
	want := canonicalPathKey(absPath)
	if want == "" {
		return openSpecTarget{}, false
	}
	raw := m.unfilteredView()

	var ordered []*sessionState
	primary := m.fileSession(m.docSource)
	if primary != nil {
		ordered = append(ordered, primary)
	}
	for _, s := range m.repositoryMembers() {
		if s != nil && s != primary {
			ordered = append(ordered, s)
		}
	}

	for _, s := range ordered {
		if s.snap == nil {
			continue
		}
		if s.snap.Config != nil && canonicalPathKey(s.snap.Config.Path) == want {
			if id := m.viewID(itemOrigin{session: s.id, native: spec.ConfigID, panel: panelSpecs}); id != "" && raw.indexOf(panelSpecs, id) >= 0 {
				return openSpecTarget{panel: panelSpecs, itemID: id, tabKey: s.snap.Config.Name, kindTag: "config"}, true
			}
		}
		for _, sp := range s.snap.Specs {
			if canonicalPathKey(sp.Path) == want {
				if id := m.viewID(itemOrigin{session: s.id, native: sp.ID, panel: panelSpecs}); id != "" && raw.indexOf(panelSpecs, id) >= 0 {
					return openSpecTarget{panel: panelSpecs, itemID: id, tabKey: "spec.md", kindTag: "spec"}, true
				}
			}
		}
		for _, c := range s.snap.Changes {
			for _, a := range c.Artifacts {
				if canonicalPathKey(a.Path) == want {
					if id := m.viewID(itemOrigin{session: s.id, native: c.ID, panel: panelChanges}); id != "" && raw.indexOf(panelChanges, id) >= 0 {
						return openSpecTarget{panel: panelChanges, itemID: id, tabKey: a.Rel, kindTag: "change"}, true
					}
				}
			}
			if c.MetaFile != nil && canonicalPathKey(c.MetaFile.Path) == want {
				if id := m.viewID(itemOrigin{session: s.id, native: c.ID, panel: panelChanges}); id != "" && raw.indexOf(panelChanges, id) >= 0 {
					return openSpecTarget{panel: panelChanges, itemID: id, tabKey: c.MetaFile.Name, kindTag: "change"}, true
				}
			}
		}
	}

	if snap := m.viewSnapshot(); snap != nil {
		for _, c := range snap.Archive {
			for _, a := range c.Artifacts {
				if canonicalPathKey(a.Path) == want {
					if raw.indexOf(panelArchive, c.ID) >= 0 {
						return openSpecTarget{panel: panelArchive, itemID: c.ID, tabKey: a.Rel, kindTag: "archive"}, true
					}
				}
			}
			if c.MetaFile != nil && canonicalPathKey(c.MetaFile.Path) == want {
				if raw.indexOf(panelArchive, c.ID) >= 0 {
					return openSpecTarget{panel: panelArchive, itemID: c.ID, tabKey: c.MetaFile.Name, kindTag: "archive"}, true
				}
			}
		}
	}

	return openSpecTarget{}, false
}

func (m *Model) navigateToOpenSpec(dst openSpecTarget, fragment string) tea.Cmd {
	if m.unfilteredView().indexOf(dst.panel, dst.itemID) < 0 {
		return nil
	}
	prev := m.captureNavLocation()
	if m.indexOf(dst.panel, dst.itemID) < 0 {
		m.filterReveal[dst.panel] = dst.itemID
		m.filterCache[dst.panel] = filterIndexCache{}
	}
	idx := m.indexOf(dst.panel, dst.itemID)
	if idx < 0 {
		return nil
	}
	m.pushNavBack(prev)
	m.clearSearchHighlight()
	m.tocFocused = false
	m.tocHasReturn = false
	m.fromActivity = false
	m.activeActivity = activityRowID{}
	m.diffMode = false
	m.cursors[dst.panel] = idx
	m.selected[dst.panel] = dst.itemID
	m.lastList = dst.panel
	if dst.tabKey != "" {
		m.tabs[targetKey(dst.panel, dst.itemID)] = dst.tabKey
	}
	m.setFocus(panelMain)
	m.pendingScroll = nil
	m.pendingAnchor = fragment
	return m.syncMain()
}

func (m *Model) scrollToSameDocAnchor(fragment string) {
	row, ok := m.resolveCurrentAnchorRow(fragment)
	if !ok {
		m.err = fmt.Errorf("heading not found: #%s", fragment)
		return
	}
	prev := m.captureNavLocation()
	m.pushNavBack(prev)
	m.clearSearchHighlight()
	m.tocFocused = false
	m.tocHasReturn = false
	m.setFocus(panelMain)
	m.vp.SetYOffset(row)
	if m.viewKey != "" {
		m.scroll[m.viewKey] = m.vp.YOffset()
	}
}

func (m *Model) applyPendingNavigation() {
	if m.pendingScroll != nil {
		y := *m.pendingScroll
		m.pendingScroll = nil
		m.pendingAnchor = ""
		m.vp.SetYOffset(y)
		if m.viewKey != "" {
			m.scroll[m.viewKey] = m.vp.YOffset()
		}
		return
	}
	if m.pendingAnchor != "" {
		frag := m.pendingAnchor
		m.pendingAnchor = ""
		if row, ok := m.resolveCurrentAnchorRow(frag); ok {
			m.vp.SetYOffset(row)
			if m.viewKey != "" {
				m.scroll[m.viewKey] = m.vp.YOffset()
			}
		} else {
			m.vp.SetYOffset(0)
			if m.viewKey != "" {
				m.scroll[m.viewKey] = 0
			}
			m.err = fmt.Errorf("heading not found: #%s", frag)
		}
	}
}

func (m Model) captureNavLocation() navLocation {
	loc := navLocation{
		fromActivity:   m.fromActivity,
		activeActivity: m.activeActivity,
		panel:          m.lastList,
		diffMode:       m.diffMode,
		diffBase:       m.diffBase,
		diffTotal:      m.diffTotal,
		scrollY:        m.vp.YOffset(),
	}
	if !m.fromActivity {
		t := m.target()
		if t.ok {
			loc.panel = t.panel
			if t.panel == panelSpecs {
				loc.itemID = t.spec.ID
			} else {
				loc.itemID = t.change.ID
			}
			if tb, ok := m.currentTab(t); ok {
				loc.tabKey = tb.key
			}
		}
	}
	return loc
}

func pushNavStack(stack *[]navLocation, loc navLocation) {
	*stack = append(*stack, loc)
	if len(*stack) > maxNavHistory {
		*stack = (*stack)[len(*stack)-maxNavHistory:]
	}
}

func (m *Model) pushNavBack(loc navLocation) {
	pushNavStack(&m.navBack, loc)
	m.navForward = nil
}

func (m *Model) navigateBack() tea.Cmd {
	if len(m.navBack) == 0 {
		return nil
	}
	cur := m.captureNavLocation()
	for len(m.navBack) > 0 {
		loc := m.navBack[len(m.navBack)-1]
		m.navBack = m.navBack[:len(m.navBack)-1]
		if ok, cmd := m.restoreNavLocation(loc); ok {
			pushNavStack(&m.navForward, cur)
			return cmd
		}
	}
	return nil
}

func (m *Model) navigateForward() tea.Cmd {
	if len(m.navForward) == 0 {
		return nil
	}
	cur := m.captureNavLocation()
	for len(m.navForward) > 0 {
		loc := m.navForward[len(m.navForward)-1]
		m.navForward = m.navForward[:len(m.navForward)-1]
		if ok, cmd := m.restoreNavLocation(loc); ok {
			pushNavStack(&m.navBack, cur)
			return cmd
		}
	}
	return nil
}

func (m *Model) restoreNavLocation(loc navLocation) (bool, tea.Cmd) {
	if loc.fromActivity {
		if loc.activeActivity.key == "" {
			return false, nil
		}
		found := false
		for _, entry := range m.activity {
			if entry.key != loc.activeActivity.key {
				continue
			}
			for _, v := range entry.versions {
				if v.num == loc.activeActivity.versionNum {
					found = true
					break
				}
			}
			break
		}
		if !found {
			return false, nil
		}
		m.clearSearchHighlight()
		m.err = nil
		m.tocFocused = false
		m.tocHasReturn = false
		m.fromActivity = true
		m.activeActivity = loc.activeActivity
		m.expandedActivity = loc.activeActivity.key
		if rowIdx := m.findActivityRow(loc.activeActivity); rowIdx >= 0 {
			m.cursors[panelActivity] = rowIdx
		}
		m.diffMode = loc.diffMode
		m.diffBase = loc.diffBase
		m.diffTotal = loc.diffTotal
		m.setFocus(panelMain)
		scrollY := loc.scrollY
		m.pendingScroll = &scrollY
		m.pendingAnchor = ""
		return true, m.syncMain()
	}

	raw := m.unfilteredView()
	rawIdx := raw.indexOf(loc.panel, loc.itemID)
	if rawIdx < 0 {
		return false, nil
	}
	var t target
	switch loc.panel {
	case panelChanges:
		if cs := raw.changes(); rawIdx < len(cs) {
			t = target{panel: loc.panel, change: cs[rawIdx], ok: true}
		}
	case panelSpecs:
		if sp, ok := raw.specAt(rawIdx); ok {
			t = target{panel: loc.panel, spec: sp, ok: true}
		}
	case panelArchive:
		if rawIdx < raw.count(panelArchive) {
			t = target{panel: loc.panel, change: raw.archiveAt(rawIdx), ok: true}
		}
	}
	if !t.ok {
		return false, nil
	}
	if loc.tabKey != "" {
		foundTab := false
		for _, tb := range m.tabsFor(t) {
			if tb.key == loc.tabKey {
				foundTab = true
				break
			}
		}
		if !foundTab {
			return false, nil
		}
	}
	if m.indexOf(loc.panel, loc.itemID) < 0 {
		m.filterReveal[loc.panel] = loc.itemID
		m.filterCache[loc.panel] = filterIndexCache{}
	}
	idx := m.indexOf(loc.panel, loc.itemID)
	if idx < 0 {
		return false, nil
	}

	m.clearSearchHighlight()
	m.err = nil
	m.tocFocused = false
	m.tocHasReturn = false
	m.fromActivity = false
	m.activeActivity = activityRowID{}
	m.cursors[loc.panel] = idx
	m.selected[loc.panel] = loc.itemID
	m.lastList = loc.panel
	if loc.tabKey != "" {
		m.tabs[targetKey(loc.panel, loc.itemID)] = loc.tabKey
	}
	m.diffMode = loc.diffMode
	m.diffBase = loc.diffBase
	m.diffTotal = loc.diffTotal
	m.setFocus(panelMain)
	scrollY := loc.scrollY
	m.pendingScroll = &scrollY
	m.pendingAnchor = ""
	return true, m.syncMain()
}

func extractMarkdownHeadings(src string) []headingAnchor {
	md := goldmark.New(
		goldmark.WithExtensions(extension.GFM, extension.DefinitionList),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
	)
	srcBytes := []byte(src)
	doc := md.Parser().Parse(text.NewReader(srcBytes))
	var headings []headingAnchor
	_ = ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		h, ok := node.(*ast.Heading)
		if !ok || h.Lines().Len() == 0 {
			return ast.WalkContinue, nil
		}
		rawID, exists := h.AttributeString("id")
		if !exists {
			return ast.WalkContinue, nil
		}
		var id string
		switch v := rawID.(type) {
		case []byte:
			id = string(v)
		case string:
			id = v
		}
		if id == "" {
			return ast.WalkContinue, nil
		}
		seg := h.Lines().At(0)
		line := bytes.Count(srcBytes[:seg.Start], []byte("\n")) + 1
		headings = append(headings, headingAnchor{id: id, line: line})
		return ast.WalkContinue, nil
	})
	return headings
}

func findMarkdownHeadingLine(src, fragment string) (int, bool) {
	want := strings.TrimSpace(fragment)
	want = strings.TrimPrefix(want, "#")
	if unescaped, err := url.PathUnescape(want); err == nil {
		want = unescaped
	}
	want = strings.TrimSpace(want)
	if want == "" {
		return 0, false
	}
	for _, h := range extractMarkdownHeadings(src) {
		if strings.EqualFold(h.id, want) {
			return h.line, true
		}
	}
	return 0, false
}

func (m Model) resolveCurrentAnchorRow(fragment string) (int, bool) {
	if !m.docMeta.markdown {
		return 0, false
	}
	line, ok := findMarkdownHeadingLine(m.rawContent, fragment)
	if !ok {
		return 0, false
	}
	rows := m.renderer.outlineRows(
		m.docMeta.identity,
		m.docMeta.mod,
		m.rawContent,
		m.docMeta.width,
		m.theme,
		m.docMeta.kind,
		[]spec.OutlineEntry{{Line: line}},
		m.widthMethod,
	)
	row, found := rows[line]
	if !found {
		return 0, false
	}
	return m.tocRows + row, true
}

func browserOpener(goos string) string {
	switch goos {
	case "darwin":
		return "open"
	case "windows":
		return "rundll32"
	default:
		return "xdg-open"
	}
}

func browserArgs(target string) (string, []string) {
	if runtime.GOOS == "windows" {
		return browserOpener(runtime.GOOS), []string{"url.dll,FileProtocolHandler", target}
	}
	return browserOpener(runtime.GOOS), []string{target}
}

// renderedLinkSpans reads the OSC 8 markers produced by Glamour after wrapping.
// It uses the same width method as the viewport so hit testing matches display.
func renderedLinkSpans(content string, method ansi.Method) []linkSpan {
	spans, _ := extractDocumentLinks(content, method)
	return spans
}

// extractDocumentLinks reads OSC 8 markers from rendered Markdown content and
// returns both per-cell hit-test spans (for Ctrl+Click) and logical document
// links (for the keyboard Link Picker).
func extractDocumentLinks(content string, method ansi.Method) ([]linkSpan, []docLink) {
	var spans []linkSpan
	var links []docLink
	var state byte
	var target string
	line, col := 0, 0

	sawNonSpaceGap := true
	sawSameLineSpace := false
	newlinesSinceLink := 0
	lastLinkLine := -1

	for len(content) > 0 {
		seq, width, n, next := method.DecodeSequenceInString(content, state, nil)
		if n == 0 {
			break
		}
		content, state = content[n:], next
		if strings.HasPrefix(seq, "\x1b]8;") {
			body := strings.TrimSuffix(strings.TrimSuffix(seq[4:], "\x1b\\"), "\a")
			_, target, _ = strings.Cut(body, ";")
			if strings.HasPrefix(target, "toc://") || strings.HasPrefix(target, losPrefix) {
				target = ""
			}
			continue
		}
		if seq == "\n" {
			line, col = line+1, 0
			newlinesSinceLink++
			continue
		}
		if target != "" && width > 0 {
			last := len(spans) - 1
			if last >= 0 && spans[last].line == line && spans[last].end == col && spans[last].target == target {
				spans[last].end += width
			} else {
				spans = append(spans, linkSpan{line, col, col + width, target})
			}

			clean := strings.ReplaceAll(seq, "\u00a0", " ")
			canMerge := len(links) > 0 &&
				links[len(links)-1].target == target &&
				!sawNonSpaceGap &&
				newlinesSinceLink < 2 &&
				(line > lastLinkLine || !sawSameLineSpace)
			if canMerge {
				if line > lastLinkLine {
					if !strings.HasSuffix(links[len(links)-1].label, " ") && !strings.HasPrefix(clean, " ") {
						links[len(links)-1].label += " "
					}
				}
				links[len(links)-1].label += clean
			} else {
				links = append(links, docLink{label: clean, target: target, line: line})
			}
			sawNonSpaceGap = false
			sawSameLineSpace = false
			newlinesSinceLink = 0
			lastLinkLine = line
		} else if target == "" && width > 0 {
			if strings.TrimSpace(seq) != "" {
				sawNonSpaceGap = true
			} else if newlinesSinceLink == 0 {
				sawSameLineSpace = true
			}
		}
		col += width
	}

	out := links[:0]
	for _, item := range links {
		item.label = strings.Join(strings.Fields(ansi.Strip(item.label)), " ")
		if strings.ReplaceAll(item.label, " ", "") == item.target {
			item.label = item.target
		}
		if item.label == "" {
			item.label = strings.TrimPrefix(item.target, "./")
		}
		out = append(out, item)
	}
	return spans, out
}

// removeLinkMarkers prevents terminals from activating OSC 8 links themselves.
// Activation must go through the viewer to resolve paths and open on its host.
func removeLinkMarkers(content string, method ansi.Method) string {
	var out strings.Builder
	var state byte
	for len(content) > 0 {
		seq, _, n, next := method.DecodeSequenceInString(content, state, nil)
		if n == 0 {
			break
		}
		content, state = content[n:], next
		if !strings.HasPrefix(seq, "\x1b]8;") {
			out.WriteString(seq)
		}
	}
	return out.String()
}
