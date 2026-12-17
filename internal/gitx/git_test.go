package gitx

import (
	"maps"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseStatus(t *testing.T) {
	const head = "1234567890abcdef1234567890abcdef12345678"
	raw := strings.Join([]string{
		"# branch.oid " + head,
		"# branch.head main",
		"1 .M N... 100644 100644 100644 old new openspec/edited file.md",
		"2 R. N... 100644 100644 100644 old new R100 openspec/ renamed.md",
		"? openspec/old name.md",
		"u UU N... 100644 100644 100644 100644 one two three openspec/conflicted.md",
		"? openspec/untracked.md",
		"",
	}, "\x00")
	top := t.TempDir()
	status := Status{Dirty: map[string]string{}}
	parseStatus(&status, top, raw)
	want := map[string]string{
		filepath.Join(top, "openspec", "edited file.md"): " M",
		filepath.Join(top, "openspec", " renamed.md"):    "R ",
		filepath.Join(top, "openspec", "conflicted.md"):  "UU",
		filepath.Join(top, "openspec", "untracked.md"):   "??",
	}
	if status.Branch != "main" || status.Head != head || !maps.Equal(status.Dirty, want) {
		t.Fatalf("status = %+v, want main at %s with %v", status, head, want)
	}
}

func TestReadRepositoryUnbornBranch(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git unavailable")
	}
	root := t.TempDir()
	fixtureGit(t, root, "init", "-b", "main")
	status, worktrees := ReadRepository(root, filepath.Join(root, "openspec"), false)
	if !status.IsRepo || status.Head != "" || status.Branch != "main" || len(status.Dirty) != 0 || worktrees.Key != "" {
		t.Fatalf("unborn repository status = %+v, discovery = %+v", status, worktrees)
	}
}
