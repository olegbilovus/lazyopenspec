package ui

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/olegbilovus/lazyopenspec/internal/gitx"
	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

func writeLinkTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}

func makeLinkedRepo(t *testing.T) (string, Model) {
	t.Helper()
	root := t.TempDir()
	writeLinkTestFile(t, filepath.Join(root, "README.md"), "# External README\n\n## Install\n\nRun go install.\n")
	writeLinkTestFile(t, filepath.Join(root, "openspec", "config.yaml"), "schema: spec-driven\n")

	var filler strings.Builder
	for i := range 24 {
		fmt.Fprintf(&filler, "Filler paragraph line %d for scrolling tests.\n\n", i+1)
	}

	writeLinkTestFile(t, filepath.Join(root, "openspec", "specs", "spec-a", "spec.md"),
		"# Spec A\n\n## Purpose\n\nPrimary spec with links.\n\n"+
			"Links:\n"+
			"- [Go to Spec B](../spec-b/spec.md)\n"+
			"- [Go to Spec B Heading](../spec-b/spec.md#requirement-keyboard-selection)\n"+
			"- [Go to Spec B Missing](../spec-b/spec.md#does-not-exist)\n"+
			"- [Go to Design](../../changes/chg-a/design.md)\n"+
			"- [Go to Archive](../../changes/archive/2026-01-01-old-change/proposal.md)\n"+
			"- [Go to Config](../../config.yaml)\n"+
			"- [Jump to Architecture](#architecture)\n"+
			"- [Jump to Second Overview](#overview-1)\n"+
			"- [Jump to Missing](#does-not-exist)\n"+
			"- [External README](../../../README.md#install)\n"+
			"- [OpenSpec Site](https://example.org/docs)\n"+
			"- [Broken File](../missing/spec.md)\n\n"+
			filler.String()+
			"## Overview\n\nFirst overview body.\n\n"+
			"## Overview\n\nSecond overview body.\n\n"+
			"## Architecture\n\nArchitecture details.\n\n"+
			"## Requirements\n\n### Requirement: Alpha\n\nThe system SHALL work.\n\n#### Scenario: Basic\n\n- **WHEN** tested\n- **THEN** it passes\n\n"+
			filler.String())

	writeLinkTestFile(t, filepath.Join(root, "openspec", "specs", "spec-b", "spec.md"),
		"# Spec B\n\n## Purpose\n\nTarget spec.\n\n"+
			filler.String()+
			"## Requirements\n\n### Requirement: Keyboard selection\n\nThe viewer SHALL support keyboard selection.\n\n#### Scenario: Selecting lines\n\n- **WHEN** the user presses V\n- **THEN** selection starts\n\n"+
			"Back to [Spec A](../spec-a/spec.md) or [Spec C](../spec-c/spec.md).\n\n"+
			filler.String())

	writeLinkTestFile(t, filepath.Join(root, "openspec", "specs", "spec-c", "spec.md"),
		"# Spec C\n\n## Purpose\n\nThird spec.\n\n## Requirements\n\n### Requirement: Gamma\n\nThe system SHALL support gamma.\n\n#### Scenario: Gamma\n\n- **WHEN** opened\n- **THEN** visible\n")

	writeLinkTestFile(t, filepath.Join(root, "openspec", "changes", "chg-a", "proposal.md"),
		"# Proposal\n\n## Why\n\nTesting change links.\n\nSee [Spec A](../../specs/spec-a/spec.md), [Design](design.md), and [Impact](#impact).\n\n"+
			filler.String()+
			"## Impact\n\nImpact details.\n\n"+
			filler.String())
	writeLinkTestFile(t, filepath.Join(root, "openspec", "changes", "chg-a", "design.md"),
		"# Design\n\n## Architecture\n\nDesign details.\n")

	writeLinkTestFile(t, filepath.Join(root, "openspec", "changes", "archive", "2026-01-01-old-change", "proposal.md"),
		"# Archived Proposal\n\n## Why\n\nOld archived change.\n")

	snap, err := spec.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	m := New(Options{Root: root, Interval: time.Hour})
	m = step(t, step(t, m, tea.WindowSizeMsg{Width: 120, Height: 26}), loadedMsg{snap: snap})
	return root, m
}

func selectSpecByID(t *testing.T, m Model, id string) Model {
	t.Helper()
	m = step(t, m, key("2"))
	idx := m.indexOf(panelSpecs, id)
	if idx < 0 {
		t.Fatalf("spec %q not found in Specs panel", id)
	}
	m.cursors[panelSpecs] = idx
	m.selected[panelSpecs] = id
	m.lastList = panelSpecs
	m.fromActivity = false
	m.activeActivity = activityRowID{}
	m = step(t, m, key("enter"))
	return m
}

