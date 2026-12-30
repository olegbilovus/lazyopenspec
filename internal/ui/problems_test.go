package ui

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

func writeRepoFile(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

const (
	proposalText = "## Why\nBecause it matters.\n\n## What Changes\n- Stuff.\n"
	validDelta   = "## ADDED Requirements\n### Requirement: Fresh\nUsers SHALL do it.\n\n#### Scenario: s\n- **WHEN** x\n- **THEN** y\n"
)

func problemRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeRepoFile(t, root, "openspec/changes/bad/proposal.md", proposalText)
	writeRepoFile(t, root, "openspec/changes/bad/design.md", "")
	writeRepoFile(t, root, "openspec/changes/bad/tasks.md", "- [x] 1.1 done\n")
	writeRepoFile(t, root, "openspec/changes/bad/specs/auth/spec.md",
		"## ADDED Requirements\n### Requirement: A\nUsers can do it.\n")
	writeRepoFile(t, root, "openspec/changes/good/proposal.md", proposalText)
	writeRepoFile(t, root, "openspec/changes/good/tasks.md", "- [x] 1.1 done\n")
	writeRepoFile(t, root, "openspec/changes/good/specs/login/spec.md", validDelta)
	writeRepoFile(t, root, "openspec/specs/s/spec.md",
		"# S\n\n## Purpose\nTBD - created by archiving change add-x. Update Purpose after archive.\n\n"+
			"## Requirements\n### Requirement: R\nUsers SHALL r.\n\n#### Scenario: s\n- **WHEN** x\n- **THEN** y\n")
	return root
}

func repoModel(t *testing.T, root string, w, h int) Model {
	t.Helper()
	snap, err := spec.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	m := New(Options{Root: root, Interval: time.Hour})
	return step(t, step(t, m, tea.WindowSizeMsg{Width: w, Height: h}), loadedMsg{snap: snap})
}

func selectChange(t *testing.T, m Model, id string) Model {
	t.Helper()
	m = step(t, m, key("1"))
	for range len(m.changes()) {
		if m.target().change.ID == id {
			return m
		}
		m = step(t, m, key("j"))
	}
	t.Fatalf("change %q not found", id)
	return m
}

func tabKeys(m Model) []string {
	var keys []string
	for _, tb := range m.tabsFor(m.target()) {
		keys = append(keys, tb.key)
	}
	return keys
}

func TestProblemsShortcut(t *testing.T) {
	m := repoModel(t, problemRepo(t), 60, 16)
	m = selectChange(t, m, "bad")
	if footer := ansi.Strip(m.renderFooter()); !strings.Contains(footer, "p problems") {
		t.Fatalf("missing Problems hint: %s", footer)
	}
	m = step(t, m, key("p"))
	if m.focus != panelMain || !m.onProblemsTab() {
		t.Fatal("p should focus the Problems tab for a change with diagnostics")
	}
	m = selectChange(t, m, "good")
	if footer := ansi.Strip(m.renderFooter()); strings.Contains(footer, "p problems") {
		t.Fatalf("clean item has Problems hint: %s", footer)
	}
	before := m.tabs[m.target().key()]
	m = step(t, m, key("p"))
	if m.focus != panelChanges || m.tabs[m.target().key()] != before {
		t.Fatal("p should leave a clean change unchanged")
	}
	m = step(t, m, key("2"))
	m = step(t, m, key("p"))
	if m.focus != panelMain || !m.onProblemsTab() {
		t.Fatal("p should focus the Problems tab for a spec with diagnostics")
	}
}

func TestProblemChipAndTabAppearOnlyWithProblems(t *testing.T) {
	m := repoModel(t, problemRepo(t), 140, 40)
	w, _ := m.mainInner()

	m = selectChange(t, m, "bad")
	row3, hits := m.changeHeaderRow3(m.target().change, w)
	if !strings.Contains(ansi.Strip(row3), "✗ 3") {
		t.Errorf("row 3 = %q, want a ✗ 3 chip", ansi.Strip(row3))
	}
	if !slices.ContainsFunc(hits, func(h headerHit) bool { return h.tabKey == problemsTabKey }) {
		t.Errorf("no click target for the chip in %+v", hits)
	}
	keys := tabKeys(m)
	if keys[len(keys)-1] != problemsTabKey {
		t.Errorf("tabs = %v, want the Problems tab last", keys)
	}
	if bar := ansi.Strip(m.tabBar(m.target(), w)); !strings.Contains(bar, "✗ Problems 3") {
		t.Errorf("tab bar = %q", bar)
	}

	m = selectChange(t, m, "good")
	row3, hits = m.changeHeaderRow3(m.target().change, w)
	if s := ansi.Strip(row3); strings.Contains(s, "✗") || strings.Contains(s, "!") {
		t.Errorf("clean change row 3 = %q, want no chip", ansi.Strip(row3))
	}
	if slices.ContainsFunc(hits, func(h headerHit) bool { return h.tabKey == problemsTabKey }) {
		t.Error("clean change has a problems click target")
	}
	if slices.Contains(tabKeys(m), problemsTabKey) {
		t.Errorf("clean change tabs = %v, want no Problems tab", tabKeys(m))
	}
}

