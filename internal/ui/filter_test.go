package ui

import (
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
