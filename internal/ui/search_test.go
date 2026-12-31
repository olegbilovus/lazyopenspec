package ui

import (
	"bytes"
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	"github.com/olegbilovus/lazyopenspec/internal/gitx"
	"github.com/olegbilovus/lazyopenspec/internal/spec"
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
	themes := []struct {
		name string
		dark bool
		oled bool
	}{
		{DefaultTheme, false, false},
		{DefaultTheme, true, false},
		{DefaultTheme, true, true},
		{"catppuccin-mocha", true, false},
		{"cyber", true, true},
	}
	for _, tc := range themes {
		for _, width := range []int{20, 70} {
			m := New(Options{Root: t.TempDir(), Theme: tc.name, OLEDBlack: tc.oled})
			m.isDark = tc.dark
			m.theme = newThemeWithOLED(tc.name, tc.dark || tc.oled, tc.oled)
			m.search.input = newSessionInput()
			m.search.input.SetValue("needle")
			m.search.results = []searchResult{
				{
					document:   searchDocument{item: "first", artifact: "spec.md"},
					excerpt:    "first needle excerpt",
					matchStart: 6,
					matchLen:   6,
				},
				{
					document:   searchDocument{item: "second", artifact: "spec.md"},
					excerpt:    "second needle excerpt",
					matchStart: 7,
					matchLen:   6,
				},
			}
			m.search.cursor = 1
			got := m.renderSearch(rect{w: width, h: 8})
			var selected, unselected string
			for _, line := range strings.Split(got, "\n") {
				if cellWidth(line, m.widthMethod) > width {
					t.Fatalf("%+v width=%d: row exceeds width: %q", tc, width, line)
				}
				plain := ansi.Strip(line)
				if strings.Contains(plain, "▌ second") {
					selected = line
				}
				if strings.Contains(plain, "first/") {
					unselected = line
				}
			}
			if selected == "" || unselected == "" {
				t.Fatalf("%+v width=%d: missing rows:\n%s", tc, width, got)
			}
			// Label prefix on selected row must NOT be painted solid yellow; only the matched excerpt span is highlighted.
			selBeforeColon, selAfterColon, ok := strings.Cut(selected, ":")
			if !ok {
				t.Fatalf("%+v width=%d: selected row missing separator: %q", tc, width, selected)
			}
			if strings.Contains(selBeforeColon, "48;2;255;215;0") {
				t.Fatalf("%+v width=%d: selected label painted full yellow: %q", tc, width, selBeforeColon)
			}
			// Selected row uses theme selection background on the label/cursor.
			r, g, b, _ := m.theme.selBg.RGBA()
			wantSelBg := fmt.Sprintf("48;2;%d;%d;%d", r>>8, g>>8, b>>8)
			if !strings.Contains(selBeforeColon, wantSelBg) {
				t.Fatalf("%+v width=%d: selected row missing theme selBg %s: %q", tc, width, wantSelBg, selBeforeColon)
			}
			// Both selected and unselected rows highlight the matched span inside the excerpt.
			if !strings.Contains(selAfterColon, "48;2;255;215;0") || !strings.Contains(selAfterColon, "38;2;0;0;0") {
				t.Fatalf("%+v width=%d: selected excerpt missing match highlight: %q", tc, width, selAfterColon)
			}
			unselBeforeColon, unselAfterColon, ok := strings.Cut(unselected, ":")
			if !ok {
				t.Fatalf("%+v width=%d: unselected row missing separator: %q", tc, width, unselected)
			}
			if strings.Contains(unselBeforeColon, "48;2;255;215;0") {
				t.Fatalf("%+v width=%d: unselected label unexpectedly highlighted: %q", tc, width, unselBeforeColon)
			}
			if !strings.Contains(unselAfterColon, "48;2;255;215;0") || !strings.Contains(unselAfterColon, "38;2;0;0;0") {
				t.Fatalf("%+v width=%d: unselected excerpt missing match highlight: %q", tc, width, unselAfterColon)
			}
			// Monochrome / ASCII fallback preserves ▌ selection indicator and underline on matched spans.
			for _, labelAndRow := range []struct {
				name string
				row  string
				sel  bool
			}{{"selected", selected, true}, {"unselected", unselected, false}} {
				var plain bytes.Buffer
				writer := &colorprofile.Writer{Forward: &plain, Profile: colorprofile.ASCII}
				if _, err := writer.WriteString(labelAndRow.row); err != nil {
					t.Fatal(err)
				}
				if labelAndRow.sel && !strings.Contains(ansi.Strip(plain.String()), "▌ second") {
					t.Fatalf("%+v width=%d: selected row lost cursor under ASCII: %q", tc, width, plain.String())
				}
				if !strings.Contains(plain.String(), "\x1b[4m") && !strings.Contains(plain.String(), ";4m") {
					t.Fatalf("%+v width=%d: %s row lost underline under ASCII: %q", tc, width, labelAndRow.name, plain.String())
				}
			}
		}
	}
}

