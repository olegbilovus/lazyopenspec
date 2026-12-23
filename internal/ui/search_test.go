package ui

import (
	"bytes"
	tea "charm.land/bubbletea/v2"
	"context"
	"github.com/charmbracelet/colorprofile"
	"github.com/olegbilovus/lazyopenspec/internal/gitx"
	"github.com/olegbilovus/lazyopenspec/internal/spec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestSearchRenderedLinkAndUnicode(t *testing.T) {
	docs := []searchDocument{{path: "link.md", content: "# Header\n\nRead [Café guide](https://hidden.example/secret) today."}}
	th := newThemeByName(DefaultTheme, true)
	for _, tc := range []struct {
		q    string
		want int
	}{{"café guide", 1}, {"CAFÉ", 1}, {"hidden.example", 0}, {"secret", 0}} {
		got := searchRun(context.Background(), docs, tc.q, th, ansi.WcWidth)
		if len(got) != tc.want {
			t.Fatalf("search %q: %+v", tc.q, got)
		}
	}
}
func TestSearchCancellationAndOrder(t *testing.T) {
	docs := []searchDocument{{path: "a", content: "alpha alpha"}, {path: "b", content: "alpha"}}
	th := newThemeByName(DefaultTheme, true)
	hits := searchRun(context.Background(), docs, "alpha", th, ansi.WcWidth)
	if len(hits) != 3 || hits[0].document.path != "a" || hits[1].offset <= hits[0].offset || hits[2].document.path != "b" {
		t.Fatalf("results: %+v", hits)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if got := searchRun(ctx, docs, "alpha", th, ansi.WcWidth); len(got) != 0 {
		t.Fatalf("cancelled results: %+v", got)
	}
}
func TestSearchOpensWrappedMatch(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "openspec", "changes", "draft", "proposal.md")
	m := New(Options{Root: root})
	m = step(t, m, tea.WindowSizeMsg{Width: 60, Height: 30})
	art := spec.Artifact{Rel: "proposal.md", Path: path, Content: "Start with a visible phrase that will wrap across several lines in this narrow document pane and keep going."}
	snap := &spec.Snapshot{Exists: true, Changes: []spec.Change{{ID: "draft", Dir: filepath.Dir(path), Artifacts: []spec.Artifact{art}}}}
	m = step(t, m, loadedMsg{snap: snap})
	hits := searchRun(context.Background(), m.searchDocuments(), "that will wrap across several lines", m.theme, m.widthMethod)
	if len(hits) != 1 {
		t.Fatalf("hits %+v", hits)
	}
	m.openSearchResult(hits[0])
	m.syncMain()
	sel, ok := m.searchRange()
	if !ok || sel.anchor.line == sel.head.line {
		t.Fatalf("wrapped mapping: %+v %v\n%q", sel, ok, m.docLines)
	}
	m = step(t, m, tea.WindowSizeMsg{Width: 80, Height: 30})
	if _, ok = m.searchRange(); !ok {
		t.Fatal("mapping lost on resize")
	}
}
func TestSearchGenerationAndFollow(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "openspec", "changes", "draft", "proposal.md")
	m := New(Options{Root: root, Follow: true})
	m = step(t, m, tea.WindowSizeMsg{Width: 100, Height: 30})
	art := spec.Artifact{Rel: "proposal.md", Path: path, Content: "alpha beta"}
	m = step(t, m, loadedMsg{snap: &spec.Snapshot{Exists: true, Changes: []spec.Change{{ID: "draft", Dir: filepath.Dir(path), Artifacts: []spec.Artifact{art}}, {ID: "other"}}}})
	m.openSearch()
	m.search.input.SetValue("alpha")
	first := m.runSearch()
	m.search.input.SetValue("beta")
	second := m.runSearch()
	stale := searchResultsMsg{sessionID: m.id, generation: m.search.generation - 1, results: []searchResult{{excerpt: "stale"}}}
	m = step(t, m, stale)
	if !m.search.busy || len(m.search.results) != 0 {
		t.Fatal("stale result accepted")
	}
	_ = first
	msg := second()
	m = step(t, m, msg)
	if m.search.busy || len(m.search.results) != 1 || !strings.Contains(m.search.results[0].excerpt, "beta") {
		t.Fatalf("current result %+v", m.search)
	}
	m.openSearchResult(m.search.results[0])
	m.syncMain()
	if m.search.highlight == nil {
		t.Fatal("missing highlight")
	}
	m = step(t, m, key("1"))
	if m.search.highlight != nil {
		t.Fatal("navigation did not clear highlight")
	}
}
func TestSearchConfigAndArchive(t *testing.T) {
	m := New(Options{Root: t.TempDir()})
	m.snap = &spec.Snapshot{Exists: true, Config: &spec.Config{Name: "config.yaml", Path: "config.yaml", Content: "key:\n  nested: value"}, Archive: []spec.Change{{ID: "2025-01-01-old", Name: "old", Artifacts: []spec.Artifact{{Rel: "design.md", Path: "archive/design.md", Content: "Archived phrase"}}}}}
	docs := m.searchDocuments()
	cfg := searchRun(context.Background(), docs, "  nested", m.theme, m.widthMethod)
	if len(cfg) != 1 || !cfg[0].document.config {
		t.Fatalf("config result: %+v", cfg)
	}
	archived := searchRun(context.Background(), docs, "archived phrase", m.theme, m.widthMethod)
	if len(archived) != 1 || archived[0].document.panel != panelArchive || archived[0].document.artifact != "design.md" {
		t.Fatalf("archive result: %+v", archived)
	}
}
func TestSearchRefreshAndFollowSuppression(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "openspec", "changes", "draft", "proposal.md")
	m := New(Options{Root: root, Follow: true})
	m = step(t, m, tea.WindowSizeMsg{Width: 60, Height: 16})
	old := &spec.Snapshot{Exists: true, Changes: []spec.Change{{ID: "draft", Dir: filepath.Dir(p), Artifacts: []spec.Artifact{{Rel: "proposal.md", Path: p, Content: "first needle"}}}}}
	m = step(t, m, loadedMsg{snap: old})
	m.openSearch()
	m.search.input.SetValue("needle")
	cmd := m.runSearch()
	m = step(t, m, cmd())
	if len(m.search.results) != 1 {
		t.Fatalf("results %+v", m.search.results)
	}
	frame := ansi.Strip(m.View().Content)
	if !strings.Contains(frame, "needle") || !strings.Contains(frame, "enter open") {
		t.Fatalf("compact search %s", frame)
	}
	oldFocus := m.focus
	updated := cloneSnapshot(old)
	updated.Changes = append(updated.Changes, spec.Change{ID: "new"})
	updated.Changes[0].Artifacts[0].Content = "first needle plus needle"
	m = step(t, m, loadedMsg{snap: updated})
	if !m.search.open || m.focus != oldFocus {
		t.Fatal("follow interrupted search")
	}
	cmd = m.runSearch()
	m = step(t, m, cmd())
	if len(m.search.results) != 2 || m.search.cursor != 0 {
		t.Fatalf("updated results %+v", m.search.results)
	}
	m.openSearchResult(m.search.results[0])
	m.syncMain()
	updated2 := cloneSnapshot(updated)
	updated2.Changes[0].Artifacts[0].Content = "no match"
	m = step(t, m, loadedMsg{snap: updated2})
	cmd = m.runSearch()
	m = step(t, m, cmd())
	if m.search.highlight != nil || len(m.search.results) != 0 {
		t.Fatal("removed match remained highlighted")
	}
}
func TestSearchWorktreeSourceAndOpen(t *testing.T) {
	base := t.TempDir()
	main, linked := filepath.Join(base, "main"), filepath.Join(base, "linked")
	m := New(Options{Root: main})
	m = step(t, m, tea.WindowSizeMsg{Width: 120, Height: 30})
	group := gitx.Worktrees{Key: "fixture", Roots: []gitx.Worktree{{Root: main}, {Root: linked, Branch: "branch"}}}
	m = step(t, m, gitMsg{sessionID: m.id, worktrees: group})
	a, b := m.id, m.sessions[1].id
	m = step(t, m, loadedMsg{sessionID: a, snap: &spec.Snapshot{Root: main, Exists: true}})
	dir := filepath.Join(linked, "openspec", "changes", "draft")
	path := filepath.Join(dir, "design.md")
	m = step(t, m, loadedMsg{sessionID: b, snap: &spec.Snapshot{Root: linked, Exists: true, Changes: []spec.Change{{ID: "draft", Dir: dir, Artifacts: []spec.Artifact{{Rel: "design.md", Path: path, Content: "linked phrase"}}}}}})
	hits := searchRun(context.Background(), m.searchDocuments(), "linked phrase", m.theme, m.widthMethod)
	if len(hits) != 1 || hits[0].document.source != "branch" {
		t.Fatalf("worktree hits: %+v", hits)
	}
	m.openSearchResult(hits[0])
	m.syncMain()
	tb, ok := m.currentTab(m.target())
	if !ok || tb.path != path {
		t.Fatalf("opened tab %+v", tb)
	}
}
func TestSearchHighlightPreservesSelectionAndLinks(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "openspec", "changes", "draft", "proposal.md")
	m := New(Options{Root: root})
	m = step(t, m, tea.WindowSizeMsg{Width: 60, Height: 30})
	art := spec.Artifact{Rel: "proposal.md", Path: p, Content: "[A long visible label that wraps over several rows](https://example.com)"}
	m = step(t, m, loadedMsg{snap: &spec.Snapshot{Exists: true, Changes: []spec.Change{{ID: "draft", Dir: filepath.Dir(p), Artifacts: []spec.Artifact{art}}, {ID: "other"}}}})
	m.setFilter(panelChanges, "other")
	hits := searchRun(context.Background(), m.searchDocuments(), "visible label that wraps", m.theme, m.widthMethod)
	m.openSearchResult(hits[0])
	m.syncMain()
	if m.target().change.ID != "draft" || m.filters[panelChanges] != "other" || len(m.docLinks) == 0 {
		t.Fatal("filtered result or link not preserved")
	}
	sel, ok := m.searchRange()
	if !ok {
		t.Fatal("missing match range")
	}
	m.sel = sel
	copied := m.selectedText()
	m.refreshViewportSelection()
	if !strings.Contains(copied, "visible label") {
		t.Fatalf("copied selection %q", copied)
	}
	m.theme = newThemeByName("default", false)
	m.mainKey = ""
	m.syncMain()
	if _, ok = m.searchRange(); !ok || len(m.docLinks) == 0 {
		t.Fatal("theme change lost highlight mapping or links")
	}
}
func TestSearchInputAndSessionState(t *testing.T) {
	m, _, _ := multiSessionModel(t, 120, 40, false)
	m.openSearch()
	m = step(t, m, key("q"))
	if !m.search.open || m.search.input.Value() != "q" || !m.search.busy {
		t.Fatal("ordinary search input triggered navigation or omitted progress")
	}
	m = step(t, m, key("esc"))
	m.switchSession(1)
	if m.search.input.Value() != "" {
		t.Fatal("search leaked into other session")
	}
	m.openSearch()
	m.search.input.SetValue("missing literal")
	cmd := m.runSearch()
	m = step(t, m, cmd())
	if m.search.busy || len(m.search.results) != 0 || !strings.Contains(ansi.Strip(m.View().Content), "no results") {
		t.Fatal("no-results state missing")
	}
	m = step(t, m, key("esc"))
	m.switchSession(0)
	if m.search.input.Value() != "q" {
		t.Fatal("first session search lost")
	}
}
func TestSearchStableSelectionOnRefresh(t *testing.T) {
	m := New(Options{Root: t.TempDir()})
	m.search.generation = 3
	a := searchResult{document: searchDocument{path: "a"}, offset: 5}
	b := searchResult{document: searchDocument{path: "b"}, offset: 9}
	m.search.results = []searchResult{a, b}
	m.search.cursor = 1
	m = step(t, m, searchResultsMsg{sessionID: m.id, generation: 3, results: []searchResult{{document: searchDocument{path: "new"}}, a, b}})
	if m.search.cursor != 2 {
		t.Fatalf("selection after refresh: %d", m.search.cursor)
	}
}
func BenchmarkSearchLarge(b *testing.B) {
	d := searchDocument{path: "large.md", content: strings.Repeat("sample ", 15000)}
	th := newThemeByName(DefaultTheme, true)
	for i := 0; i < b.N; i++ {
		searchRun(context.Background(), []searchDocument{d}, "sample sample", th, ansi.WcWidth)
	}
}
func TestSearchLongSoftWrapAndIndentation(t *testing.T) {
	doc := searchDocument{path: "long.md", content: strings.Repeat("a", 33000) + " boundary phrase\n\n```\n  indented code\n```"}
	th := newThemeByName(DefaultTheme, true)
	for _, q := range []string{"a boundary phrase", "  indented code"} {
		if got := searchRun(context.Background(), []searchDocument{doc}, q, th, ansi.WcWidth); len(got) != 1 {
			t.Fatalf("query %q got %d", q, len(got))
		}
	}
}
func TestSearchTableMatch(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "openspec", "changes", "draft", "proposal.md")
	m := New(Options{Root: root})
	m = step(t, m, tea.WindowSizeMsg{Width: 60, Height: 30})
	art := spec.Artifact{Rel: "proposal.md", Path: p, Content: "| Column | Other |\n| --- | --- |\n| visible label | second |"}
	m = step(t, m, loadedMsg{snap: &spec.Snapshot{Exists: true, Changes: []spec.Change{{ID: "draft", Dir: filepath.Dir(p), Artifacts: []spec.Artifact{art}}}}})
	hits := searchRun(context.Background(), m.searchDocuments(), "visible label", m.theme, m.widthMethod)
	if len(hits) != 1 {
		t.Fatalf("table hits %+v", hits)
	}
	m.openSearchResult(hits[0])
	m.syncMain()
	if _, ok := m.searchRange(); !ok {
		t.Fatalf("table mapping failed: %q, canonical %q", m.docLines, hits[0].text)
	}
}
func TestSearchWrappedTableCell(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "openspec", "changes", "draft", "proposal.md")
	m := New(Options{Root: root})
	m = step(t, m, tea.WindowSizeMsg{Width: 60, Height: 30})
	art := spec.Artifact{Rel: "proposal.md", Path: p, Content: "| Column | Other |\n| --- | --- |\n| a long phrase that wraps across multiple rows and continues | another value |"}
	m = step(t, m, loadedMsg{snap: &spec.Snapshot{Exists: true, Changes: []spec.Change{{ID: "draft", Dir: filepath.Dir(p), Artifacts: []spec.Artifact{art}}}}})
	hits := searchRun(context.Background(), m.searchDocuments(), "wraps across multiple rows", m.theme, m.widthMethod)
	if len(hits) != 1 {
		t.Fatalf("table hits %+v", hits)
	}
	m.openSearchResult(hits[0])
	m.syncMain()
	if _, ok := m.searchRange(); !ok {
		t.Fatalf("wrapped table mapping failed: %q, canonical %q", ansi.Strip(strings.Join(m.docLines, "\n")), hits[0].text)
	}
}
func TestSearchHighlightFollowsMovedMatch(t *testing.T) {
	m := New(Options{Root: t.TempDir()})
	m.search.generation = 1
	old := searchResult{document: searchDocument{path: "a"}, offset: 5, excerpt: "same context"}
	m.search.results = []searchResult{old}
	m.search.highlight = &old
	moved := searchResult{document: old.document, offset: 12, excerpt: old.excerpt}
	m = step(t, m, searchResultsMsg{sessionID: m.id, generation: 1, results: []searchResult{moved}})
	if m.search.highlight == nil || m.search.highlight.offset != 12 {
		t.Fatal("highlight did not follow moved match")
	}
}
func TestSearchRepeatedWordsInThreeColumnTable(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "openspec", "changes", "draft", "proposal.md")
	m := New(Options{Root: root})
	m = step(t, m, tea.WindowSizeMsg{Width: 60, Height: 30})
	art := spec.Artifact{Rel: "proposal.md", Path: p, Content: "| First | Second | Third |\n| --- | --- | --- |\n| repeat target repeat words | repeat target repeat words | prefix target repeat marker end suffix |"}
	m = step(t, m, loadedMsg{snap: &spec.Snapshot{Exists: true, Changes: []spec.Change{{ID: "draft", Dir: filepath.Dir(p), Artifacts: []spec.Artifact{art}}}}})
	hits := searchRun(context.Background(), m.searchDocuments(), "target repeat marker end", m.theme, m.widthMethod)
	if len(hits) != 1 {
		t.Fatalf("hits %+v", hits)
	}
	m.openSearchResult(hits[0])
	m.syncMain()
	for _, width := range []int{60, 80, 100} {
		m = step(t, m, tea.WindowSizeMsg{Width: width, Height: 30})
		sel, ok := m.searchRange()
		if !ok {
			t.Fatalf("width %d: missing mapping", width)
		}
		for _, pos := range []docPos{sel.anchor, sel.head} {
			separators := tableSeparators(ansi.Strip(m.docLines[pos.line]), m.widthMethod)
			if len(separators) < 2 || pos.col <= separators[1] {
				t.Fatalf("width %d: matched wrong column: %+v separators %v", width, pos, separators)
			}
		}
		for _, span := range m.searchSpans() {
			separators := tableSeparators(ansi.Strip(m.docLines[span.line]), m.widthMethod)
			if len(separators) < 2 || span.start <= separators[1] {
				t.Fatalf("width %d: highlight escaped target cell: %+v", width, span)
			}
		}
	}
}
func TestSearchRepeatedTableMatchesSelectExactCell(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "openspec", "changes", "draft", "proposal.md")
	m := New(Options{Root: root})
	m = step(t, m, tea.WindowSizeMsg{Width: 60, Height: 30})
	art := spec.Artifact{Rel: "proposal.md", Path: p, Content: "| A | B | C |\n| --- | --- | --- |\n| repeat | repeat | repeat |\n| repeat | repeat | repeat |"}
	m = step(t, m, loadedMsg{snap: &spec.Snapshot{Exists: true, Changes: []spec.Change{{ID: "draft", Dir: filepath.Dir(p), Artifacts: []spec.Artifact{art}}}}})
	hits := searchRun(context.Background(), m.searchDocuments(), "repeat", m.theme, m.widthMethod)
	if len(hits) != 6 {
		t.Fatalf("got %d hits", len(hits))
	}
	for i, hit := range hits {
		m.openSearchResult(hit)
		m.syncMain()
		sel, ok := m.searchRange()
		if !ok {
			t.Fatalf("hit %d not mapped", i)
		}
		separators := tableSeparators(ansi.Strip(m.docLines[sel.anchor.line]), m.widthMethod)
		col := 0
		for _, sep := range separators {
			if sep < sel.anchor.col {
				col++
			}
		}
		if col != i%3 {
			t.Fatalf("hit %d mapped to column %d", i, col)
		}
	}
}
func TestSearchParagraphAndLiteralPipeBesideWrappedTable(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "openspec", "changes", "draft", "proposal.md")
	m := New(Options{Root: root})
	m = step(t, m, tea.WindowSizeMsg{Width: 60, Height: 30})
	art := spec.Artifact{Rel: "proposal.md", Path: p, Content: "Paragraph target before table.\n\n| A | B | C |\n| --- | --- | --- |\n| long words wrapping in first column | middle value | third value |\n\nParagraph after table.\n\n```\nvalue │ literal\n```"}
	m = step(t, m, loadedMsg{snap: &spec.Snapshot{Exists: true, Changes: []spec.Change{{ID: "draft", Dir: filepath.Dir(p), Artifacts: []spec.Artifact{art}}}}})
	for _, query := range []string{"target before", "after table", "value │ literal", "│"} {
		hits := searchRun(context.Background(), m.searchDocuments(), query, m.theme, m.widthMethod)
		if len(hits) == 0 {
			t.Fatalf("no hit for %q", query)
		}
		hit := hits[len(hits)-1]
		m.openSearchResult(hit)
		m.syncMain()
		sel, ok := m.searchRange()
		if !ok {
			t.Fatalf("no mapping for %q", query)
		}
		line := ansi.Strip(m.docLines[sel.anchor.line])
		if query == "│" && !strings.Contains(line, "literal") {
			t.Fatalf("literal pipe mapped to wrong row: %q", line)
		}
	}
}
func TestSearchEscapeResumesFollow(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "openspec", "changes", "draft", "proposal.md")
	m := New(Options{Root: root, Follow: true})
	m = step(t, m, tea.WindowSizeMsg{Width: 100, Height: 30})
	art := spec.Artifact{Rel: "proposal.md", Path: p, Content: "needle"}
	m = step(t, m, loadedMsg{snap: &spec.Snapshot{Exists: true, Changes: []spec.Change{{ID: "draft", Dir: filepath.Dir(p), Artifacts: []spec.Artifact{art}}, {ID: "other"}}}})
	hits := searchRun(context.Background(), m.searchDocuments(), "needle", m.theme, m.widthMethod)
	m.openSearchResult(hits[0])
	m.syncMain()
	m = step(t, m, key("esc"))
	if m.search.highlight != nil || !m.follow || m.focus != panelChanges {
		t.Fatal("escape failed to resume follow")
	}
	m.followEvent(spec.Event{Item: spec.ItemChange, ID: "other"})
	if m.target().change.ID != "other" {
		t.Fatal("follow did not navigate")
	}
}

