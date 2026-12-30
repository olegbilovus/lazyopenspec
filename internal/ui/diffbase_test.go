package ui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/olegbilovus/lazyopenspec/internal/diffx"
	"github.com/olegbilovus/lazyopenspec/internal/gitx"
	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

func runTestGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, string(out))
	}
	return strings.TrimSpace(string(out))
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func commitTestRepo(t *testing.T, repo, msg string) string {
	t.Helper()
	runTestGit(t, repo, "add", ".")
	runTestGit(t, repo, "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "-c", "commit.gpgsign=false", "commit", "-m", msg)
	return runTestGit(t, repo, "rev-parse", "HEAD")
}

func drainBranchBaseline(t *testing.T, m Model, cmd tea.Cmd) Model {
	t.Helper()
	var walk func(tea.Cmd)
	walk = func(c tea.Cmd) {
		if c == nil {
			return
		}
		msg := c()
		if msg == nil {
			return
		}
		switch v := msg.(type) {
		case tea.BatchMsg:
			for _, sub := range v {
				walk(sub)
			}
		case branchBaselineMsg:
			next, _ := m.Update(v)
			m = next.(Model)
		}
	}
	walk(cmd)
	return m
}

func TestDiffBaseEligibilityAndFallback(t *testing.T) {
	m := fixtureModel(t, 120, 40)
	// Select active change with delta targeting existing main spec `data-export`.
	m = selectChange(t, m, "add-csv-export-filters")
	tChange := m.target()
	deltaRel := "specs/data-export/spec.md"

	// Switch to delta tab (outside Git first).
	m.tabs[tChange.key()] = deltaRel
	m = step(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})
	tb, ok := m.currentTab(tChange)
	if !ok || tb.key != deltaRel {
		t.Fatalf("expected delta tab %q, got %+v", deltaRel, tb)
	}
	if got := m.availableDiffBases(tChange, tb); !slices.Equal(got, []diffBase{diffBaseHEAD, diffBaseSpec}) {
		t.Fatalf("non-git delta bases = %v, want [HEAD Spec]", got)
	}

	// Non-delta tab outside Git only has HEAD; pressing D is a no-op.
	m.tabs[tChange.key()] = "proposal.md"
	tbProp, _ := m.currentTab(tChange)
	if got := m.availableDiffBases(tChange, tbProp); !slices.Equal(got, []diffBase{diffBaseHEAD}) {
		t.Fatalf("non-git proposal bases = %v, want [HEAD]", got)
	}
	m = step(t, m, key("D"))
	if m.diffMode {
		t.Fatal("D on non-git proposal.md should be a no-op")
	}

	// Mark session as a Git repo.
	m = step(t, m, gitMsg{sessionID: m.id, status: gitx.Status{IsRepo: true, Branch: "feat", Head: "abc1234"}})
	if got := m.availableDiffBases(tChange, tb); !slices.Equal(got, []diffBase{diffBaseHEAD, diffBaseSpec, diffBaseBranch}) {
		t.Fatalf("git delta bases = %v, want [HEAD Spec Branch]", got)
	}
	if got := m.availableDiffBases(tChange, tbProp); !slices.Equal(got, []diffBase{diffBaseHEAD, diffBaseBranch}) {
		t.Fatalf("git proposal bases = %v, want [HEAD Branch]", got)
	}

	// Graceful fallback: enable semantic diff on delta tab, switch to proposal.md,
	// verify effective base falls back to HEAD without discarding m.diffBase,
	// and switching back restores semantic diff.
	m.tabs[tChange.key()] = deltaRel
	m = step(t, m, key("D"))
	if !m.diffMode || m.diffBase != diffBaseSpec {
		t.Fatalf("after D on delta tab: diffMode=%v diffBase=%v, want true Spec", m.diffMode, m.diffBase)
	}
	m.tabs[tChange.key()] = "proposal.md"
	m = step(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})
	if eff := m.effectiveDiffBase(tChange, tbProp); eff != diffBaseHEAD {
		t.Fatalf("effectiveDiffBase on proposal.md = %v, want HEAD", eff)
	}
	if m.diffBase != diffBaseSpec {
		t.Fatalf("m.diffBase was mutated to %v on ineligible tab", m.diffBase)
	}
	bar, _ := m.tabBarLayout(tChange, 80)
	if !strings.Contains(ansi.Strip(bar), "[diff vs HEAD]") {
		t.Fatalf("tab bar on proposal.md fallback = %q, want [diff vs HEAD]", ansi.Strip(bar))
	}
	m.tabs[tChange.key()] = deltaRel
	if eff := m.effectiveDiffBase(tChange, tb); eff != diffBaseSpec {
		t.Fatalf("effectiveDiffBase back on delta tab = %v, want Spec", eff)
	}

	// Specs panel: pending delta tab gets [HEAD, Spec, Branch], spec.md and config.yaml get [HEAD, Branch].
	m = step(t, m, key("2"))
	for i := range m.count(panelSpecs) {
		if m.idAt(panelSpecs, i) == "data-export" {
			m.cursors[panelSpecs] = i
			m.selected[panelSpecs] = "data-export"
			break
		}
	}
	tSpec := m.target()
	specTab, _ := m.currentTab(tSpec)
	if got := m.availableDiffBases(tSpec, specTab); !slices.Equal(got, []diffBase{diffBaseHEAD, diffBaseBranch}) {
		t.Fatalf("spec.md bases = %v, want [HEAD Branch]", got)
	}
	pending := m.pendingDeltas(tSpec.spec.ID)
	if len(pending) == 0 {
		t.Fatal("fixture missing pending delta on data-export")
	}
	if got := m.availableDiffBases(tSpec, pending[0]); !slices.Equal(got, []diffBase{diffBaseHEAD, diffBaseSpec, diffBaseBranch}) {
		t.Fatalf("pending delta tab bases = %v, want [HEAD Spec Branch]", got)
	}

	// Archived change delta tab must NOT include diffBaseSpec.
	m = step(t, m, key("3"))
	tArch := m.target()
	var archDelta tab
	for _, tb := range m.tabsFor(tArch) {
		if _, ok := deltaCapability(tb.key); ok {
			archDelta = tb
			break
		}
	}
	if archDelta.key == "" {
		t.Fatal("fixture missing archived delta tab")
	}
	if got := m.availableDiffBases(tArch, archDelta); !slices.Equal(got, []diffBase{diffBaseHEAD, diffBaseBranch}) {
		t.Fatalf("archived delta bases = %v, want [HEAD Branch]", got)
	}

	// Virtual tabs (Problems, History, deletion) have no diff bases, D is no-op, no badge rendered.
	for _, vtab := range []tab{
		{key: problemsTabKey, problems: true},
		{key: historyTabKey, history: true},
		{key: "!deleted", deletion: true},
	} {
		if got := m.availableDiffBases(tSpec, vtab); len(got) != 0 {
			t.Fatalf("virtual tab %+v bases = %v, want empty", vtab, got)
		}
	}
	m = step(t, m, key("2"))
	m.tabs[tSpec.key()] = historyTabKey
	if len(m.specHistory(tSpec.spec.ID)) > 0 {
		m.diffMode = true
		bar, hits := m.tabBarLayout(tSpec, 80)
		if strings.Contains(ansi.Strip(bar), "[diff") {
			t.Fatalf("History tab bar should not show diff badge: %q", ansi.Strip(bar))
		}
		if slices.ContainsFunc(hits, func(h headerHit) bool { return h.cycleDiffBase }) {
			t.Fatalf("History tab bar should not have clickable diff badge: %+v", hits)
		}
		m.diffMode = false
		m = step(t, m, key("D"))
		if m.diffMode {
			t.Fatal("D on History tab should be a no-op")
		}
	}
}

