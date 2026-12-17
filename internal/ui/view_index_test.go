package ui

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/olegbilovus/lazyopenspec/internal/gitx"
	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

func TestRecentOrderRefreshesAndPreservesSelection(t *testing.T) {
	m := New(Options{Root: t.TempDir()})
	m = step(t, m, tea.WindowSizeMsg{Width: 140, Height: 40})
	stamp := time.Unix(100, 0)
	initial := &spec.Snapshot{Exists: true, Changes: []spec.Change{
		{ID: "a", ModTime: stamp}, {ID: "b", ModTime: stamp}, {ID: "c", ModTime: stamp.Add(time.Second)},
	}}
	m = step(t, m, loadedMsg{sessionID: m.id, snap: initial})
	m = step(t, m, key("s"))
	if got := m.changes(); got[0].ID != "c" || got[1].ID != "a" || m.selected[panelChanges] != "a" {
		t.Fatalf("initial recent order = %v, selection = %q", got, m.selected[panelChanges])
	}
	updated := *initial
	updated.Changes = slices.Clone(initial.Changes)
	updated.Changes[1].ModTime = stamp.Add(2 * time.Second)
	m = step(t, m, loadedMsg{sessionID: m.id, snap: &updated})
	if got := m.changes(); got[0].ID != "b" || m.idAt(panelChanges, m.cursors[panelChanges]) != "a" {
		t.Fatalf("updated recent order = %v, cursor = %d", got, m.cursors[panelChanges])
	}
	m = step(t, m, key("s"))
	if got := m.changes(); got[0].ID != "a" || got[1].ID != "b" {
		t.Fatalf("name order = %v", got)
	}
}

func TestViewIndexFollowsSessionSwitches(t *testing.T) {
	m, _, _ := multiSessionModel(t, 140, 40, false)
	m = step(t, m, key("s"))
	for _, session := range []int{0, 1, 0} {
		m.switchSession(session)
		prefix := m.root + string(filepath.Separator)
		deltas := m.pendingDeltas("data-export")
		if len(deltas) != 1 || !strings.HasPrefix(deltas[0].path, prefix) {
			t.Fatalf("session %d pending deltas = %v", session, deltas)
		}
		if changes := m.changes(); !strings.HasPrefix(changes[0].Dir, prefix) {
			t.Fatalf("session %d changes belong to %s", session, changes[0].Dir)
		}
	}
}

func TestWorktreeIndexesFollowBranchAndMembership(t *testing.T) {
	base := t.TempDir()
	main, linked := filepath.Join(base, "main"), filepath.Join(base, "linked")
	m := New(Options{Root: main})
	m = step(t, m, tea.WindowSizeMsg{Width: 140, Height: 40})
	group := gitx.Worktrees{Key: "fixture", Roots: []gitx.Worktree{{Root: main}, {Root: linked, Branch: "agent"}}}
	m = step(t, m, gitMsg{sessionID: m.id, worktrees: group})
	mainID, linkedID := m.id, m.sessions[1].id
	m = step(t, m, loadedMsg{sessionID: mainID, snap: &spec.Snapshot{Root: main, Exists: true, Specs: []spec.Spec{{ID: "auth"}}}})
	dir := filepath.Join(linked, "openspec", "changes", "draft")
	delta := spec.Artifact{Kind: spec.KindDelta, Rel: "specs/auth/spec.md", Path: filepath.Join(dir, "specs", "auth", "spec.md"), Content: "old"}
	linkedSnapshot := &spec.Snapshot{Root: linked, Exists: true, Changes: []spec.Change{{ID: "draft", Dir: dir, Artifacts: []spec.Artifact{delta}}}}
	m = step(t, m, loadedMsg{sessionID: linkedID, snap: linkedSnapshot})
	specID := m.viewID(itemOrigin{mainID, "auth", panelSpecs})
	if got := m.pendingDeltas(specID); len(got) != 1 || got[0].label != "Δ draft [agent]" {
		t.Fatalf("initial pending deltas = %v", got)
	}
	m = step(t, m, gitMsg{sessionID: linkedID, status: gitx.Status{Branch: "renamed", Dirty: map[string]string{delta.Path: " M"}}})
	if got := m.pendingDeltas(specID); len(got) != 1 || got[0].label != "Δ draft [renamed]" {
		t.Fatalf("pending deltas after branch change = %v", got)
	}
	if got := m.fileSession(dir).dirtyDirs[dir]; got != "M" {
		t.Fatalf("linked dirty marker = %q", got)
	}
	delta.Content = "new"
	updated := *linkedSnapshot
	updated.Changes = []spec.Change{{ID: "draft", Dir: dir, Artifacts: []spec.Artifact{delta}}}
	m = step(t, m, loadedMsg{sessionID: linkedID, snap: &updated})
	if got := m.pendingDeltas(specID); len(got) != 1 || got[0].content != "new" {
		t.Fatalf("pending deltas after reload = %v", got)
	}
	m = step(t, m, gitMsg{sessionID: linkedID, status: gitx.Status{Branch: "renamed"}})
	if got := m.fileSession(dir).dirtyDirs[dir]; got != "" {
		t.Fatalf("clean linked dirty marker = %q", got)
	}
	group.Roots = group.Roots[:1]
	m = step(t, m, gitMsg{sessionID: mainID, worktrees: group})
	if got := m.pendingDeltas("auth"); len(got) != 0 {
		t.Fatalf("pending deltas after worktree removal = %v", got)
	}
}

func TestIndexDirtyDirsUsesDirectoryBoundaries(t *testing.T) {
	root := t.TempDir()
	changes := filepath.Join(root, "openspec", "changes")
	untracked := filepath.Join(changes, "draft")
	mixed := filepath.Join(changes, "draft-other")
	dirs := indexDirtyDirs(root, map[string]string{
		filepath.Join(untracked, "specs", "auth", "spec.md"): "??",
		filepath.Join(mixed, "proposal.md"):                  "??",
		filepath.Join(mixed, "nested", "tasks.md"):           " M",
	})
	if dirs[untracked] != "+" || dirs[mixed] != "M" || dirs[changes] != "M" || dirs[filepath.Join(changes, "dra")] != "" {
		t.Fatalf("dirty directories = %v", dirs)
	}
}