func TestListRowsShowProblemCounts(t *testing.T) {
	m := repoModel(t, problemRepo(t), 140, 40)
	row := func(p panelID, i int) string { return ansi.Strip(m.renderRow(p, i, 60, false, false)) }

	if r := row(panelChanges, 0); !strings.Contains(r, "✗3") {
		t.Errorf("bad change row = %q, want ✗3", r)
	}
	if r := row(panelChanges, 1); strings.ContainsAny(r, "✗!") {
		t.Errorf("clean change row = %q, want no marker", r)
	}
	if r := row(panelSpecs, 0); !strings.Contains(r, "!1") {
		t.Errorf("spec row = %q, want !1", r)
	}
}

func TestClickingListRowProblemBadgeOpensProblems(t *testing.T) {
	root := problemRepo(t)
	for _, size := range [][2]int{{120, 40}, {60, 20}} {
		// Changes row with ✗3: clicking non-badge cells only selects; clicking ✗3 opens Problems.
		m := repoModel(t, root, size[0], size[1])
		m = selectChange(t, m, "good")
		badIdx := m.indexOf(panelChanges, "bad")
		if badIdx < 0 {
			t.Fatal("missing bad change")
		}
		// Ensure bad is visible in the viewport (compact 60x20 shows 1 row when scrolled down).
		m.offsets[panelChanges] = 0
		content := m.geometry().listContent(panelChanges)
		rowY := content.y + badIdx - m.offsets[panelChanges]
		_, _, _, spans := m.listRowRight(panelChanges, badIdx, content.w)
		if len(spans) != 1 {
			t.Fatalf("%dx%d: expected 1 problem span on bad change, got %+v", size[0], size[1], spans)
		}
		rendered := ansi.Strip(m.renderRow(panelChanges, badIdx, content.w, false, false))
		if got := cutWidth(rendered, spans[0].x0, spans[0].x1, m.widthMethod); got != "✗3" {
			t.Fatalf("%dx%d: change problem span %+v covers %q in %q", size[0], size[1], spans[0], got, rendered)
		}

		// Click on the change name: selects bad without opening Problems.
		m = step(t, m, tea.MouseClickMsg{X: content.x + 3, Y: rowY, Button: tea.MouseLeft})
		if m.target().change.ID != "bad" || m.onProblemsTab() || m.focus == panelMain {
			t.Fatalf("%dx%d: name click gave change=%q focus=%v onProblems=%v", size[0], size[1], m.target().change.ID, m.focus, m.onProblemsTab())
		}
		// Click on PDST right of ✗3: stays on Changes without opening Problems.
		m = step(t, m, tea.MouseClickMsg{X: content.x + spans[0].x1 + 1, Y: rowY, Button: tea.MouseLeft})
		if m.onProblemsTab() || m.focus == panelMain {
			t.Fatalf("%dx%d: PDST click unexpectedly opened Problems (focus=%v)", size[0], size[1], m.focus)
		}
		// Click directly on ✗3: focuses Main and opens Problems.
		m = step(t, m, tea.MouseClickMsg{X: content.x + spans[0].x0, Y: rowY, Button: tea.MouseLeft})
		if !m.onProblemsTab() || m.focus != panelMain {
			t.Fatalf("%dx%d: clicking ✗3 did not open Problems (focus=%v onProblems=%v)", size[0], size[1], m.focus, m.onProblemsTab())
		}

		// Specs row with !1: clicking non-badge cells only selects; clicking !1 opens Problems.
		sm := repoModel(t, root, size[0], size[1])
		sm = step(t, sm, key("2"))
		specIdx := sm.indexOf(panelSpecs, "s")
		if specIdx < 0 {
			t.Fatal("missing spec s")
		}
		sContent := sm.geometry().listContent(panelSpecs)
		sRowY := sContent.y + specIdx - sm.offsets[panelSpecs]
		_, _, _, sSpans := sm.listRowRight(panelSpecs, specIdx, sContent.w)
		if len(sSpans) != 1 {
			t.Fatalf("%dx%d: expected 1 problem span on spec s, got %+v", size[0], size[1], sSpans)
		}
		sRendered := ansi.Strip(sm.renderRow(panelSpecs, specIdx, sContent.w, false, false))
		if got := cutWidth(sRendered, sSpans[0].x0, sSpans[0].x1, sm.widthMethod); got != "!1" {
			t.Fatalf("%dx%d: spec problem span %+v covers %q in %q", size[0], size[1], sSpans[0], got, sRendered)
		}
		// Click on req column right of !1: does not open Problems.
		sm = step(t, sm, tea.MouseClickMsg{X: sContent.x + sSpans[0].x1 + 2, Y: sRowY, Button: tea.MouseLeft})
		if sm.onProblemsTab() || sm.focus == panelMain {
			t.Fatalf("%dx%d: clicking req unexpectedly opened Problems (focus=%v)", size[0], size[1], sm.focus)
		}
		// Click directly on !1: focuses Main and opens Problems.
		sm = step(t, sm, tea.MouseClickMsg{X: sContent.x + sSpans[0].x0, Y: sRowY, Button: tea.MouseLeft})
		if !sm.onProblemsTab() || sm.focus != panelMain {
			t.Fatalf("%dx%d: clicking !1 on spec row did not open Problems (focus=%v onProblems=%v)", size[0], size[1], sm.focus, sm.onProblemsTab())
		}
	}
}