func TestSemanticDeltaDiffChangesSpecsNonGitAndLiveReload(t *testing.T) {
	root := t.TempDir()
	mainSpecPath := filepath.Join(root, "openspec", "specs", "auth", "spec.md")
	deltaPath := filepath.Join(root, "openspec", "changes", "tighten-auth", "specs", "auth", "spec.md")
	propPath := filepath.Join(root, "openspec", "changes", "tighten-auth", "proposal.md")

	mainContent := "# Auth\n\n## Purpose\nAuthentication rules.\n\n## Requirements\n\n" +
		"### Requirement: Password login\nUsers SHALL log in with a password.\n\n#### Scenario: Valid login\n- **WHEN** credentials match\n- **THEN** access is granted\n\n" +
		"### Requirement: Session timeout\nSessions SHALL expire after 30 minutes.\n\n#### Scenario: Idle timeout\n- **WHEN** idle for 30 minutes\n- **THEN** session ends\n"
	deltaContent := "## MODIFIED Requirements\n\n### Requirement: Session timeout\nSessions SHALL expire after 15 minutes.\n\n#### Scenario: Idle timeout\n- **WHEN** idle for 15 minutes\n- **THEN** session ends\n"

	writeTestFile(t, mainSpecPath, mainContent)
	writeTestFile(t, propPath, "# Proposal\nTighten auth timeout.\n")
	writeTestFile(t, deltaPath, deltaContent)

	snap, err := spec.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	// Non-Git repository: git.IsRepo stays false.
	m := New(Options{Root: root, Interval: time.Hour})
	m = step(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})
	m = step(t, m, loadedMsg{sessionID: m.id, snap: snap})

	// Open the delta tab in Changes.
	m.tabs[m.target().key()] = "specs/auth/spec.md"
	m = step(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})

	// Pressing d keeps vs HEAD default.
	m = step(t, m, key("d"))
	if !m.diffMode || m.diffBase != diffBaseHEAD {
		t.Fatalf("d default: diffMode=%v diffBase=%v, want true HEAD", m.diffMode, m.diffBase)
	}
	bar, _ := m.tabBarLayout(m.target(), 80)
	if !strings.Contains(ansi.Strip(bar), "[diff vs HEAD]") {
		t.Fatalf("d tab bar = %q, want [diff vs HEAD]", ansi.Strip(bar))
	}

	// Turn diff off, then press D -> enables semantic diff directly even outside Git.
	m = step(t, m, key("d"))
	m = step(t, m, key("D"))
	if !m.diffMode || m.diffBase != diffBaseSpec {
		t.Fatalf("D from off outside Git: diffMode=%v diffBase=%v, want true Spec", m.diffMode, m.diffBase)
	}
	doc := ansi.Strip(strings.Join(m.docLines, "\n"))
	if !m.docSelectable {
		t.Fatal("semantic diff should be selectable")
	}
	if !strings.Contains(doc, "[vs specs/auth/spec.md]") || !strings.Contains(doc, "15 minutes") || !strings.Contains(doc, "30 minutes") {
		t.Fatalf("semantic diff missing expected change:\n%s", doc)
	}
	if strings.Contains(doc, "- ### Requirement: Password login") || strings.Contains(doc, "Password login") {
		// Password login is untouched and outside 3 lines of context, must NOT appear as deleted.
		t.Fatalf("untouched requirement should not appear deleted in semantic diff:\n%s", doc)
	}

	// Switch to Specs -> pending delta tab -> semantic diff projects against main spec.
	m = step(t, m, key("2"))
	m = step(t, m, key("]"))
	tbSpecPending, _ := m.currentTab(m.target())
	if !strings.HasPrefix(tbSpecPending.key, "Δ ") {
		t.Fatalf("expected pending delta tab on Specs, got %+v", tbSpecPending)
	}
	docPending := ansi.Strip(strings.Join(m.docLines, "\n"))
	if !strings.Contains(docPending, "[vs specs/auth/spec.md]") || !strings.Contains(docPending, "15 minutes") {
		t.Fatalf("Specs pending delta semantic diff unexpected:\n%s", docPending)
	}

	// Live edit to main spec refreshes semantic diff while keeping scroll offset.
	m = step(t, m, key("1"))
	m.tabs[m.target().key()] = "specs/auth/spec.md"
	// Use a short viewport so the rendered semantic diff overflows and can scroll.
	m = step(t, m, tea.WindowSizeMsg{Width: 120, Height: 14})
	m.vp.SetYOffset(2)
	if m.vp.YOffset() != 2 {
		t.Fatalf("setup: semantic diff did not scroll to 2 (got %d, total=%d, h=%d)", m.vp.YOffset(), m.vp.TotalLineCount(), m.vp.Height())
	}
	updatedMain := strings.ReplaceAll(mainContent, "30 minutes", "45 minutes")
	writeTestFile(t, mainSpecPath, updatedMain)
	// Bump modtime explicitly so ModTime stamp changes reliably on Windows coarse clocks.
	future := time.Now().Add(2 * time.Second)
	_ = os.Chtimes(mainSpecPath, future, future)
	snap2, err := spec.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	m = step(t, m, loadedMsg{sessionID: m.id, snap: snap2})
	docAfterMain := ansi.Strip(strings.Join(m.docLines, "\n"))
	if !strings.Contains(docAfterMain, "45 minutes") {
		t.Fatalf("live edit to main spec did not refresh semantic diff:\n%s", docAfterMain)
	}
	if m.vp.YOffset() != 2 {
		t.Fatalf("live edit to main spec lost scroll offset: got %d, want 2", m.vp.YOffset())
	}

	// Live edit to delta spec with no recognizable delta operations shows muted informative message.
	writeTestFile(t, deltaPath, "# Notes\nJust plain prose without delta headings.\n")
	future2 := future.Add(2 * time.Second)
	_ = os.Chtimes(deltaPath, future2, future2)
	snap3, err := spec.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	m = step(t, m, loadedMsg{sessionID: m.id, snap: snap3})
	docEmpty := ansi.Strip(strings.Join(m.docLines, "\n"))
	if !strings.Contains(docEmpty, "No recognizable delta operations") {
		t.Fatalf("unrecognized delta message unexpected:\n%s", docEmpty)
	}
	if m.docSelectable {
		t.Fatal("muted empty-delta message should not be selectable")
	}

	// Delta producing identical content to main spec shows clean message.
	noOpDelta := "## MODIFIED Requirements\n\n### Requirement: Session timeout\nSessions SHALL expire after 45 minutes.\n\n#### Scenario: Idle timeout\n- **WHEN** idle for 45 minutes\n- **THEN** session ends\n"
	writeTestFile(t, deltaPath, noOpDelta)
	future3 := future2.Add(2 * time.Second)
	_ = os.Chtimes(deltaPath, future3, future3)
	snap4, err := spec.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	m = step(t, m, loadedMsg{sessionID: m.id, snap: snap4})
	docNoDiff := ansi.Strip(strings.Join(m.docLines, "\n"))
	if !strings.Contains(docNoDiff, "No differences (vs specs/auth/spec.md)") {
		t.Fatalf("no-op delta message unexpected:\n%s", docNoDiff)
	}
}

