package ui

import (
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/olegbilovus/lazyopenspec/internal/gitx"
	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

func uiConflictModel(t *testing.T, inputs []conflictInput) Model {
	t.Helper()
	main, linked := inputs[0].snapshot.Root, inputs[1].snapshot.Root
	m := New(Options{Root: main})
	m = step(t, m, tea.WindowSizeMsg{Width: 140, Height: 44})
	m = step(t, m, gitMsg{sessionID: m.id, worktrees: gitx.Worktrees{
		Key: inputs[0].group, Roots: []gitx.Worktree{
			{Root: main, Top: inputs[0].top, Head: inputs[0].head, Branch: "main"},
			{Root: linked, Top: inputs[1].top, Head: inputs[1].head, Branch: "agent"},
		},
	}})
	for i, input := range inputs {
		m = step(t, m, loadedMsg{sessionID: m.sessions[i].id, snap: input.snapshot})
	}
	return step(t, m, analyzeConflictInputs(m.conflictInputs(), nil))
}

func selectConflictChange(t *testing.T, m Model, checkout int, change string) Model {
	t.Helper()
	id := m.viewID(itemOrigin{m.sessions[checkout].id, change, panelChanges})
	i := m.indexOf(panelChanges, id)
	if i < 0 {
		t.Fatalf("missing change %s", change)
	}
	m.cursors[panelChanges] = i
	m.clampAll()
	m.setFocus(panelChanges)
	w, _ := m.mainInner()
	_, hits := m.changeHeaderRow3(m.target().change, w)
	for _, h := range hits {
		if h.tabKey == problemsTabKey {
			g := m.geometry().main
			return step(t, m, tea.MouseClickMsg{X: g.x + 1 + h.x0, Y: g.y + 3, Button: tea.MouseLeft})
		}
	}
	t.Fatalf("missing conflict chip for %s", change)
	return m
}

func TestWorktreeConflictViewAndNavigation(t *testing.T) {
	main, linked, _ := linkedConflictFixture(t)
	inputs := fixtureConflictInputs(t, main, linked)
	m := uiConflictModel(t, inputs)
	if header := ansi.Strip(m.renderHeader()); !strings.Contains(header, "3 conflicts") || !strings.Contains(header, "2 worktrees") {
		t.Fatalf("header = %q", header)
	}
	if m.count(panelChanges) != 5 {
		t.Fatalf("expected the inherited draft to show once, got %d changes", m.count(panelChanges))
	}
	for i, change := range []string{"expire-early", "expire-late"} {
		id := m.viewID(itemOrigin{m.sessions[i].id, change, panelChanges})
		row := ansi.Strip(m.renderRow(panelChanges, m.indexOf(panelChanges, id), 56, false, false))
		if !strings.Contains(row, "⇄1 ") || !strings.Contains(row, change) {
			t.Fatalf("change row = %q", row)
		}
		narrow := ansi.Strip(m.renderRow(panelChanges, m.indexOf(panelChanges, id), 34, false, false))
		if !strings.Contains(narrow, change) || !strings.Contains(narrow, "⇄1") {
			t.Fatalf("narrow change row = %q", narrow)
		}
	}
	auth := m.viewID(itemOrigin{m.id, "auth", panelSpecs})
	row := ansi.Strip(m.renderRow(panelSpecs, m.indexOf(panelSpecs, auth), 56, false, false))
	if !strings.Contains(row, "⇄1 Δ2") {
		t.Fatalf("spec row = %q", row)
	}
	m = selectConflictChange(t, m, 0, "expire-early")
	doc := ansi.Strip(strings.Join(m.docLines, "\n"))
	if !m.onProblemsTab() || !strings.Contains(doc, "Expired session") || !strings.Contains(doc, "agent checkout") {
		t.Fatalf("conflict problems view = %s", doc)
	}
	m = step(t, m, key("j"))
	m = step(t, m, key("enter"))
	if tab, ok := m.currentTab(m.target()); !ok || !strings.HasPrefix(tab.path, linked) || !strings.Contains(tab.path, "expire-late") {
		t.Fatalf("keyboard navigation opened %+v", tab)
	}
	m = selectConflictChange(t, m, 1, "send-alert")
	y := m.mainViewportRect().y + m.problemFirst[0] - m.vp.YOffset()
	m = step(t, m, tea.MouseClickMsg{X: m.mainViewportRect().x + 2, Y: y, Button: tea.MouseLeft})
	if tab, ok := m.currentTab(m.target()); !ok || !tab.deletion || !strings.HasPrefix(tab.path, main) {
		t.Fatalf("mouse navigation opened %+v", tab)
	}
	doc = ansi.Strip(strings.Join(m.docLines, "\n"))
	if !strings.Contains(doc, "shared ancestor") || !strings.Contains(doc, "the session ends") {
		t.Fatalf("expected a deletion diff, got %s", doc)
	}
	updated := *inputs[0].snapshot
	updated.Changes = nil
	m = step(t, m, loadedMsg{sessionID: m.id, snap: &updated})
	m = step(t, m, analyzeConflictInputs(m.conflictInputs(), m.analysis.result.cache))
	if m.conflictCount != 1 || !strings.Contains(ansi.Strip(m.renderHeader()), "1 conflict") {
		t.Fatalf("expected only the deletion conflict after refresh, got %d", m.conflictCount)
	}
	m = step(t, m, key("x"))
	r := m.sessionModalRect()
	for i, path := range []string{main, linked} {
		var lines []string
		for _, row := range m.sessionRows(r.w - 2) {
			if row.session == i {
				lines = append(lines, strings.TrimSpace(ansi.Strip(row.content)))
			}
		}
		if !strings.Contains(strings.Join(lines, ""), path) {
			t.Fatalf("session switcher omitted part of path %q: %v", path, lines)
		}
	}
}

func TestProblemsShortcutOpensLinkedConflictSource(t *testing.T) {
	main, linked, _ := linkedConflictFixture(t)
	m := uiConflictModel(t, fixtureConflictInputs(t, main, linked))
	id := m.viewID(itemOrigin{m.sessions[0].id, "expire-early", panelChanges})
	m.cursors[panelChanges] = m.indexOf(panelChanges, id)
	m.setFocus(panelChanges)
	m = step(t, m, tea.WindowSizeMsg{Width: 60, Height: 16})
	m = step(t, m, key("p"))
	if m.focus != panelMain || !m.onProblemsTab() {
		t.Fatal("p did not open conflict Problems")
	}
	m = step(t, m, key("j"))
	m = step(t, m, key("enter"))
	if tab, ok := m.currentTab(m.target()); !ok || !strings.HasPrefix(tab.path, linked) {
		t.Fatalf("linked source = %+v", tab)
	}
}

func TestSessionSwitcherWrapsFullPaths(t *testing.T) {
	root := t.TempDir()
	main := filepath.Join(root, "primary", "project")
	linked := filepath.Join(root, strings.Repeat("agent-parent/", 14), "agent-leaf", "project")
	m := New(Options{Sessions: []SessionTarget{{Root: main}, {Root: linked}}})
	m = step(t, m, tea.WindowSizeMsg{Width: 48, Height: 12})
	m = step(t, m, gitMsg{sessionID: m.id, worktrees: gitx.Worktrees{Key: "fixture", Roots: []gitx.Worktree{
		{Root: main, Branch: "main"}, {Root: linked, Branch: "agent"},
	}}})
	m = step(t, m, loadedMsg{sessionID: m.id, snap: &spec.Snapshot{Root: main, Exists: true}})
	if header := ansi.Strip(m.renderHeader()); !strings.Contains(header, "project") || strings.Contains(header, "primary") {
		t.Fatalf("expected basename in narrow main view, got %q", header)
	}
	m = step(t, m, key("x"))
	r := m.sessionModalRect()
	rows := m.sessionRows(r.w - 2)
	var last int
	for i, row := range rows {
		if row.session == 1 {
			last = i
		}
		if strings.Contains(ansi.Strip(row.content), "…") && (i > 0 && rows[i-1].session == row.session) {
			t.Fatalf("wrapped path was truncated in %q", row.content)
		}
	}
	if last < 5 {
		t.Fatal("long path did not wrap")
	}
	for range len(rows) {
		m = step(t, m, key("pgdown"))
	}
	if m.sessionCursor != 1 || last < m.sessionOffset || last >= m.sessionOffset+m.sessionListHeight() {
		t.Fatal("last line of a long path was not reachable")
	}
	if view := ansi.Strip(m.View().Content); !strings.Contains(view, "project") {
		t.Fatalf("missing path suffix in Session Switcher: %s", view)
	}
	m = step(t, m, tea.MouseClickMsg{X: r.x + 2, Y: r.y + 2 + last - m.sessionOffset, Button: tea.MouseLeft})
	if m.active != 1 || m.showSessions {
		t.Fatal("clicking a wrapped line did not switch its worktree")
	}
}

func TestConflictSourcesConsistentShortening(t *testing.T) {
	base := t.TempDir()
	mainDir := filepath.Join(base, "medium-parent-folder", "project-alpha")
	linkedDir := filepath.Join(base, strings.Repeat("nested-worktree/", 5), "project-alpha-wt-conflict")

	m := New(Options{Sessions: []SessionTarget{
		{Root: mainDir, Display: mainDir},
		{Root: linkedDir, Display: linkedDir},
	}})
	m = step(t, m, tea.WindowSizeMsg{Width: 140, Height: 40})
	m = step(t, m, gitMsg{sessionID: m.id, worktrees: gitx.Worktrees{
		Key: "fixture",
		Roots: []gitx.Worktree{
			{Root: mainDir, Branch: "main"},
			{Root: linkedDir, Branch: "conflict"},
		},
	}})

	cs := []spec.Conflict{{
		Capability:  "payments",
		Requirement: "Charge validation",
		Message:     "Two changes edit the same scenario.",
		Sources: [2]spec.ConflictSource{
			{
				Root:       mainDir,
				Capability: "payments",
				Change:     "wt-payments-overhaul",
				File:       filepath.Join(mainDir, "openspec", "changes", "wt-payments-overhaul", "specs", "payments", "spec.md"),
				Line:       12,
				Action:     "modifies scenario",
			},
			{
				Root:       linkedDir,
				Capability: "payments",
				Change:     "wt-payments-refunds",
				File:       filepath.Join(linkedDir, "openspec", "changes", "wt-payments-refunds", "specs", "payments", "spec.md"),
				Line:       15,
				Action:     "modifies scenario",
			},
		},
	}}

	m.problemFirst = make([]int, 2)
	var lines []string
	m.renderConflictSources(cs, 96, func(idx int, parts ...problemPart) {
		var sb strings.Builder
		for _, pt := range parts {
			sb.WriteString(pt.text)
		}
		lines = append(lines, sb.String())
		m.problemRows = append(m.problemRows, idx)
	})
	rendered := strings.Join(lines, "\n")
	if strings.Contains(rendered, "medium-parent-folder") || strings.Contains(rendered, "nested-worktree") {
		t.Fatalf("renderConflictSources mixed or kept full paths instead of shortening consistently:\n%s", rendered)
	}
	if !strings.Contains(rendered, "main project-alpha / wt-payments-overhaul  modifies scenario") {
		t.Fatalf("expected crisp single-line source for main worktree, got:\n%s", rendered)
	}
	if !strings.Contains(rendered, "conflict project-alpha-wt-conflict / wt-payments-refunds  modifies scenario") {
		t.Fatalf("expected crisp single-line source for linked worktree, got:\n%s", rendered)
	}
}

func TestConflictRowAlignmentAndClickTargets(t *testing.T) {
	main, linked, _ := linkedConflictFixture(t)
	m := uiConflictModel(t, fixtureConflictInputs(t, main, linked))

	conflictedID := m.viewID(itemOrigin{m.sessions[0].id, "expire-early", panelChanges})
	cleanID := m.viewID(itemOrigin{m.sessions[0].id, "shared", panelChanges})
	confIdx := m.indexOf(panelChanges, conflictedID)
	cleanIdx := m.indexOf(panelChanges, cleanID)
	if confIdx < 0 || cleanIdx < 0 {
		t.Fatalf("missing test changes: confIdx=%d cleanIdx=%d", confIdx, cleanIdx)
	}

	// PDST columns stay vertically aligned in display cells between conflicted and clean rows.
	displayCol := func(s, sub string) int {
		idx := strings.Index(s, sub)
		if idx < 0 {
			return -1
		}
		return ansi.StringWidth(s[:idx])
	}
	for _, w := range []int{56, 36, 34} {
		confRow := ansi.Strip(m.renderRow(panelChanges, confIdx, w, false, false))
		cleanRow := ansi.Strip(m.renderRow(panelChanges, cleanIdx, w, false, false))
		confPDST := displayCol(confRow, "PDST")
		cleanPDST := displayCol(cleanRow, "PDST")
		if confPDST < 0 || confPDST != cleanPDST {
			t.Fatalf("width %d: PDST misaligned: conflicted=%d (%q) vs clean=%d (%q)", w, confPDST, confRow, cleanPDST, cleanRow)
		}
		badgeCol := displayCol(confRow, "⇄1")
		if badgeCol < 0 || badgeCol >= confPDST {
			t.Fatalf("width %d: expected ⇄1 left of PDST in %q", w, confRow)
		}
	}

	// Clicking the relocated ⇄1 badge opens Problems at both wide (120x40) and narrow (60x20) sizes.
	for _, size := range [][2]int{{120, 40}, {60, 20}} {
		cm := uiConflictModel(t, fixtureConflictInputs(t, main, linked))
		cm = step(t, cm, tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		cm = step(t, cm, key("1"))
		// Ensure the conflicted row is scrolled into view (at 60x20, Changes shows 1 row).
		cm.cursors[panelChanges] = confIdx
		cm.clampAll()
		content := cm.geometry().listContent(panelChanges)
		rowY := content.y + confIdx - cm.offsets[panelChanges]
		_, _, _, spans := cm.listRowRight(panelChanges, confIdx, content.w)
		if len(spans) != 1 || spans[0].x1 <= spans[0].x0 {
			t.Fatalf("%dx%d: unexpected conflict click spans: %+v", size[0], size[1], spans)
		}
		x0, x1 := spans[0].x0, spans[0].x1
		rendered := ansi.Strip(cm.renderRow(panelChanges, confIdx, content.w, false, false))
		if got := cutWidth(rendered, x0, x1, cm.widthMethod); got != "⇄1" {
			t.Fatalf("%dx%d: conflict span [%d,%d) covers %q in %q", size[0], size[1], x0, x1, got, rendered)
		}

		// Clicking right of the badge (on PDST) selects the row without opening Problems.
		cm = step(t, cm, tea.MouseClickMsg{X: content.x + x1 + 2, Y: rowY, Button: tea.MouseLeft})
		if cm.onProblemsTab() || cm.focus == panelMain {
			t.Fatalf("%dx%d: clicking PDST unexpectedly opened Problems (focus=%v)", size[0], size[1], cm.focus)
		}

		// Clicking directly on ⇄1 focuses panelMain and opens the Problems tab.
		cm = step(t, cm, tea.MouseClickMsg{X: content.x + x0, Y: rowY, Button: tea.MouseLeft})
		if !cm.onProblemsTab() || cm.focus != panelMain {
			t.Fatalf("%dx%d: clicking ⇄1 did not open Problems (focus=%v onProblems=%v)", size[0], size[1], cm.focus, cm.onProblemsTab())
		}
	}

	// Clicking ⇄1 on a Specs row also opens Problems.
	sm := uiConflictModel(t, fixtureConflictInputs(t, main, linked))
	sm = step(t, sm, tea.WindowSizeMsg{Width: 120, Height: 40})
	sm = step(t, sm, key("2"))
	authIdx := sm.indexOf(panelSpecs, sm.viewID(itemOrigin{sm.sessions[0].id, "auth", panelSpecs}))
	content := sm.geometry().listContent(panelSpecs)
	_, _, _, spans := sm.listRowRight(panelSpecs, authIdx, content.w)
	if len(spans) != 1 || spans[0].x1 <= spans[0].x0 {
		t.Fatalf("missing spec conflict click span: %+v", spans)
	}
	specRendered := ansi.Strip(sm.renderRow(panelSpecs, authIdx, content.w, false, false))
	if got := cutWidth(specRendered, spans[0].x0, spans[0].x1, sm.widthMethod); got != "⇄1" {
		t.Fatalf("spec conflict span %+v covers %q in %q", spans[0], got, specRendered)
	}
	sm = step(t, sm, tea.MouseClickMsg{X: content.x + spans[0].x0, Y: content.y + authIdx - sm.offsets[panelSpecs], Button: tea.MouseLeft})
	if !sm.onProblemsTab() || sm.focus != panelMain {
		t.Fatalf("clicking ⇄1 on spec row did not open Problems (focus=%v onProblems=%v)", sm.focus, sm.onProblemsTab())
	}
}

func TestConflictAndWarningCombinedRowAndClicks(t *testing.T) {
	main, linked, _ := linkedConflictFixture(t)
	newCombinedModel := func(w, h int) (Model, int, int, int) {
		m := uiConflictModel(t, fixtureConflictInputs(t, main, linked))
		confID := m.viewID(itemOrigin{m.sessions[0].id, "expire-early", panelChanges})
		cleanID := m.viewID(itemOrigin{m.sessions[0].id, "shared", panelChanges})
		authID := m.viewID(itemOrigin{m.sessions[0].id, "auth", panelSpecs})
		snap := m.viewSnapshot()
		snap.Problems = append(snap.Problems,
			spec.Problem{
				Level:   spec.LevelWarning,
				Subject: spec.SubjectChange,
				ID:      confID,
				File:    "design.md",
				Message: "file is empty",
			},
			spec.Problem{
				Level:   spec.LevelWarning,
				Subject: spec.SubjectSpec,
				ID:      authID,
				File:    "spec.md",
				Message: "purpose is TBD",
			},
		)
		m = step(t, m, tea.WindowSizeMsg{Width: w, Height: h})
		return m, m.indexOf(panelChanges, confID), m.indexOf(panelChanges, cleanID), m.indexOf(panelSpecs, authID)
	}

	m, confIdx, cleanIdx, _ := newCombinedModel(120, 40)
	displayCol := func(s, sub string) int {
		idx := strings.Index(s, sub)
		if idx < 0 {
			return -1
		}
		return ansi.StringWidth(s[:idx])
	}
	for _, w := range []int{56, 36, 34} {
		confRow := ansi.Strip(m.renderRow(panelChanges, confIdx, w, false, false))
		cleanRow := ansi.Strip(m.renderRow(panelChanges, cleanIdx, w, false, false))
		if !strings.Contains(confRow, "⇄1 !1 ") {
			t.Fatalf("width %d: expected distinct '⇄1 !1 ' in %q", w, confRow)
		}
		if got, want := displayCol(confRow, "PDST"), displayCol(cleanRow, "PDST"); got < 0 || got != want {
			t.Fatalf("width %d: PDST misaligned on combined row: got %d (%q) vs clean %d (%q)", w, got, confRow, want, cleanRow)
		}
	}

	// Wide and narrow clicks on a Changes row carrying both ⇄1 and !1.
	for _, size := range [][2]int{{120, 40}, {60, 20}} {
		cm, cIdx, _, _ := newCombinedModel(size[0], size[1])
		cm = step(t, cm, key("1"))
		cm.cursors[panelChanges] = cIdx
		cm.clampAll()
		content := cm.geometry().listContent(panelChanges)
		rowY := content.y + cIdx - cm.offsets[panelChanges]
		_, _, _, spans := cm.listRowRight(panelChanges, cIdx, content.w)
		if len(spans) != 2 {
			t.Fatalf("%dx%d: expected 2 badge spans, got %+v", size[0], size[1], spans)
		}
		rendered := ansi.Strip(cm.renderRow(panelChanges, cIdx, content.w, false, false))
		if got := cutWidth(rendered, spans[0].x0, spans[0].x1, cm.widthMethod); got != "⇄1" {
			t.Fatalf("%dx%d: conflict span %+v covers %q in %q", size[0], size[1], spans[0], got, rendered)
		}
		if got := cutWidth(rendered, spans[1].x0, spans[1].x1, cm.widthMethod); got != "!1" {
			t.Fatalf("%dx%d: warning span %+v covers %q in %q", size[0], size[1], spans[1], got, rendered)
		}
		if spans[1].x0 != spans[0].x1+1 {
			t.Fatalf("%dx%d: expected single space between spans %+v", size[0], size[1], spans)
		}

		// Non-badge clicks (name, space between badges, PDST) only select the row.
		for _, click := range []struct {
			label string
			x     int
		}{
			{"name", content.x + 3},
			{"gap between badges", content.x + spans[0].x1},
			{"PDST", content.x + spans[1].x1 + 1},
		} {
			cm = step(t, cm, tea.MouseClickMsg{X: click.x, Y: rowY, Button: tea.MouseLeft})
			if cm.onProblemsTab() || cm.focus == panelMain {
				t.Fatalf("%dx%d: clicking %s unexpectedly opened Problems (focus=%v)", size[0], size[1], click.label, cm.focus)
			}
		}

		// Clicking ⇄1 opens Problems and focuses Main.
		cm = step(t, cm, tea.MouseClickMsg{X: content.x + spans[0].x0, Y: rowY, Button: tea.MouseLeft})
		if !cm.onProblemsTab() || cm.focus != panelMain {
			t.Fatalf("%dx%d: clicking ⇄1 did not open Problems (focus=%v onProblems=%v)", size[0], size[1], cm.focus, cm.onProblemsTab())
		}

		// Reset to a regular tab and list focus, then click !1 independently.
		cm.tabs[cm.target().key()] = "proposal.md"
		cm = step(t, cm, key("1"))
		cm.cursors[panelChanges] = cIdx
		cm.clampAll()
		cm = step(t, cm, tea.MouseClickMsg{X: content.x + spans[1].x0, Y: rowY, Button: tea.MouseLeft})
		if !cm.onProblemsTab() || cm.focus != panelMain {
			t.Fatalf("%dx%d: clicking !1 did not open Problems (focus=%v onProblems=%v)", size[0], size[1], cm.focus, cm.onProblemsTab())
		}
	}

	// Specs row carrying both ⇄1 and !1.
	sm, _, _, aIdx := newCombinedModel(120, 40)
	sm = step(t, sm, key("2"))
	content := sm.geometry().listContent(panelSpecs)
	rowY := content.y + aIdx - sm.offsets[panelSpecs]
	specRow := ansi.Strip(sm.renderRow(panelSpecs, aIdx, content.w, false, false))
	if !strings.Contains(specRow, "⇄1 !1 Δ2") {
		t.Fatalf("spec row = %q, want '⇄1 !1 Δ2'", specRow)
	}
	_, _, _, spans := sm.listRowRight(panelSpecs, aIdx, content.w)
	if len(spans) != 2 {
		t.Fatalf("expected 2 spec badge spans, got %+v", spans)
	}
	if got := cutWidth(specRow, spans[0].x0, spans[0].x1, sm.widthMethod); got != "⇄1" {
		t.Fatalf("spec conflict span %+v covers %q in %q", spans[0], got, specRow)
	}
	if got := cutWidth(specRow, spans[1].x0, spans[1].x1, sm.widthMethod); got != "!1" {
		t.Fatalf("spec warning span %+v covers %q in %q", spans[1], got, specRow)
	}
	// Clicking space between badges or req does not open Problems.
	for _, clickX := range []int{content.x + spans[0].x1, content.x + content.w - 2} {
		sm = step(t, sm, tea.MouseClickMsg{X: clickX, Y: rowY, Button: tea.MouseLeft})
		if sm.onProblemsTab() || sm.focus == panelMain {
			t.Fatalf("spec non-badge click at x=%d unexpectedly opened Problems", clickX)
		}
	}
	// Clicking ⇄1 opens Problems.
	sm = step(t, sm, tea.MouseClickMsg{X: content.x + spans[0].x0, Y: rowY, Button: tea.MouseLeft})
	if !sm.onProblemsTab() || sm.focus != panelMain {
		t.Fatalf("clicking ⇄1 on combined spec row did not open Problems (focus=%v onProblems=%v)", sm.focus, sm.onProblemsTab())
	}
	// Reset and click !1 independently.
	sm.tabs[sm.target().key()] = "spec.md"
	sm = step(t, sm, key("2"))
	sm = step(t, sm, tea.MouseClickMsg{X: content.x + spans[1].x0, Y: rowY, Button: tea.MouseLeft})
	if !sm.onProblemsTab() || sm.focus != panelMain {
		t.Fatalf("clicking !1 on combined spec row did not open Problems (focus=%v onProblems=%v)", sm.focus, sm.onProblemsTab())
	}
}

func TestConflictTabLabelsIncludeCapability(t *testing.T) {
	main, linked, _ := linkedConflictFixture(t)
	m := uiConflictModel(t, fixtureConflictInputs(t, main, linked))

	// 1. Deleted spec source -> "Deleted <capability> [<source>]"
	m = selectConflictChange(t, m, 1, "send-alert")
	y := m.mainViewportRect().y + m.problemFirst[0] - m.vp.YOffset()
	m = step(t, m, tea.MouseClickMsg{X: m.mainViewportRect().x + 2, Y: y, Button: tea.MouseLeft})
	tab, ok := m.currentTab(m.target())
	if !ok || !tab.deletion || !strings.HasPrefix(tab.label, "Deleted notifications [") {
		t.Fatalf("deleted conflict tab label = %q (ok=%v), want prefix %q", tab.label, ok, "Deleted notifications [")
	}

	// 2. Ad-hoc change delta source -> "Δ <capability> [<source>]"
	deltaSrc := spec.ConflictSource{
		Root:       linked,
		Capability: "user-auth",
		Change:     "expire-late",
		File:       filepath.Join(linked, "openspec", "changes", "expire-late", "specs", "auth", "spec.md"),
	}
	if got := conflictTabLabel(deltaSrc, "agent checkout"); got != "Δ user-auth [agent checkout]" {
		t.Fatalf("delta tab label = %q, want %q", got, "Δ user-auth [agent checkout]")
	}

	// 3. Ad-hoc main spec source -> "<capability>/spec.md [<source>]"
	specSrc := spec.ConflictSource{
		Root:       main,
		Capability: "user-auth",
		File:       filepath.Join(main, "openspec", "specs", "user-auth", "spec.md"),
	}
	if got := conflictTabLabel(specSrc, "main primary"); got != "user-auth/spec.md [main primary]" {
		t.Fatalf("main spec tab label = %q, want %q", got, "user-auth/spec.md [main primary]")
	}

	// Fallbacks when capability is empty.
	if got := conflictTabLabel(spec.ConflictSource{Deleted: true}, "main repo"); got != "Deleted spec [main repo]" {
		t.Fatalf("deleted fallback = %q", got)
	}
	if got := conflictTabLabel(spec.ConflictSource{}, "main repo"); got != "spec.md [main repo]" {
		t.Fatalf("spec fallback = %q", got)
	}
}
