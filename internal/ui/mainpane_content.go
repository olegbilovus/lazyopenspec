package ui

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	glamouransi "charm.land/glamour/v2/ansi"
	"charm.land/glamour/v2/styles"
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

func (r *mdRenderer) render(path string, mod time.Time, src string, width int, style string) string {
	key := fmt.Sprintf("%s|%d|%d|%s|%s", path, mod.UnixNano(), width, style, src)
	if out, ok := r.cache[key]; ok {
		return out
	}
	rkey := fmt.Sprintf("%s|%d", style, width)
	tr, ok := r.renderers[rkey]
	if !ok {
		config, ok := styles.DefaultStyles[style]
		if !ok {
			return src
		}
		wrap := max(width-4, 20)
		if width == 0 {
			wrap = 0
		}
		ar := glamouransi.NewRenderer(glamouransi.Options{Styles: *config, WordWrap: wrap, HyperlinkMode: glamouransi.HyperlinkModeInline})
		tr = goldmark.New(goldmark.WithExtensions(extension.GFM, extension.DefinitionList),
			goldmark.WithParserOptions(parser.WithAutoHeadingID(), parser.WithASTTransformers(util.Prioritized(fragmentLinkTransformer{}, 100))))
		// Extensions register HTML renderers during construction; replace those
		// registrations so their nodes are rendered as terminal output instead.
		tr.SetRenderer(renderer.NewRenderer(renderer.WithNodeRenderers(util.Prioritized(ar, 1000))))
		if len(r.renderers) >= 4 { // one per width; drop old sizes after resizes
			clear(r.renderers)
		}
		r.renderers[rkey] = tr
	}
	var buf bytes.Buffer
	out := src
	if err := tr.Convert([]byte(src), &buf); err == nil {
		out = buf.String()
	}
	if len(r.cache) > 256 {
		clear(r.cache)
	}
	r.cache[key] = out
	return out
}
