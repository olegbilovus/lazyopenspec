//go:build unix

package spec

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestRefreshLinkedChangeContainers(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "openspec")
	changes := filepath.Join(root, "linked-changes")
	archive := filepath.Join(root, "linked-archive")
	writeFile(t, filepath.Join(dir, "config.yaml"), "schema: spec-driven\n")
	writeFile(t, filepath.Join(changes, "active", "proposal.md"), "## Why\nActive.\n")
	writeFile(t, filepath.Join(archive, "2026-12-15-done", "proposal.md"), "## Why\nDone.\n")
	for name, target := range map[string]string{
		filepath.Join(dir, "changes"):                 changes,
		filepath.Join(changes, "archive"):             archive,
		filepath.Join(changes, "changes"):             changes,
		filepath.Join(changes, "active", "linked.md"): filepath.Join(archive, "2026-12-15-done", "proposal.md"),
	} {
		if err := os.Symlink(target, name); err != nil {
			t.Fatal(err)
		}
	}
	before := mustLoad(t, root)
	if len(before.Changes) != 1 || len(before.Changes[0].Artifacts) != 1 || len(before.Archive) != 1 {
		t.Fatalf("unexpected linked contents: %d active changes, %d archive entries", len(before.Changes), len(before.Archive))
	}
	writeFile(t, filepath.Join(archive, "2026-12-15-done", "proposal.md"), "## Why\nEdited archive.\n")
	if after := requireRefresh(t, before); after.Archive[0].Summary != "Edited archive." {
		t.Fatalf("linked archive summary = %q", after.Archive[0].Summary)
	}
}

// A FIFO in a change dir must not block Load: reading it would hang forever.
func TestLoadIgnoresFIFO(t *testing.T) {
	root := copyFixture(t)
	if err := syscall.Mkfifo(filepath.Join(root, "openspec", "changes", "add-due-dates", "pipe.md"), 0o644); err != nil {
		t.Skip("mkfifo unsupported:", err)
	}
	done := make(chan *Snapshot, 1)
	go func() { done <- mustLoad(t, root) }()
	select {
	case s := <-done:
		if len(s.Changes) != 5 {
			t.Errorf("Changes = %v, want the 5 fixture changes", changeIDs(s.Changes))
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Load blocked on a FIFO")
	}
}
