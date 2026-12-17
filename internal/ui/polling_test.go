package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

func TestBurstPollRequiresRecentActivity(t *testing.T) {
	now := time.Now()
	m := New(Options{})
	if m.opts.Interval != DefaultPollInterval || m.burstPollCmd(m.sessionState, now, now) != nil {
		t.Fatal("an idle session should use the default idle interval")
	}
	m.lastActivityAt = now.Add(-burstPollWindow)
	if m.burstPollCmd(m.sessionState, now, now) != nil {
		t.Fatal("expired activity scheduled another burst poll")
	}
	m.lastActivityAt = now
	if m.burstPollCmd(m.sessionState, now, now) == nil || m.burstPollCmd(m.sessionState, now, now) != nil {
		t.Fatal("recent activity should schedule exactly one follow-up")
	}
	fixed := New(Options{Interval: DefaultPollInterval})
	fixed.lastActivityAt = now
	if fixed.burstPollCmd(fixed.sessionState, now, now) != nil {
		t.Fatal("an explicit 400 ms interval must remain fixed")
	}
}

func TestAdaptivePollSpeedsUpOnlyTheChangedSession(t *testing.T) {
	root := t.TempDir()
	m := New(Options{Sessions: []SessionTarget{{Root: root}, {Root: filepath.Join(root, "other")}}})
	a, b := m.sessions[0], m.sessions[1]
	initial := &spec.Snapshot{Exists: true}
	m = step(t, m, loadedMsg{sessionID: a.id, snap: initial, startedAt: time.Now()})
	m = step(t, m, loadedMsg{sessionID: b.id, snap: initial, startedAt: time.Now()})
	if a.burstScheduled || b.burstScheduled {
		t.Fatal("the initial load should not start a burst")
	}
	updated := &spec.Snapshot{Exists: true, Changes: []spec.Change{{ID: "edit"}}}
	m = step(t, m, loadedMsg{sessionID: a.id, snap: updated, startedAt: time.Now()})
	if !a.burstScheduled || b.burstScheduled {
		t.Fatal("the update should schedule a burst for just the changed session")
	}
	now := time.Now()
	m = step(t, m, pollMsg(now))
	if a.scanning || b.scanning {
		t.Fatal("the active tick should skip the scheduled burst and stagger the background scan")
	}
	m = step(t, m, backgroundPollMsg(now.Add(100*time.Millisecond)))
	if !b.scanning {
		t.Fatal("the background dispatch should start the due scan")
	}
	m = step(t, m, burstPollMsg{sessionID: a.id})
	if !a.scanning || a.burstScheduled {
		t.Fatal("the burst timer should start one scan")
	}
	a.lastActivityAt = time.Now().Add(-burstPollWindow)
	m = step(t, m, loadedMsg{sessionID: a.id, snap: updated, startedAt: time.Now()})
	if a.burstScheduled || a.scanning {
		t.Fatal("the quiet session should stop scheduling burst scans")
	}
	_ = step(t, m, pollMsg(time.Now()))
	if !a.scanning {
		t.Fatal("the session should resume scanning on the idle tick")
	}
}

func TestQuietBackgroundPollStartsTheOldestDueSession(t *testing.T) {
	m := New(Options{Sessions: []SessionTarget{{}, {}, {}, {}}})
	now := time.Now()
	for _, s := range m.sessions {
		s.snap = &spec.Snapshot{}
		s.scanAt = now.Add(-time.Second)
	}
	oldest, fresh := m.sessions[2], m.sessions[3]
	oldest.scanAt = now.Add(-2 * time.Second)
	fresh.scanAt = now.Add(-400 * time.Millisecond)

	m = step(t, m, pollMsg(now))
	if !m.scanning || oldest.scanning {
		t.Fatal("the regular tick should scan the active session first")
	}
	m = step(t, m, backgroundPollMsg(now))
	if !oldest.scanning || m.sessions[1].scanning || fresh.scanning {
		t.Fatal("one dispatch should start only the oldest due background session")
	}
	m = step(t, m, backgroundPollMsg(now.Add(200*time.Millisecond)))
	if !m.sessions[1].scanning || fresh.scanning {
		t.Fatal("the next dispatch should skip a recently scanned background session")
	}
}