func TestLinkLaunchers(t *testing.T) {
	m := fixtureModel(t, 120, 30)
	dir := t.TempDir()
	path := filepath.Join(dir, "target.md")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	m.docSource = filepath.Join(dir, "spec.md")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("VISUAL", exe)
	var editorArgs []string
	m.linkEditor = func(args []string) tea.Cmd { editorArgs = args; return nil }
	m.openMarkdownLink("target.md#section")
	if len(editorArgs) != 2 || editorArgs[1] != path {
		t.Fatalf("editor args (fragment must be stripped): %#v", editorArgs)
	}
	var browserName string
	var browserArguments []string
	m.linkBrowser = func(name string, args []string) tea.Cmd {
		browserName, browserArguments = name, args
		return func() tea.Msg { return editorDoneMsg{errors.New("launch failed")} }
	}
	url := "https://example.org/a?x=1&y=2"
	cmd := m.openMarkdownLink(url)
	wantName, wantArgs := browserArgs(url)
	if browserName != wantName || !reflect.DeepEqual(browserArguments, wantArgs) {
		t.Fatalf("browser args: %q %#v", browserName, browserArguments)
	}
	m = step(t, m, cmd())
	if m.err == nil || m.err.Error() != "launch failed" {
		t.Fatalf("launch error not reported: %v", m.err)
	}
}

func TestLinkClickAndSelection(t *testing.T) {
	m := noOpCopyModel(t, 120, 30)
	vp := m.mainViewportRect()
	row := m.tocRows
	m.docLinks = []linkSpan{{row, 2, 5, "missing.md"}}
	m.docSource = filepath.Join(t.TempDir(), "spec.md")
	m.vp.SetYOffset(0)
	click := tea.MouseClickMsg{X: vp.x + 2, Y: vp.y + row, Button: tea.MouseLeft, Mod: tea.ModCtrl}
	m = step(t, m, click)
	if m.err == nil || m.sel.dragging {
		t.Fatalf("expected error without selection, got %v and %#v", m.err, m.sel)
	}
	m.err = nil
	click.Mod = 0
	m = step(t, m, click)
	if !m.sel.dragging || m.err != nil {
		t.Fatalf("ordinary click should start selection: %#v, %v", m.sel, m.err)
	}
	m.sel = selection{}
	click.Mod = tea.ModCtrl
	click.X = vp.x + 8
	m = step(t, m, click)
	if !m.sel.dragging || m.err != nil {
		t.Fatalf("outside click should start selection: %#v, %v", m.sel, m.err)
	}
}

func TestDiffClearsLinkSpans(t *testing.T) {
	m := fixtureModel(t, 120, 30)
	m.docLinks = []linkSpan{{0, 0, 2, "target.md"}}
	m.docLinkItems = []docLink{{label: "target", target: "target.md", line: 0}}
	m.diffMode = true
	m.syncMain()
	if len(m.docLinks) != 0 || len(m.docLinkItems) != 0 {
		t.Fatalf("diff retained links: spans=%#v items=%#v", m.docLinks, m.docLinkItems)
	}
}

func TestRenderedLinkSpans(t *testing.T) {
	content := "a " + ansi.SetHyperlink("one", "") + "界x\ny" + ansi.ResetHyperlink() + " " + ansi.SetHyperlink("two", "") + "界x" + ansi.ResetHyperlink()
	want := []linkSpan{{0, 2, 5, "one"}, {1, 0, 1, "one"}, {1, 2, 5, "two"}}
	if got := renderedLinkSpans(content, ansi.WcWidth); !reflect.DeepEqual(got, want) {
		t.Fatalf("spans = %#v, want %#v", got, want)
	}
	if got := removeLinkMarkers(content, ansi.WcWidth); strings.Contains(got, "\x1b]8;") || got != "a 界x\ny 界x" {
		t.Fatalf("markers not removed: %q", got)
	}
}

