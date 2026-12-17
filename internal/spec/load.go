package spec

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// DirName is the name of the OpenSpec directory at a repository root.
const DirName = "openspec"

var archivePrefixRe = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})-(.+)$`)

// DisplayRoot returns root as reached from start without resolving symlinks
// (e.g. /tmp/repo rather than /private/tmp/repo), for showing to the user.
// It falls back to root when no unresolved ancestor of start resolves to it.
func DisplayRoot(start, root string) string {
	abs, err := filepath.Abs(start)
	if err != nil {
		return root
	}
	for dir := abs; ; dir = filepath.Dir(dir) {
		if real, err := filepath.EvalSymlinks(dir); err == nil && real == root {
			return dir
		}
		if filepath.Dir(dir) == dir {
			return root
		}
	}
}

// ArchiveName strips the YYYY-MM-DD- prefix from an archived change's ID.
func ArchiveName(id string) string {
	if m := archivePrefixRe.FindStringSubmatch(id); m != nil {
		return m[2]
	}
	return id
}

// FindRoot walks up from start looking for a directory that contains
// openspec/. It returns start itself when no ancestor has one. The result has
// symlinks resolved so it matches the paths git reports; DisplayRoot gives
// the same directory as the user would write it.
func FindRoot(start string) (string, error) {
	abs, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}
	// Resolve first so the walk goes up the real tree, not a symlink's
	// parents, and so paths match what git reports (/tmp on macOS).
	if real, err := filepath.EvalSymlinks(abs); err == nil {
		abs = real
	}
	for dir := abs; ; {
		if fi, err := os.Stat(filepath.Join(dir, DirName)); err == nil && fi.IsDir() {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return abs, nil
		}
		dir = parent
	}
}

func classify(rel string) ArtifactKind {
	switch rel {
	case "proposal.md":
		return KindProposal
	case "design.md":
		return KindDesign
	case "tasks.md":
		return KindTasks
	}
	// The CLI reads deltas only from specs/<capability>/spec.md.
	if dir, ok := strings.CutPrefix(rel, "specs/"); ok && strings.Count(dir, "/") == 1 && strings.HasSuffix(dir, "/spec.md") {
		return KindDelta
	}
	return KindOther
}
