package ui

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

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
	m.openMarkdownLink("target.md")
	if len(editorArgs) != 2 || editorArgs[1] != path {
		t.Fatalf("editor args: %#v", editorArgs)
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
	m.diffMode = true
	m.syncMain()
	if len(m.docLinks) != 0 {
		t.Fatalf("diff retained link spans: %#v", m.docLinks)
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
	got, web, err := resolveLinkTarget(source, "../with%20space.md")
	if err != nil || web || got != path {
		t.Fatalf("local = %q, %v, %v", got, web, err)
	}
	got, web, err = resolveLinkTarget(source, "https://example.com/a?q=1#x")
	if err != nil || !web || got != "https://example.com/a?q=1#x" {
		t.Fatalf("web = %q, %v, %v", got, web, err)
	}
	for _, target := range []string{"#fragment", "missing.md", "../", "javascript:alert(1)", "with%20space.md#part"} {
		if _, _, err := resolveLinkTarget(source, target); err == nil {
			t.Errorf("expected error for %q", target)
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
	got, _, err := resolveLinkTarget(source, "../../../target.md")
	want := filepath.Join(root, "linked", "target.md")
	if err != nil || got != want {
		t.Fatalf("worktree target = %q, %v; want %q", got, err, want)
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
	got, web, err := resolveLinkTarget("irrelevant.md", filepath.ToSlash(path))
	if err != nil || web || got != path {
		t.Fatalf("absolute target = %q, %v, %v", got, web, err)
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
	spans := renderedLinkSpans(content, ansi.WcWidth)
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
}

func TestRenderedFragmentLink(t *testing.T) {
	r := newMDRenderer()
	th := newThemeByName(DefaultTheme, true)
	content := r.render("links.md", time.Time{}, "[section](#section)", 80, th, mdDocGeneric)
	spans := renderedLinkSpans(content, ansi.WcWidth)
	if len(spans) == 0 || spans[0].target != "./#section" {
		t.Fatalf("fragment link missing: %#v; rendered %q", spans, content)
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
