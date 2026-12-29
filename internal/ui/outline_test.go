package ui

import (
	"context"
	"fmt"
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

func longOutlineModel(t *testing.T, width, height int) Model {
	t.Helper()
	root := t.TempDir()
	path := filepath.Join(root, "openspec", "specs", "long", "spec.md")
	var sb strings.Builder
	sb.WriteString("## Purpose\nLong specification used to test scrolling, pre-selection, and in-place TOC collapse.\n\n## Requirements\n\n")
	for i := 1; i <= 6; i++ {
		fmt.Fprintf(&sb, "### Requirement: Req %d\nThe system SHALL handle requirement %d cleanly.\n\n", i, i)
		for p := 1; p <= 4; p++ {
			fmt.Fprintf(&sb, "Paragraph %d for requirement %d with enough text to occupy multiple lines in the viewport.\n\n", p, i)
		}
		fmt.Fprintf(&sb, "#### Scenario: Case %d\n- **WHEN** trigger %d fires\n- **THEN** outcome %d is observed\n\n", i, i, i)
	}
	snap := &spec.Snapshot{Exists: true, Specs: []spec.Spec{{ID: "long", Path: path, Content: sb.String()}}}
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
	divider := ansi.Strip(m.docLines[m.tocRows-1])
	if !strings.HasPrefix(divider, "───") || strings.Trim(divider, "─") != "" {
		t.Fatalf("expanded divider missing: %q", divider)
	}
	m = step(t, m, key("o"))
	if !m.tocFocused {
		t.Fatal("o did not focus")
	}
	m = step(t, m, key("enter"))
	if m.tocRows != 2 || !m.tocCollapsed[m.tocKey] {
		t.Fatalf("not collapsed: tocRows=%d collapsed=%v", m.tocRows, m.tocCollapsed[m.tocKey])
	}
	collapsedDivider := ansi.Strip(m.docLines[m.tocRows-1])
	if !strings.HasPrefix(collapsedDivider, "───") || strings.Trim(collapsedDivider, "─") != "" {
		t.Fatalf("collapsed divider missing: %q", collapsedDivider)
	}
	m = step(t, m, key("enter"))
	if m.tocRows <= 2 {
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
	if m.tocFocused || m.vp.YOffset() != want {
		t.Fatalf("escape focused=%v y=%d want=%d", m.tocFocused, m.vp.YOffset(), want)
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
	if strings.Contains(copied, "Table of contents") || strings.Contains(copied, "───") || strings.Count(copied, "Requirement: First") != 1 {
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
	m = step(t, m, key("O"))
	if m.tocFocused {
		t.Fatal("o/O in diff")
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
	if footer := ansi.Strip(m.renderFooter()); !strings.Contains(footer, "o contents") || !strings.Contains(footer, "O toggle") {
		t.Fatalf("footer %q", footer)
	}
	help := ansi.Strip(strings.Join(m.helpLines(), "\n"))
	for _, want := range []string{"toggle table of contents focus", "collapse or expand the table of contents", "✗", "!", "⇄"} {
		if !strings.Contains(help, want) {
			t.Fatalf("help missing %q:\n%s", want, help)
		}
	}
	// Clicking the divider row should not toggle or begin selection.
	dividerY := vp.y + m.tocRows - 1
	beforeRows := m.tocRows
	m = step(t, m, tea.MouseClickMsg{X: vp.x + 1, Y: dividerY, Button: tea.MouseLeft})
	if m.tocRows != beforeRows || m.sel.dragging {
		t.Fatalf("divider click altered state: rows=%d dragging=%v", m.tocRows, m.sel.dragging)
	}
	m = step(t, m, tea.MouseClickMsg{X: vp.x + 1, Y: vp.y, Button: tea.MouseLeft})
	if m.tocRows != 2 {
		t.Fatalf("mouse collapse: tocRows=%d", m.tocRows)
	}
	m = step(t, m, tea.MouseClickMsg{X: vp.x + 1, Y: vp.y, Button: tea.MouseLeft})
	if m.tocRows <= 2 {
		t.Fatalf("mouse expand: tocRows=%d", m.tocRows)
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
	if m.tocRows <= 2 {
		t.Fatal("historical versions share state")
	}
	m.diffMode = true
	m.syncMainActivity(entry, 1, 60, 15)
	if m.tocKey != "" {
		t.Fatal("historical diff has outline")
	}

	// Non-spec Markdown in Activity defaults to collapsed, and config.yaml has no outline.
	m.diffMode = false
	designEntry := activityEntry{key: "design", source: "design.md", event: spec.Event{Item: spec.ItemChange, ID: "draft", Rel: "design.md"}, versions: []fileVersion{{num: 1, content: "## Context\nDetails\n### Choice\nOption\n"}}}
	m.syncMainActivity(designEntry, 0, 60, 15)
	if m.tocKey == "" || m.tocRows != 2 || !m.tocIsCollapsed(m.tocKey) {
		t.Fatalf("activity design outline: key=%q rows=%d collapsed=%v", m.tocKey, m.tocRows, m.tocIsCollapsed(m.tocKey))
	}
	cfgEntry := activityEntry{key: "cfg", source: "config.yaml", event: spec.Event{Item: spec.ItemSpec, ID: spec.ConfigID, Rel: "config.yaml"}, versions: []fileVersion{{num: 1, content: "schema: spec-driven\n"}}}
	m.syncMainActivity(cfgEntry, 0, 60, 15)
	if m.tocKey != "" {
		t.Fatal("config.yaml in activity should not have outline")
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
		t.Fatal("heading-less proposal should not have outline")
	}
}

func TestOutlineMarkdownArtifactsAndTasks(t *testing.T) {
	root := t.TempDir()
	base := filepath.Join(root, "openspec", "changes", "feat")
	proposal := spec.Artifact{
		Kind:    spec.KindProposal,
		Rel:     "proposal.md",
		Path:    filepath.Join(base, "proposal.md"),
		Content: "# Proposal\n\n## Why\nBecause.\n\n```md\n## Ignored In Fence\n```\n\n## What Changes\n### Summary\nDetails.\n",
	}
	design := spec.Artifact{
		Kind:    spec.KindDesign,
		Rel:     "design.md",
		Path:    filepath.Join(base, "design.md"),
		Content: "# Design\n\n## Context\nBackground.\n\n## Decisions\n### Choice One\nAlpha.\n### Choice Two\nBeta.\n" + strings.Repeat("\nExtra design paragraph to ensure vertical scrolling room.\n", 25),
	}
	tasks := spec.Artifact{
		Kind:    spec.KindTasks,
		Rel:     "tasks.md",
		Path:    filepath.Join(base, "tasks.md"),
		Content: "# Tasks\n\n## 1. Setup\n- [x] 1.1 First\n  - [ ] Nested ignored\n- [X] 1.2 Second\n\n## 2. Build Very Long Section Heading Name For Truncation\n- [x] 2.1 Done\n- [ ] 2.2 Pending\n* [ ] 2.3 Also pending\n\n## 3. Notes Only\nNo tasks here.\n",
	}
	notes := spec.Artifact{
		Kind:    spec.KindOther,
		Rel:     "notes.md",
		Path:    filepath.Join(base, "notes.md"),
		Content: "# Plain Title\nJust prose, no h2 or h3.\n",
	}
	snap := &spec.Snapshot{
		Exists:  true,
		Changes: []spec.Change{{ID: "feat", Artifacts: []spec.Artifact{proposal, design, tasks, notes}}},
		Config:  &spec.Config{Path: filepath.Join(root, "openspec", "config.yaml"), Name: "config.yaml", Content: "schema: spec-driven\n"},
	}
	m := New(Options{Root: root})
	m = step(t, m, tea.WindowSizeMsg{Width: 100, Height: 30})
	m = step(t, m, loadedMsg{snap: snap})
	m = step(t, m, key("enter"))

	// proposal.md defaults to collapsed (header + divider).
	if m.tocKey == "" || m.tocRows != 2 || !m.tocIsCollapsed(m.tocKey) {
		t.Fatalf("proposal should default collapsed: key=%q rows=%d", m.tocKey, m.tocRows)
	}
	if !strings.Contains(ansi.Strip(m.docLines[0]), "▸ Table of contents") {
		t.Fatalf("expected collapsed header, got %q", ansi.Strip(m.docLines[0]))
	}
	if div := ansi.Strip(m.docLines[1]); !strings.HasPrefix(div, "───") {
		t.Fatalf("expected divider on row 1, got %q", div)
	}

	// Switch to design.md: also defaults to collapsed; expand with O.
	m = step(t, m, key("]"))
	if m.tocKey == "" || m.tocRows != 2 || !m.tocIsCollapsed(m.tocKey) {
		t.Fatalf("design should default collapsed: key=%q rows=%d", m.tocKey, m.tocRows)
	}
	m = step(t, m, key("O"))
	if m.tocIsCollapsed(m.tocKey) || len(m.tocEntries) != 4 {
		t.Fatalf("design expand failed: collapsed=%v entries=%#v", m.tocIsCollapsed(m.tocKey), m.tocEntries)
	}
	tocPlain := strings.Join(m.docLines[:m.tocRows], "\n")
	if strings.Contains(tocPlain, "Ignored In Fence") {
		t.Fatal("fenced heading leaked")
	}
	if !strings.Contains(ansi.Strip(m.docLines[1]), "  Context") || !strings.Contains(ansi.Strip(m.docLines[3]), "    Choice One") {
		t.Fatalf("unexpected design TOC layout:\n%s", ansi.Strip(tocPlain))
	}
	// Jump to subsection "Choice Two".
	m = step(t, m, key("o"))
	for range 4 {
		m = step(t, m, key("j"))
	}
	want := m.tocRows + m.tocEntries[3].target
	m = step(t, m, key("enter"))
	if m.tocFocused || m.vp.YOffset() != want {
		t.Fatalf("design jump: focused=%v y=%d want=%d", m.tocFocused, m.vp.YOffset(), want)
	}

	// Switch back to proposal.md (still collapsed) and return to design.md (still expanded).
	m = step(t, m, key("["))
	if !m.tocIsCollapsed(m.tocKey) || m.tocRows != 2 {
		t.Fatal("proposal should remain collapsed")
	}
	m = step(t, m, key("]"))
	if m.tocIsCollapsed(m.tocKey) || m.tocRows <= 2 {
		t.Fatal("design should remember expanded state")
	}

	// Switch to tasks.md: defaults to collapsed; expand with O and verify counts.
	m = step(t, m, key("]"))
	if !m.tocIsCollapsed(m.tocKey) || m.tocRows != 2 {
		t.Fatalf("tasks should default collapsed: rows=%d", m.tocRows)
	}
	m = step(t, m, key("O"))
	if len(m.tocEntries) != 3 {
		t.Fatalf("tasks entries = %#v", m.tocEntries)
	}
	row1 := ansi.Strip(m.docLines[1])
	row2 := ansi.Strip(m.docLines[2])
	row3 := ansi.Strip(m.docLines[3])
	if !strings.Contains(row1, "1. Setup") || !strings.Contains(row1, "2/2") {
		t.Fatalf("section 1 missing 2/2: %q", row1)
	}
	if !strings.Contains(row2, "1/3") {
		t.Fatalf("section 2 missing 1/3: %q", row2)
	}
	if strings.Contains(row3, "/") {
		t.Fatalf("section 3 should not show count: %q", row3)
	}
	// Completed 2/2 uses addSt while incomplete 1/3 uses muted.
	if !strings.Contains(m.docLines[1], m.theme.addSt.Render(" 2/2")) {
		t.Fatalf("completed count not styled with addSt: %q", m.docLines[1])
	}
	if !strings.Contains(m.docLines[2], m.theme.muted.Render(" 1/3")) {
		t.Fatalf("incomplete count not styled with muted: %q", m.docLines[2])
	}
	// Narrow truncation must preserve trailing task count.
	narrowOut, _ := m.withOutline("body", tasks.Content, tasks.Path, time.Time{}, 24, outlineOptions{mode: outlineTasks})
	narrowLines := strings.Split(ansi.Strip(narrowOut), "\n")
	if !strings.HasSuffix(narrowLines[2], " 1/3") || ansi.StringWidth(narrowLines[2]) > 24 {
		t.Fatalf("narrow tasks row clipped count: %q (w=%d)", narrowLines[2], ansi.StringWidth(narrowLines[2]))
	}
	// Copy and search exclude TOC rows & task counts.
	sel := selection{active: true, anchor: docPos{0, 0}, head: docPos{len(m.docLines) - 1, 80}}
	copied := extractSelectionWithMethod(m.docLines, m.docRows, sel, m.widthMethod)
	if strings.Contains(copied, "Table of contents") || strings.Contains(copied, "2/2") || strings.Contains(copied, "1/3") {
		t.Fatalf("TOC counts leaked into copied text: %q", copied)
	}

	// Switch to notes.md (no ## or ### headings): TOC omitted.
	m = step(t, m, key("]"))
	if m.tocKey != "" || m.tocRows != 0 {
		t.Fatalf("heading-less markdown should omit TOC: key=%q rows=%d", m.tocKey, m.tocRows)
	}

	// Switch to Specs -> config.yaml: TOC omitted.
	m = step(t, m, key("2"))
	if m.tocKey != "" || m.tocRows != 0 {
		t.Fatalf("config.yaml should omit TOC: key=%q rows=%d", m.tocKey, m.tocRows)
	}
}

func TestOutlineDiagnosticAndConflictBadges(t *testing.T) {
	root := t.TempDir()
	specPath := filepath.Join(root, "openspec", "specs", "auth", "spec.md")
	specSrc := "## Purpose\nAuthentication capability description that is comfortably longer than fifty characters.\n\n## Requirements\n\n### Requirement: Broken Req\nThe system SHALL enforce tokens.\n\n### Requirement: Weak Req\nThe system validates sessions.\n#### Scenario: Valid\n- **WHEN** checked\n- **THEN** allowed\n\n### Requirement: Very Long Conflicted Requirement Title For Narrow Width Testing\nThe system SHALL expire sessions.\n#### Scenario: Expiry\n- **WHEN** expired\n- **THEN** rejected\n"
	deltaPath := filepath.Join(root, "openspec", "changes", "fix-auth", "specs", "auth", "spec.md")
	deltaSrc := "## MODIFIED Requirements\n\n### Requirement: Very Long Conflicted Requirement Title For Narrow Width Testing\nThe system updates expiry.\n#### Scenario: Expiry\n- **WHEN** expired\n- **THEN** rejected\n\n## ADDED Requirements\n\n### Requirement: Incomplete Added\nThe system SHALL add audit.\n"
	archPath := filepath.Join(root, "openspec", "changes", "archive", "2026-01-01-old", "specs", "auth", "spec.md")
	archSrc := deltaSrc

	snap := &spec.Snapshot{
		Exists: true,
		Root:   root,
		Specs:  []spec.Spec{{ID: "auth", Path: specPath, Content: specSrc}},
		Changes: []spec.Change{{
			ID: "fix-auth",
			Artifacts: []spec.Artifact{{
				Kind:    spec.KindDelta,
				Rel:     "specs/auth/spec.md",
				Path:    deltaPath,
				Content: deltaSrc,
			}},
		}},
		Archive: []spec.Change{{
			ID:       "2026-01-01-old",
			Name:     "old",
			Archived: true,
			Artifacts: []spec.Artifact{{
				Kind:    spec.KindDelta,
				Rel:     "specs/auth/spec.md",
				Path:    archPath,
				Content: archSrc,
			}},
		}},
	}
	snap.Problems = spec.Validate(snap)

	m := New(Options{Root: root})
	m = step(t, m, tea.WindowSizeMsg{Width: 100, Height: 30})
	m = step(t, m, loadedMsg{snap: snap})

	// Inject a conflict on the main spec's 3rd requirement (line 15) and the delta's 1st requirement (line 3).
	conflict := spec.Conflict{
		Capability:  "auth",
		Requirement: "Very Long Conflicted Requirement Title For Narrow Width Testing",
		Message:     "Both operations affect the same requirement.",
		Sources: [2]spec.ConflictSource{
			{Root: root, Capability: "auth", File: specPath, Line: 15},
			{Root: root, Change: "fix-auth", Capability: "auth", File: deltaPath, Line: 3},
		},
	}
	m.conflictsByItem = map[string][]spec.Conflict{
		targetKey(panelSpecs, "auth"):       {conflict},
		targetKey(panelChanges, "fix-auth"): {conflict},
	}

	// 1. Active main spec: error (✗), warning (!), conflict (⇄).
	m = step(t, m, key("2"))
	m = step(t, m, key("enter"))
	tocPlain := ansi.Strip(strings.Join(m.docLines[:m.tocRows], "\n"))
	if !strings.Contains(tocPlain, "Broken Req  ✗") {
		t.Fatalf("main spec missing error badge ✗:\n%s", tocPlain)
	}
	if !strings.Contains(tocPlain, "Weak Req  !") {
		t.Fatalf("main spec missing warning badge !:\n%s", tocPlain)
	}
	if !strings.Contains(tocPlain, "⇄") {
		t.Fatalf("main spec missing conflict badge ⇄:\n%s", tocPlain)
	}
	// Copy must exclude TOC markers.
	sel := selection{active: true, anchor: docPos{0, 0}, head: docPos{len(m.docLines) - 1, 80}}
	copied := extractSelectionWithMethod(m.docLines, m.docRows, sel, m.widthMethod)
	if strings.ContainsAny(copied, "✗⇄") {
		t.Fatalf("badges leaked into copied text: %q", copied)
	}

	// Narrow width preserves trailing badges without clipping.
	opts, ok := m.mainOutlineOptions(m.target(), func() tab { tb, _ := m.currentTab(m.target()); return tb }())
	if !ok {
		t.Fatal("expected outline options")
	}
	narrowOut, _ := m.withOutline("body", specSrc, specPath, time.Time{}, 26, opts)
	narrowPlain := ansi.Strip(narrowOut)
	if !strings.Contains(narrowPlain, "…  ⇄") {
		t.Fatalf("narrow truncation clipped ⇄ badge:\n%s", narrowPlain)
	}

	// 2. Pending delta tab (Δ fix-auth) on main spec: warning (!) + conflict (⇄) combined, and error (✗).
	m = step(t, m, key("]"))
	pendingPlain := ansi.Strip(strings.Join(m.docLines[:m.tocRows], "\n"))
	if !strings.Contains(pendingPlain, "! ⇄") {
		t.Fatalf("pending delta tab missing combined ! ⇄ badge:\n%s", pendingPlain)
	}
	if !strings.Contains(pendingPlain, "Incomplete Added  ✗") {
		t.Fatalf("pending delta tab missing error ✗ badge:\n%s", pendingPlain)
	}

	// 3. Active change delta tab in Changes panel.
	m = step(t, m, key("1"))
	m = step(t, m, key("enter"))
	changePlain := ansi.Strip(strings.Join(m.docLines[:m.tocRows], "\n"))
	if !strings.Contains(changePlain, "! ⇄") || !strings.Contains(changePlain, "Incomplete Added  ✗") {
		t.Fatalf("active change delta missing badges:\n%s", changePlain)
	}

	// 4. Live clearing: removing conflicts and fixing problems clears badges automatically via contentKey digest.
	m.conflictsByItem = nil
	m.syncMain()
	noConflictPlain := ansi.Strip(strings.Join(m.docLines[:m.tocRows], "\n"))
	if strings.Contains(noConflictPlain, "⇄") {
		t.Fatalf("conflict badge did not clear live:\n%s", noConflictPlain)
	}
	if !strings.Contains(noConflictPlain, "Incomplete Added  ✗") {
		t.Fatalf("unrelated error badge disappeared:\n%s", noConflictPlain)
	}
	fixed := *m.snap
	fixed.Changes = []spec.Change{{
		ID: "fix-auth",
		Artifacts: []spec.Artifact{{
			Kind:    spec.KindDelta,
			Rel:     "specs/auth/spec.md",
			Path:    deltaPath,
			Content: "## MODIFIED Requirements\n\n### Requirement: Very Long Conflicted Requirement Title For Narrow Width Testing\nThe system SHALL update expiry.\n#### Scenario: Expiry\n- **WHEN** expired\n- **THEN** rejected\n",
		}},
	}}
	fixed.Problems = spec.Validate(&fixed)
	m = step(t, m, loadedMsg{snap: &fixed})
	cleanPlain := ansi.Strip(strings.Join(m.docLines[:m.tocRows], "\n"))
	if strings.ContainsAny(cleanPlain, "✗!⇄") {
		t.Fatalf("resolved problems still badged:\n%s", cleanPlain)
	}

	// 5. Archived change delta & Activity versions NEVER show badges.
	m = step(t, m, key("3"))
	m = step(t, m, key("enter"))
	archPlain := ansi.Strip(strings.Join(m.docLines[:m.tocRows], "\n"))
	if strings.ContainsAny(archPlain, "✗!⇄") {
		t.Fatalf("archive outline should not show badges:\n%s", archPlain)
	}
	actEntry := activityEntry{
		key: "act-auth", source: specPath,
		event:    spec.Event{Item: spec.ItemSpec, ID: "auth", Rel: "spec.md"},
		versions: []fileVersion{{num: 1, content: specSrc}},
	}
	m.syncMainActivity(actEntry, 0, 80, 20)
	actPlain := ansi.Strip(strings.Join(m.docLines[:m.tocRows], "\n"))
	if strings.ContainsAny(actPlain, "✗!⇄") {
		t.Fatalf("activity outline should not show badges:\n%s", actPlain)
	}
}

func TestOutlineToggleInPlaceWithO(t *testing.T) {
	m := longOutlineModel(t, 100, 20)
	// Scroll midway down to Requirement 4.
	targetIdx := -1
	for i, item := range m.tocEntries {
		if item.entry.Name == "Req 4" {
			targetIdx = i
			break
		}
	}
	if targetIdx < 0 {
		t.Fatal("missing Req 4")
	}
	docOffset := m.tocEntries[targetIdx].target + 2
	m.vp.SetYOffset(m.tocRows + docOffset)
	topLineBefore := ansi.Strip(m.docLines[m.vp.YOffset()])

	// Press O from panelMain: collapses in place without stealing focus or losing reading position.
	m = step(t, m, key("O"))
	if m.focus != panelMain || m.tocFocused || m.tocRows != 2 || !m.tocIsCollapsed(m.tocKey) {
		t.Fatalf("O collapse state: focus=%v tocFocused=%v rows=%d", m.focus, m.tocFocused, m.tocRows)
	}
	if got := ansi.Strip(m.docLines[m.vp.YOffset()]); got != topLineBefore {
		t.Fatalf("O collapse shifted reading position: got %q want %q", got, topLineBefore)
	}

	// Press O again: expands in place while keeping the same top document line.
	m = step(t, m, key("O"))
	if m.focus != panelMain || m.tocFocused || m.tocRows <= 2 || m.tocIsCollapsed(m.tocKey) {
		t.Fatalf("O expand state: focus=%v tocFocused=%v rows=%d", m.focus, m.tocFocused, m.tocRows)
	}
	if got := ansi.Strip(m.docLines[m.vp.YOffset()]); got != topLineBefore {
		t.Fatalf("O expand shifted reading position: got %q want %q", got, topLineBefore)
	}

	// Switch focus to Specs list preview and press O: toggles without changing focus.
	m = step(t, m, key("2"))
	if m.focus != panelSpecs {
		t.Fatal("expected panelSpecs focus")
	}
	m = step(t, m, key("O"))
	if m.focus != panelSpecs || m.tocFocused || m.tocRows != 2 {
		t.Fatalf("O from list preview failed: focus=%v tocFocused=%v rows=%d", m.focus, m.tocFocused, m.tocRows)
	}
	if got := ansi.Strip(m.docLines[m.vp.YOffset()]); got != topLineBefore {
		t.Fatalf("O from list preview shifted scroll: got %q want %q", got, topLineBefore)
	}

	// In keyboard selection mode, o/O should not hijack selection.
	m = step(t, m, key("0"))
	m = step(t, m, key("V"))
	if !m.keySel.active {
		t.Fatal("expected keyboard selection active")
	}
	m = step(t, m, key("O"))
	m = step(t, m, key("o"))
	if m.tocFocused || m.tocRows != 2 || !m.keySel.active {
		t.Fatal("o/O should be ignored during keyboard selection")
	}
}

func TestOutlinePreselectActiveSectionAndEscRestore(t *testing.T) {
	for _, size := range [][2]int{{100, 24}, {60, 16}} {
		t.Run(fmt.Sprintf("%dx%d", size[0], size[1]), func(t *testing.T) {
			m := longOutlineModel(t, size[0], size[1])
			// Scroll partway down into Requirement 5.
			req5Idx := -1
			for i, item := range m.tocEntries {
				if item.entry.Name == "Req 5" {
					req5Idx = i
					break
				}
			}
			if req5Idx < 0 {
				t.Fatal("missing Req 5")
			}
			savedY := m.tocRows + m.tocEntries[req5Idx].target + 1
			m.vp.SetYOffset(savedY)
			actualSavedY := m.vp.YOffset()

			// Press o: pre-selects Req 5 and ensures its TOC row is visible in the viewport.
			m = step(t, m, key("o"))
			if !m.tocFocused || m.tocSelected != req5Idx+1 {
				t.Fatalf("preselect got focused=%v sel=%d want %d", m.tocFocused, m.tocSelected, req5Idx+1)
			}
			selRow := m.tocEntries[req5Idx].row
			if selRow < m.vp.YOffset() || selRow >= m.vp.YOffset()+m.vp.Height() {
				t.Fatalf("selected row %d outside viewport [%d, %d)", selRow, m.vp.YOffset(), m.vp.YOffset()+m.vp.Height())
			}

			// Pressing Esc leaves TOC focus and restores exact prior scroll offset.
			m = step(t, m, key("esc"))
			if m.tocFocused || m.vp.YOffset() != actualSavedY {
				t.Fatalf("esc restore: focused=%v y=%d want %d", m.tocFocused, m.vp.YOffset(), actualSavedY)
			}

			// Pressing o then o toggles TOC focus off and restores exact prior scroll offset.
			m = step(t, m, key("o"))
			if !m.tocFocused || m.tocSelected != req5Idx+1 {
				t.Fatalf("re-focus got focused=%v sel=%d", m.tocFocused, m.tocSelected)
			}
			m = step(t, m, key("o"))
			if m.tocFocused || m.vp.YOffset() != actualSavedY {
				t.Fatalf("o toggle off: focused=%v y=%d want %d", m.tocFocused, m.vp.YOffset(), actualSavedY)
			}

			// Pressing o -> k -> Enter jumps to the chosen entry and clears return state.
			m = step(t, m, key("o"))
			m = step(t, m, key("k"))
			chosen := m.tocEntries[m.tocSelected-1]
			wantJump := m.tocRows + chosen.target
			m = step(t, m, key("enter"))
			if m.tocFocused || m.tocHasReturn || m.vp.YOffset() != wantJump {
				t.Fatalf("enter jump: focused=%v hasReturn=%v y=%d want %d", m.tocFocused, m.tocHasReturn, m.vp.YOffset(), wantJump)
			}

			// At top of document, pressing o selects header (0) with "> ▾ Table of contents".
			m.vp.GotoTop()
			m = step(t, m, key("o"))
			if !m.tocFocused || m.tocSelected != 0 {
				t.Fatalf("top o: focused=%v sel=%d", m.tocFocused, m.tocSelected)
			}
			if hdr := ansi.Strip(m.docLines[0]); !strings.HasPrefix(hdr, "> ▾ Table of contents") {
				t.Fatalf("expanded selected header = %q", hdr)
			}
			// Collapsing with O while focused collapses AND leaves TOC focus back to the document.
			m = step(t, m, key("O"))
			if m.tocFocused || m.tocRows != 2 || !m.tocIsCollapsed(m.tocKey) {
				t.Fatalf("O collapse while tocFocused: focused=%v rows=%d collapsed=%v", m.tocFocused, m.tocRows, m.tocIsCollapsed(m.tocKey))
			}
		})
	}
}

func TestOutlineExitFlowsAndHeaderSpacing(t *testing.T) {
	// 1. o -> O while scrolled midway collapses and returns to the same document line.
	m := longOutlineModel(t, 100, 20)
	req4Idx := -1
	for i, item := range m.tocEntries {
		if item.entry.Name == "Req 4" {
			req4Idx = i
			break
		}
	}
	if req4Idx < 0 {
		t.Fatal("missing Req 4")
	}
	m.vp.SetYOffset(m.tocRows + m.tocEntries[req4Idx].target + 1)
	topLineBefore := ansi.Strip(m.docLines[m.vp.YOffset()])
	m = step(t, m, key("o"))
	if !m.tocFocused {
		t.Fatal("expected tocFocused")
	}
	m = step(t, m, key("O"))
	if m.tocFocused || m.tocRows != 2 || !m.tocIsCollapsed(m.tocKey) {
		t.Fatalf("o -> O state: focused=%v rows=%d collapsed=%v", m.tocFocused, m.tocRows, m.tocIsCollapsed(m.tocKey))
	}
	if got := ansi.Strip(m.docLines[m.vp.YOffset()]); got != topLineBefore {
		t.Fatalf("o -> O shifted reading position: got %q want %q", got, topLineBefore)
	}

	// 2. o -> Enter (collapses on header) renders "> ▸ Table of contents", and down/j exits into document body.
	m = longOutlineModel(t, 100, 20)
	m = step(t, m, key("o"))
	m = step(t, m, key("enter"))
	if !m.tocFocused || m.tocRows != 2 || !m.tocIsCollapsed(m.tocKey) {
		t.Fatalf("o -> enter collapse: focused=%v rows=%d", m.tocFocused, m.tocRows)
	}
	hdr := ansi.Strip(m.docLines[0])
	if !strings.HasPrefix(hdr, "> ▸ Table of contents") || strings.Contains(hdr, ">▸") {
		t.Fatalf("collapsed selected header glued marker: %q", hdr)
	}
	yBefore := m.vp.YOffset()
	m = step(t, m, tea.KeyPressMsg{Code: tea.KeyDown})
	if m.tocFocused || m.tocHasReturn || m.vp.YOffset() <= yBefore {
		t.Fatalf("down from collapsed header did not exit and scroll: focused=%v hasReturn=%v y=%d (was %d)", m.tocFocused, m.tocHasReturn, m.vp.YOffset(), yBefore)
	}

	// Same with j from collapsed header.
	m.vp.GotoTop()
	m = step(t, m, key("o"))
	if !m.tocFocused {
		t.Fatal("expected tocFocused on collapsed header")
	}
	m = step(t, m, key("j"))
	if m.tocFocused || m.vp.YOffset() == 0 {
		t.Fatalf("j from collapsed header did not exit and scroll: focused=%v y=%d", m.tocFocused, m.vp.YOffset())
	}

	// 3. o -> j past the last expanded TOC entry exits TOC focus into document body.
	m = longOutlineModel(t, 100, 20)
	m = step(t, m, key("o"))
	for range len(m.tocEntries) {
		m = step(t, m, key("j"))
	}
	if !m.tocFocused || m.tocSelected != len(m.tocEntries) {
		t.Fatalf("expected focus on last entry %d, got focused=%v sel=%d", len(m.tocEntries), m.tocFocused, m.tocSelected)
	}
	yLast := m.vp.YOffset()
	m = step(t, m, key("j"))
	if m.tocFocused || m.tocHasReturn || m.vp.YOffset() <= yLast {
		t.Fatalf("j past last expanded entry did not exit and scroll: focused=%v hasReturn=%v y=%d (was %d)", m.tocFocused, m.tocHasReturn, m.vp.YOffset(), yLast)
	}
}

func TestOutlineHelpAndFooterHints(t *testing.T) {
	m := outlineModel(t, 110, 30)
	if footer := ansi.Strip(m.renderFooter()); !strings.Contains(footer, "o contents") || !strings.Contains(footer, "O toggle") {
		t.Fatalf("standard main footer missing o/O hints: %q", footer)
	}
	m = step(t, m, key("o"))
	if footer := ansi.Strip(m.renderFooter()); !strings.Contains(footer, "enter open/toggle") || !strings.Contains(footer, "O toggle") || !strings.Contains(footer, "esc leave") {
		t.Fatalf("tocFocused footer: %q", footer)
	}
	m = step(t, m, key("esc"))
	m = step(t, m, key("2"))
	if footer := ansi.Strip(m.renderFooter()); !strings.Contains(footer, "o contents") || !strings.Contains(footer, "O toggle") {
		t.Fatalf("standard list preview footer missing o/O hints: %q", footer)
	}
	// Diff mode has no TOC -> footer omits o/O hints.
	m = step(t, m, key("0"))
	m = step(t, m, key("d"))
	if footer := ansi.Strip(m.renderFooter()); strings.Contains(footer, "o contents") || strings.Contains(footer, "O toggle") {
		t.Fatalf("diff footer should omit TOC hints: %q", footer)
	}
	// Help modal at narrow and wide sizes documents o, O, and outline markers.
	for _, size := range [][2]int{{120, 40}, {60, 16}} {
		m = step(t, m, tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		help := ansi.Strip(strings.Join(m.helpLines(), "\n"))
		for _, want := range []string{"o", "O", "table of contents", "✗", "!", "⇄"} {
			if !strings.Contains(help, want) {
				t.Fatalf("%dx%d help missing %q:\n%s", size[0], size[1], want, help)
			}
		}
	}
}

func TestOutlineIdentityAndSessions(t *testing.T) {
	m := outlineModel(t, 100, 30)
	original := m.tocKey
	m.tocCollapsed[original] = true
	src := "## Requirements\n### Requirement: A\n"
	linked := filepath.Join(t.TempDir(), "openspec", "specs", "sample", "spec.md")
	body := m.renderer.render(linked, time.Time{}, src, 60, m.theme.glamourStyle())
	m.withOutline(body, src, linked, time.Time{}, 60, outlineOptions{mode: outlineMainSpec})
	if m.tocRows <= 2 || m.tocCollapsed[linked] {
		t.Fatal("linked worktree inherited collapse")
	}
	other := outlineModel(t, 100, 30)
	if other.tocCollapsed[original] || other.tocRows <= 2 {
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
	if m.tocRows != 2 {
		t.Fatal("collapse from preview failed")
	}
	m = step(t, m, key("enter"))
	if m.tocRows <= 2 {
		t.Fatal("expand from preview failed")
	}
}

func TestOutlineStylesAndSelection(t *testing.T) {
	for _, dark := range []bool{false, true} {
		m := outlineModel(t, 100, 30)
		m.theme = newThemeByName("default", dark)
		src := "## ADDED Requirements\n### Requirement: First\n#### Scenario: Example\n## REMOVED Requirements\n### Requirement: Old\n"
		m.tocFocused = false
		out, _ := m.withOutline("body", src, "style-test", time.Time{}, 80, outlineOptions{mode: outlineDeltaSpec})
		lines := strings.Split(out, "\n")
		if len(lines) < 7 {
			t.Fatalf("missing outline rows: %q", out)
		}
		for _, line := range lines[:7] {
			if !strings.Contains(line, "\x1b[") {
				t.Fatalf("missing style in %q", line)
			}
		}
		if div := ansi.Strip(lines[6]); !strings.HasPrefix(div, "───") {
			t.Fatalf("missing divider at row 6: %q", div)
		}
		if lines[1] == strings.Replace(lines[4], "Removed", "Added", 1) {
			t.Fatal("operation groups have same style")
		}
		if lines[2] == strings.Replace(lines[3], "    Example", "  First", 1) {
			t.Fatal("requirement and scenario have same style")
		}
		m.tocFocused, m.tocSelected = true, 1
		selected, _ := m.withOutline("body", src, "style-test", time.Time{}, 80, outlineOptions{mode: outlineDeltaSpec})
		plain := strings.Split(ansi.Strip(selected), "\n")
		if !strings.HasPrefix(plain[2], "> First") {
			t.Fatalf("selection not visible without color: %q", plain[2])
		}
		if len(strings.Split(selected, "\n")) != len(lines) {
			t.Fatal("selection changed row count")
		}
	}
}
