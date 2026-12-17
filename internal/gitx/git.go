// Package gitx shells out to git for the small amount of repository context
// the viewer shows: the current branch, uncommitted openspec files, and diffs.
package gitx

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const timeout = 3 * time.Second

// Status is the repository context shown in the status bar.
type Status struct {
	IsRepo bool
	Branch string
	Head   string
	// Dirty maps absolute paths under the openspec dir to their two-letter
	// porcelain status (e.g. " M", "??", "A ").
	Dirty map[string]string
}

func run(dir string, args ...string) (string, error) {
	return runInput(dir, "", args...)
}

func runInput(dir, input string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	// Never take .git/index.lock: status/diff would otherwise refresh the
	// index and make an agent's concurrent `git add`/`git commit` fail.
	cmd.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0")
	cmd.Stdin = strings.NewReader(input)
	var out, errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	err := cmd.Run()
	if err != nil && errOut.Len() > 0 {
		err = fmt.Errorf("%w: %s", err, strings.TrimSpace(errOut.String()))
	}
	return out.String(), err
}

// ReadRepository collects status and, when requested, discovers linked worktrees.
func ReadRepository(root, openspecDir string, discover bool) (Status, Worktrees) {
	top, common, err := repositoryPaths(root, discover)
	if err != nil {
		return Status{}, Worktrees{}
	}
	if common == "" {
		return readStatus(root, top, openspecDir), Worktrees{}
	}
	var workers sync.WaitGroup
	var worktrees Worktrees
	workers.Go(func() { worktrees, _ = discoverWorktrees(root, top, common) })
	status := readStatus(root, top, openspecDir)
	workers.Wait()
	return status, worktrees
}

func readStatus(root, top, openspecDir string) Status {
	s := Status{IsRepo: true, Dirty: map[string]string{}}
	out, err := run(root, "status", "--porcelain=v2", "--branch", "--no-ahead-behind", "-z", "--untracked-files=all", "--", openspecDir)
	if err != nil {
		// A failed status can still leave branch and HEAD available.
		s.Branch = currentBranch(root)
		if head, err := run(root, "rev-parse", "--verify", "HEAD"); err == nil {
			s.Head = strings.TrimSpace(head)
		}
	} else {
		parseStatus(&s, top, out)
	}
	if s.Branch == "(detached)" {
		s.Branch = currentBranch(root) // a real branch may also have this name
	}
	if s.Branch == "" && s.Head != "" {
		if h, err := run(root, "rev-parse", "--short", "HEAD"); err == nil {
			s.Branch = "@" + strings.TrimSpace(h)
		}
	}
	return s
}

func currentBranch(root string) string {
	out, err := run(root, "branch", "--show-current")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

func parseStatus(s *Status, top, out string) {
	for out != "" {
		var entry string
		entry, out, _ = strings.Cut(out, "\x00")
		switch {
		case strings.HasPrefix(entry, "# branch.oid "):
			if oid := strings.TrimPrefix(entry, "# branch.oid "); oid != "(initial)" {
				s.Head = oid
			}
		case strings.HasPrefix(entry, "# branch.head "):
			s.Branch = strings.TrimPrefix(entry, "# branch.head ")
		case strings.HasPrefix(entry, "? "):
			s.Dirty[filepath.Join(top, filepath.FromSlash(entry[2:]))] = "??"
		default:
			code, path := statusPath(entry)
			if strings.HasPrefix(entry, "2 ") {
				_, out, _ = strings.Cut(out, "\x00") // source path
			}
			if path != "" {
				s.Dirty[filepath.Join(top, filepath.FromSlash(path))] = code
			}
		}
	}
}

func statusPath(entry string) (code, path string) {
	fields := 0
	switch {
	case strings.HasPrefix(entry, "1 "):
		fields = 9
	case strings.HasPrefix(entry, "2 "):
		fields = 10
	case strings.HasPrefix(entry, "u "):
		fields = 11
	default:
		return "", ""
	}
	parts := strings.SplitN(entry, " ", fields)
	if len(parts) != fields || len(parts[1]) != 2 {
		return "", ""
	}
	return strings.ReplaceAll(parts[1], ".", " "), parts[fields-1]
}

// Diff returns the working-tree diff of path against HEAD. Untracked files
// are diffed against /dev/null so new artifacts show up in full.
func Diff(root, path string, untracked bool) (string, error) {
	// Relative paths keep the diff header short (a/openspec/...).
	if rel, err := filepath.Rel(root, path); err == nil && !strings.HasPrefix(rel, "..") {
		path = rel
	}
	if !untracked {
		if _, err := run(root, "rev-parse", "--verify", "--quiet", "HEAD"); err != nil {
			untracked = true // no commits yet: show the whole file as added
		}
	}
	if untracked {
		out, err := run(root, "diff", "--no-color", "--no-ext-diff", "--no-index", "--", "/dev/null", path)
		// --no-index exits 1 when files differ.
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
			err = nil
		}
		return out, err
	}
	return run(root, "diff", "--no-color", "--no-ext-diff", "HEAD", "--", path)
}