func TestProblemChipOnMainSpec(t *testing.T) {
	m := repoModel(t, problemRepo(t), 140, 40)
	m = step(t, m, key("2"))
	w, _ := m.mainInner()
	row3, hits := m.specHeaderRow3(m.target().spec, w)
	if !strings.Contains(ansi.Strip(row3), "! 1") {
		t.Errorf("spec row 3 = %q, want ! 1", ansi.Strip(row3))
	}
	if !slices.ContainsFunc(hits, func(h headerHit) bool { return h.tabKey == problemsTabKey }) {
		t.Errorf("no click target in %+v", hits)
	}
	if keys := tabKeys(m); keys[len(keys)-1] != problemsTabKey {
		t.Errorf("spec tabs = %v", keys)
	}
}

func TestClickingChipOpensProblemsTabAndKeepsDiffMode(t *testing.T) {
	m := repoModel(t, problemRepo(t), 140, 40)
	m = selectChange(t, m, "bad")
	m = step(t, m, key("d"))
	g := m.geometry()
	w, _ := m.mainInner()
	_, hits := m.changeHeaderRow3(m.target().change, w)
	i := slices.IndexFunc(hits, func(h headerHit) bool { return h.tabKey == problemsTabKey })
	if i < 0 {
		t.Fatalf("no chip hit in %+v", hits)
	}
	m = step(t, m, tea.MouseClickMsg{X: g.main.x + 1 + hits[i].x0, Y: g.main.y + 3, Button: tea.MouseLeft})
	if m.focus != panelMain {
		t.Errorf("focus = %v, want main", m.focus)
	}
	if !m.diffMode {
		t.Error("clicking the chip should preserve diff mode")
	}
	if !m.onProblemsTab() {
		t.Fatal("chip click did not select the Problems tab")
	}
	if len(m.problemList) != 3 {
		t.Errorf("rendered %d problems, want 3", len(m.problemList))
	}
}

func TestProblemsTabListsProblemsWithLocations(t *testing.T) {
	m := repoModel(t, problemRepo(t), 140, 40)
	m = selectChange(t, m, "bad")
	m.tabs[m.target().key()] = problemsTabKey
	m = step(t, m, key("0"))
	view := ansi.Strip(m.render())
	for _, want := range []string{
		"1 error, 2 warnings",
		"specs/auth/spec.md:2",
		"must have at least one scenario",
		"design.md",
		"file is empty",
		"should contain SHALL or MUST",
	} {
		if !strings.Contains(view, want) {
			t.Errorf("view missing %q", want)
		}
	}
	if strings.Index(view, "at least one scenario") > strings.Index(view, "file is empty") {
		t.Error("error should be listed before warnings")
	}
}

