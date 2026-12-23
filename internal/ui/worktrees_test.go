package ui

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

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

func TestHistoricalWorktreeLinkUsesCapturedSource(t *testing.T) {
	base := t.TempDir()
	main, linked := filepath.Join(base, "main"), filepath.Join(base, "linked")
	source := filepath.Join(linked, "openspec", "changes", "draft", "proposal.md")
	s := newSessionState(2, SessionTarget{Root: linked}, false, time.Now())
	s.seedActiveChanges(&spec.Snapshot{Changes: []spec.Change{{ID: "draft", Artifacts: []spec.Artifact{{Path: source, Rel: "proposal.md", Content: "[link](../../../target.md)"}}}}})
	if len(s.activity) != 1 || s.activity[0].source != source {
		t.Fatalf("activity lost source: %#v", s.activity)
	}
	m := New(Options{Root: main})
	m.sessionState = s
	m.syncMainActivity(s.activity[0], 0, 100, 20)
	if m.docSource != source {
		t.Fatalf("historical source = %q, want %q", m.docSource, source)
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

func TestCombinedWorktreeConfig(t *testing.T) {
	m, _, linked := multiSessionModel(t, 120, 40, false)
	group := gitx.Worktrees{Key: "fixture", Roots: []gitx.Worktree{{Root: m.root}, {Root: linked}}}
	m = step(t, m, gitMsg{sessionID: m.id, worktrees: group})
	if m.viewSnapshot().Config == nil || m.count(panelSpecs) != len(m.viewSnapshot().Specs)+1 || m.idAt(panelSpecs, 0) != spec.ConfigID {
		t.Fatal("expected one active config")
	}
	row := ansi.Strip(m.renderRow(panelSpecs, 0, 100, true, true))
	if strings.Contains(row, "[") || strings.Contains(row, "req") {
		t.Fatalf("unexpected config markers: %q", row)
	}
	next := cloneSnapshot(m.sessions[1].snap)
	c := *next.Config
	c.Content += "edited"
	c.ModTime = c.ModTime.Add(time.Second)
	next.Config = &c
	before := len(m.activity)
	m = step(t, m, loadedMsg{sessionID: m.sessions[1].id, snap: next})
	if len(m.activity) != before || m.viewSnapshot().Config.Content == c.Content {
		t.Fatal("other checkout leaked into active view")
	}
	active := cloneSnapshot(m.snap)
	active.Config = nil
	m = step(t, m, loadedMsg{sessionID: m.id, snap: active})
	if m.viewSnapshot().Config != nil || m.idAt(panelSpecs, 0) == spec.ConfigID {
		t.Fatal("linked config appeared without active config")
	}
	// Switching to a worktree session whose Specs selection is unset should focus its config row.
	m.sessions[1].selected[panelSpecs] = ""
	m.switchSession(1)
	if m.selected[panelSpecs] != spec.ConfigID || m.cursors[panelSpecs] != 0 {
		t.Fatalf("switchSession did not focus config: selected=%q cursor=%d", m.selected[panelSpecs], m.cursors[panelSpecs])
	}
}

func TestCombinedWorktreeMainPaneTitleUsesNativeID(t *testing.T) {
	base := t.TempDir()
	mainDir, linkedDir := filepath.Join(base, "project-alpha"), filepath.Join(base, "project-alpha-wt-feat")
	m := New(Options{Root: mainDir})
	m = step(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})
	group := gitx.Worktrees{Key: "fixture", Roots: []gitx.Worktree{
		{Root: mainDir, Branch: "main"},
		{Root: linkedDir, Branch: "feat"},
	}}
	m = step(t, m, gitMsg{sessionID: m.id, worktrees: group})
	mainPath := filepath.Join(mainDir, "openspec", "changes", "alpha-complete-ready", "proposal.md")
	linkedPath := filepath.Join(linkedDir, "openspec", "changes", "alpha-complete-ready", "proposal.md")
	m = step(t, m, loadedMsg{sessionID: m.sessions[0].id, snap: &spec.Snapshot{
		Root: mainDir, Exists: true,
		Changes: []spec.Change{{
			ID: "alpha-complete-ready", Name: "alpha-complete-ready",
			Dir:       filepath.Dir(mainPath),
			Artifacts: []spec.Artifact{{Path: mainPath, Rel: "proposal.md", Kind: spec.KindProposal, Content: "# Main"}},
		}},
	}})
	m = step(t, m, loadedMsg{sessionID: m.sessions[1].id, snap: &spec.Snapshot{
		Root: linkedDir, Exists: true,
		Changes: []spec.Change{{
			ID:        "alpha-complete-ready",
			Dir:       filepath.Dir(linkedPath),
			Artifacts: []spec.Artifact{{Path: linkedPath, Rel: "proposal.md", Kind: spec.KindProposal, Content: "# Linked"}},
		}},
	}})
	view := m.View().Content
	plain := ansi.Strip(view)
	if strings.Contains(view, "\x00") {
		t.Fatalf("rendered view leaked NUL byte from qualifiedID")
	}
	if !strings.Contains(plain, "Change alpha-complete-ready") {
		t.Fatalf("expected clean Change border title, got:\n%s", plain)
	}
	if strings.Contains(plain, "Change 10alpha-complete-ready") || strings.Contains(plain, "Change 20alpha-complete-ready") {
		t.Fatalf("qualifiedID numeric prefix leaked into Change title:\n%s", plain)
	}
}

func TestMultiWorktreeStartupRaceSelectsActiveCheckoutFirst(t *testing.T) {
	makeFixtures := func(t *testing.T) (string, string, *spec.Snapshot, *spec.Snapshot) {
		t.Helper()
		base := t.TempDir()
		mainDir := filepath.Join(base, "main")
		linkedDir := filepath.Join(base, "linked")
		mainSnap := &spec.Snapshot{
			Root:   mainDir,
			Exists: true,
			Config: &spec.Config{Name: "config.yaml", Path: filepath.Join(mainDir, "openspec", "config.yaml"), Content: "schema: spec-driven\n"},
			Changes: []spec.Change{{
				ID: "alpha-complete-ready", Name: "alpha-complete-ready",
				Dir:       filepath.Join(mainDir, "openspec", "changes", "alpha-complete-ready"),
				Artifacts: []spec.Artifact{{Path: filepath.Join(mainDir, "openspec", "changes", "alpha-complete-ready", "proposal.md"), Rel: "proposal.md", Content: "main version"}},
			}},
			Specs: []spec.Spec{{
				ID: "auth", Path: filepath.Join(mainDir, "openspec", "specs", "auth", "spec.md"),
				Title: "Auth", Content: "# Auth\n",
			}},
		}
		linkedSnap := &spec.Snapshot{
			Root:   linkedDir,
			Exists: true,
			Changes: []spec.Change{
				{
					ID: "alpha-complete-ready", Name: "alpha-complete-ready",
					Dir:       filepath.Join(linkedDir, "openspec", "changes", "alpha-complete-ready"),
					Artifacts: []spec.Artifact{{Path: filepath.Join(linkedDir, "openspec", "changes", "alpha-complete-ready", "proposal.md"), Rel: "proposal.md", Content: "linked divergent version"}},
				},
				{
					ID: "beta-feature", Name: "beta-feature",
					Dir:       filepath.Join(linkedDir, "openspec", "changes", "beta-feature"),
					Artifacts: []spec.Artifact{{Path: filepath.Join(linkedDir, "openspec", "changes", "beta-feature", "proposal.md"), Rel: "proposal.md", Content: "beta"}},
				},
			},
			Specs: []spec.Spec{{
				ID: "auth", Path: filepath.Join(linkedDir, "openspec", "specs", "auth", "spec.md"),
				Title: "Auth", Content: "# Auth\n",
			}},
		}
		return mainDir, linkedDir, mainSnap, linkedSnap
	}

	t.Run("linked snapshot before active snapshot does not latch row 2", func(t *testing.T) {
		mainDir, linkedDir, mainSnap, linkedSnap := makeFixtures(t)
		m := New(Options{Root: mainDir})
		m = step(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})
		group := gitx.Worktrees{Key: "fixture", Roots: []gitx.Worktree{
			{Root: mainDir, Branch: "main"},
			{Root: linkedDir, Branch: "feat"},
		}}
		m = step(t, m, gitMsg{sessionID: m.id, worktrees: group})
		// Linked worktree finishes loading while active session still has snap == nil.
		m = step(t, m, loadedMsg{sessionID: m.sessions[1].id, snap: linkedSnap})
		// Conflict analysis and window resize both trigger clampAll while active snap is still nil.
		m = step(t, m, analyzeConflictInputs(m.conflictInputs(), nil))
		m = step(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})
		// Now the opened checkout's initial snapshot arrives.
		m = step(t, m, loadedMsg{sessionID: m.sessions[0].id, snap: mainSnap})

		wantChange := m.viewID(itemOrigin{m.sessions[0].id, "alpha-complete-ready", panelChanges})
		if m.cursors[panelChanges] != 0 || m.selected[panelChanges] != wantChange {
			t.Fatalf("Changes selected cursor=%d id=%q, want cursor=0 id=%q", m.cursors[panelChanges], m.selected[panelChanges], wantChange)
		}
		if m.cursors[panelSpecs] != 0 || m.selected[panelSpecs] != spec.ConfigID {
			t.Fatalf("Specs selected cursor=%d id=%q, want cursor=0 id=%q", m.cursors[panelSpecs], m.selected[panelSpecs], spec.ConfigID)
		}
	})

	t.Run("explicit user navigation before active snapshot is preserved", func(t *testing.T) {
		mainDir, linkedDir, mainSnap, linkedSnap := makeFixtures(t)
		m := New(Options{Root: mainDir})
		m = step(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})
		group := gitx.Worktrees{Key: "fixture", Roots: []gitx.Worktree{
			{Root: mainDir, Branch: "main"},
			{Root: linkedDir, Branch: "feat"},
		}}
		m = step(t, m, gitMsg{sessionID: m.id, worktrees: group})
		m = step(t, m, loadedMsg{sessionID: m.sessions[1].id, snap: linkedSnap})
		// User explicitly moves down to beta-feature in Changes before main loads.
		m = step(t, m, key("j"))
		m = step(t, m, loadedMsg{sessionID: m.sessions[0].id, snap: mainSnap})

		wantChange := m.viewID(itemOrigin{m.sessions[1].id, "beta-feature", panelChanges})
		if m.selected[panelChanges] != wantChange || m.idAt(panelChanges, m.cursors[panelChanges]) != wantChange {
			t.Fatalf("explicit Changes navigation lost: cursor=%d selected=%q want=%q", m.cursors[panelChanges], m.selected[panelChanges], wantChange)
		}
		// Specs was untouched, so it still selects config.yaml on row 1.
		if m.cursors[panelSpecs] != 0 || m.selected[panelSpecs] != spec.ConfigID {
			t.Fatalf("untouched Specs should select config.yaml: cursor=%d selected=%q", m.cursors[panelSpecs], m.selected[panelSpecs])
		}
	})

	t.Run("active snapshot before linked snapshot stays on row 1", func(t *testing.T) {
		mainDir, linkedDir, mainSnap, linkedSnap := makeFixtures(t)
		m := New(Options{Root: mainDir})
		m = step(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})
		m = step(t, m, loadedMsg{sessionID: m.sessions[0].id, snap: mainSnap})
		group := gitx.Worktrees{Key: "fixture", Roots: []gitx.Worktree{
			{Root: mainDir, Branch: "main"},
			{Root: linkedDir, Branch: "feat"},
		}}
		m = step(t, m, gitMsg{sessionID: m.id, worktrees: group})
		m = step(t, m, loadedMsg{sessionID: m.sessions[1].id, snap: linkedSnap})

		wantChange := m.viewID(itemOrigin{m.sessions[0].id, "alpha-complete-ready", panelChanges})
		if m.cursors[panelChanges] != 0 || m.selected[panelChanges] != wantChange {
			t.Fatalf("Changes cursor=%d selected=%q want cursor=0 id=%q", m.cursors[panelChanges], m.selected[panelChanges], wantChange)
		}
		if m.cursors[panelSpecs] != 0 || m.selected[panelSpecs] != spec.ConfigID {
			t.Fatalf("Specs cursor=%d selected=%q want cursor=0 id=%q", m.cursors[panelSpecs], m.selected[panelSpecs], spec.ConfigID)
		}
	})
}

