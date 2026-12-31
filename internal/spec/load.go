package spec

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

// DirName is the name of the OpenSpec directory at a repository root.
const DirName = "openspec"

// WorkspaceDirName and WorkspaceViewFile identify an OpenSpec Workspace root.
const (
	WorkspaceDirName  = ".openspec-workspace"
	WorkspaceViewFile = "view.yaml"
)

func hasWorkspaceView(dir string) bool {
	fi, err := os.Stat(filepath.Join(dir, WorkspaceDirName, WorkspaceViewFile))
	return err == nil && fi.Mode().IsRegular()
}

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
// .openspec-workspace/view.yaml (an OpenSpec Workspace) or openspec/, skipping
// OS and XDG global app-data/config/cache directories. A workspace root wins
// whenever it is at least as deep as the nearest openspec/. It returns start
// itself when no ancestor matches. The result has symlinks resolved so it
// matches the paths git reports; DisplayRoot gives the same directory as the
// user would write it.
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
		if !isGlobalAppDataDir(dir) {
			if hasWorkspaceView(dir) {
				return dir, nil
			}
			if fi, err := os.Stat(filepath.Join(dir, DirName)); err == nil && fi.IsDir() {
				return dir, nil
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return abs, nil
		}
		dir = parent
	}
}

func isGlobalAppDataDir(dir string) bool {
	normDir := normalizeDir(dir)
	for _, candidate := range globalAppDataDirs() {
		if samePath(normDir, candidate) {
			return true
		}
	}
	return false
}

func globalAppDataDirs() []string {
	var dirs []string
	add := func(p string) {
		if p = normalizeDir(p); p != "" {
			dirs = append(dirs, p)
		}
	}

	if d, err := os.UserConfigDir(); err == nil {
		add(d)
	}
	if d, err := os.UserCacheDir(); err == nil {
		add(d)
	}

	home, homeErr := os.UserHomeDir()
	xdgOrDefault := func(env string, fallback ...string) string {
		if v := os.Getenv(env); filepath.IsAbs(v) {
			return v
		}
		if homeErr == nil && home != "" {
			return filepath.Join(append([]string{home}, fallback...)...)
		}
		return ""
	}
	add(xdgOrDefault("XDG_CONFIG_HOME", ".config"))
	add(xdgOrDefault("XDG_DATA_HOME", ".local", "share"))
	add(xdgOrDefault("XDG_CACHE_HOME", ".cache"))
	return dirs
}

func normalizeDir(p string) string {
	if p == "" {
		return ""
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return filepath.Clean(p)
	}
	if real, err := filepath.EvalSymlinks(abs); err == nil {
		return real
	}
	return filepath.Clean(abs)
}

func samePath(a, b string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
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
