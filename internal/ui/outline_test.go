package ui

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

func outlineModel(t *testing.T, width, height int) Model {
	t.Helper()
	root := t.TempDir()
	path := filepath.Join(root, "openspec", "specs", "sample", "spec.md")
	src := "## Requirements\n\n### Requirement: First\nText [link](other.md).\n#### Scenario: One\nbody\n### Requirement: Second\n#### Scenario: Two\nend\n"
	delta := spec.Artifact{Kind: spec.KindDelta, Rel: "specs/sample/spec.md", Path: filepath.Join(root, "openspec", "changes", "draft", "specs", "sample", "spec.md"), Content: "## ADDED Requirements\n### Requirement: Delta\n#### Scenario: New\n"}
	snap := &spec.Snapshot{Exists: true, Specs: []spec.Spec{{ID: "sample", Path: path, Content: src}}, Changes: []spec.Change{{ID: "draft", Artifacts: []spec.Artifact{delta}}}}
	m := New(Options{Root: root})
	m = step(t, m, tea.WindowSizeMsg{Width: width, Height: height})
	m = step(t, m, loadedMsg{snap: snap})
	m = step(t, m, key("2"))
	m = step(t, m, key("enter"))
	return m
}

func TestOutlineNavigationAndCollapse(t *testing.T) {
	m := outlineModel(t, 60, 16)
	if m.tocKey == "" || len(m.tocEntries) != 4 {
		t.Fatalf("outline missing: %#v", m.tocEntries)
	}
	m = step(t, m, key("o"))
	if !m.tocFocused {
		t.Fatal("o did not focus")
	}
	m = step(t, m, key("enter"))
	if m.tocRows != 1 || !m.tocCollapsed[m.tocKey] {
		t.Fatal("not collapsed")
	}
	m = step(t, m, key("enter"))
	if m.tocRows <= 1 {
		t.Fatal("not expanded")
	}
	m = step(t, m, key("j"))
	m = step(t, m, key("j"))
	want := m.tocRows + m.tocEntries[1].target
	m = step(t, m, key("enter"))
	if m.tocFocused || m.vp.YOffset() != want {
		t.Fatalf("jump %d want %d", m.vp.YOffset(), want)
	}
	m = step(t, m, key("o"))
	m = step(t, m, key("esc"))
	if m.tocFocused {
		t.Fatal("escape")
	}
}

func TestOutlineSearchCopyAndLinks(t *testing.T) {
	m := outlineModel(t, 100, 30)
	for i := 0; i < m.tocRows; i++ {
		if !rowAt(m.docRows, i).chrome {
			t.Fatal("outline selectable")
		}
	}
	sel := selection{active: true, anchor: docPos{0, 0}, head: docPos{len(m.docLines) - 1, 70}}
	copied := extractSelectionWithMethod(m.docLines, m.docRows, sel, m.widthMethod)
	if strings.Contains(copied, "Table of contents") || strings.Count(copied, "Requirement: First") != 1 {
		t.Fatalf("copy %q", copied)
	}
	if len(m.docLinks) == 0 || m.docLinks[0].line < m.tocRows {
		t.Fatalf("links %#v", m.docLinks)
	}
	hits := searchRun(context.Background(), m.searchDocuments(), "Scenario: One", m.theme, m.widthMethod)
	if len(hits) != 1 {
		t.Fatalf("hits %#v", hits)
	}
	m.openSearchResult(hits[0])
	m.syncMain()
	hit, ok := m.searchRange()
	if !ok || hit.anchor.line < m.tocRows {
		t.Fatalf("search %#v %v", hit, ok)
	}
}

func TestOutlineDeltaAndOtherViews(t *testing.T) {
	m := outlineModel(t, 100, 30)
	m = step(t, m, key("o"))
	m = step(t, m, key("enter"))
	main := m.tocKey
	m = step(t, m, key("]"))
	if m.tocKey == "" || m.tocKey == main || m.tocCollapsed[m.tocKey] {
		t.Fatal("delta state")
	}
	if !strings.Contains(ansi.Strip(strings.Join(m.docLines, "\n")), "Delta") {
		t.Fatal("missing delta")
	}
	m = step(t, m, key("["))
	if !m.tocCollapsed[main] {
		t.Fatal("main state lost")
	}
	m = step(t, m, key("d"))
	if m.tocKey != "" {
		t.Fatal("table in diff")
	}
	m = step(t, m, key("o"))
	if m.tocFocused {
		t.Fatal("o in diff")
	}
}

