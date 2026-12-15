package ui

import (
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/olegbilovus/lazyopenspec/internal/gitx"
	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

func TestReconcileWorktreesKeepsArtifactOrigin(t *testing.T) {
	base := t.TempDir()
	main, linked := filepath.Join(base, "main"), filepath.Join(base, "linked")
	m := New(Options{Root: main})
	m = step(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})
	group := gitx.Worktrees{Key: "fixture", Roots: []gitx.Worktree{
		{Root: main, Branch: "main"}, {Root: linked, Branch: "agent"},
	}}
	m = step(t, m, gitMsg{sessionID: m.id, worktrees: group})
	if len(m.sessions) != 2 || m.sessions[1].root != linked || !m.sessions[1].scanning {
		t.Fatalf("worktrees not added and queued for poll: %+v", m.sessions)
	}
	path := filepath.Join(linked, "openspec", "changes", "draft", "proposal.md")
	snapshot := &spec.Snapshot{Root: linked, Exists: true, Changes: []spec.Change{{
		ID: "draft", Artifacts: []spec.Artifact{{Path: path, Rel: "proposal.md", Content: "agent draft"}},
	}}}
	linkedID := m.sessions[1].id
	m = step(t, m, loadedMsg{sessionID: linkedID, snap: snapshot})
	if got := m.count(panelChanges); got != 1 {
		t.Fatalf("combined change count = %d", got)
	}
	tab, ok := m.currentTab(m.target())
	if !ok || tab.path != path || m.fileSession(tab.path).id != linkedID {
		t.Fatalf("combined tab = %+v, ok = %v", tab, ok)
	}
	m = step(t, m, gitMsg{sessionID: m.id, worktrees: group})
	if len(m.sessions) != 2 || m.sessions[1].id != linkedID {
		t.Fatal("rediscovery duplicated a checkout")
	}
	group.Roots = group.Roots[:1]
	m = step(t, m, gitMsg{sessionID: m.id, worktrees: group})
	if len(m.sessions) != 1 || m.count(panelChanges) != 0 {
		t.Fatal("removed worktree is still in the view")
	}
}

func TestReconcileWorktreesDeduplicatesExplicitSessions(t *testing.T) {
	m, primary, linked := multiSessionModel(t, 120, 40, false)
	linkedID := m.sessions[1].id
	m = step(t, m, gitMsg{sessionID: m.id, worktrees: gitx.Worktrees{
		Key: "fixture", Roots: []gitx.Worktree{{Root: primary}, {Root: linked}},
	}})
	if len(m.sessions) != 2 || m.sessions[1].id != linkedID || m.sessions[1].discovered {
		t.Fatal("discovery replaced or duplicated an explicit session")
	}
}
