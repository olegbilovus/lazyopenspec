package gitx

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

func MergeBase(root, first, second string) (string, error) {
	if first == "" || second == "" {
		return "", fmt.Errorf("missing worktree HEAD")
	}
	out, err := run(root, "merge-base", first, second)
	return strings.TrimSpace(out), err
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