func TestResolveLinkTarget(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "with space.md")
	if err := os.WriteFile(path, []byte("text"), 0600); err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(dir, "nested", "spec.md")

	got, err := resolveLinkTarget(source, "../with%20space.md")
	if err != nil || got.kind != linkLocal || got.target != path || got.fragment != "" {
		t.Fatalf("local = %#v, %v", got, err)
	}
	got, err = resolveLinkTarget(source, "../with%20space.md#part%20one")
	if err != nil || got.kind != linkLocal || got.target != path || got.fragment != "part one" {
		t.Fatalf("local+fragment = %#v, %v", got, err)
	}
	got, err = resolveLinkTarget(source, "https://example.com/a?q=1#x")
	if err != nil || got.kind != linkWeb || got.target != "https://example.com/a?q=1#x" {
		t.Fatalf("web = %#v, %v", got, err)
	}
	for _, tc := range []struct {
		raw  string
		want string
	}{
		{"#fragment", "fragment"},
		{"./#fragment", "fragment"},
		{".#fragment", "fragment"},
		{"./#my%20heading", "my heading"},
	} {
		got, err = resolveLinkTarget(source, tc.raw)
		if err != nil || got.kind != linkAnchor || got.fragment != tc.want {
			t.Fatalf("anchor(%q) = %#v, %v; want fragment %q", tc.raw, got, err, tc.want)
		}
	}
	for _, target := range []string{
		"", "#", "./#", "missing.md", "../",
		"javascript:alert(1)", "mailto:a@example.com", "file:///etc/passwd",
		"https://", "../with%20space.md?x=1", "with%20space.md#part",
	} {
		if got, err := resolveLinkTarget(source, target); err == nil {
			t.Errorf("expected error for %q, got %#v", target, got)
		}
	}
}

func TestResolveLinkTargetFromWorktree(t *testing.T) {
	root := t.TempDir()
	for _, worktree := range []string{"main", "linked"} {
		dir := filepath.Join(root, worktree)
		if err := os.MkdirAll(filepath.Join(dir, "openspec", "changes", "demo"), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "target.md"), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	source := filepath.Join(root, "linked", "openspec", "changes", "demo", "proposal.md")
	got, err := resolveLinkTarget(source, "../../../target.md#top")
	want := filepath.Join(root, "linked", "target.md")
	if err != nil || got.kind != linkLocal || got.target != want || got.fragment != "top" {
		t.Fatalf("worktree target = %#v, %v; want %q #top", got, err, want)
	}
}

func TestWindowsAbsoluteLink(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows path syntax")
	}
	path := filepath.Join(t.TempDir(), "absolute.md")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	got, err := resolveLinkTarget("irrelevant.md", filepath.ToSlash(path))
	if err != nil || got.kind != linkLocal || got.target != path || got.fragment != "" {
		t.Fatalf("absolute target = %#v, %v", got, err)
	}
	got, err = resolveLinkTarget("irrelevant.md", filepath.ToSlash(path)+"#section")
	if err != nil || got.kind != linkLocal || got.target != path || got.fragment != "section" {
		t.Fatalf("absolute target+fragment = %#v, %v", got, err)
	}
}

func TestRenderedLinkSpansGlamour(t *testing.T) {
	r := newMDRenderer()
	th := newThemeByName(DefaultTheme, true)
	content := r.render("links.md", time.Time{}, "[same](first.md) [same][ref]\n\n[ref]: second.md\n", 80, th, mdDocGeneric)
	spans := renderedLinkSpans(content, ansi.WcWidth)
	found := map[string]bool{}
	for _, span := range spans {
		found[span.target] = true
	}
	if !found["first.md"] || !found["second.md"] {
		t.Fatalf("missing links in spans %#v, rendered %q", spans, content)
	}
}

func TestRenderedLinkSpansWrappedAutolink(t *testing.T) {
	r := newMDRenderer()
	th := newThemeByName(DefaultTheme, true)
	content := r.render("links.md", time.Time{}, "[a long label that should wrap over multiple lines](file.md)\n\n<https://example.org>\n", 24, th, mdDocGeneric)
	spans, links := extractDocumentLinks(content, ansi.WcWidth)
	lines := map[int]bool{}
	web := false
	for _, span := range spans {
		if span.target == "file.md" {
			lines[span.line] = true
		}
		web = web || span.target == "https://example.org"
	}
	if len(lines) < 2 || !web {
		t.Fatalf("wrapped link or autolink missing: %#v; rendered %q", spans, content)
	}
	if len(links) != 2 {
		t.Fatalf("expected 2 logical links, got %#v", links)
	}
	if links[0].label != "a long label that should wrap over multiple lines" || links[0].target != "file.md" {
		t.Fatalf("wrapped logical link = %#v", links[0])
	}
	if links[1].label != "https://example.org" || links[1].target != "https://example.org" {
		t.Fatalf("autolink logical link = %#v", links[1])
	}
}

func TestExtractDocumentLinksFormattingAndDuplicates(t *testing.T) {
	r := newMDRenderer()
	th := newThemeByName(DefaultTheme, true)
	src := strings.Join([]string{
		"[**bold** and `code`](fmt.md)",
		"",
		"[First](same.md) [Second](same.md)",
		"",
		"- [Item One](same.md)",
		"- [Item Two](same.md)",
	}, "\n")
	content := r.render("links.md", time.Time{}, src, 80, th, mdDocGeneric)
	_, links := extractDocumentLinks(content, ansi.WcWidth)
	if len(links) != 5 {
		t.Fatalf("expected 5 logical links, got %d: %#v", len(links), links)
	}
	wantLabels := []string{"bold and code", "First", "Second", "Item One", "Item Two"}
	wantTargets := []string{"fmt.md", "same.md", "same.md", "same.md", "same.md"}
	for i := range wantLabels {
		if links[i].label != wantLabels[i] || links[i].target != wantTargets[i] {
			t.Errorf("link[%d] = %#v, want label=%q target=%q", i, links[i], wantLabels[i], wantTargets[i])
		}
	}
}

