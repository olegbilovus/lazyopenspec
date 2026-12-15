package gitx

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type Worktree struct {
	Root   string // OpenSpec project root within this checkout
	Top    string // checkout root
	Head   string
	Branch string
}

type Worktrees struct {
	Key   string // common Git directory and project path within the checkout
	Roots []Worktree
}

// DiscoverWorktrees maps a project's location to the same location in each
// accessible, linked checkout. A project can be below the Git toplevel.
func DiscoverWorktrees(root string) (Worktrees, error) {
	top, err := gitDirectory(root, "--show-toplevel")
	if err != nil {
		return Worktrees{}, err
	}
	common, err := gitDirectory(root, "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return Worktrees{}, err
	}
	rel, err := filepath.Rel(top, root)
	if err != nil {
		return Worktrees{}, err
	}
	out, err := run(root, "worktree", "list", "--porcelain", "-z")
	if err != nil {
		return Worktrees{}, err
	}
	result := Worktrees{Key: pathKey(common) + "\x00" + pathKey(rel)}
	for _, wt := range parseWorktrees(out) {
		if candidate, ok := resolveWorktree(wt, rel); ok {
			result.Roots = append(result.Roots, candidate)
		}
	}
	return result, nil
}

func gitDirectory(root string, args ...string) (string, error) {
	out, err := run(root, append([]string{"rev-parse"}, args...)...)
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(filepath.FromSlash(strings.TrimSuffix(strings.TrimSuffix(out, "\n"), "\r")))
}

func pathKey(path string) string {
	if runtime.GOOS == "windows" {
		return strings.ToLower(path)
	}
	return path
}

func resolveWorktree(wt Worktree, rel string) (Worktree, bool) {
	top, err := filepath.EvalSymlinks(wt.Top)
	if err != nil {
		return Worktree{}, false
	}
	project, err := filepath.EvalSymlinks(filepath.Join(top, rel))
	if err != nil || pathKey(project) != pathKey(filepath.Join(top, rel)) {
		return Worktree{}, false
	}
	dir, err := os.Open(project)
	if err != nil {
		return Worktree{}, false
	}
	defer dir.Close()
	info, err := dir.Stat()
	if err != nil || !info.IsDir() {
		return Worktree{}, false
	}
	wt.Root, wt.Top = project, top
	return wt, true
}

func parseWorktrees(raw string) []Worktree {
	var result []Worktree
	for record := range strings.SplitSeq(raw, "\x00\x00") {
		var wt Worktree
		bare := false
		for field := range strings.SplitSeq(record, "\x00") {
			key, value, _ := strings.Cut(field, " ")
			switch key {
			case "worktree":
				wt.Top = filepath.FromSlash(value)
			case "HEAD":
				wt.Head = value
			case "branch":
				wt.Branch = strings.TrimPrefix(value, "refs/heads/")
			case "bare", "prunable":
				bare = true
			}
		}
		if !bare && filepath.IsAbs(wt.Top) {
			result = append(result, wt)
		}
	}
	return result
}
