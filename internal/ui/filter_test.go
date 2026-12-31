package ui

import (
	"errors"
	"fmt"
	"github.com/olegbilovus/lazyopenspec/internal/gitx"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

func TestFilterNavigationAndRestore(t *testing.T) {
	m := New(Options{Root: t.TempDir()})
	m = step(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})
	snap := &spec.Snapshot{Exists: true, Changes: []spec.Change{{ID: "alpha"}, {ID: "beta"}, {ID: "gamma"}}, Specs: []spec.Spec{{ID: "auth"}}, Config: &spec.Config{Name: "config.yaml"}}
	m = step(t, m, loadedMsg{snap: snap})
	m = step(t, m, key("j"))
	m = step(t, m, key("/"))
	m = step(t, m, key("a"))
	m = step(t, m, key("l"))
	if m.count(panelChanges) != 1 || m.idAt(panelChanges, 0) != "alpha" {
		t.Fatalf("filtered changes: %v", m.changes())
	}
	m = step(t, m, key("esc"))
	if m.count(panelChanges) != 3 || m.idAt(panelChanges, m.cursors[panelChanges]) != "beta" {
		t.Fatal("escape did not restore selection")
	}
	m = step(t, m, key("/"))
	m = step(t, m, key("g"))
	m = step(t, m, key("enter"))
	if m.idAt(panelChanges, 0) != "gamma" {
		t.Fatal("filter not retained")
	}
	m = step(t, m, key("2"))
	m = step(t, m, key("/"))
	m = step(t, m, key("a"))
	m = step(t, m, key("enter"))
	if m.count(panelSpecs) != 2 || m.idAt(panelSpecs, 0) != spec.ConfigID {
		t.Fatal("config ordering changed")
	}
	m = step(t, m, key("1"))
	if m.filters[panelChanges] != "g" {
		t.Fatal("panel filter lost")
	}
	m.setFilter(panelChanges, "")
	if m.idAt(panelChanges, m.cursors[panelChanges]) != "beta" {
		t.Fatal("clear did not restore prior item")
	}
}

func TestFilterCompactNoMatches(t *testing.T) {
	m := fixtureModel(t, 60, 16)
	m = step(t, m, key("/"))
	m = step(t, m, key("q"))
	m = step(t, m, key("q"))
	view := ansi.Strip(m.View().Content)
	if !strings.Contains(view, "/qq  (0)") || !strings.Contains(view, "no matches") {
		t.Fatalf("compact filter feedback missing: %s", view)
	}
}
func TestFilterReloadAndActivityGroups(t *testing.T) {
	m := New(Options{Root: t.TempDir()})
	m = step(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})
	snap := &spec.Snapshot{Exists: true, Changes: []spec.Change{{ID: "alpha"}, {ID: "alpine"}, {ID: "beta"}}}
	m = step(t, m, loadedMsg{snap: snap})
	m.setFilter(panelChanges, "AL")
	m = step(t, m, key("j"))
	next := *snap
	next.Changes = []spec.Change{{ID: "alpaca"}, {ID: "alpha"}, {ID: "alpine"}, {ID: "beta"}}
	m = step(t, m, loadedMsg{snap: &next})
	if got := m.idAt(panelChanges, m.cursors[panelChanges]); got != "alpine" {
		t.Fatalf("selection after reload %q", got)
	}
	next2 := next
	next2.Changes = []spec.Change{{ID: "alpha"}, {ID: "beta"}}
	m = step(t, m, loadedMsg{snap: &next2})
	if got := m.idAt(panelChanges, m.cursors[panelChanges]); got != "alpha" {
		t.Fatalf("nearest selection %q", got)
	}
	m.activity = []activityEntry{{key: "one", event: spec.Event{ID: "alpha", Detail: "proposal"}, versions: []fileVersion{{num: 1, detail: "initial"}, {num: 2, detail: "updated"}}}, {key: "two", event: spec.Event{ID: "other"}}}
	m.expandedActivity = "one"
	m.setFilter(panelActivity, "updated")
	rows := m.activityRows()
	if len(rows) != 2 || rows[0].versionIdx != -1 || rows[1].versionIdx != 1 {
		t.Fatalf("filtered activity group: %+v", rows)
	}
	m.setFilter(panelActivity, "alpha")
	if len(m.activityRows()) != 3 {
		t.Fatalf("parent match should retain group: %+v", m.activityRows())
	}
}

