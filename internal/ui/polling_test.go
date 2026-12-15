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
	m = step(t, m, pollMsg(time.Now()))
	if a.scanning || !b.scanning {
		t.Fatal("the idle tick should skip the session with a scheduled burst")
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
