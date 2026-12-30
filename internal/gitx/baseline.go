package gitx

import (
	"bufio"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"
)

// BaseRef describes the auto-detected merge-base commit for branch-baseline diffs.
type BaseRef struct {
	Label     string
	Commit    string
	OnBase    bool
	NoCommits bool
}

func MergeBase(root, first, second string) (string, error) {
	if first == "" || second == "" {
		return "", fmt.Errorf("missing worktree HEAD")
	}
	out, err := run(root, "merge-base", first, second)
	return strings.TrimSpace(out), err
}

// DetectBaseBranch resolves a local-only merge-base commit for root without
// taking .git/index.lock or accessing the network. Candidates are checked in
// order: origin/HEAD, main/origin/main, master/origin/master, then a shared
// ancestor with any linked worktree in siblingHeads.
func DetectBaseBranch(root string, siblingHeads []string) (BaseRef, error) {
	headOut, err := run(root, "rev-parse", "--verify", "--quiet", "HEAD^{commit}")
	head := strings.TrimSpace(headOut)
	if err != nil || head == "" {
		return BaseRef{NoCommits: true}, nil
	}

	resolveRef := func(label, rev string) (BaseRef, bool) {
		targetOut, err := run(root, "rev-parse", "--verify", "--quiet", rev+"^{commit}")
		target := strings.TrimSpace(targetOut)
		if err != nil || target == "" {
			return BaseRef{}, false
		}
		mb, err := MergeBase(root, head, target)
		if err != nil || mb == "" {
			return BaseRef{}, false
		}
		return BaseRef{Label: label, Commit: mb}, true
	}

	if symOut, err := run(root, "symbolic-ref", "--quiet", "--short", "refs/remotes/origin/HEAD"); err == nil {
		if label := strings.TrimSpace(symOut); label != "" {
			if base, ok := resolveRef(label, "refs/remotes/origin/HEAD"); ok {
				return base, nil
			}
		}
	}

	branch := currentBranch(root)
	type candidate struct{ label, rev string }
	var candidates []candidate
	if branch != "main" {
		candidates = append(candidates,
			candidate{"main", "refs/heads/main"},
			candidate{"origin/main", "refs/remotes/origin/main"},
		)
	} else {
		candidates = append(candidates, candidate{"origin/main", "refs/remotes/origin/main"})
	}
	if branch != "master" {
		candidates = append(candidates,
			candidate{"master", "refs/heads/master"},
			candidate{"origin/master", "refs/remotes/origin/master"},
		)
	} else {
		candidates = append(candidates, candidate{"origin/master", "refs/remotes/origin/master"})
	}
	for _, c := range candidates {
		if base, ok := resolveRef(c.label, c.rev); ok {
			return base, nil
		}
	}

	for _, sh := range siblingHeads {
		sh = strings.TrimSpace(sh)
		if sh == "" || sh == head {
			continue
		}
		if mb, err := MergeBase(root, head, sh); err == nil && mb != "" {
			return BaseRef{Label: "shared base", Commit: mb}, nil
		}
	}

	if branch == "main" || branch == "master" {
		return BaseRef{Label: branch, OnBase: true}, nil
	}
	return BaseRef{}, nil
}

// ReadFileAtCommit reads the regular blob at absPath in commit using lock-free
// Git commands. Returns ("", false, nil) when the file is absent or not a
// regular blob (e.g., symlinks).
func ReadFileAtCommit(root, commit, absPath string) (string, bool, error) {
	if commit == "" || absPath == "" {
		return "", false, fmt.Errorf("missing commit or path")
	}
	top, _, err := repositoryPaths(root, false)
	if err != nil {
		return "", false, err
	}
	repoRel, ok := relToTop(top, absPath)
	if !ok {
		return "", false, nil
	}
	out, err := run(root, "ls-tree", "-z", "--full-tree", commit, "--", repoRel)
	if err != nil {
		return "", false, err
	}
	if out == "" {
		return "", false, nil
	}
	entry, _, _ := strings.Cut(out, "\x00")
	attr, _, ok := strings.Cut(entry, "\t")
	fields := strings.Fields(attr)
	if !ok || len(fields) != 3 || fields[1] != "blob" || fields[0] == "120000" {
		return "", false, nil
	}
	content, err := run(root, "cat-file", "blob", fields[2])
	if err != nil {
		return "", false, err
	}
	return content, true, nil
}

func relToTop(top, absPath string) (string, bool) {
	isInside := func(rel string) bool {
		return rel != "" && rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
	}
	if rel, err := filepath.Rel(top, absPath); err == nil && isInside(rel) {
		return filepath.ToSlash(rel), true
	}
	evalTop, err1 := filepath.EvalSymlinks(top)
	if err1 != nil {
		return "", false
	}
	if evalPath, err2 := filepath.EvalSymlinks(absPath); err2 == nil {
		if rel, err := filepath.Rel(evalTop, evalPath); err == nil && isInside(rel) {
			return filepath.ToSlash(rel), true
		}
	}
	if evalDir, err2 := filepath.EvalSymlinks(filepath.Dir(absPath)); err2 == nil {
		candidate := filepath.Join(evalDir, filepath.Base(absPath))
		if rel, err := filepath.Rel(evalTop, candidate); err == nil && isInside(rel) {
			return filepath.ToSlash(rel), true
		}
	}
	return "", false
}

// ReadTree reads selected tracked files below dir at commit. A selector can
// keep an entry for its presence alone, avoiding a blob read for that path.
func ReadTree(root, commit, dir string, selectFile func(string) (keep, read bool)) (map[string]string, error) {
	out, err := run(root, "ls-tree", "-r", "-z", "--full-tree", commit, "--", dir)
	if err != nil {
		return nil, err
	}
	files := make(map[string]string)
	var paths []string
	var objects strings.Builder
	for entry := range strings.SplitSeq(out, "\x00") {
		attr, path, ok := strings.Cut(entry, "\t")
		fields := strings.Fields(attr)
		rel, below := strings.CutPrefix(path, dir+"/")
		if !ok || !below || len(fields) != 3 || fields[1] != "blob" || fields[0] == "120000" {
			continue
		}
		if keep, read := selectFile(rel); keep {
			files[rel] = ""
			if read {
				paths = append(paths, rel)
				objects.WriteString(fields[2] + "\n")
			}
		}
	}
	if len(paths) == 0 {
		return files, nil
	}
	blobs, err := runInput(root, objects.String(), "cat-file", "--batch")
	if err != nil {
		return nil, err
	}
	return readBlobs(files, paths, blobs)
}

func readBlobs(files map[string]string, paths []string, batch string) (map[string]string, error) {
	r := bufio.NewReader(strings.NewReader(batch))
	for _, path := range paths {
		header, err := r.ReadString('\n')
		fields := strings.Fields(header)
		if err != nil || len(fields) != 3 || fields[1] != "blob" {
			return nil, fmt.Errorf("read baseline blob for %s: invalid header %q", path, header)
		}
		size, err := strconv.Atoi(fields[2])
		if err != nil || size < 0 || size > len(batch) {
			return nil, fmt.Errorf("read baseline blob for %s: invalid size %q", path, fields[2])
		}
		data := make([]byte, size)
		if _, err := io.ReadFull(r, data); err != nil {
			return nil, fmt.Errorf("read baseline blob for %s: %w", path, err)
		}
		if end, err := r.ReadByte(); err != nil || end != '\n' {
			return nil, fmt.Errorf("read baseline blob for %s: missing terminator", path)
		}
		files[path] = string(data)
	}
	return files, nil
}
