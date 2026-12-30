package gitx

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func commitFixtureFile(t *testing.T, repo, relPath, content, msg string) string {
	t.Helper()
	full := filepath.Join(repo, filepath.FromSlash(relPath))
	if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	fixtureGit(t, repo, "add", relPath)
	fixtureGit(t, repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false", "commit", "-m", msg)
	return fixtureGit(t, repo, "rev-parse", "HEAD")
}

func TestDetectBaseBranchUnbornHead(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git unavailable")
	}
	repo := t.TempDir()
	fixtureGit(t, repo, "init", "-b", "main")
	base, err := DetectBaseBranch(repo, nil)
	if err != nil {
		t.Fatalf("DetectBaseBranch error = %v", err)
	}
	if !base.NoCommits || base.Commit != "" || base.OnBase {
		t.Fatalf("unborn repo base = %+v, want NoCommits=true", base)
	}
}

func TestDetectBaseBranchFeatureOffMainAndAlreadyOnBase(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git unavailable")
	}
	repo := t.TempDir()
	fixtureGit(t, repo, "init", "-b", "main")
	baseCommit := commitFixtureFile(t, repo, "openspec/specs/auth/spec.md", "# Auth\n", "initial")

	// Already on local main with no remote tracking ref or siblings.
	onBase, err := DetectBaseBranch(repo, nil)
	if err != nil {
		t.Fatalf("DetectBaseBranch on main error = %v", err)
	}
	if !onBase.OnBase || onBase.Label != "main" || onBase.Commit != "" {
		t.Fatalf("on local main = %+v, want Label=main OnBase=true", onBase)
	}

	// Branch off main and commit on feature branch.
	fixtureGit(t, repo, "checkout", "-b", "feat/auth")
	commitFixtureFile(t, repo, "openspec/specs/auth/spec.md", "# Auth v2\n", "feat commit")

	featBase, err := DetectBaseBranch(repo, nil)
	if err != nil {
		t.Fatalf("DetectBaseBranch on feat error = %v", err)
	}
	if featBase.Label != "main" || featBase.Commit != baseCommit || featBase.OnBase || featBase.NoCommits {
		t.Fatalf("featBase = %+v, want Label=main Commit=%s", featBase, baseCommit)
	}
}

func TestDetectBaseBranchOriginHeadAndMaster(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git unavailable")
	}
	baseDir := t.TempDir()
	origin := filepath.Join(baseDir, "origin")
	fixtureGit(t, baseDir, "init", "-b", "develop", "origin")
	originCommit := commitFixtureFile(t, origin, "openspec/specs/api/spec.md", "# API\n", "initial")

	clone := filepath.Join(baseDir, "clone")
	fixtureGit(t, baseDir, "clone", origin, clone)
	fixtureGit(t, clone, "checkout", "-b", "feat/api")
	commitFixtureFile(t, clone, "openspec/specs/api/spec.md", "# API v2\n", "feat")

	// Cloned repo has refs/remotes/origin/HEAD -> refs/remotes/origin/develop.
	got, err := DetectBaseBranch(clone, nil)
	if err != nil {
		t.Fatalf("DetectBaseBranch with origin/HEAD error = %v", err)
	}
	if got.Label != "origin/develop" || got.Commit != originCommit {
		t.Fatalf("origin/HEAD base = %+v, want Label=origin/develop Commit=%s", got, originCommit)
	}

	// Unpushed commit on main diffs against origin/main when origin/HEAD is absent.
	mainOrigin := filepath.Join(baseDir, "main-origin")
	fixtureGit(t, baseDir, "init", "-b", "main", "main-origin")
	mainOriginCommit := commitFixtureFile(t, mainOrigin, "openspec/specs/core/spec.md", "# Core\n", "initial")
	mainClone := filepath.Join(baseDir, "main-clone")
	fixtureGit(t, baseDir, "clone", mainOrigin, mainClone)
	fixtureGit(t, mainClone, "symbolic-ref", "-d", "refs/remotes/origin/HEAD")
	commitFixtureFile(t, mainClone, "openspec/specs/core/spec.md", "# Core local\n", "unpushed")

	gotMain, err := DetectBaseBranch(mainClone, nil)
	if err != nil {
		t.Fatalf("DetectBaseBranch on main with origin/main error = %v", err)
	}
	if gotMain.Label != "origin/main" || gotMain.Commit != mainOriginCommit {
		t.Fatalf("unpushed main base = %+v, want Label=origin/main Commit=%s", gotMain, mainOriginCommit)
	}

	// Master-only repository.
	masterRepo := filepath.Join(baseDir, "master-repo")
	fixtureGit(t, baseDir, "init", "-b", "master", "master-repo")
	masterCommit := commitFixtureFile(t, masterRepo, "openspec/specs/a/spec.md", "# A\n", "initial")
	onMaster, err := DetectBaseBranch(masterRepo, nil)
	if err != nil || !onMaster.OnBase || onMaster.Label != "master" {
		t.Fatalf("on master = %+v, err=%v", onMaster, err)
	}
	fixtureGit(t, masterRepo, "checkout", "-b", "topic")
	commitFixtureFile(t, masterRepo, "openspec/specs/a/spec.md", "# A2\n", "topic")
	offMaster, err := DetectBaseBranch(masterRepo, nil)
	if err != nil || offMaster.Label != "master" || offMaster.Commit != masterCommit {
		t.Fatalf("off master = %+v, err=%v, want master@%s", offMaster, err, masterCommit)
	}
}

