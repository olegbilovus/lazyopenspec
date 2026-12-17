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
		if !strings.Contains(row, "1 conflict") || !strings.Contains(row, change) {
			t.Fatalf("change row = %q", row)
		}
		narrow := ansi.Strip(m.renderRow(panelChanges, m.indexOf(panelChanges, id), 34, false, false))
		if !strings.Contains(narrow, change) || !strings.Contains(narrow, "!1") {
			t.Fatalf("narrow change row = %q", narrow)
		}
	}
	auth := m.viewID(itemOrigin{m.id, "auth", panelSpecs})
	row := ansi.Strip(m.renderRow(panelSpecs, m.indexOf(panelSpecs, auth), 56, false, false))
	if !strings.Contains(row, "1 conflict") || !strings.Contains(row, "Δ2") {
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