func TestOriginLabelConsistentShortening(t *testing.T) {
	base := t.TempDir()
	mainDir := filepath.Join(base, "medium-root-dir", "project-alpha")
	featDir := filepath.Join(base, "medium-root-dir", "project-alpha-wt-feat")
	conflictDir := filepath.Join(base, strings.Repeat("deep-nested-worktree/", 4), "project-alpha-wt-conflict")

	m := New(Options{Sessions: []SessionTarget{
		{Root: mainDir, Display: mainDir},
		{Root: featDir, Display: featDir},
		{Root: conflictDir, Display: conflictDir},
	}})
	m = step(t, m, tea.WindowSizeMsg{Width: 160, Height: 40})
	m = step(t, m, gitMsg{sessionID: m.id, worktrees: gitx.Worktrees{
		Key: "fixture",
		Roots: []gitx.Worktree{
			{Root: mainDir, Branch: "main"},
			{Root: featDir, Branch: "feat"},
			{Root: conflictDir, Branch: "fix/conflict"},
		},
	}})
	for i, dir := range []string{mainDir, featDir, conflictDir} {
		m = step(t, m, loadedMsg{sessionID: m.sessions[i].id, snap: &spec.Snapshot{
			Root: dir, Exists: true,
			Specs: []spec.Spec{{
				ID:      "auth",
				Path:    filepath.Join(dir, "openspec", "specs", "auth", "spec.md"),
				Title:   "Authentication",
				Purpose: "Handles user authentication and token lifecycle.",
				Content: "# Auth\n",
			}},
		}})
	}

	specID := m.viewID(itemOrigin{m.sessions[0].id, "auth", panelSpecs})
	short := m.originLabel(specID, 100)
	wantShort := "main project-alpha, feat project-alpha-wt-feat, fix/conflict project-alpha-wt-conflict"
	if short != wantShort {
		t.Fatalf("originLabel(100) = %q, want %q", short, wantShort)
	}
	if strings.Contains(short, "medium-root-dir") || strings.Contains(short, "deep-nested-worktree") {
		t.Fatalf("originLabel mixed full paths with basenames: %q", short)
	}

	// When very wide, full paths are still kept.
	full := m.originLabel(specID, 600)
	if !strings.Contains(full, mainDir) || !strings.Contains(full, featDir) || !strings.Contains(full, conflictDir) {
		t.Fatalf("originLabel(600) did not preserve full paths: %q", full)
	}

	// specHeader shortens all origins consistently so the purpose stays visible.
	sp, ok := m.specAt(0)
	if !ok {
		t.Fatal("expected auth spec")
	}
	header := m.specHeader(sp, 140)
	row2 := ansi.Strip(header[1])
	if strings.Contains(row2, "medium-root-dir") {
		t.Fatalf("specHeader row 2 kept full path instead of shortening for purpose: %q", row2)
	}
	for _, want := range []string{"main project-alpha", "feat project-alpha-wt-feat", "fix/conflict project-alpha-wt-conflict", "Handles user authentication"} {
		if !strings.Contains(row2, want) {
			t.Fatalf("specHeader row 2 = %q missing %q", row2, want)
		}
	}
}