func TestSearchExcerptMatchOffsetsAndFallback(t *testing.T) {
	th := newThemeByName(DefaultTheme, true)
	docs := []searchDocument{
		{path: "unicode.md", content: "Intro line\nRead [Café guide](https://example.com) for details."},
		{path: "ascii.md", content: "Prefix before NeedleMatch suffix."},
	}
	unicodeHits := searchRun(context.Background(), docs, "CAFÉ", th, ansi.WcWidth)
	if len(unicodeHits) != 1 {
		t.Fatalf("unicode hits = %+v", unicodeHits)
	}
	u := unicodeHits[0]
	uRunes := []rune(u.excerpt)
	if u.matchLen != 4 || string(uRunes[u.matchStart:u.matchStart+u.matchLen]) != "Café" {
		t.Fatalf("unicode span [%d:%d] in %q", u.matchStart, u.matchStart+u.matchLen, u.excerpt)
	}

	asciiHits := searchRun(context.Background(), docs, "needlematch", th, ansi.WcWidth)
	if len(asciiHits) != 1 {
		t.Fatalf("ascii hits = %+v", asciiHits)
	}
	a := asciiHits[0]
	aRunes := []rune(a.excerpt)
	if a.matchLen != len("needlematch") || string(aRunes[a.matchStart:a.matchStart+a.matchLen]) != "NeedleMatch" {
		t.Fatalf("ascii span [%d:%d] in %q", a.matchStart, a.matchStart+a.matchLen, a.excerpt)
	}

	// Synthetic searchResult without precomputed matchStart/matchLen falls back to query matching.
	synthetic := searchResult{excerpt: "Read Café guide today"}
	start, length, ok := searchExcerptMatchRange(synthetic, "café")
	if !ok || start != 5 || length != 4 {
		t.Fatalf("fallback range = (%d, %d, %v), want (5, 4, true)", start, length, ok)
	}
	if _, _, ok := searchExcerptMatchRange(synthetic, "missing"); ok {
		t.Fatal("unexpected fallback match for missing query")
	}
}

func TestSearchNarrowExcerptTrimsLeadingContext(t *testing.T) {
	m := New(Options{Root: t.TempDir()})
	m.theme = newThemeByName(DefaultTheme, true)
	m.search.input = newSessionInput()
	m.search.input.SetValue("targetword")
	prefix := "this is a very long leading prefix before the actual "
	excerpt := prefix + "targetword appears in the middle"
	m.search.results = []searchResult{{
		document:   searchDocument{item: "draft", artifact: "proposal.md"},
		excerpt:    excerpt,
		matchStart: len([]rune(prefix)),
		matchLen:   len([]rune("targetword")),
	}}
	got := m.renderSearch(rect{w: 44, h: 8})
	var row string
	for _, line := range strings.Split(got, "\n") {
		if cellWidth(line, m.widthMethod) > 44 {
			t.Fatalf("line exceeds width 44: %q", line)
		}
		if strings.Contains(ansi.Strip(line), "▌ draft") {
			row = line
		}
	}
	if row == "" {
		t.Fatalf("missing result row:\n%s", got)
	}
	plain := ansi.Strip(row)
	if !strings.Contains(plain, "…") || !strings.Contains(plain, "targetword") {
		t.Fatalf("expected leading ellipsis and visible targetword, got %q", plain)
	}
	if !strings.Contains(row, "48;2;255;215;0") {
		t.Fatalf("missing highlight on targetword: %q", row)
	}
}