func TestDetectBaseBranchLinkedWorktreeFallbackAndNoBase(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git unavailable")
	}
	baseDir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	primary := filepath.Join(baseDir, "primary")
	fixtureGit(t, baseDir, "init", "-b", "custom-a", "primary")
	sharedCommit := commitFixtureFile(t, primary, "openspec/specs/auth/spec.md", "# Auth\n", "shared ancestor")

	linked := filepath.Join(baseDir, "linked")
	fixtureGit(t, primary, "worktree", "add", "-b", "custom-b", linked)
	linkedHead := commitFixtureFile(t, linked, "openspec/specs/auth/spec.md", "# Auth B\n", "worktree b")
	commitFixtureFile(t, primary, "openspec/specs/auth/spec.md", "# Auth A\n", "worktree a")

	// Without sibling heads, custom-only branch detects no base.
	none, err := DetectBaseBranch(primary, nil)
	if err != nil {
		t.Fatalf("DetectBaseBranch without siblings error = %v", err)
	}
	if none != (BaseRef{}) {
		t.Fatalf("custom branch without siblings = %+v, want empty BaseRef", none)
	}

	// With sibling head, falls back to shared ancestor.
	shared, err := DetectBaseBranch(primary, []string{linkedHead})
	if err != nil {
		t.Fatalf("DetectBaseBranch with sibling error = %v", err)
	}
	if shared.Label != "shared base" || shared.Commit != sharedCommit {
		t.Fatalf("shared base = %+v, want Label='shared base' Commit=%s", shared, sharedCommit)
	}
}

func TestReadFileAtCommitMonorepoAndMissingBlob(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git unavailable")
	}
	repo := t.TempDir()
	fixtureGit(t, repo, "init", "-b", "main")
	subRoot := filepath.Join(repo, "packages", "app")
	specRel := "packages/app/openspec/specs/auth/spec.md"
	specAbs := filepath.Join(repo, filepath.FromSlash(specRel))
	baseContent := "# Auth\n\n## Requirements\n\n### Requirement: Login\nUsers SHALL sign in.\n"
	baseCommit := commitFixtureFile(t, repo, specRel, baseContent, "initial spec")

	// Modify file and add a new file on feature branch.
	fixtureGit(t, repo, "checkout", "-b", "feat/login")
	commitFixtureFile(t, repo, specRel, "# Auth Updated\n", "update spec")
	newRel := "packages/app/openspec/changes/add-mfa/proposal.md"
	newAbs := filepath.Join(repo, filepath.FromSlash(newRel))
	commitFixtureFile(t, repo, newRel, "# Add MFA\n", "add proposal")

	// Reading existing file at baseCommit from monorepo subdirectory returns baseContent.
	got, exists, err := ReadFileAtCommit(subRoot, baseCommit, specAbs)
	if err != nil {
		t.Fatalf("ReadFileAtCommit existing error = %v", err)
	}
	if !exists || got != baseContent {
		t.Fatalf("ReadFileAtCommit existing = (%q, %v), want (%q, true)", got, exists, baseContent)
	}

	// Reading newly added file at baseCommit returns ("", false, nil).
	gotMissing, existsMissing, err := ReadFileAtCommit(subRoot, baseCommit, newAbs)
	if err != nil {
		t.Fatalf("ReadFileAtCommit missing error = %v", err)
	}
	if existsMissing || gotMissing != "" {
		t.Fatalf("ReadFileAtCommit missing = (%q, %v), want (\"\", false)", gotMissing, existsMissing)
	}

	// Reading path outside repository returns ("", false, nil).
	outside := filepath.Join(t.TempDir(), "outside.md")
	gotOut, existsOut, err := ReadFileAtCommit(subRoot, baseCommit, outside)
	if err != nil || existsOut || gotOut != "" {
		t.Fatalf("ReadFileAtCommit outside = (%q, %v, %v), want (\"\", false, nil)", gotOut, existsOut, err)
	}
}