func TestBranchBaselineDiffScenarios(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git unavailable")
	}

	// 1. Unborn HEAD repo -> clear message.
	t.Run("unborn HEAD", func(t *testing.T) {
		repo := t.TempDir()
		runTestGit(t, repo, "init", "-b", "main")
		writeTestFile(t, filepath.Join(repo, "openspec", "specs", "a", "spec.md"), "# A\n")
		snap, err := spec.Load(repo)
		if err != nil {
			t.Fatal(err)
		}
		m := New(Options{Root: repo, Interval: time.Hour})
		m = step(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})
		m = step(t, m, loadedMsg{sessionID: m.id, snap: snap})
		m = step(t, m, gitMsg{sessionID: m.id, status: gitx.Status{IsRepo: true, Branch: "main"}})
		m = step(t, m, key("2"))
		next, cmd := m.Update(key("D"))
		m = drainBranchBaseline(t, next.(Model), cmd)
		doc := ansi.Strip(strings.Join(m.docLines, "\n"))
		if !strings.Contains(doc, "No commits yet") {
			t.Fatalf("unborn repo branch diff = %q, want 'No commits yet'", doc)
		}
	})

	// 2. Already on base branch (main) -> clear message.
	t.Run("already on base branch", func(t *testing.T) {
		repo := t.TempDir()
		runTestGit(t, repo, "init", "-b", "main")
		writeTestFile(t, filepath.Join(repo, "openspec", "specs", "a", "spec.md"), "# A\n")
		head := commitTestRepo(t, repo, "initial")
		snap, err := spec.Load(repo)
		if err != nil {
			t.Fatal(err)
		}
		m := New(Options{Root: repo, Interval: time.Hour})
		m = step(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})
		m = step(t, m, loadedMsg{sessionID: m.id, snap: snap})
		m = step(t, m, gitMsg{sessionID: m.id, status: gitx.Status{IsRepo: true, Branch: "main", Head: head}})
		m = step(t, m, key("2"))
		next, cmd := m.Update(key("D"))
		m = drainBranchBaseline(t, next.(Model), cmd)
		doc := ansi.Strip(strings.Join(m.docLines, "\n"))
		if !strings.Contains(doc, "Already on base branch (main)") {
			t.Fatalf("on-base branch diff = %q, want 'Already on base branch (main)'", doc)
		}
	})

	// 3. Feature branch: committed change, new file, committed+uncommitted + live edit, clean file, r reload.
	t.Run("feature branch committed new live clean and reload", func(t *testing.T) {
		repo := t.TempDir()
		runTestGit(t, repo, "init", "-b", "main")
		authPath := filepath.Join(repo, "openspec", "specs", "auth", "spec.md")
		cleanPath := filepath.Join(repo, "openspec", "specs", "clean", "spec.md")
		writeTestFile(t, authPath, "# Auth\n\nOriginal line.\n")
		writeTestFile(t, cleanPath, "# Clean\n\nUnchanged.\n")
		commitTestRepo(t, repo, "base")

		runTestGit(t, repo, "checkout", "-b", "feat/work")
		writeTestFile(t, authPath, "# Auth\n\nCommitted line.\n")
		newPropPath := filepath.Join(repo, "openspec", "changes", "new-feat", "proposal.md")
		writeTestFile(t, newPropPath, "# New Feature\n\nAdded on branch.\n")
		featHead := commitTestRepo(t, repo, "feat commit")

		// Also create an untracked draft in the change.
		untrackedPath := filepath.Join(repo, "openspec", "changes", "new-feat", "design.md")
		writeTestFile(t, untrackedPath, "# Design\n\nUntracked draft.\n")

		snap, err := spec.Load(repo)
		if err != nil {
			t.Fatal(err)
		}
		m := New(Options{Root: repo, Interval: time.Hour})
		m = step(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})
		m = step(t, m, loadedMsg{sessionID: m.id, snap: snap})
		m = step(t, m, gitMsg{sessionID: m.id, status: gitx.Status{
			IsRepo: true,
			Branch: "feat/work",
			Head:   featHead,
			Dirty:  map[string]string{untrackedPath: "??"},
		}})

		// Committed change on auth/spec.md (git diff HEAD is clean, branch diff shows commit).
		m = step(t, m, key("2"))
		for i := range m.count(panelSpecs) {
			if m.idAt(panelSpecs, i) == "auth" {
				m.cursors[panelSpecs] = i
				m.selected[panelSpecs] = "auth"
				break
			}
		}
		next, cmd := m.Update(key("D"))
		m = drainBranchBaseline(t, next.(Model), cmd)
		doc := ansi.Strip(strings.Join(m.docLines, "\n"))
		if !strings.Contains(doc, "[vs main]") || !strings.Contains(doc, "Original line.") || !strings.Contains(doc, "Committed line.") {
			t.Fatalf("committed branch diff unexpected:\n%s", doc)
		}
		bar, _ := m.tabBarLayout(m.target(), 80)
		if !strings.Contains(ansi.Strip(bar), "[diff: vs main]") {
			t.Fatalf("branch diff tab bar = %q, want [diff: vs main]", ansi.Strip(bar))
		}

		// Live uncommitted edit on top of committed change: refreshes in memory with zero new Git request.
		writeTestFile(t, authPath, "# Auth\n\nCommitted line.\nUncommitted addition.\n")
		future := time.Now().Add(2 * time.Second)
		_ = os.Chtimes(authPath, future, future)
		snap2, err := spec.Load(repo)
		if err != nil {
			t.Fatal(err)
		}
		next2, cmd2 := m.Update(loadedMsg{sessionID: m.id, snap: snap2})
		m = next2.(Model)
		if len(m.branchBaselineReq) != 0 {
			t.Fatalf("live edit should reuse cached baseline without spawning new git request, req=%v", m.branchBaselineReq)
		}
		_ = cmd2
		docCombined := ansi.Strip(strings.Join(m.docLines, "\n"))
		if !strings.Contains(docCombined, "Original line.") || !strings.Contains(docCombined, "Committed line.") || !strings.Contains(docCombined, "Uncommitted addition.") {
			t.Fatalf("combined committed+uncommitted diff unexpected:\n%s", docCombined)
		}

		// Clean spec unchanged since merge-base.
		for i := range m.count(panelSpecs) {
			if m.idAt(panelSpecs, i) == "clean" {
				m.cursors[panelSpecs] = i
				m.selected[panelSpecs] = "clean"
				break
			}
		}
		next3, cmd3 := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
		m = drainBranchBaseline(t, next3.(Model), cmd3)
		docClean := ansi.Strip(strings.Join(m.docLines, "\n"))
		if !strings.Contains(docClean, "No changes to") || !strings.Contains(docClean, "compared to main") {
			t.Fatalf("clean branch diff unexpected:\n%s", docClean)
		}

		// New committed file (proposal.md) and untracked draft (design.md) diff as added against /dev/null.
		next4, cmd4 := m.Update(key("1"))
		m = drainBranchBaseline(t, next4.(Model), cmd4)
		docNew := ansi.Strip(strings.Join(m.docLines, "\n"))
		if !strings.Contains(docNew, "[vs main]") || !strings.Contains(docNew, "Added on branch.") || !strings.Contains(docNew, "-0") {
			t.Fatalf("new file branch diff unexpected:\n%s", docNew)
		}
		next5, cmd5 := m.Update(key("]"))
		m = drainBranchBaseline(t, next5.(Model), cmd5)
		docUntracked := ansi.Strip(strings.Join(m.docLines, "\n"))
		if !strings.Contains(docUntracked, "[vs main]") || !strings.Contains(docUntracked, "Untracked draft.") || !strings.Contains(docUntracked, "-0") {
			t.Fatalf("untracked file branch diff unexpected:\n%s", docUntracked)
		}

		// Stale baseline preserved while HEAD changes until new baseline arrives.
		m = step(t, m, gitMsg{sessionID: m.id, status: gitx.Status{IsRepo: true, Branch: "feat/work", Head: "newhead123456"}})
		docWhileReloading := ansi.Strip(strings.Join(m.docLines, "\n"))
		if strings.Contains(docWhileReloading, "Loading branch diff") || !strings.Contains(docWhileReloading, "Untracked draft.") {
			t.Fatalf("expected stale baseline kept while reloading on HEAD change, got:\n%s", docWhileReloading)
		}

		// Manual 'r' reload clears branchBaselines and branchBaselineReq.
		_, _ = m.Update(key("r"))
		if len(m.branchBaselines) != 0 {
			t.Fatalf("expected r to clear branchBaselines, got %d entries", len(m.branchBaselines))
		}
	})
}

