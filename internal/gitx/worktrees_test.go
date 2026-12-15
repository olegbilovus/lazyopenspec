package gitx

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func fixtureGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := run(dir, args...)
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
	return strings.TrimSpace(out)
}

func TestDiscoverWorktrees(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git unavailable")
	}
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	fixtureGit(t, base, "init", "-b", "main", "primary checkout")
	primary := filepath.Join(base, "primary checkout")
	nested := filepath.Join(primary, "packages", "example")
	if err := os.MkdirAll(nested, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nested, "README.md"), []byte("fixture\n"), 0644); err != nil {
		t.Fatal(err)
	}
	fixtureGit(t, primary, "add", ".")
	fixtureGit(t, primary, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false", "commit", "-m", "Fixture")
	linked := filepath.Join(base, "detached checkout")
	fixtureGit(t, primary, "worktree", "add", "--detach", linked)
	fixtureGit(t, primary, "worktree", "add", "-b", "missing", filepath.Join(base, "missing checkout"))
	if err := os.Rename(filepath.Join(base, "missing checkout"), filepath.Join(base, "moved checkout")); err != nil {
		t.Fatal(err)
	}
	fixtureGit(t, base, "clone", primary, "separate checkout")
	group, err := DiscoverWorktrees(nested)
	if err != nil || len(group.Roots) != 2 {
		t.Fatalf("group = %+v, error = %v", group, err)
	}
	otherProject := filepath.Join(linked, "packages", "example")
	if got := group.Roots[1]; pathKey(got.Root) != pathKey(otherProject) || got.Branch != "" || got.Head == "" {
		t.Fatalf("detached worktree = %+v", got)
	}
	other, err := DiscoverWorktrees(otherProject)
	if err != nil || group.Key != other.Key {
		t.Fatalf("linked project = %+v, error = %v", other, err)
	}
	head := fixtureGit(t, otherProject, "rev-parse", "HEAD")
	short := fixtureGit(t, otherProject, "rev-parse", "--short", "HEAD")
	dirty := filepath.Join(otherProject, "untracked file.md")
	if err := os.WriteFile(dirty, []byte("fixture\n"), 0644); err != nil {
		t.Fatal(err)
	}
	status, discovered := ReadRepository(otherProject, otherProject, true)
	if !status.IsRepo || status.Branch != "@"+short || status.Head != head || status.Dirty[dirty] != "??" || discovered.Key != group.Key {
		t.Fatalf("linked repository status = %+v, discovery = %+v", status, discovered)
	}
	clone, err := DiscoverWorktrees(filepath.Join(base, "separate checkout", "packages", "example"))
	if err != nil || clone.Key == group.Key || len(clone.Roots) != 1 {
		t.Fatalf("clone = %+v, error = %v", clone, err)
	}
}
