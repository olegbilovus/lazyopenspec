package ui

import (
	"bytes"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	glamouransi "charm.land/glamour/v2/ansi"
	"github.com/charmbracelet/x/ansi"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"

	"github.com/olegbilovus/lazyopenspec/internal/diffx"
	"github.com/olegbilovus/lazyopenspec/internal/gitx"
	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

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
		return m.theme.mutedItalic.Render("\n  Not a git repository; diff unavailable."), nil, false, nil
	}
	if dirty == "" {
		return m.theme.mutedItalic.Render("\n  No uncommitted changes to " + m.relPath(tb.path) + "."), nil, false, nil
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
		return m.theme.mutedItalic.Render("\n  Loading diff…"), nil, false, cmd
	case prev.err != nil:
		return m.theme.errBold.Render("\n  git diff failed: " + prev.err.Error()), nil, false, cmd
	default:
		content, rows := m.colorDiff(prev.text, m.relPath(tb.path), "HEAD", width)
		return content, rows, true, cmd
	}
}

// semanticDiffContent projects an active delta spec tab onto its target main
// spec in memory and renders the GitLab MR-style diff without requiring Git.
func (m Model) semanticDiffContent(t target, tb tab, width int) (string, []rowMeta, bool) {
	capID, ok := m.deltaTargetCapability(t, tb)
	if !ok {
		return m.theme.mutedItalic.Render("\n  Semantic diff is only available on active delta spec tabs."), nil, false
	}
	mainSpec, found := m.targetMainSpec(t, tb)
	if !found {
		return m.theme.mutedItalic.Render(fmt.Sprintf("\n  No existing main spec specs/%s/spec.md to diff against.", capID)), nil, false
	}
	projected, applied := spec.ApplyDelta(mainSpec.Content, tb.content)
	if !applied {
		return m.theme.mutedItalic.Render(fmt.Sprintf("\n  No recognizable delta operations to project onto specs/%s/spec.md.", capID)), nil, false
	}
	specPath := "specs/" + capID + "/spec.md"
	u := diffx.Unified(specPath, specPath, mainSpec.Content, projected, 3)
	if u == "" {
		return m.theme.mutedItalic.Render(fmt.Sprintf("\n  No differences (vs %s).", specPath)), nil, false
	}
	content, rows := renderGitLabDiffWithMethod(diffx.Parse(u), specPath, "vs "+specPath, width, m.theme, m.widthMethod)
	return content, rows, true
}

// branchDiffContent diffs the current working-tree file against the file at
// the repository's auto-detected branch merge-base commit in memory.
func (m *Model) branchDiffContent(tb tab, width int) (string, []rowMeta, bool, tea.Cmd) {
	owner := m.fileSession(tb.path)
	if owner == nil || !owner.git.IsRepo {
		return m.theme.mutedItalic.Render("\n  Not a git repository; branch diff unavailable."), nil, false, nil
	}
	if owner.branchBaselines == nil {
		owner.branchBaselines = map[string]branchBaselineMsg{}
	}
	if owner.branchBaselineReq == nil {
		owner.branchBaselineReq = map[string]bool{}
	}
	key, siblingHeads := m.branchBaselineKey(owner, tb.path)
	prev, havePrev := owner.branchBaselines[tb.path]
	var cmd tea.Cmd
	if (!havePrev || prev.key != key) && !owner.branchBaselineReq[key] {
		owner.branchBaselineReq[key] = true
		sid := owner.id
		gen := owner.branchBaselineGen
		root, path := owner.root, tb.path
		siblings := slices.Clone(siblingHeads)
		cmd = func() tea.Msg {
			base, err := gitx.DetectBaseBranch(root, siblings)
			if err != nil {
				return branchBaselineMsg{sessionID: sid, gen: gen, path: path, key: key, err: err}
			}
			if base.NoCommits || base.OnBase || base.Commit == "" {
				return branchBaselineMsg{sessionID: sid, gen: gen, path: path, key: key, base: base}
			}
			content, existed, err := gitx.ReadFileAtCommit(root, base.Commit, path)
			return branchBaselineMsg{
				sessionID: sid,
				gen:       gen,
				path:      path,
				key:       key,
				base:      base,
				content:   content,
				existed:   existed,
				err:       err,
			}
		}
	}
	switch {
	case !havePrev:
		return m.theme.mutedItalic.Render("\n  Loading branch diff…"), nil, false, cmd
	case prev.err != nil:
		return m.theme.errBold.Render("\n  Branch diff failed: " + prev.err.Error()), nil, false, cmd
	case prev.base.NoCommits:
		return m.theme.mutedItalic.Render("\n  No commits yet; branch diff unavailable."), nil, false, cmd
	case prev.base.OnBase:
		return m.theme.mutedItalic.Render(fmt.Sprintf("\n  Already on base branch (%s).", prev.base.Label)), nil, false, cmd
	case prev.base.Commit == "":
		return m.theme.mutedItalic.Render("\n  No base branch detected (checked origin/HEAD, main, master)."), nil, false, cmd
	}
	relPath := m.relPath(tb.path)
	oldLabel, oldText := "/dev/null", ""
	if prev.existed {
		oldLabel, oldText = relPath, prev.content
	}
	u := diffx.Unified(oldLabel, relPath, oldText, tb.content, 3)
	if u == "" {
		return m.theme.mutedItalic.Render(fmt.Sprintf("\n  No changes to %s compared to %s.", relPath, prev.base.Label)), nil, false, cmd
	}
	content, rows := renderGitLabDiffWithMethod(diffx.Parse(u), relPath, "vs "+prev.base.Label, width, m.theme, m.widthMethod)
	return content, rows, true, cmd
}