func TestDiffBaseCyclingBadgeClickNarrowBadgeAndFooterHelp(t *testing.T) {
	root := t.TempDir()
	longCap := "very-long-capability-name-for-narrow-tab-bar-check"
	writeTestFile(t, filepath.Join(root, "openspec", "specs", longCap, "spec.md"),
		"# Long\n\n## Requirements\n\n### Requirement: One\nSystem SHALL work.\n\n#### Scenario: Ok\n- **WHEN** run\n- **THEN** ok\n")
	writeTestFile(t, filepath.Join(root, "openspec", "changes", "chg", "proposal.md"), "# Proposal\n")
	writeTestFile(t, filepath.Join(root, "openspec", "changes", "chg", "specs", longCap, "spec.md"),
		"## ADDED Requirements\n\n### Requirement: Two\nSystem SHALL also work.\n\n#### Scenario: Ok\n- **WHEN** run\n- **THEN** ok\n")

	snap, err := spec.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	m := New(Options{Root: root, Interval: time.Hour})
	m = step(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})
	m = step(t, m, loadedMsg{sessionID: m.id, snap: snap})
	m = step(t, m, gitMsg{sessionID: m.id, status: gitx.Status{IsRepo: true, Branch: "feat", Head: "abc"}})

	// On non-delta proposal.md in Git repo, D from off turns on diffBaseBranch.
	m = step(t, m, key("D"))
	if !m.diffMode || m.diffBase != diffBaseBranch {
		t.Fatalf("D on proposal.md: diffMode=%v diffBase=%v, want true Branch", m.diffMode, m.diffBase)
	}

	// Switch to delta tab, reset to diffMode=false and diffBase=HEAD.
	m.diffMode = false
	m.diffBase = diffBaseHEAD
	m.tabs[m.target().key()] = "specs/" + longCap + "/spec.md"
	m = step(t, m, key("0")) // focus panelMain

	// In panelMain with diffMode off, footer advertises D main spec.
	if footer := ansi.Strip(m.renderFooter()); !strings.Contains(footer, "D main spec") {
		t.Fatalf("panelMain footer with diff off = %q, want 'D main spec'", footer)
	}

	// Press d -> enters HEAD; footer advertises D main spec.
	m = step(t, m, key("d"))
	if m.diffBase != diffBaseHEAD {
		t.Fatalf("after d: diffBase=%v, want HEAD", m.diffBase)
	}
	if footer := ansi.Strip(m.renderFooter()); !strings.Contains(footer, "D main spec") {
		t.Fatalf("footer in HEAD mode = %q, want 'D main spec'", footer)
	}

	// Cycle via D: HEAD -> Spec -> Branch -> HEAD, checking footer hints at each step.
	m = step(t, m, key("D"))
	if m.diffBase != diffBaseSpec {
		t.Fatalf("after 1st D: diffBase=%v, want Spec", m.diffBase)
	}
	if footer := ansi.Strip(m.renderFooter()); !strings.Contains(footer, "D base") {
		t.Fatalf("footer in Spec mode = %q, want 'D base'", footer)
	}

	// Narrow tab bar shortens long semantic badge to [diff: vs main spec] and keeps it clickable.
	narrowBar, narrowHits := m.tabBarLayout(m.target(), 60)
	if !strings.Contains(ansi.Strip(narrowBar), "[diff: vs main spec]") {
		t.Fatalf("narrow semantic tab bar = %q, want '[diff: vs main spec]'", ansi.Strip(narrowBar))
	}
	if !slices.ContainsFunc(narrowHits, func(h headerHit) bool { return h.cycleDiffBase }) {
		t.Fatalf("narrow semantic tab bar missing clickable badge hit: %+v", narrowHits)
	}

	// Clicking the tab-bar badge advances Spec -> Branch -> HEAD -> Spec.
	clickBadge := func() {
		d := m.detailLayout()
		_, hits := m.tabBarLayout(m.target(), d.viewport.w)
		idx := slices.IndexFunc(hits, func(h headerHit) bool { return h.cycleDiffBase })
		if idx < 0 {
			t.Fatalf("missing cycleDiffBase hit in %+v", hits)
		}
		m = step(t, m, tea.MouseClickMsg{X: d.viewport.x + hits[idx].x0, Y: d.tabRow, Button: tea.MouseLeft})
	}
	clickBadge()
	if m.diffBase != diffBaseBranch {
		t.Fatalf("after 1st badge click: diffBase=%v, want Branch", m.diffBase)
	}
	if footer := ansi.Strip(m.renderFooter()); !strings.Contains(footer, "D HEAD") {
		t.Fatalf("footer in Branch mode = %q, want 'D HEAD'", footer)
	}
	// List panel footer when diffMode is on also shows D HEAD.
	m = step(t, m, key("1"))
	if footer := ansi.Strip(m.renderFooter()); !strings.Contains(footer, "D HEAD") {
		t.Fatalf("list panel footer with diff on = %q, want 'D HEAD'", footer)
	}
	clickBadge()
	if m.diffBase != diffBaseHEAD {
		t.Fatalf("after 2nd badge click: diffBase=%v, want HEAD", m.diffBase)
	}
	clickBadge()
	if m.diffBase != diffBaseSpec {
		t.Fatalf("after 3rd badge click: diffBase=%v, want Spec", m.diffBase)
	}

	// Help overlay documents D cycling diff bases outside Activity and step/total in Activity.
	m = step(t, m, key("?"))
	help := ansi.Strip(m.renderHelpOverlay(rect{x: 0, y: 0, w: 120, h: 60}))
	if !strings.Contains(help, "cycle diff base") || !strings.Contains(help, "step/total in Activity") {
		t.Fatalf("Help overlay missing updated D description:\n%s", help)
	}
}