func TestFiltersAreIndependentPerSession(t *testing.T) {
	m, _, _ := multiSessionModel(t, 120, 40, false)
	m.setFilter(panelChanges, "export")
	m.switchSession(1)
	if m.filters[panelChanges] != "" {
		t.Fatal("filter leaked to session")
	}
	m.setFilter(panelSpecs, "data")
	m.switchSession(0)
	if m.filters[panelChanges] != "export" || m.filters[panelSpecs] != "" {
		t.Fatal("session filters not preserved")
	}
}
func TestFilterMouseAndMetadata(t *testing.T) {
	m := New(Options{Root: t.TempDir()})
	m = step(t, m, tea.WindowSizeMsg{Width: 60, Height: 16})
	snap := &spec.Snapshot{Exists: true, Changes: []spec.Change{{ID: "first", Tasks: spec.TaskStats{Done: 1, Total: 2}}, {ID: "second", Tasks: spec.TaskStats{Done: 1, Total: 2}}, {ID: "other"}}}
	m = step(t, m, loadedMsg{snap: snap})
	m.setFilter(panelChanges, "1/2")
	if m.count(panelChanges) != 2 {
		t.Fatalf("metadata matches %d", m.count(panelChanges))
	}
	r := m.geometry().listContent(panelChanges)
	m = step(t, m, tea.MouseClickMsg{X: r.x + 1, Y: r.y + 1, Button: tea.MouseLeft})
	if got := m.idAt(panelChanges, m.cursors[panelChanges]); got != "second" {
		t.Fatalf("mouse selected %q", got)
	}
}
func TestFilterSortAndNormalFeedback(t *testing.T) {
	m := New(Options{Root: t.TempDir()})
	m = step(t, m, tea.WindowSizeMsg{Width: 140, Height: 40})
	snap := &spec.Snapshot{Exists: true, Changes: []spec.Change{{ID: "alpha", ModTime: time.Unix(1, 0)}, {ID: "alpine", ModTime: time.Unix(2, 0)}, {ID: "beta"}}}
	m = step(t, m, loadedMsg{snap: snap})
	m.setFilter(panelChanges, "al")
	m = step(t, m, key("s"))
	if m.idAt(panelChanges, 0) != "alpine" || m.idAt(panelChanges, m.cursors[panelChanges]) != "alpha" {
		t.Fatalf("sort failed: %+v", m.changes())
	}
	view := ansi.Strip(m.View().Content)
	if !strings.Contains(view, "/al (2)") {
		t.Fatalf("normal feedback missing: %s", view)
	}
}
func TestFilterWorktreeSource(t *testing.T) {
	base := t.TempDir()
	main, linked := filepath.Join(base, "main"), filepath.Join(base, "linked")
	m := New(Options{Root: main})
	m = step(t, m, tea.WindowSizeMsg{Width: 140, Height: 40})
	group := gitx.Worktrees{Key: "fixture", Roots: []gitx.Worktree{{Root: main}, {Root: linked, Branch: "agent-branch"}}}
	m = step(t, m, gitMsg{sessionID: m.id, worktrees: group})
	mainID, linkedID := m.id, m.sessions[1].id
	m = step(t, m, loadedMsg{sessionID: mainID, snap: &spec.Snapshot{Root: main, Exists: true}})
	m = step(t, m, loadedMsg{sessionID: linkedID, snap: &spec.Snapshot{Root: linked, Exists: true, Changes: []spec.Change{{ID: "draft", Dir: filepath.Join(linked, "openspec", "changes", "draft")}}}})
	m.setFilter(panelChanges, "AGENT-BRANCH")
	if m.count(panelChanges) != 1 {
		t.Fatalf("source label did not match; got %d", m.count(panelChanges))
	}
}
func BenchmarkFilterRows(b *testing.B) {
	m := New(Options{})
	m.snap = &spec.Snapshot{Exists: true}
	for i := 0; i < 500; i++ {
		m.snap.Changes = append(m.snap.Changes, spec.Change{ID: fmt.Sprintf("item-%d", i)})
	}
	m.filters[panelChanges] = "item"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = m.renderPanel(panelChanges, rect{w: 40, h: 15})
	}
}
func TestFilterRevealsActivityAndFollowTargets(t *testing.T) {
	m := New(Options{Root: t.TempDir()})
	m = step(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})
	snap := &spec.Snapshot{Exists: true, Changes: []spec.Change{{ID: "alpha"}, {ID: "beta"}}, Specs: []spec.Spec{{ID: "auth"}, {ID: "billing"}}}
	m = step(t, m, loadedMsg{snap: snap})
	m.setFilter(panelChanges, "alpha")
	m.jumpTo(spec.Event{Item: spec.ItemChange, ID: "beta"})
	if m.target().change.ID != "beta" || m.filters[panelChanges] != "alpha" {
		t.Fatalf("activity jump: %+v", m.target())
	}
	m.scrollOrMove(-1)
	if m.count(panelChanges) != 1 || m.idAt(panelChanges, 0) != "alpha" {
		t.Fatal("temporary reveal was not cleared")
	}
	m.setFilter(panelSpecs, "auth")
	m.followEvent(spec.Event{Item: spec.ItemSpec, ID: "billing"})
	if m.target().spec.ID != "billing" || m.filters[panelSpecs] != "auth" {
		t.Fatalf("follow target: %+v", m.target())
	}
}

