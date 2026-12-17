package ui

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/olegbilovus/lazyopenspec/internal/gitx"
	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

func worktreeGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func writeWorktreeFile(t *testing.T, root, rel, content string) string {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

const fixtureRequirement = "### Requirement: Session expiry\nSessions SHALL expire.\n\n" +
	"#### Scenario: Expired session\n- **WHEN** a session expires\n- **THEN** the session ends\n"

const fixtureMain = "## Purpose\nTracks how the application maintains and expires sessions.\n\n## Requirements\n\n" + fixtureRequirement

func fixtureDelta(outcome string) string {
	return "## MODIFIED Requirements\n\n" + strings.ReplaceAll(fixtureRequirement, "the session ends", outcome)
}

func linkedConflictFixture(t *testing.T) (main, linked, authDelta string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git unavailable")
	}
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	main, linked = filepath.Join(base, "main checkout"), filepath.Join(base, "agent checkout")
	worktreeGit(t, base, "init", "-b", "main", "main checkout")
	for _, cap := range []string{"auth", "billing", "notifications"} {
		writeWorktreeFile(t, main, "openspec/specs/"+cap+"/spec.md", fixtureMain)
	}
	writeWorktreeFile(t, main, "openspec/changes/shared/proposal.md", "## Why\n\nAn inherited draft.\n")
	worktreeGit(t, main, "add", ".")
	commit := []string{"-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false", "commit", "-m"}
	worktreeGit(t, main, append(commit, "Spec baseline")...)
	worktreeGit(t, main, "worktree", "add", "-b", "agent", linked)
	writeWorktreeFile(t, linked, "openspec/specs/billing/spec.md", strings.ReplaceAll(fixtureMain, "the session ends", "the trial ends"))
	worktreeGit(t, linked, "add", ".")
	worktreeGit(t, linked, append(commit, "Direct spec edit")...)
	if err := os.Remove(filepath.Join(main, "openspec", "specs", "notifications", "spec.md")); err != nil {
		t.Fatal(err)
	}
	authDelta = writeWorktreeFile(t, main, "openspec/changes/expire-early/specs/auth/spec.md", fixtureDelta("the token expires"))
	writeWorktreeFile(t, linked, "openspec/changes/expire-late/specs/auth/spec.md", fixtureDelta("the user is signed out"))
	writeWorktreeFile(t, main, "openspec/changes/billing-rules/specs/billing/spec.md", fixtureDelta("the invoice is canceled"))
	writeWorktreeFile(t, linked, "openspec/changes/send-alert/specs/notifications/spec.md", fixtureDelta("an alert is sent"))
	return main, linked, authDelta
}

func fixtureConflictInputs(t *testing.T, main, linked string) []conflictInput {
	t.Helper()
	group, err := gitx.DiscoverWorktrees(main)
	if err != nil {
		t.Fatal(err)
	}
	var inputs []conflictInput
	for _, want := range []string{main, linked} {
		for _, wt := range group.Roots {
			if normRootKey(wt.Root) != normRootKey(want) {
				continue
			}
			snapshot, err := spec.Load(wt.Root)
			if err != nil {
				t.Fatal(err)
			}
			inputs = append(inputs, conflictInput{snapshot, wt.Top, group.Key, wt.Head})
		}
	}
	if len(inputs) != 2 {
		t.Fatalf("expected two worktree snapshots, got %+v", inputs)
	}
	return inputs
}

func TestLinkedWorktreeBaseline(t *testing.T) {
	main, linked, authDelta := linkedConflictFixture(t)
	inputs := fixtureConflictInputs(t, main, linked)
	result := analyzeConflictInputs(inputs, nil)
	if result.incomplete || len(result.report.Drafts) != 1 || len(result.report.Conflicts) != 3 || len(result.cache.trees) != 1 {
		t.Fatalf("unexpected result: %+v", result)
	}
	for i, capability := range []string{"auth", "billing", "notifications"} {
		c := result.report.Conflicts[i]
		if c.Capability != capability || capability == "notifications" && !c.Sources[0].Deleted {
			t.Fatalf("conflict = %+v, wanted %s", c, capability)
		}
	}
	if err := os.Remove(authDelta); err != nil {
		t.Fatal(err)
	}
	inputs = fixtureConflictInputs(t, main, linked)
	refreshed := analyzeConflictInputs(inputs, result.cache)
	if len(refreshed.report.Conflicts) != 2 || refreshed.report.Conflicts[0].Capability != "billing" {
		t.Fatalf("conflict survived a local edit: %+v", refreshed.report.Conflicts)
	}
}