func TestSearchEmptyLoadingAndCounterStates(t *testing.T) {
	m := New(Options{Root: t.TempDir()})
	m.theme = newThemeByName(DefaultTheme, true)
	m.search.input = newSessionInput()

	// Empty query shows "type to search…" and "0 results".
	emptyFrame := ansi.Strip(m.renderSearch(rect{w: 60, h: 10}))
	if !strings.Contains(emptyFrame, "type to search…") || !strings.Contains(emptyFrame, "0 results") {
		t.Fatalf("empty state:\n%s", emptyFrame)
	}

	// Busy state shows "searching…".
	m.search.input.SetValue("foo")
	m.search.busy = true
	busyFrame := ansi.Strip(m.renderSearch(rect{w: 60, h: 10}))
	if strings.Count(busyFrame, "searching…") < 2 {
		t.Fatalf("busy state should show searching… in body and footer:\n%s", busyFrame)
	}

	// Non-empty query with zero results shows "no results".
	m.search.busy = false
	noMatchFrame := ansi.Strip(m.renderSearch(rect{w: 60, h: 10}))
	if !strings.Contains(noMatchFrame, "no results") || !strings.Contains(noMatchFrame, "0 results") {
		t.Fatalf("no-results state:\n%s", noMatchFrame)
	}

	// Results show "i of N" counter.
	m.search.results = []searchResult{
		{document: searchDocument{item: "a", artifact: "spec.md"}, excerpt: "foo one", matchStart: 0, matchLen: 3},
		{document: searchDocument{item: "b", artifact: "spec.md"}, excerpt: "foo two", matchStart: 0, matchLen: 3},
	}
	m.search.cursor = 1
	resFrame := ansi.Strip(m.renderSearch(rect{w: 60, h: 10}))
	if !strings.Contains(resFrame, "2 of 2") {
		t.Fatalf("expected 2 of 2 counter:\n%s", resFrame)
	}
}

func makeSearchScrollModel(t *testing.T, count int) Model {
	t.Helper()
	root := t.TempDir()
	m := New(Options{Root: root})
	m = step(t, m, tea.WindowSizeMsg{Width: 100, Height: 30})
	changes := make([]spec.Change, 0, count)
	for i := range count {
		id := fmt.Sprintf("change-%02d", i)
		p := filepath.Join(root, "openspec", "changes", id, "proposal.md")
		body := strings.Repeat("line\n", 40) + fmt.Sprintf("match %02d needle here", i)
		changes = append(changes, spec.Change{
			ID:        id,
			Dir:       filepath.Dir(p),
			Artifacts: []spec.Artifact{{Rel: "proposal.md", Path: p, Content: body}},
		})
	}
	m = step(t, m, loadedMsg{snap: &spec.Snapshot{Exists: true, Changes: changes}})
	m.openSearch()
	m.search.input.SetValue("needle")
	cmd := m.runSearch()
	m = step(t, m, cmd())
	if len(m.search.results) != count {
		t.Fatalf("got %d results, want %d", len(m.search.results), count)
	}
	return m
}