func TestProblemsTabFitsNarrowTerminals(t *testing.T) {
	for _, size := range [][2]int{{140, 40}, {80, 24}, {60, 30}, {40, 20}, {30, 15}} {
		m := repoModel(t, problemRepo(t), size[0], size[1])
		m = selectChange(t, m, "bad")
		m.tabs[m.target().key()] = problemsTabKey
		m = step(t, m, key("0"))
		lines := strings.Split(m.render(), "\n")
		if len(lines) != size[1] {
			t.Errorf("%dx%d: %d lines", size[0], size[1], len(lines))
		}
		for i, l := range lines {
			if w := ansi.StringWidth(l); w > size[0] {
				t.Errorf("%dx%d: line %d is %d cells wide", size[0], size[1], i, w)
			}
		}
		joined := strings.Join(strings.Fields(ansi.Strip(strings.Join(m.docLines, "\n"))), " ")
		if size[0] >= 60 && !strings.Contains(joined, "at least one scenario") {
			t.Errorf("%dx%d: message missing from %q", size[0], size[1], joined)
		}
	}
}

func TestProblemsTabKeyboardNavigation(t *testing.T) {
	m := repoModel(t, problemRepo(t), 140, 40)
	m = selectChange(t, m, "bad")
	m.tabs[m.target().key()] = problemsTabKey
	m = step(t, m, key("0"))

	if m.problemCursor != 0 {
		t.Fatalf("cursor = %d, want 0", m.problemCursor)
	}
	m = step(t, m, key("j"))
	if m.problemCursor != 1 {
		t.Errorf("after j cursor = %d, want 1 (j/k move the selection here)", m.problemCursor)
	}
	m = step(t, m, key("G"))
	if m.problemCursor != 2 {
		t.Errorf("after G cursor = %d, want 2", m.problemCursor)
	}
	m = step(t, m, key("j"))
	if m.problemCursor != 2 {
		t.Errorf("cursor ran past the end: %d", m.problemCursor)
	}
	m = step(t, m, key("g"))
	m = step(t, m, key("j"))
	m = step(t, m, key("enter"))
	if cur, _ := m.currentTab(m.target()); cur.key != "design.md" {
		t.Errorf("enter opened %q, want design.md", cur.key)
	}
	if m.focus != panelMain {
		t.Errorf("focus = %v, want main", m.focus)
	}
}

func TestProblemsTabMouseRowOpensFile(t *testing.T) {
	m := repoModel(t, problemRepo(t), 140, 40)
	m = selectChange(t, m, "bad")
	m.tabs[m.target().key()] = problemsTabKey
	m = step(t, m, key("0"))

	vp := m.mainViewportRect()
	row := m.problemFirst[0]
	m = step(t, m, tea.MouseClickMsg{X: vp.x + 5, Y: vp.y + row - m.vp.YOffset(), Button: tea.MouseLeft})
	if cur, _ := m.currentTab(m.target()); cur.key != "specs/auth/spec.md" {
		t.Errorf("click opened %q, want specs/auth/spec.md", cur.key)
	}
	if m.sel.dragging {
		t.Error("clicking a problem should not start a text selection")
	}
}

func TestOpenProblemOnMainSpecAndMissingFile(t *testing.T) {
	m := repoModel(t, problemRepo(t), 140, 40)
	m = step(t, m, key("2"))
	m.tabs[m.target().key()] = problemsTabKey
	if !m.openProblem(0) {
		t.Fatal("openProblem failed for a main spec problem")
	}
	if cur, _ := m.currentTab(m.target()); cur.key != "spec.md" {
		t.Errorf("opened %q, want spec.md", cur.key)
	}

	m.snap.Problems = append(m.snap.Problems, spec.Problem{
		Level: spec.LevelError, Subject: spec.SubjectSpec, ID: "s", File: "gone.md", Message: "x",
	})
	m.tabs[m.target().key()] = problemsTabKey
	idx := len(m.problemsFor(m.target())) - 1
	if m.openProblem(idx) {
		t.Error("openProblem reported success for a file without a tab")
	}
	if cur, _ := m.currentTab(m.target()); !cur.problems {
		t.Errorf("current tab = %q, want it unchanged", cur.key)
	}
	if m.openProblem(99) || m.openProblem(-1) {
		t.Error("out-of-range problem index should be a no-op")
	}
}

func TestProblemsTabDisappearsWhenFixed(t *testing.T) {
	root := problemRepo(t)
	m := repoModel(t, root, 140, 40)
	m = selectChange(t, m, "bad")
	m.tabs[m.target().key()] = problemsTabKey
	m = step(t, m, key("0"))

	writeRepoFile(t, root, "openspec/changes/bad/design.md", "## Context\nSomething.\n")
	writeRepoFile(t, root, "openspec/changes/bad/specs/auth/spec.md", validDelta)
	snap, err := spec.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	m = step(t, m, loadedMsg{snap: snap})
	if slices.Contains(tabKeys(m), problemsTabKey) {
		t.Errorf("tabs = %v, want the Problems tab gone", tabKeys(m))
	}
	if cur, ok := m.currentTab(m.target()); !ok || cur.problems {
		t.Errorf("current tab = %+v, want it to fall back to a file tab", cur)
	}
}