func TestConflictBaselineLookupsReuseTreesAndRetryFailures(t *testing.T) {
	top := t.TempDir()
	var inputs []conflictInput
	for i, head := range []string{"base", "one", "two", "base", "one", "two"} {
		root := filepath.Join(top, string(rune('a'+i)))
		inputs = append(inputs, conflictInput{&spec.Snapshot{Root: root, Dir: filepath.Join(top, "openspec")}, top, "group", head})
	}
	inputs[0].top = filepath.Join(top, "removed-worktree")
	inputs[0].snapshot.Dir = filepath.Join(inputs[0].top, "openspec")
	var mergeCalls atomic.Int32
	var mu sync.Mutex
	readCalls := make(map[string]int)
	git := baselineGit{
		mergeBase: func(dir, _, _ string) (string, error) {
			if dir != top {
				t.Errorf("merge-base ran in %q, want %q", dir, top)
			}
			mergeCalls.Add(1)
			return "base", nil
		},
		readFiles: func(dir, commit, project string) (commonFiles, error) {
			if dir != top || project != "openspec" {
				t.Errorf("tree lookup ran in %q for %q", dir, project)
			}
			mu.Lock()
			defer mu.Unlock()
			readCalls[commit]++
			if commit == "two" && readCalls[commit] == 1 {
				return commonFiles{}, errors.New("temporary read failure")
			}
			return commonFiles{}, nil
		},
	}
	baselines, first, incomplete := resolveConflictBaselines(inputs, nil, git)
	if !incomplete || len(baselines) != 14 || len(first.trees) != 2 || mergeCalls.Load() != 3 ||
		readCalls["base"] != 1 || readCalls["one"] != 1 || readCalls["two"] != 1 {
		t.Fatalf("initial lookup: pairs=%d, incomplete=%t, merges=%d, reads=%v", len(baselines), incomplete, mergeCalls.Load(), readCalls)
	}
	_, retained, _ := resolveConflictBaselines(inputs[:1], first, git)
	if retained != first {
		t.Fatal("an analysis without worktree pairs discarded cached baselines")
	}
	baselines, _, incomplete = resolveConflictBaselines(inputs, retained, git)
	if incomplete || len(baselines) != 15 || len(first.trees) != 2 || mergeCalls.Load() != 3 ||
		readCalls["base"] != 1 || readCalls["one"] != 1 || readCalls["two"] != 2 {
		t.Fatalf("retry: pairs=%d, incomplete=%t, merges=%d, reads=%v", len(baselines), incomplete, mergeCalls.Load(), readCalls)
	}
}

func TestLookupBaselinesBoundsWorkers(t *testing.T) {
	keys := make(map[int]struct{})
	for i := range baselineWorkers * 3 {
		keys[i] = struct{}{}
	}
	started := make(chan struct{}, len(keys))
	release := make(chan struct{})
	done := make(chan map[int]int, 1)
	var active atomic.Int32
	var overLimit atomic.Bool
	go func() {
		done <- lookupBaselines(keys, nil, func(key int) (int, bool) {
			if active.Add(1) > baselineWorkers {
				overLimit.Store(true)
			}
			started <- struct{}{}
			select {
			case <-release:
			case <-t.Context().Done():
			}
			active.Add(-1)
			return key, true
		})
	}()
	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	for range baselineWorkers {
		select {
		case <-started:
		case <-timer.C:
			t.Fatal("baseline workers did not run concurrently")
		}
	}
	close(release)
	select {
	case found := <-done:
		if len(found) != len(keys) || overLimit.Load() {
			t.Fatalf("completed %d lookups, exceeded worker limit = %t", len(found), overLimit.Load())
		}
	case <-timer.C:
		t.Fatal("baseline workers did not finish")
	}
}