func TestSearchMouseWheelAndPaging(t *testing.T) {
	m := makeSearchScrollModel(t, 20)
	listH := searchLayout(m.searchRect()).listHeight
	if listH <= 0 || listH >= 20 {
		t.Fatalf("unexpected listHeight %d", listH)
	}
	origPanelCursor := m.cursors[panelChanges]
	origMainY := m.vp.YOffset()

	// Scroll wheel down past the bottom of the visible window.
	r := m.searchRect()
	for range listH + 2 {
		m = step(t, m, tea.MouseWheelMsg{X: r.x + 2, Y: r.y + 4, Button: tea.MouseWheelDown})
	}
	if m.search.cursor != listH+2 || m.search.offset != 3 {
		t.Fatalf("after wheel down: cursor=%d offset=%d (listH=%d)", m.search.cursor, m.search.offset, listH)
	}
	if m.cursors[panelChanges] != origPanelCursor || m.vp.YOffset() != origMainY {
		t.Fatalf("wheel leaked to background: panelCursor=%d mainY=%d", m.cursors[panelChanges], m.vp.YOffset())
	}

	// Scroll wheel up.
	m = step(t, m, tea.MouseWheelMsg{X: r.x + 2, Y: r.y + 4, Button: tea.MouseWheelUp})
	if m.search.cursor != listH+1 {
		t.Fatalf("after wheel up: cursor=%d, want %d", m.search.cursor, listH+1)
	}

	// Reset to top and test pgdown / pgup.
	m.search.cursor, m.search.offset = 0, 0
	m = step(t, m, tea.KeyPressMsg{Code: tea.KeyPgDown})
	if m.search.cursor != listH || m.search.offset != 1 {
		t.Fatalf("after pgdown: cursor=%d offset=%d (listH=%d)", m.search.cursor, m.search.offset, listH)
	}
	m = step(t, m, tea.KeyPressMsg{Code: tea.KeyPgUp})
	if m.search.cursor != 0 || m.search.offset != 0 {
		t.Fatalf("after pgup: cursor=%d offset=%d", m.search.cursor, m.search.offset)
	}
	if m.cursors[panelChanges] != origPanelCursor || m.vp.YOffset() != origMainY {
		t.Fatalf("paging leaked to background: panelCursor=%d mainY=%d", m.cursors[panelChanges], m.vp.YOffset())
	}

	// Ordinary letters j/k/q still type into input instead of navigating or quitting.
	m = step(t, m, key("j"))
	if !m.search.open || !strings.HasSuffix(m.search.input.Value(), "j") {
		t.Fatalf("expected j to edit search input, got open=%v value=%q", m.search.open, m.search.input.Value())
	}
}

func TestSearchMouseClickRowAndOutside(t *testing.T) {
	m := makeSearchScrollModel(t, 20)
	r := m.searchRect()
	layout := searchLayout(r)

	// Scroll so offset > 0 to verify scrolled row hit-testing.
	m.search.cursor = layout.listHeight + 2
	m.clampSearchCursor()
	if m.search.offset == 0 {
		t.Fatalf("expected positive offset, got %d", m.search.offset)
	}

	// Clicking inside input row or footer keeps Search open.
	m = step(t, m, tea.MouseClickMsg{X: r.x + 3, Y: r.y + 1, Button: tea.MouseLeft})
	if !m.search.open {
		t.Fatal("click in search input closed modal")
	}
	m = step(t, m, tea.MouseClickMsg{X: r.x + 3, Y: r.y + r.h - 2, Button: tea.MouseLeft})
	if !m.search.open {
		t.Fatal("click in search footer closed modal")
	}

	// Right-click outside modal does not dismiss Search.
	m = step(t, m, tea.MouseClickMsg{X: 0, Y: 0, Button: tea.MouseRight})
	if !m.search.open {
		t.Fatal("right-click dismissed search")
	}

	// Left-click the 2nd visible result row (index = offset + 1).
	wantIdx := m.search.offset + 1
	wantID := m.search.results[wantIdx].document.id
	m = step(t, m, tea.MouseClickMsg{X: r.x + 4, Y: layout.listStartRow + 1, Button: tea.MouseLeft})
	if m.search.open {
		t.Fatal("clicking result row did not close search")
	}
	if m.selected[panelChanges] != wantID || m.focus != panelMain || m.search.highlight == nil {
		t.Fatalf("clicked row did not open %q: selected=%q focus=%v highlight=%v", wantID, m.selected[panelChanges], m.focus, m.search.highlight)
	}

	// Reopen Search and left-click outside modal bounds (over main pane) to dismiss without changing state or starting selection.
	m.openSearch()
	m.search.busy = false
	beforeFocus := m.focus
	beforeSelected := m.selected[panelChanges]
	m = step(t, m, tea.MouseClickMsg{X: 1, Y: 1, Button: tea.MouseLeft})
	if m.search.open {
		t.Fatal("outside click did not dismiss search")
	}
	if m.focus != beforeFocus || m.selected[panelChanges] != beforeSelected || m.sel.dragging || m.sel.active {
		t.Fatalf("outside click mutated state: focus=%v selected=%q sel=%+v", m.focus, m.selected[panelChanges], m.sel)
	}
}

