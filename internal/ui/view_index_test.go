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

func TestViewIndexSpecHistory(t *testing.T) {
	authDeltaNew := "## ADDED Requirements\n### Requirement: OAuth\nUsers SHALL sign in.\n\n" +
		"## MODIFIED Requirements\n### Requirement: Session\nUsers SHALL stay signed in.\n"
	billingDeltaNew := "## ADDED Requirements\n### Requirement: Invoices\nUsers SHALL view invoices.\n\n" +
		"## REMOVED Requirements\n### Requirement: Legacy\n**Reason**: replaced.\n\n" +
		"## RENAMED Requirements\n- FROM: `### Requirement: Old`\n- TO: `### Requirement: New`\n"
	authDeltaOld := "## ADDED Requirements\n### Requirement: Login\nUsers SHALL log in.\n"

	base := t.TempDir()
	main, linked := filepath.Join(base, "main"), filepath.Join(base, "linked")
	m := New(Options{Root: main})
	m = step(t, m, tea.WindowSizeMsg{Width: 140, Height: 40})
	snap := &spec.Snapshot{
		Root:   main,
		Exists: true,
		Specs: []spec.Spec{
			{ID: "auth"},
			{ID: "billing"},
			{ID: "unused"},
		},
		Archive: []spec.Change{
			{
				ID:         "2026-09-20-multi-cap",
				Name:       "multi-cap",
				Archived:   true,
				ArchivedOn: "2026-09-20",
				Summary:    "Touch auth and billing together.",
				Artifacts: []spec.Artifact{
					{Kind: spec.KindProposal, Rel: "proposal.md", Content: "# Proposal"},
					{Kind: spec.KindDelta, Rel: "specs/auth/spec.md", Content: authDeltaNew},
					{Kind: spec.KindDelta, Rel: "specs/billing/spec.md", Content: billingDeltaNew},
				},
			},
			{
				ID:         "2026-08-10-init-auth",
				Name:       "init-auth",
				Archived:   true,
				ArchivedOn: "2026-08-10",
				Summary:    "Initial auth spec.",
				Artifacts: []spec.Artifact{
					{Kind: spec.KindDelta, Rel: "specs/auth/spec.md", Content: authDeltaOld},
				},
			},
		},
	}
	m = step(t, m, loadedMsg{sessionID: m.id, snap: snap})

	authHistory := m.specHistory("auth")
	if len(authHistory) != 2 {
		t.Fatalf("auth history len = %d, want 2: %+v", len(authHistory), authHistory)
	}
	if authHistory[0].changeID != "2026-09-20-multi-cap" || authHistory[1].changeID != "2026-08-10-init-auth" {
		t.Fatalf("auth history order = %+v, want newest first", authHistory)
	}
	if authHistory[0].name != "multi-cap" || authHistory[0].archivedOn != "2026-09-20" ||
		authHistory[0].rel != "specs/auth/spec.md" || authHistory[0].summary != "Touch auth and billing together." {
		t.Fatalf("auth history[0] metadata = %+v", authHistory[0])
	}
	if want := (spec.DeltaStats{Added: 1, Modified: 1}); authHistory[0].deltas != want {
		t.Fatalf("auth history[0] deltas = %+v, want %+v", authHistory[0].deltas, want)
	}
	if want := (spec.DeltaStats{Added: 1}); authHistory[1].deltas != want {
		t.Fatalf("auth history[1] deltas = %+v, want %+v", authHistory[1].deltas, want)
	}

	billingHistory := m.specHistory("billing")
	if len(billingHistory) != 1 {
		t.Fatalf("billing history len = %d, want 1: %+v", len(billingHistory), billingHistory)
	}
	if want := (spec.DeltaStats{Added: 1, Removed: 1, Renamed: 1}); billingHistory[0].deltas != want {
		t.Fatalf("billing history[0] deltas = %+v, want %+v", billingHistory[0].deltas, want)
	}
	if billingHistory[0].rel != "specs/billing/spec.md" {
		t.Fatalf("billing history[0] rel = %q", billingHistory[0].rel)
	}

	if got := m.specHistory("unused"); len(got) != 0 {
		t.Fatalf("unused spec history = %+v, want empty", got)
	}
	if got := m.specHistory(spec.ConfigID); len(got) != 0 {
		t.Fatalf("config history = %+v, want empty", got)
	}

	// Verify multi-worktree native capability ID resolution.
	group := gitx.Worktrees{Key: "hist-wt", Roots: []gitx.Worktree{{Root: main}, {Root: linked, Branch: "wt"}}}
	m = step(t, m, gitMsg{sessionID: m.id, worktrees: group})
	mainID, linkedID := m.id, m.sessions[1].id
	m = step(t, m, loadedMsg{sessionID: linkedID, snap: &spec.Snapshot{
		Root:   linked,
		Exists: true,
		Specs:  []spec.Spec{{ID: "auth", Content: "different-content"}},
	}})
	for _, origin := range []itemOrigin{
		{mainID, "auth", panelSpecs},
		{linkedID, "auth", panelSpecs},
	} {
		qID := m.viewID(origin)
		if qID == "" || qID == "auth" {
			t.Fatalf("expected qualified worktree spec ID for %+v, got %q", origin, qID)
		}
		got := m.specHistory(qID)
		if len(got) != 2 || got[0].changeID != "2026-09-20-multi-cap" {
			t.Fatalf("specHistory(%q) = %+v, want 2 entries", qID, got)
		}
	}
}