func TestDiffBaseIndependentScrollMemory(t *testing.T) {
	root := t.TempDir()
	specPath := filepath.Join(root, "openspec", "specs", "long", "spec.md")
	var baseLines, curLines strings.Builder
	baseLines.WriteString("# Long Spec\n\n")
	curLines.WriteString("# Long Spec\n\n")
	for i := 1; i <= 80; i++ {
		fmt.Fprintf(&baseLines, "Line %02d original content.\n", i)
		fmt.Fprintf(&curLines, "Line %02d updated content on branch.\n", i)
	}
	writeTestFile(t, specPath, curLines.String())

	snap, err := spec.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	m := New(Options{Root: root, Interval: time.Hour})
	m = step(t, m, tea.WindowSizeMsg{Width: 120, Height: 24})
	m = step(t, m, loadedMsg{sessionID: m.id, snap: snap})
	m = step(t, m, gitMsg{sessionID: m.id, status: gitx.Status{
		IsRepo: true,
		Branch: "feat",
		Head:   "head123",
		Dirty:  map[string]string{specPath: " M"},
	}})
	m = step(t, m, key("2"))
	m = step(t, m, key("0"))
	cur, _ := m.currentTab(m.target())

	// Pre-populate both HEAD diff and branch baseline caches.
	headDiff := diffx.Unified("a", "b", baseLines.String(), curLines.String(), 3)
	m = step(t, m, diffMsg{
		sessionID: m.id,
		path:      cur.path,
		key:       fmt.Sprintf("%s|%d|%s", cur.path, cur.mod.UnixNano(), " M"),
		text:      headDiff,
	})
	bKey, _ := m.branchBaselineKey(m.sessionState, cur.path)
	m = step(t, m, branchBaselineMsg{
		sessionID: m.id,
		path:      cur.path,
		key:       bKey,
		base:      gitx.BaseRef{Label: "main", Commit: "base123"},
		content:   baseLines.String(),
		existed:   true,
	})

	// Scroll Markdown view to offset 5.
	m.vp.SetYOffset(5)

	// Enter vs HEAD diff (d), scroll to offset 12.
	m = step(t, m, key("d"))
	if m.vp.YOffset() != 0 {
		t.Fatalf("initial HEAD diff offset = %d, want 0", m.vp.YOffset())
	}
	m.vp.SetYOffset(12)

	// Switch to vs branch diff (D), scroll to offset 25.
	m = step(t, m, key("D"))
	if m.diffBase != diffBaseBranch || m.vp.YOffset() != 0 {
		t.Fatalf("initial branch diff: base=%v offset=%d, want Branch, 0", m.diffBase, m.vp.YOffset())
	}
	m.vp.SetYOffset(25)

	// Cycle back to vs HEAD (D) -> restores offset 12.
	m = step(t, m, key("D"))
	if m.diffBase != diffBaseHEAD || m.vp.YOffset() != 12 {
		t.Fatalf("restored HEAD diff: base=%v offset=%d, want HEAD, 12", m.diffBase, m.vp.YOffset())
	}

	// Cycle back to vs branch (D) -> restores offset 25.
	m = step(t, m, key("D"))
	if m.diffBase != diffBaseBranch || m.vp.YOffset() != 25 {
		t.Fatalf("restored branch diff: base=%v offset=%d, want Branch, 25", m.diffBase, m.vp.YOffset())
	}

	// Exit diff mode (d) -> restores Markdown offset 5.
	m = step(t, m, key("d"))
	if m.diffMode || m.vp.YOffset() != 5 {
		t.Fatalf("restored Markdown view: diffMode=%v offset=%d, want false, 5", m.diffMode, m.vp.YOffset())
	}
}