func TestRenderedFragmentLink(t *testing.T) {
	r := newMDRenderer()
	th := newThemeByName(DefaultTheme, true)
	content := r.render("links.md", time.Time{}, "[section](#section)", 80, th, mdDocGeneric)
	spans, links := extractDocumentLinks(content, ansi.WcWidth)
	if len(spans) == 0 || spans[0].target != "./#section" {
		t.Fatalf("fragment link missing: %#v; rendered %q", spans, content)
	}
	if len(links) != 1 || links[0].label != "section" || links[0].target != "./#section" {
		t.Fatalf("logical fragment link = %#v", links)
	}
}

func TestLinkSpansResizeAndLiveContent(t *testing.T) {
	r := newMDRenderer()
	th := newThemeByName(DefaultTheme, true)
	stamp := time.Time{}
	src := "[a long label that wraps in a narrow pane](first.md)"
	for _, width := range []int{24, 80} {
		spans := renderedLinkSpans(r.render("doc.md", stamp, src, width, th, mdDocGeneric), ansi.WcWidth)
		if len(spans) == 0 || spans[0].target != "first.md" {
			t.Fatalf("width %d: %#v", width, spans)
		}
	}
	changed := renderedLinkSpans(r.render("doc.md", stamp, "[a new label](second.md)", 80, th, mdDocGeneric), ansi.WcWidth)
	if len(changed) == 0 || changed[0].target != "second.md" {
		t.Fatalf("stale spans: %#v", changed)
	}
}

func TestScrolledLinkClick(t *testing.T) {
	m := fixtureModel(t, 120, 20)
	m.docSource = filepath.Join(t.TempDir(), "doc.md")
	m.docLinks = []linkSpan{{5, 2, 5, "missing.md"}}
	m.vp.SetYOffset(5)
	if m.vp.YOffset() != 5 {
		t.Skip("fixture does not have enough scrollable lines")
	}
	vp := m.mainViewportRect()
	m = step(t, m, tea.MouseClickMsg{X: vp.x + 2, Y: vp.y, Button: tea.MouseLeft, Mod: tea.ModCtrl})
	if m.err == nil {
		t.Fatal("scrolled click did not activate link")
	}
}