func TestBackgroundWorkersPreserveActiveScansAndQueuedReloads(t *testing.T) {
	root := t.TempDir()
	targets := []SessionTarget{{Root: root}, {Root: root}, {Root: root}, {Root: root}}
	m := New(Options{Sessions: targets})
	first := m.loadCmd(m.sessions[1], false)
	second := m.loadCmd(m.sessions[2], false)
	waiting := m.sessions[3]
	if first == nil || second == nil || m.loadCmd(waiting, true) != nil || !waiting.reloadPending {
		t.Fatal("the worker limit should defer the third background scan and remember a forced reload")
	}
	if m.loadCmd(m.sessionState, false) == nil {
		t.Fatal("background workers should leave capacity for the active scan")
	}
	m = step(t, m, first())
	if cmd := m.pollBackground(time.Now()); cmd == nil || !waiting.loading || waiting.reloadPending {
		t.Fatal("a completed background scan should free a worker for the queued reload")
	}

	fixed := New(Options{Sessions: targets, Interval: 400 * time.Millisecond})
	fixed = step(t, fixed, pollMsg(time.Now()))
	for _, s := range fixed.sessions {
		if !s.scanning {
			t.Fatal("the explicit interval should still scan every session on the regular tick")
		}
	}
}

func TestFocusedProbeDetectsChangesOnlyInTheOpenItem(t *testing.T) {
	root := t.TempDir()
	open := writeWorktreeFile(t, root, "openspec/changes/active/proposal.md", "## Why\nOld.\n")
	other := writeWorktreeFile(t, root, "openspec/changes/other/proposal.md", "## Why\nOld.\n")
	snapshot, err := spec.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	m := New(Options{Root: root})
	m = step(t, m, loadedMsg{sessionID: m.id, snap: snapshot})
	probe := m.focusedProbe()
	if probe.snapshot != snapshot || probe.sessionID != m.id || len(probe.paths) != 1 || probe.paths[0] != open {
		t.Fatalf("focused probe = %+v", probe)
	}
	if err := os.WriteFile(other, []byte("## Why\nNon-focused edit.\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if probe.snapshot.WatchedFilesChanged(probe.paths) {
		t.Fatal("an unrelated save triggered a focused scan")
	}
	if err := os.WriteFile(open, []byte("## Why\nFocused edit.\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if !probe.snapshot.WatchedFilesChanged(probe.paths) {
		t.Fatal("the open file's save did not trigger a focused scan")
	}
	m.probeSlot <- struct{}{}
	if command := m.focusedProbeCmd(); command == nil || command() != nil {
		t.Fatal("a busy probe should make the next probe a no-op")
	}
	<-m.probeSlot
	m.adaptivePoll = false
	if m.focusedProbe().snapshot != nil {
		t.Fatal("a fixed cadence scheduled focused checks")
	}
}

func TestFocusedProbeIncludesSelectedFileWithinLimit(t *testing.T) {
	m := New(Options{Root: t.TempDir()})
	change := spec.Change{ID: "active", Dir: m.root}
	for i := range focusedProbeLimit + 2 {
		name := fmt.Sprintf("artifact-%d.md", i)
		change.Artifacts = append(change.Artifacts, spec.Artifact{Rel: name, Path: filepath.Join(m.root, name)})
	}
	m = step(t, m, loadedMsg{sessionID: m.id, snap: &spec.Snapshot{Exists: true, Changes: []spec.Change{change}}})
	selected := change.Artifacts[len(change.Artifacts)-1]
	m.tabs[m.target().key()] = selected.Rel
	paths := m.focusedProbe().paths
	if len(paths) != focusedProbeLimit || paths[0] != selected.Path {
		t.Fatalf("focused paths = %v, want %d starting with %q", paths, focusedProbeLimit, selected.Path)
	}
}

func TestFocusedPollIgnoresAnOldSnapshot(t *testing.T) {
	m := New(Options{Root: t.TempDir()})
	snapshot := &spec.Snapshot{Exists: true}
	m = step(t, m, loadedMsg{sessionID: m.id, snap: snapshot})
	msg := focusedPollMsg{sessionID: m.id, snapshot: &spec.Snapshot{}}
	next, command := m.Update(msg)
	m = next.(Model)
	if m.scanning || command != nil {
		t.Fatal("a stale probe started a scan")
	}
	msg.snapshot = snapshot
	next, command = m.Update(msg)
	m = next.(Model)
	if !m.scanning || command == nil {
		t.Fatal("a valid probe did not schedule an early refresh")
	}
}