func TestDOnUnversionedActivityRowIsNoOp(t *testing.T) {
	m := fixtureModel(t, 120, 40)
	m = selectChange(t, m, "add-csv-export-filters")
	m.tabs[m.target().key()] = "specs/data-export/spec.md"
	m = step(t, m, gitMsg{sessionID: m.id, status: gitx.Status{IsRepo: true, Branch: "feat", Head: "abc123"}})

	// Prepend an unversioned lifecycle event (e.g. archived change) at the top of Activity.
	m.activity = append([]activityEntry{{
		key: "ev:999",
		event: spec.Event{
			Kind:   spec.EventArchived,
			Item:   spec.ItemArchive,
			ID:     "2026-04-01-old-change",
			Detail: "archived",
		},
	}}, m.activity...)

	// Focus Activity and select row 0 (the unversioned lifecycle event).
	m = step(t, m, key("4"))
	m = step(t, m, key("g"))
	if m.focus != panelActivity {
		t.Fatalf("expected focus on panelActivity, got %v", m.focus)
	}
	if _, _, ok := m.currentActivityVersion(); ok {
		t.Fatal("setup: expected unversioned Activity row")
	}

	// Pressing D on an unversioned Activity row must be a no-op.
	m = step(t, m, key("D"))
	if m.diffMode || m.diffBase != diffBaseHEAD || m.diffTotal {
		t.Fatalf("D on unversioned Activity row mutated diff state: diffMode=%v diffBase=%v diffTotal=%v", m.diffMode, m.diffBase, m.diffTotal)
	}
}