func TestOpenSpecLinkRoutingWithoutEditor(t *testing.T) {
	// Ensure tracked OpenSpec links navigate in-app even when NO editor exists in PATH.
	t.Setenv("PATH", "")
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "")

	root, m := makeLinkedRepo(t)
	m = selectSpecByID(t, m, "spec-a")

	var editorCalled bool
	m.linkEditor = func([]string) tea.Cmd { editorCalled = true; return nil }

	// 1. Cross-spec link -> Spec B in Markdown view, Main focused.
	m.openMarkdownLink("../spec-b/spec.md")
	if m.err != nil {
		t.Fatalf("cross-spec link failed: %v", m.err)
	}
	if editorCalled {
		t.Fatal("tracked OpenSpec link must not invoke external editor")
	}
	if m.focus != panelMain || m.lastList != panelSpecs || m.selected[panelSpecs] != "spec-b" || m.tabs[targetKey(panelSpecs, "spec-b")] != "spec.md" {
		t.Fatalf("unexpected target after cross-spec link: focus=%v lastList=%v sel=%q tab=%q", m.focus, m.lastList, m.selected[panelSpecs], m.tabs[targetKey(panelSpecs, "spec-b")])
	}

	// 2. Link to active change artifact (design.md).
	m = selectSpecByID(t, m, "spec-a")
	m.openMarkdownLink("../../changes/chg-a/design.md")
	if m.err != nil || m.lastList != panelChanges || m.selected[panelChanges] != "chg-a" || m.tabs[targetKey(panelChanges, "chg-a")] != "design.md" || m.focus != panelMain {
		t.Fatalf("change link failed: err=%v lastList=%v sel=%q tab=%q focus=%v", m.err, m.lastList, m.selected[panelChanges], m.tabs[targetKey(panelChanges, "chg-a")], m.focus)
	}

	// 3. Link to archived change artifact.
	m = selectSpecByID(t, m, "spec-a")
	m.openMarkdownLink("../../changes/archive/2026-01-01-old-change/proposal.md")
	if m.err != nil || m.lastList != panelArchive || m.selected[panelArchive] != "2026-01-01-old-change" || m.tabs[targetKey(panelArchive, "2026-01-01-old-change")] != "proposal.md" {
		t.Fatalf("archive link failed: err=%v lastList=%v sel=%q tab=%q", m.err, m.lastList, m.selected[panelArchive], m.tabs[targetKey(panelArchive, "2026-01-01-old-change")])
	}

	// 4. Link to project config.yaml.
	m = selectSpecByID(t, m, "spec-a")
	m.openMarkdownLink("../../config.yaml")
	if m.err != nil || m.lastList != panelSpecs || m.selected[panelSpecs] != spec.ConfigID || m.tabs[targetKey(panelSpecs, spec.ConfigID)] != "config.yaml" {
		t.Fatalf("config link failed: err=%v lastList=%v sel=%q tab=%q", m.err, m.lastList, m.selected[panelSpecs], m.tabs[targetKey(panelSpecs, spec.ConfigID)])
	}

	// 5. External local file outside openspec/ falls back to editor (and reports missing editor when PATH is empty).
	m = selectSpecByID(t, m, "spec-a")
	m.openMarkdownLink("../../../README.md#install")
	if m.err == nil || !strings.Contains(m.err.Error(), "editor executable not found") {
		t.Fatalf("expected missing editor error for non-OpenSpec file, got %v", m.err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("VISUAL", exe)
	var gotArgs []string
	m.linkEditor = func(args []string) tea.Cmd { gotArgs = args; return nil }
	m.openMarkdownLink("../../../README.md#install")
	wantReadme := filepath.Join(root, "README.md")
	if m.err != nil || len(gotArgs) != 2 || gotArgs[1] != wantReadme {
		t.Fatalf("non-OpenSpec fallback args = %#v (err=%v), want path %q", gotArgs, m.err, wantReadme)
	}
}

func TestOpenSpecLinkRevealsFilterHiddenTarget(t *testing.T) {
	_, m := makeLinkedRepo(t)
	m = selectSpecByID(t, m, "spec-a")
	m.filters[panelSpecs] = "spec-a"
	m.filterCache[panelSpecs] = filterIndexCache{}
	if m.indexOf(panelSpecs, "spec-b") >= 0 {
		t.Fatal("expected spec-b to be hidden by filter")
	}

	m.openMarkdownLink("../spec-b/spec.md")
	if m.err != nil {
		t.Fatalf("filter-hidden link failed: %v", m.err)
	}
	if m.selected[panelSpecs] != "spec-b" || m.filterReveal[panelSpecs] != "spec-b" {
		t.Fatalf("expected spec-b revealed and selected, got sel=%q reveal=%q", m.selected[panelSpecs], m.filterReveal[panelSpecs])
	}
}

func TestOpenSpecLinkRoutingInLinkedWorktree(t *testing.T) {
	base := t.TempDir()
	mainRoot := filepath.Join(base, "main")
	linkedRoot := filepath.Join(base, "linked")

	sharedSpec := "# Shared\n\n## Purpose\n\nIdentical across worktrees.\n\n## Requirements\n\n### Requirement: Shared\n\nThe system SHALL work.\n\n#### Scenario: Ok\n\n- **WHEN** run\n- **THEN** ok\n"
	writeLinkTestFile(t, filepath.Join(mainRoot, "openspec", "specs", "shared", "spec.md"), sharedSpec)
	writeLinkTestFile(t, filepath.Join(linkedRoot, "openspec", "specs", "shared", "spec.md"), sharedSpec)
	writeLinkTestFile(t, filepath.Join(linkedRoot, "openspec", "specs", "wt-only", "spec.md"),
		"# WT Only\n\n## Purpose\n\nWorktree-only spec.\n\n## Requirements\n\n### Requirement: WT\n\nThe system SHALL route worktree links.\n\n#### Scenario: Route\n\n- **WHEN** clicked\n- **THEN** routed\n")
	writeLinkTestFile(t, filepath.Join(linkedRoot, "openspec", "changes", "wt-change", "proposal.md"),
		"# WT Change\n\n## Why\n\nSee [WT Spec](../../specs/wt-only/spec.md) and [Shared](../../specs/shared/spec.md).\n")

	mainSnap, err := spec.Load(mainRoot)
	if err != nil {
		t.Fatal(err)
	}
	linkedSnap, err := spec.Load(linkedRoot)
	if err != nil {
		t.Fatal(err)
	}

	m := New(Options{
		Sessions: []SessionTarget{
			{Root: mainRoot, Display: mainRoot},
			{Root: linkedRoot, Display: linkedRoot},
		},
		Interval: time.Hour,
	})
	m.sessions[0].group, m.sessions[1].group = "repo-group", "repo-group"
	m.sessions[0].worktree = gitx.Worktree{Root: mainRoot, Branch: "main"}
	m.sessions[1].worktree = gitx.Worktree{Root: linkedRoot, Branch: "feature"}
	m = step(t, m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m = step(t, m, loadedMsg{sessionID: m.sessions[0].id, snap: mainSnap})
	m = step(t, m, loadedMsg{sessionID: m.sessions[1].id, snap: linkedSnap})

	if m.repositoryView == nil {
		t.Fatal("expected combined repositoryView")
	}

	// Open linked worktree's wt-change/proposal.md.
	wtChangeID := m.viewID(itemOrigin{session: m.sessions[1].id, native: "wt-change", panel: panelChanges})
	if idx := m.indexOf(panelChanges, wtChangeID); idx < 0 {
		t.Fatalf("wt-change not found in combined Changes")
	} else {
		m.cursors[panelChanges] = idx
		m.selected[panelChanges] = wtChangeID
		m.lastList = panelChanges
		m = step(t, m, key("enter"))
	}

	// Follow link to worktree-only spec.
	m.openMarkdownLink("../../specs/wt-only/spec.md")
	wantWT := m.viewID(itemOrigin{session: m.sessions[1].id, native: "wt-only", panel: panelSpecs})
	if m.err != nil || m.lastList != panelSpecs || m.selected[panelSpecs] != wantWT {
		t.Fatalf("wt-only link failed: err=%v panel=%v sel=%q want=%q", m.err, m.lastList, m.selected[panelSpecs], wantWT)
	}

	// Navigate back to wt-change, then follow link to deduplicated shared spec.
	m = step(t, m, tea.KeyPressMsg{Code: tea.KeyBackspace})
	if m.selected[panelChanges] != wtChangeID {
		t.Fatalf("back from wt-only: sel=%q want=%q", m.selected[panelChanges], wtChangeID)
	}
	m.openMarkdownLink("../../specs/shared/spec.md")
	wantShared := m.viewID(itemOrigin{session: m.sessions[1].id, native: "shared", panel: panelSpecs})
	if m.err != nil || m.lastList != panelSpecs || m.selected[panelSpecs] != wantShared {
		t.Fatalf("deduplicated shared spec link failed: err=%v panel=%v sel=%q want=%q", m.err, m.lastList, m.selected[panelSpecs], wantShared)
	}
}

func TestNavigationHistoryBackForwardCapAndDeletedTargets(t *testing.T) {
	_, m := makeLinkedRepo(t)
	m = selectSpecByID(t, m, "spec-a")

	// Scroll down spec-a before jumping.
	m.vp.SetYOffset(8)
	priorY := m.vp.YOffset()
	if priorY == 0 {
		t.Fatal("expected spec-a to be scrollable")
	}

	// Failed link does NOT push history.
	m.openMarkdownLink("../missing/spec.md")
	if m.err == nil || len(m.navBack) != 0 {
		t.Fatalf("failed link should report error without pushing history: err=%v back=%d", m.err, len(m.navBack))
	}

	// Jump spec-a -> spec-b.
	m.openMarkdownLink("../spec-b/spec.md")
	if m.selected[panelSpecs] != "spec-b" || len(m.navBack) != 1 {
		t.Fatalf("expected spec-b with 1 back entry, got sel=%q back=%d", m.selected[panelSpecs], len(m.navBack))
	}

	// Back via backspace restores spec-a and exact scroll offset.
	m = step(t, m, tea.KeyPressMsg{Code: tea.KeyBackspace})
	if m.selected[panelSpecs] != "spec-a" || m.vp.YOffset() != priorY {
		t.Fatalf("backspace failed: sel=%q y=%d want spec-a y=%d", m.selected[panelSpecs], m.vp.YOffset(), priorY)
	}
	if len(m.navForward) != 1 {
		t.Fatalf("expected 1 forward entry, got %d", len(m.navForward))
	}

	// Forward via alt+right returns to spec-b.
	m = step(t, m, tea.KeyPressMsg{Code: tea.KeyRight, Mod: tea.ModAlt})
	if m.selected[panelSpecs] != "spec-b" || len(m.navBack) != 1 || len(m.navForward) != 0 {
		t.Fatalf("alt+right failed: sel=%q back=%d fwd=%d", m.selected[panelSpecs], len(m.navBack), len(m.navForward))
	}

	// Back via ctrl+o and alt+left.
	m = step(t, m, tea.KeyPressMsg{Code: 'o', Mod: tea.ModCtrl})
	if m.selected[panelSpecs] != "spec-a" || m.vp.YOffset() != priorY {
		t.Fatalf("ctrl+o failed: sel=%q y=%d", m.selected[panelSpecs], m.vp.YOffset())
	}
	m = step(t, m, tea.KeyPressMsg{Code: tea.KeyRight, Mod: tea.ModAlt})
	m = step(t, m, tea.KeyPressMsg{Code: tea.KeyLeft, Mod: tea.ModAlt})
	if m.selected[panelSpecs] != "spec-a" || m.vp.YOffset() != priorY {
		t.Fatalf("alt+left failed: sel=%q y=%d", m.selected[panelSpecs], m.vp.YOffset())
	}

	// History cap at 64 entries.
	for range 70 {
		m.openMarkdownLink("../spec-b/spec.md")
		m.openMarkdownLink("../spec-a/spec.md")
	}
	if len(m.navBack) != maxNavHistory {
		t.Fatalf("navBack len = %d, want cap %d", len(m.navBack), maxNavHistory)
	}

	// Deleted intermediate target is skipped cleanly.
	m.navBack, m.navForward = nil, nil
	m = selectSpecByID(t, m, "spec-a")
	m.openMarkdownLink("../spec-b/spec.md")
	m.openMarkdownLink("../spec-c/spec.md")
	if m.selected[panelSpecs] != "spec-c" || len(m.navBack) != 2 {
		t.Fatalf("setup failed: sel=%q back=%d", m.selected[panelSpecs], len(m.navBack))
	}
	nextSnap := *m.snap
	nextSnap.Specs = []spec.Spec{}
	for _, sp := range m.snap.Specs {
		if sp.ID != "spec-b" {
			nextSnap.Specs = append(nextSnap.Specs, sp)
		}
	}
	m = step(t, m, loadedMsg{snap: &nextSnap})
	m = step(t, m, tea.KeyPressMsg{Code: tea.KeyBackspace})
	if m.selected[panelSpecs] != "spec-a" {
		t.Fatalf("expected back to skip deleted spec-b and land on spec-a, got %q", m.selected[panelSpecs])
	}

	// All history entries deleted -> view remains intact without crashing.
	m.navBack = []navLocation{{panel: panelSpecs, itemID: "gone-spec", tabKey: "spec.md"}}
	m = step(t, m, tea.KeyPressMsg{Code: tea.KeyBackspace})
	if m.selected[panelSpecs] != "spec-a" || len(m.navBack) != 0 {
		t.Fatalf("expected view intact on all-stale back, got sel=%q back=%d", m.selected[panelSpecs], len(m.navBack))
	}
}

func TestNavigationHistoryFromActivity(t *testing.T) {
	_, m := makeLinkedRepo(t)
	// Focus Activity (seeded with active change chg-a/proposal.md as v1).
	m = step(t, m, key("4"))
	found := false
	for i := range m.count(panelActivity) {
		row, ok := m.activityRowAt(i)
		if ok && m.activity[row.entryIdx].event.Rel == "proposal.md" {
			m.cursors[panelActivity] = i
			m.activateActivityRow(i)
			found = true
			break
		}
	}
	if !found || !m.fromActivity {
		t.Fatalf("failed to activate Activity proposal.md row: found=%v fromActivity=%v", found, m.fromActivity)
	}
	m = step(t, m, key("0"))
	wantAct := m.activeActivity
	m.openMarkdownLink("../../specs/spec-a/spec.md")
	if m.fromActivity || m.selected[panelSpecs] != "spec-a" {
		t.Fatalf("expected jump from Activity to spec-a, got fromActivity=%v sel=%q", m.fromActivity, m.selected[panelSpecs])
	}

	// Press backspace -> returns to captured Activity version!
	m = step(t, m, tea.KeyPressMsg{Code: tea.KeyBackspace})
	if !m.fromActivity || m.activeActivity != wantAct {
		t.Fatalf("expected Activity version %#v restored, got fromActivity=%v active=%#v", wantAct, m.fromActivity, m.activeActivity)
	}

	// Same-document #fragment inside an Activity version scrolls to heading and back restores scroll.
	m.vp.SetYOffset(0)
	m.openMarkdownLink("#impact")
	if m.err != nil || !m.fromActivity || m.vp.YOffset() == 0 {
		t.Fatalf("Activity same-doc #impact failed: err=%v fromActivity=%v y=%d", m.err, m.fromActivity, m.vp.YOffset())
	}
	if !strings.Contains(ansi.Strip(m.docLines[m.vp.YOffset()]), "Impact") {
		t.Fatalf("Activity #impact landed on %q", ansi.Strip(m.docLines[m.vp.YOffset()]))
	}
	m = step(t, m, tea.KeyPressMsg{Code: tea.KeyBackspace})
	if !m.fromActivity || m.vp.YOffset() != 0 {
		t.Fatalf("Activity back after #impact failed: fromActivity=%v y=%d", m.fromActivity, m.vp.YOffset())
	}
}

func TestHeadingAnchorNavigation(t *testing.T) {
	_, m := makeLinkedRepo(t)
	m = selectSpecByID(t, m, "spec-a")

	// 1. Same-document anchor with TOC expanded.
	expandedTOC := m.tocRows
	if expandedTOC == 0 {
		t.Fatal("expected expanded TOC rows on spec-a")
	}
	m.vp.SetYOffset(0)
	m.openMarkdownLink("./#architecture")
	if m.err != nil {
		t.Fatalf("same-doc #architecture failed: %v", m.err)
	}
	archExpandedY := m.vp.YOffset()
	if archExpandedY <= expandedTOC {
		t.Fatalf("expected #architecture below TOC (%d), got %d", expandedTOC, archExpandedY)
	}
	if !strings.Contains(ansi.Strip(m.docLines[archExpandedY]), "Architecture") {
		t.Fatalf("row %d does not contain Architecture heading: %q", archExpandedY, ansi.Strip(m.docLines[archExpandedY]))
	}

	// Back restores prior scroll (0).
	m = step(t, m, tea.KeyPressMsg{Code: tea.KeyBackspace})
	if m.vp.YOffset() != 0 {
		t.Fatalf("expected back to restore scroll 0, got %d", m.vp.YOffset())
	}

	// 2. Duplicate headings resolve distinct rows (#overview vs #overview-1).
	m.openMarkdownLink("#overview")
	yFirst := m.vp.YOffset()
	m.openMarkdownLink("#overview-1")
	ySecond := m.vp.YOffset()
	if m.err != nil || ySecond <= yFirst {
		t.Fatalf("duplicate heading rows invalid: first=%d second=%d err=%v", yFirst, ySecond, m.err)
	}
	if !strings.Contains(ansi.Strip(m.docLines[yFirst]), "Overview") || !strings.Contains(ansi.Strip(m.docLines[ySecond]), "Overview") {
		t.Fatalf("expected Overview headings at %d and %d", yFirst, ySecond)
	}

	// 3. Collapsed TOC shifts target row cleanly by delta in m.tocRows.
	m = step(t, m, key("O")) // collapse TOC
	collapsedTOC := m.tocRows
	if collapsedTOC >= expandedTOC {
		t.Fatalf("expected collapsed TOC (%d) < expanded TOC (%d)", collapsedTOC, expandedTOC)
	}
	m.vp.SetYOffset(0)
	m.openMarkdownLink("#architecture")
	archCollapsedY := m.vp.YOffset()
	if archCollapsedY != archExpandedY-(expandedTOC-collapsedTOC) {
		t.Fatalf("collapsed #architecture row = %d, want %d", archCollapsedY, archExpandedY-(expandedTOC-collapsedTOC))
	}

	// 4. Missing same-document fragment keeps scroll position, does not push history, and sets error.
	backBefore := len(m.navBack)
	yBefore := m.vp.YOffset()
	m.openMarkdownLink("#does-not-exist")
	if m.err == nil || !strings.Contains(m.err.Error(), "heading not found: #does-not-exist") {
		t.Fatalf("expected missing heading error, got %v", m.err)
	}
	if m.vp.YOffset() != yBefore || len(m.navBack) != backBefore {
		t.Fatalf("missing same-doc anchor altered state: y=%d (want %d), back=%d (want %d)", m.vp.YOffset(), yBefore, len(m.navBack), backBefore)
	}

	// 5. Cross-file link with Requirement: slug opens spec-b and scrolls directly to heading.
	m.openMarkdownLink("../spec-b/spec.md#requirement-keyboard-selection")
	if m.err != nil || m.selected[panelSpecs] != "spec-b" {
		t.Fatalf("cross-file fragment failed: err=%v sel=%q", m.err, m.selected[panelSpecs])
	}
	gotY := m.vp.YOffset()
	if gotY <= m.tocRows || !strings.Contains(ansi.Strip(m.docLines[gotY]), "Keyboard selection") {
		t.Fatalf("cross-file fragment row %d (toc=%d) missing heading: %q", gotY, m.tocRows, ansi.Strip(m.docLines[gotY]))
	}

	// 6. Cross-file link with missing fragment opens target at top and reports error.
	m = selectSpecByID(t, m, "spec-a")
	m.openMarkdownLink("../spec-b/spec.md#does-not-exist")
	if m.selected[panelSpecs] != "spec-b" || m.vp.YOffset() != 0 {
		t.Fatalf("cross-file missing fragment should open spec-b at top: sel=%q y=%d", m.selected[panelSpecs], m.vp.YOffset())
	}
	if m.err == nil || !strings.Contains(m.err.Error(), "heading not found: #does-not-exist") {
		t.Fatalf("expected missing heading error on cross-file target, got %v", m.err)
	}
}