func TestActivityFilterInvalidatedOnSameSizeUpdate(t *testing.T) {
	m := New(Options{Root: t.TempDir()})
	m = step(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})
	m.activity = []activityEntry{{key: "one", event: spec.Event{ID: "before"}}}
	m.setFilter(panelActivity, "after")
	if m.count(panelActivity) != 0 {
		t.Fatal("unexpected initial match")
	}
	m.activity[0].event.ID = "after"
	m = step(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})
	if m.count(panelActivity) != 1 {
		t.Fatal("same-size activity update left stale filter index")
	}
}

func TestFilterEscapeClearsActiveListFilterAndFooterHint(t *testing.T) {
	m := New(Options{Root: t.TempDir()})
	m = step(t, m, tea.WindowSizeMsg{Width: 140, Height: 40})
	snap := &spec.Snapshot{
		Exists:  true,
		Changes: []spec.Change{{ID: "alpha"}, {ID: "beta"}, {ID: "gamma"}},
		Specs:   []spec.Spec{{ID: "auth"}},
	}
	m = step(t, m, loadedMsg{snap: snap})

	// Select "beta" before filtering so clearing restores it.
	m = step(t, m, key("j"))
	if got := m.idAt(panelChanges, m.cursors[panelChanges]); got != "beta" {
		t.Fatalf("pre-filter selection = %q, want beta", got)
	}

	// Unfiltered footer does not advertise esc clear.
	if footer := ansi.Strip(m.renderFooter()); strings.Contains(footer, "esc clear") {
		t.Fatalf("unfiltered footer unexpectedly advertised esc clear: %q", footer)
	}

	// Commit filter "/g".
	m = step(t, m, key("/"))
	m = step(t, m, key("g"))
	m = step(t, m, key("enter"))
	if m.filterEditing || m.filters[panelChanges] != "g" || m.count(panelChanges) != 1 {
		t.Fatalf("after commit: editing=%v filter=%q count=%d", m.filterEditing, m.filters[panelChanges], m.count(panelChanges))
	}
	if footer := ansi.Strip(m.renderFooter()); !strings.Contains(footer, "esc clear") {
		t.Fatalf("filtered list footer missing esc clear: %q", footer)
	}

	// Switching to an unfiltered panel hides esc clear.
	m = step(t, m, key("2"))
	if footer := ansi.Strip(m.renderFooter()); strings.Contains(footer, "esc clear") {
		t.Fatalf("unfiltered Specs footer should not advertise esc clear: %q", footer)
	}
	m = step(t, m, key("1"))

	// Focusing main pane and pressing Esc returns to the filtered list without clearing the filter.
	m = step(t, m, key("enter"))
	if m.focus != panelMain {
		t.Fatalf("focus = %v, want panelMain", m.focus)
	}
	m = step(t, m, key("esc"))
	if m.focus != panelChanges || m.filters[panelChanges] != "g" {
		t.Fatalf("Esc from main should return to Changes without clearing filter: focus=%v filter=%q", m.focus, m.filters[panelChanges])
	}

	// Active error takes precedence over clearing the filter.
	m.err = errors.New("temporary error")
	m = step(t, m, key("esc"))
	if m.err != nil || m.filters[panelChanges] != "g" {
		t.Fatalf("first Esc should clear error only: err=%v filter=%q", m.err, m.filters[panelChanges])
	}

	// Next Esc clears the committed filter and restores pre-filter selection.
	m = step(t, m, key("esc"))
	if m.filters[panelChanges] != "" || m.count(panelChanges) != 3 {
		t.Fatalf("Esc did not clear filter: filter=%q count=%d", m.filters[panelChanges], m.count(panelChanges))
	}
	if got := m.idAt(panelChanges, m.cursors[panelChanges]); got != "beta" || m.selected[panelChanges] != "beta" {
		t.Fatalf("pre-filter selection not restored: cursor=%q selected=%q", got, m.selected[panelChanges])
	}
	if footer := ansi.Strip(m.renderFooter()); strings.Contains(footer, "esc clear") {
		t.Fatalf("footer kept esc clear after clearing filter: %q", footer)
	}

	// Activity panel also clears its active filter on Esc.
	m.activity = []activityEntry{
		{key: "a", event: spec.Event{ID: "alpha"}},
		{key: "b", event: spec.Event{ID: "beta"}},
	}
	m = step(t, m, key("4"))
	m = step(t, m, key("/"))
	m = step(t, m, key("b"))
	m = step(t, m, key("enter"))
	if m.count(panelActivity) != 1 {
		t.Fatalf("activity filtered count = %d, want 1", m.count(panelActivity))
	}
	m = step(t, m, key("esc"))
	if m.filters[panelActivity] != "" || m.count(panelActivity) != 2 {
		t.Fatalf("Esc did not clear Activity filter: filter=%q count=%d", m.filters[panelActivity], m.count(panelActivity))
	}
}