func TestSearchHighlightContrastAndNoColor(t *testing.T) {
	for _, dark := range []bool{false, true} {
		m := New(Options{Root: t.TempDir()})
		m.theme = newThemeByName(DefaultTheme, dark)
		m.docSource = "doc"
		m.docLines = []string{"before needle after"}
		m.search.highlight = &searchResult{document: searchDocument{path: "doc"}, text: "before needle after", offset: 7, length: 6}
		got := m.highlightedDoc()[0]
		if ansi.Strip(got) != m.docLines[0] || !strings.Contains(got, "48;2;255;215;0") || !strings.Contains(got, "38;2;0;0;0") {
			t.Fatalf("dark=%v: missing contrasting highlight: %q", dark, got)
		}
		var noColor bytes.Buffer
		writer := &colorprofile.Writer{Forward: &noColor, Profile: colorprofile.ASCII}
		if _, err := writer.WriteString(got); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(noColor.String(), "\x1b[4m") && !strings.Contains(noColor.String(), ";4m") {
			t.Fatalf("dark=%v: no underline without color: %q", dark, noColor.String())
		}
	}
}
func TestSearchSelectedResultStyle(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, width := range []int{20, 70} {
			m := New(Options{Root: t.TempDir()})
			m.theme = newThemeByName(DefaultTheme, dark)
			m.search.results = []searchResult{
				{document: searchDocument{item: "first", artifact: "spec.md"}, excerpt: "first excerpt"},
				{document: searchDocument{item: "second", artifact: "spec.md"}, excerpt: "second excerpt"},
			}
			m.search.cursor = 1
			got := m.renderSearch(rect{w: width, h: 8})
			var selected string
			for _, line := range strings.Split(got, "\n") {
				if strings.Contains(ansi.Strip(line), "▌ second") {
					selected = line
				}
				if strings.Contains(ansi.Strip(line), "first") && strings.Contains(line, "48;2;255;215;0") {
					t.Fatalf("unselected row highlighted: %q", line)
				}
				if cellWidth(line, m.widthMethod) > width {
					t.Fatalf("row exceeds width %d: %q", width, line)
				}
			}
			if !strings.Contains(selected, "48;2;255;215;0") || !strings.Contains(selected, "38;2;0;0;0") {
				t.Fatalf("dark=%v width=%d: selected row missing colors: %q", dark, width, selected)
			}
			var plain bytes.Buffer
			writer := &colorprofile.Writer{Forward: &plain, Profile: colorprofile.ASCII}
			if _, err := writer.WriteString(selected); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(ansi.Strip(plain.String()), "▌ second") || (!strings.Contains(plain.String(), "\x1b[4m") && !strings.Contains(plain.String(), ";4m")) {
				t.Fatalf("selected row lost no-color indicator: %q", plain.String())
			}
		}
	}
}