func TestSearchCompactFooterResizeAndOverlayExclusivity(t *testing.T) {
	root := t.TempDir()
	m := New(Options{Root: root})
	m = step(t, m, tea.WindowSizeMsg{Width: 120, Height: 30})
	p := filepath.Join(root, "openspec", "changes", "draft", "proposal.md")
	m = step(t, m, loadedMsg{snap: &spec.Snapshot{Exists: true, Changes: []spec.Change{{ID: "draft", Dir: filepath.Dir(p), Artifacts: []spec.Artifact{{Rel: "proposal.md", Path: p, Content: "needle"}}}}}})

	// Opening Search closes other overlays and reverts unsaved theme preview.
	m.openThemesOverlay()
	m.themeCursor = 1
	m.previewThemeAtCursor()
	if m.themeName == DefaultTheme {
		t.Fatal("expected previewed theme to differ from default")
	}
	m.openSearch()
	if m.showThemes || m.themeName != DefaultTheme {
		t.Fatalf("openSearch did not close/revert theme picker: showThemes=%v theme=%q", m.showThemes, m.themeName)
	}
	m.closeSearch()

	m.openHelpOverlay()
	m.openSearch()
	if m.showHelp {
		t.Fatal("openSearch did not close help overlay")
	}
	m.closeSearch()

	m.openSessionsOverlay()
	m.openSearch()
	if m.showSessions {
		t.Fatal("openSearch did not close sessions overlay")
	}

	// Wide terminal shows full hints including enter/click open.
	wideFrame := ansi.Strip(m.renderSearch(m.searchRect()))
	if !strings.Contains(wideFrame, "enter/click open") || !strings.Contains(wideFrame, "esc close") {
		t.Fatalf("wide footer missing hints:\n%s", wideFrame)
	}

	// Compact 60x16 shows whole priority hints without mid-token clipping, and tiny heights render safely.
	m = step(t, m, tea.WindowSizeMsg{Width: 60, Height: 16})
	compactFrame := ansi.Strip(m.renderSearch(m.searchRect()))
	if !strings.Contains(compactFrame, "enter open") || !strings.Contains(compactFrame, "esc close") {
		t.Fatalf("compact footer missing whole hints:\n%s", compactFrame)
	}
	for _, h := range []int{3, 4, 5, 6} {
		out := m.renderSearch(rect{w: 40, h: h})
		for _, line := range strings.Split(out, "\n") {
			if cellWidth(line, m.widthMethod) > 40 {
				t.Fatalf("tiny h=%d exceeded width: %q", h, line)
			}
		}
	}

	// Resize clamps search cursor & offset cleanly.
	m.search.results = make([]searchResult, 15)
	m.search.cursor = 14
	m.search.offset = 10
	m = step(t, m, tea.WindowSizeMsg{Width: 100, Height: 30})
	listH := searchLayout(m.searchRect()).listHeight
	if m.search.offset > len(m.search.results)-listH {
		t.Fatalf("resize did not clamp offset=%d (listH=%d)", m.search.offset, listH)
	}
}