func TestStaleBranchBaselineIgnoredAfterManualReload(t *testing.T) {
	root := t.TempDir()
	specPath := filepath.Join(root, "openspec", "specs", "auth", "spec.md")
	writeTestFile(t, specPath, "# Auth\n\nLive content.\n")

	snap, err := spec.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	m := New(Options{Root: root, Interval: time.Hour})
	m = step(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})
	m = step(t, m, loadedMsg{sessionID: m.id, snap: snap})
	m = step(t, m, gitMsg{sessionID: m.id, status: gitx.Status{IsRepo: true, Branch: "feat", Head: "head1"}})
	m = step(t, m, key("2"))

	// Enter branch diff mode at generation 0.
	m = step(t, m, key("D"))
	if !m.diffMode || m.diffBase != diffBaseBranch {
		t.Fatalf("setup: diffMode=%v diffBase=%v, want true Branch", m.diffMode, m.diffBase)
	}
	cur, _ := m.currentTab(m.target())
	bKey, _ := m.branchBaselineKey(m.sessionState, cur.path)
	preGen := m.branchBaselineGen

	// Press 'r' reload: increments branchBaselineGen and clears cached baselines.
	next, _ := m.Update(key("r"))
	m = next.(Model)
	if m.branchBaselineGen != preGen+1 {
		t.Fatalf("branchBaselineGen = %d, want %d", m.branchBaselineGen, preGen+1)
	}

	// Deliver a stale in-flight branchBaselineMsg from preGen -> must be ignored.
	m = step(t, m, branchBaselineMsg{
		sessionID: m.id,
		gen:       preGen,
		path:      cur.path,
		key:       bKey,
		base:      gitx.BaseRef{Label: "main", Commit: "stalebase"},
		content:   "# Auth\n\nStale pre-reload baseline.\n",
		existed:   true,
	})
	if _, ok := m.branchBaselines[cur.path]; ok {
		t.Fatalf("stale pre-r branchBaselineMsg overwrote cache: %+v", m.branchBaselines[cur.path])
	}

	// Deliver a fresh post-'r' branchBaselineMsg with current generation -> accepted.
	m = step(t, m, branchBaselineMsg{
		sessionID: m.id,
		gen:       m.branchBaselineGen,
		path:      cur.path,
		key:       bKey,
		base:      gitx.BaseRef{Label: "main", Commit: "freshbase"},
		content:   "# Auth\n\nFresh post-reload baseline.\n",
		existed:   true,
	})
	got, ok := m.branchBaselines[cur.path]
	if !ok || got.base.Commit != "freshbase" {
		t.Fatalf("fresh post-r branchBaselineMsg = (%+v, %v), want commit freshbase", got, ok)
	}
	doc := ansi.Strip(strings.Join(m.docLines, "\n"))
	if !strings.Contains(doc, "Fresh post-reload baseline.") {
		t.Fatalf("expected fresh baseline diff rendered, got:\n%s", doc)
	}
}