func TestHeaderCountsErrorsAndReadyToArchive(t *testing.T) {
	m := repoModel(t, problemRepo(t), 300, 40)
	header := ansi.Strip(m.renderHeader())
	if !strings.Contains(header, "✗ 1 error") {
		t.Errorf("header = %q, want a total error count", header)
	}
	if !strings.Contains(header, "2 active, 1 ready to archive") {
		t.Errorf("header = %q, want 1 ready to archive", header)
	}

	root := t.TempDir()
	writeRepoFile(t, root, "openspec/changes/w/proposal.md", proposalText)
	writeRepoFile(t, root, "openspec/changes/w/design.md", "")
	writeRepoFile(t, root, "openspec/changes/w/tasks.md", "- [x] 1.1 done\n")
	m = repoModel(t, root, 300, 40)
	header = ansi.Strip(m.renderHeader())
	if strings.Contains(header, "error") {
		t.Errorf("header = %q, want no error count for warnings only", header)
	}
	if !strings.Contains(header, "1 ready to archive") {
		t.Errorf("header = %q, a change with only warnings is still ready to archive", header)
	}
}

func TestHelpLegendMentionsProblems(t *testing.T) {
	m := repoModel(t, problemRepo(t), 120, 60)
	text := ansi.Strip(strings.Join(m.helpLines(), "\n"))
	for _, hint := range []string{
		"Problems:", "✗N/!N on rows", "✗ N/! N in headers",
		"Conflicts: ⇄N on rows", "N conflicts in headers",
		"! warning", "deletion diff", "full directory paths",
	} {
		if !strings.Contains(text, hint) {
			t.Errorf("help missing %q:\n%s", hint, text)
		}
	}
	if strings.Contains(text, "Conflicts: !N") {
		t.Errorf("help still documents !N for conflicts:\n%s", text)
	}

	// Compact 80x16 Help fits every legend line cleanly inside the modal inner width.
	compact := repoModel(t, problemRepo(t), 80, 16)
	innerW := max(compact.helpModalWidth()-2, 1)
	inLegend := false
	for _, line := range compact.helpLines() {
		plain := ansi.Strip(line)
		if strings.HasPrefix(plain, "  Legend:") {
			inLegend = true
		}
		if !inLegend {
			continue
		}
		if w := ansi.StringWidth(line); w > innerW {
			t.Errorf("80x16 help legend line exceeds inner width %d (%d): %q", innerW, w, plain)
		}
	}
	if !inLegend {
		t.Fatal("80x16 help missing Legend section")
	}
}

func TestUnifiedProblemsTabLabels(t *testing.T) {
	m := New(Options{Root: t.TempDir()})
	errProb := spec.Problem{Level: spec.LevelError, Message: "missing scenario"}
	warnProb := spec.Problem{Level: spec.LevelWarning, Message: "short purpose"}
	conflict := spec.Conflict{Capability: "auth", Requirement: "Login", Message: "overlap"}

	cases := []struct {
		name string
		ps   []spec.Problem
		cs   []spec.Conflict
		want string
	}{
		{"errors only", []spec.Problem{errProb, warnProb}, nil, "✗ Problems 2"},
		{"warnings only", []spec.Problem{warnProb}, nil, "! Problems 1"},
		{"conflicts only", nil, []spec.Conflict{conflict, conflict}, "✗ Problems 2"},
		{"errors and conflicts", []spec.Problem{errProb, errProb, warnProb}, []spec.Conflict{conflict, conflict}, "✗ Problems 5"},
		{"warnings and conflicts", []spec.Problem{warnProb}, []spec.Conflict{conflict}, "✗ Problems 2"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := m.problemsTab(tc.ps, tc.cs).label
			if got != tc.want {
				t.Errorf("problemsTab label = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestProblemsTabFooterAndEditGuard(t *testing.T) {
	m := repoModel(t, problemRepo(t), 140, 40)
	m = selectChange(t, m, "bad")
	m.tabs[m.target().key()] = problemsTabKey
	m = step(t, m, key("0"))
	if footer := ansi.Strip(m.renderFooter()); !strings.Contains(footer, "enter open file") {
		t.Errorf("footer = %q, want an enter hint", footer)
	}
	t.Setenv("VISUAL", "true")
	if cmd := m.editCmd(); cmd != nil {
		t.Error("editCmd should do nothing on the Problems tab")
	}
}