func TestOutlineReloadAndResize(t *testing.T) {
	m := outlineModel(t, 100, 30)
	m = step(t, m, key("o"))
	for range 4 {
		m = step(t, m, key("j"))
	}
	if m.tocEntries[m.tocSelected-1].entry.Name != "Two" {
		t.Fatal("wrong selection")
	}
	next := *m.snap
	next.Specs = append([]spec.Spec(nil), m.snap.Specs...)
	next.Specs[0].Content = strings.Replace(next.Specs[0].Content, "#### Scenario: One", "#### Scenario: Inserted\nnew\n#### Scenario: One", 1)
	m = step(t, m, loadedMsg{snap: &next})
	if m.tocEntries[m.tocSelected-1].entry.Name != "Two" {
		t.Fatal("selection lost after insertion")
	}
	m = step(t, m, tea.WindowSizeMsg{Width: 60, Height: 16})
	if m.tocEntries[m.tocSelected-1].entry.Name != "Two" {
		t.Fatal("selection lost after resize")
	}
	next2 := next
	next2.Specs = append([]spec.Spec(nil), next.Specs...)
	next2.Specs[0].Content = strings.Replace(next2.Specs[0].Content, "#### Scenario: Two\nend\n", "", 1)
	m = step(t, m, loadedMsg{snap: &next2})
	if m.tocSelected > len(m.tocEntries) {
		t.Fatal("deleted selection out of range")
	}
}

func TestOutlineMouseAndHelp(t *testing.T) {
	m := outlineModel(t, 60, 16)
	vp := m.mainViewportRect()
	if footer := ansi.Strip(m.renderFooter()); !strings.Contains(footer, "o contents") {
		t.Fatalf("footer %q", footer)
	}
	if !strings.Contains(ansi.Strip(strings.Join(m.helpLines(), "\n")), "focus spec table of contents") {
		t.Fatal("help missing")
	}
	m = step(t, m, tea.MouseClickMsg{X: vp.x + 1, Y: vp.y, Button: tea.MouseLeft})
	if m.tocRows != 1 {
		t.Fatal("mouse collapse")
	}
	m = step(t, m, tea.MouseClickMsg{X: vp.x + 1, Y: vp.y, Button: tea.MouseLeft})
	if m.tocRows < 2 {
		t.Fatal("mouse expand")
	}
	want := m.tocRows + m.tocEntries[0].target
	m = step(t, m, tea.MouseClickMsg{X: vp.x + 1, Y: vp.y + m.tocEntries[0].row, Button: tea.MouseLeft})
	if m.vp.YOffset() != want {
		t.Fatalf("mouse jump %d want %d", m.vp.YOffset(), want)
	}
}

func TestOutlineActivityAndArchive(t *testing.T) {
	m := outlineModel(t, 100, 30)
	src := "## ADDED Requirements\n### Requirement: Archived\n"
	entry := activityEntry{key: "archive", source: "archive/spec.md", event: spec.Event{Item: spec.ItemArchive, Rel: "specs/sample/spec.md"}, versions: []fileVersion{{num: 1, content: src}, {num: 2, content: src}}}
	m.syncMainActivity(entry, 0, 60, 15)
	if m.tocKey == "" || len(m.tocEntries) != 1 {
		t.Fatal("historical delta missing")
	}
	m.tocCollapsed[m.tocKey] = true
	m.syncMainActivity(entry, 1, 60, 15)
	if m.tocRows <= 1 {
		t.Fatal("historical versions share state")
	}
	m.diffMode = true
	m.syncMainActivity(entry, 1, 60, 15)
	if m.tocKey != "" {
		t.Fatal("historical diff has outline")
	}
}

func TestOutlineArchiveAndEmpty(t *testing.T) {
	root := t.TempDir()
	artifact := spec.Artifact{Kind: spec.KindDelta, Rel: "specs/sample/spec.md", Path: filepath.Join(root, "openspec", "changes", "archive", "old", "specs", "sample", "spec.md"), Content: "## ADDED Requirements\nNo entries yet.\n"}
	proposal := spec.Artifact{Rel: "proposal.md", Path: filepath.Join(root, "openspec", "changes", "archive", "old", "proposal.md"), Content: "Proposal"}
	m := New(Options{Root: root})
	m = step(t, m, tea.WindowSizeMsg{Width: 100, Height: 30})
	m = step(t, m, loadedMsg{snap: &spec.Snapshot{Exists: true, Archive: []spec.Change{{ID: "old", Name: "old", Archived: true, Artifacts: []spec.Artifact{artifact, proposal}}}}})
	m = step(t, m, key("3"))
	m = step(t, m, key("enter"))
	if m.tocKey == "" || !strings.Contains(ansi.Strip(strings.Join(m.docLines, "\n")), "No requirements") {
		t.Fatal("archive empty outline missing")
	}
	m = step(t, m, key("]"))
	if m.tocKey != "" {
		t.Fatal("outline on proposal")
	}
}