func TestFilterBadgeClickNormalAndCompactPortrait(t *testing.T) {
	m := New(Options{Root: t.TempDir()})
	m = step(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})
	snap := &spec.Snapshot{
		Exists:  true,
		Changes: []spec.Change{{ID: "alpha"}, {ID: "alpine"}, {ID: "beta"}},
		Specs:   []spec.Spec{{ID: "auth"}},
	}
	m = step(t, m, loadedMsg{snap: snap})

	// Commit filter "/al" on Changes.
	m = step(t, m, key("/"))
	m = step(t, m, key("a"))
	m = step(t, m, key("l"))
	m = step(t, m, key("enter"))

	g := m.geometry()
	r := g.panels[panelChanges]
	hit, ok := m.filterBadgeRange(panelChanges, r, false)
	if !ok {
		t.Fatal("expected filterBadgeRange for active Changes filter")
	}
	lines := strings.Split(m.View().Content, "\n")
	topRow := lines[r.y]
	if got := ansi.Strip(ansi.Cut(topRow, hit.queryX0, hit.queryX1)); got != "/al (2)" {
		t.Fatalf("query badge hit [%d,%d) = %q in %q", hit.queryX0, hit.queryX1, got, ansi.Strip(topRow))
	}
	if got := ansi.Strip(ansi.Cut(topRow, hit.clearX0, hit.clearX1)); got != " ×" {
		t.Fatalf("clear badge hit [%d,%d) = %q in %q", hit.clearX0, hit.clearX1, got, ansi.Strip(topRow))
	}

	// Switch focus to Specs, then click /al (2) on Changes -> focuses Changes and opens filter editing.
	m = step(t, m, key("2"))
	m = step(t, m, tea.MouseClickMsg{X: hit.queryX0 + 1, Y: r.y, Button: tea.MouseLeft})
	if m.focus != panelChanges || !m.filterEditing || m.filterInput.Value() != "al" {
		t.Fatalf("clicking query badge: focus=%v editing=%v value=%q", m.focus, m.filterEditing, m.filterInput.Value())
	}

	// Re-commit, switch focus to Specs, then click × on Changes -> clears filter immediately.
	m = step(t, m, key("enter"))
	m = step(t, m, key("2"))
	m = step(t, m, tea.MouseClickMsg{X: hit.clearX1 - 1, Y: r.y, Button: tea.MouseLeft})
	if m.focus != panelChanges || m.filters[panelChanges] != "" || m.count(panelChanges) != 3 {
		t.Fatalf("clicking × badge: focus=%v filter=%q count=%d", m.focus, m.filters[panelChanges], m.count(panelChanges))
	}

	// Narrow panel with a long query keeps "(N) ×" visible and aligned with its hit-box.
	m.setFilter(panelChanges, "very-long-filter-query-exceeding-sidebar")
	m = step(t, m, tea.WindowSizeMsg{Width: 90, Height: 40})
	rNarrow := m.geometry().panels[panelChanges]
	hitNarrow, ok := m.filterBadgeRange(panelChanges, rNarrow, false)
	if !ok || hitNarrow.clearX1 <= hitNarrow.clearX0 {
		t.Fatalf("expected narrow truncated query to keep clickable ×, got ok=%v hit=%+v", ok, hitNarrow)
	}
	narrowTop := strings.Split(m.View().Content, "\n")[rNarrow.y]
	if got := ansi.Strip(ansi.Cut(narrowTop, hitNarrow.clearX0, hitNarrow.clearX1)); got != " ×" {
		t.Fatalf("narrow clear badge hit [%d,%d) = %q in %q", hitNarrow.clearX0, hitNarrow.clearX1, got, ansi.Strip(narrowTop))
	}
	m = step(t, m, tea.MouseClickMsg{X: hitNarrow.clearX1 - 1, Y: rNarrow.y, Button: tea.MouseLeft})
	if m.filters[panelChanges] != "" {
		t.Fatalf("clicking × in narrow truncated title did not clear filter: %q", m.filters[panelChanges])
	}

	// Ultra-narrow panel where even "/… (N) ×" cannot fit omits the × hit-box cleanly.
	m.setFilter(panelChanges, "al")
	if ultraHit, ok := m.filterBadgeRange(panelChanges, rect{x: 0, y: 1, w: 18, h: 5}, false); ok && ultraHit.clearX1 > ultraHit.clearX0 {
		t.Fatalf("ultra-narrow title should not expose phantom × hit-box: %+v", ultraHit)
	}

	// Compact portrait layout (60x16): filterHeader renders "/al (2) ×" with working edit and clear clicks.
	m = step(t, m, tea.WindowSizeMsg{Width: 60, Height: 16})
	m.setFilter(panelChanges, "al")
	gc := m.geometry()
	if !gc.compactLists || !gc.filterHeader {
		t.Fatalf("expected compactLists+filterHeader at 60x16, got %+v", gc)
	}
	rc := gc.panels[panelChanges]
	cHit, ok := m.filterBadgeRange(panelChanges, rc, true)
	if !ok {
		t.Fatal("expected compact filterBadgeRange")
	}
	cLine := strings.Split(m.View().Content, "\n")[rc.y]
	if got := ansi.Strip(ansi.Cut(cLine, cHit.queryX0, cHit.queryX1)); got != "/al (2)" {
		t.Fatalf("compact query hit [%d,%d) = %q in %q", cHit.queryX0, cHit.queryX1, got, ansi.Strip(cLine))
	}
	if got := ansi.Strip(ansi.Cut(cLine, cHit.clearX0, cHit.clearX1)); got != " ×" {
		t.Fatalf("compact clear hit [%d,%d) = %q in %q", cHit.clearX0, cHit.clearX1, got, ansi.Strip(cLine))
	}
	m = step(t, m, tea.MouseClickMsg{X: cHit.queryX0 + 1, Y: rc.y, Button: tea.MouseLeft})
	if !m.filterEditing || m.filterInput.Value() != "al" {
		t.Fatalf("compact query click: editing=%v value=%q", m.filterEditing, m.filterInput.Value())
	}
	m = step(t, m, key("enter"))
	m = step(t, m, tea.MouseClickMsg{X: cHit.clearX1 - 1, Y: rc.y, Button: tea.MouseLeft})
	if m.filters[panelChanges] != "" || m.count(panelChanges) != 3 {
		t.Fatalf("compact × click did not clear filter: filter=%q count=%d", m.filters[panelChanges], m.count(panelChanges))
	}
}