// colorDiff renders a raw unified diff. When it parses into hunks it uses the
// GitLab-style renderer and returns its selection metadata; otherwise it prints
// the raw lines (no gutter, so no metadata is needed).
func (m Model) colorDiff(diff, headerPath, sourceBadge string, width int) (string, []rowMeta) {
	parsed := diffx.Parse(diff)
	if len(parsed.Hunks) > 0 {
		return renderGitLabDiffWithMethod(parsed, headerPath, sourceBadge, width, m.theme, m.widthMethod)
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
		return filepath.ToSlash(rel)
	}
	return filepath.ToSlash(path)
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
	case t.panel == panelSpecs && t.spec.ID == spec.ConfigID:
		title = m.theme.bold.Render(t.spec.Title)
	case t.panel == panelSpecs:
		title = "Spec " + m.theme.bold.Render(m.nativeID(t.spec.ID))
	case t.change.Archived:
		title = "Archived " + m.theme.bold.Render(t.change.Name)
	default:
		title = "Change " + m.theme.bold.Render(m.nativeID(t.change.ID))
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
	return m.box(title, footer, body, r.w, r.h, focused)
}

// mdRenderer caches glamour renderers per style/width and rendered output
// per file version, so redraws and repeat visits are cheap.
type mdRenderer struct {
	renderers map[string]goldmark.Markdown
	cache     map[string]string
}

func newMDRenderer() *mdRenderer {
	return &mdRenderer{renderers: map[string]goldmark.Markdown{}, cache: map[string]string{}}
}

type fragmentLinkTransformer struct{}

func (fragmentLinkTransformer) Transform(doc *ast.Document, _ text.Reader, _ parser.Context) {
	_ = ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if link, ok := node.(*ast.Link); ok && entering && bytes.HasPrefix(link.Destination, []byte("#")) {
			link.Destination = append([]byte("./"), link.Destination...)
		}
		return ast.WalkContinue, nil
	})
}

func (r *mdRenderer) render(path string, mod time.Time, src string, width int, th theme, kind markdownDocKind) string {
	style := th.glamourStyle()
	key := fmt.Sprintf("%s|%d|%d|%s|%d|%s", path, mod.UnixNano(), width, style, kind, src)
	if out, ok := r.cache[key]; ok {
		return out
	}
	rkey := fmt.Sprintf("%s|%d|%d", style, kind, width)
	tr, ok := r.renderers[rkey]
	if !ok {
		config := th.markdownStyleConfig(kind)
		wrap := max(width-4, 20)
		if width == 0 {
			wrap = 0
		}
		ar := glamouransi.NewRenderer(glamouransi.Options{
			Styles:          config,
			WordWrap:        wrap,
			HyperlinkMode:   glamouransi.HyperlinkModeInline,
			ChromaFormatter: "terminal16m",
		})
		tr = goldmark.New(
			goldmark.WithExtensions(extension.GFM, extension.DefinitionList),
			goldmark.WithParserOptions(
				parser.WithAutoHeadingID(),
				parser.WithASTTransformers(
					util.Prioritized(fragmentLinkTransformer{}, 100),
					util.Prioritized(semanticStyleTransformer{kind: kind}, 200),
				),
			),
		)
		// Extensions register HTML renderers during construction; replace those
		// registrations so their nodes are rendered as terminal output instead.
		tr.SetRenderer(renderer.NewRenderer(renderer.WithNodeRenderers(util.Prioritized(ar, 1000))))
		if len(r.renderers) >= 32 { // keep hot themes & widths cached during live preview
			clear(r.renderers)
		}
		r.renderers[rkey] = tr
	}
	var buf bytes.Buffer
	out := src
	if err := tr.Convert([]byte(src), &buf); err == nil {
		out = applySemanticMarkers(buf.String(), th, ansi.WcWidth)
	}
	if len(r.cache) > 256 {
		clear(r.cache)
	}
	r.cache[key] = out
	return out
}