func TestOutlineIdentityAndSessions(t *testing.T) {
	m := outlineModel(t, 100, 30)
	original := m.tocKey
	m.tocCollapsed[original] = true
	src := "## Requirements\n### Requirement: A\n"
	linked := filepath.Join(t.TempDir(), "openspec", "specs", "sample", "spec.md")
	body := m.renderer.render(linked, time.Time{}, src, 60, m.theme.glamourStyle())
	m.withOutline(body, src, linked, time.Time{}, 60, false)
	if m.tocRows <= 1 || m.tocCollapsed[linked] {
		t.Fatal("linked worktree inherited collapse")
	}
	other := outlineModel(t, 100, 30)
	if other.tocCollapsed[original] || other.tocRows <= 1 {
		t.Fatal("session inherited collapse")
	}
}

func TestOutlineReadingAnchorAfterEdit(t *testing.T) {
	m := outlineModel(t, 100, 16)
	target := m.tocEntries[2]
	m.vp.SetYOffset(m.tocRows + target.target)
	next := *m.snap
	next.Specs = append([]spec.Spec(nil), m.snap.Specs...)
	next.Specs[0].Content = strings.Replace(next.Specs[0].Content, "### Requirement: Second", "#### Scenario: Inserted\nExtra\n### Requirement: Second", 1)
	m = step(t, m, loadedMsg{snap: &next})
	var second tocItem
	for _, item := range m.tocEntries {
		if item.entry.Name == "Second" {
			second = item
		}
	}
	if got, want := m.vp.YOffset(), m.tocRows+second.target; got != want {
		t.Fatalf("anchor %d want %d", got, want)
	}
}

func TestOutlineShortcutFromListPreview(t *testing.T) {
	m := outlineModel(t, 60, 16)
	m = step(t, m, key("2"))
	if m.focus != panelSpecs || m.tocKey == "" {
		t.Fatal("expected spec list preview")
	}
	m = step(t, m, key("o"))
	if m.focus != panelMain || !m.tocFocused || m.tocSelected != 0 {
		t.Fatal("shortcut did not focus table header")
	}
	m = step(t, m, key("enter"))
	if m.tocRows != 1 {
		t.Fatal("collapse from preview failed")
	}
	m = step(t, m, key("enter"))
	if m.tocRows <= 1 {
		t.Fatal("expand from preview failed")
	}
}
func TestOutlineStylesAndSelection(t *testing.T) {
	for _, dark := range []bool{false, true} {
		m := outlineModel(t, 100, 30)
		m.theme = newThemeByName("default", dark)
		src := "## ADDED Requirements\n### Requirement: First\n#### Scenario: Example\n## REMOVED Requirements\n### Requirement: Old\n"
		m.tocFocused = false
		out, _ := m.withOutline("body", src, "style-test", time.Time{}, 80, true)
		lines := strings.Split(out, "\n")
		if len(lines) < 6 {
			t.Fatalf("missing outline rows: %q", out)
		}
		for _, line := range lines[:6] {
			if !strings.Contains(line, "\x1b[") {
				t.Fatalf("missing style in %q", line)
			}
		}
		if lines[1] == strings.Replace(lines[4], "Removed", "Added", 1) {
			t.Fatal("operation groups have same style")
		}
		if lines[2] == strings.Replace(lines[3], "    Example", "  First", 1) {
			t.Fatal("requirement and scenario have same style")
		}
		m.tocFocused, m.tocSelected = true, 1
		selected, _ := m.withOutline("body", src, "style-test", time.Time{}, 80, true)
		plain := strings.Split(ansi.Strip(selected), "\n")
		if !strings.HasPrefix(plain[2], "> First") {
			t.Fatalf("selection not visible without color: %q", plain[2])
		}
		if len(strings.Split(selected, "\n")) != len(lines) {
			t.Fatal("selection changed row count")
		}
	}
}
