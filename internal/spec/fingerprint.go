package spec

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

type stamp struct {
	mod  time.Time
	size int64
	mode fs.FileMode
	slot uint32 // index in a refresh's temporary visited bitmap
}

// Fingerprint is a cheap stat-only view of every file under openspec/. It is
// used to poll for changes without holding a file descriptor per watched file.
type Fingerprint map[string]stamp

// Scan stats every file and directory under dir, so a new empty change
// directory is noticed too. A missing dir yields an empty fingerprint.
func Scan(dir string) Fingerprint {
	fp, _ := scanInventory(dir)
	return fp
}

// ScanWorkspace stats only the OpenSpec workspace paths under root
// (.openspec-workspace/view.yaml, config.yaml/.yml, changes/, specs/, schemas/)
// without walking unrelated sibling directories.
func ScanWorkspace(root string) Fingerprint {
	fp, _ := scanWorkspaceInventory(root)
	return fp
}

func scanInventory(dir string) (Fingerprint, error) {
	return scanInventoryWith(func(visit func([]byte, stamp)) error {
		return walkInventory(dir, visit)
	})
}

func scanWorkspaceInventory(root string) (Fingerprint, error) {
	return scanInventoryWith(func(visit func([]byte, stamp)) error {
		return walkWorkspaceInventory(root, visit)
	})
}

func scanInventoryWith(walk func(func([]byte, stamp)) error) (Fingerprint, error) {
	fp := Fingerprint{}
	err := walk(func(path []byte, entry stamp) {
		key := string(path)
		if old, ok := fp[key]; ok {
			entry.slot = old.slot
		} else {
			entry.slot = uint32(len(fp))
		}
		fp[key] = entry
	})
	return fp, err
}

func walkInventory(dir string, visit func([]byte, stamp)) error {
	dir = filepath.Clean(dir)
	info, err := os.Stat(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.IsDir() {
		visit([]byte(dir), fileStamp(info))
		return nil
	}
	scan := inventoryWalk{filepath.Join(dir, "changes"), filepath.Join(dir, "changes", "archive"), visit}
	return scan.directory([]byte(dir), true)
}

func walkWorkspaceInventory(root string, visit func([]byte, stamp)) error {
	root = filepath.Clean(root)
	info, err := os.Stat(root)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.IsDir() {
		visit([]byte(root), fileStamp(info))
		return nil
	}
	visit([]byte(root), stamp{mode: fs.ModeDir})

	for _, p := range []string{
		filepath.Join(root, WorkspaceDirName, WorkspaceViewFile),
		filepath.Join(root, "config.yaml"),
		filepath.Join(root, "config.yml"),
	} {
		if fi, err := os.Lstat(p); err == nil {
			visit([]byte(p), fileStamp(fi))
		}
	}

	changesDir := filepath.Join(root, "changes")
	scan := inventoryWalk{changesDir, filepath.Join(changesDir, "archive"), visit}
	for _, sub := range []string{changesDir, filepath.Join(root, "specs"), filepath.Join(root, "schemas")} {
		fi, err := os.Lstat(sub)
		if err != nil {
			continue
		}
		if fi.IsDir() {
			_ = scan.directory([]byte(sub), false)
			continue
		}
		if fi.Mode()&fs.ModeSymlink != 0 && sub == changesDir {
			if target, err := os.Stat(sub); err == nil {
				if target.IsDir() {
					_ = scan.directory([]byte(sub), false)
				} else {
					visit([]byte(sub), fileStamp(target))
				}
			}
		}
	}
	return nil
}

type inventoryWalk struct {
	changesDir, archiveDir string
	visit                  func([]byte, stamp)
}

func (w inventoryWalk) directory(path []byte, root bool) error {
	w.visit(path, stamp{mode: fs.ModeDir}) // directory presence only
	return w.directoryEntries(path, root)
}

func (w inventoryWalk) portableDirectoryEntries(path []byte, root bool) error {
	dir, err := os.Open(string(path))
	if err != nil {
		if root && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil // a subtree can disappear or become unreadable mid-scan
	}
	// Inventory order is immaterial. File.ReadDir avoids sorting each listing.
	entries, err := dir.ReadDir(-1)
	_ = dir.Close()
	if root && err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	path = childPrefix(path)
	for _, entry := range entries {
		w.entry(append(path, entry.Name()...), entry)
	}
	return nil
}

func childPrefix(path []byte) []byte {
	if len(path) == 1 && path[0] == '.' {
		return path[:0]
	}
	if path[len(path)-1] != filepath.Separator {
		return append(path, filepath.Separator)
	}
	return path
}

func (w inventoryWalk) entry(path []byte, entry fs.DirEntry) {
	if entry.IsDir() {
		_ = w.directory(path, false)
		return
	}
	// Follow only the two container links that the loader treats as directories.
	if entry.Type()&fs.ModeSymlink != 0 && (string(path) == w.changesDir || string(path) == w.archiveDir) {
		if info, err := os.Stat(string(path)); err == nil {
			if info.IsDir() {
				_ = w.directory(path, false)
			} else {
				w.visit(path, fileStamp(info))
			}
			return
		}
	}
	if info, err := entry.Info(); err == nil {
		w.visit(path, fileStamp(info))
	}
}

func fileStamp(info fs.FileInfo) stamp {
	return stamp{mod: info.ModTime(), size: info.Size(), mode: info.Mode().Type()}
}

func (s stamp) matches(other stamp) bool {
	return s.mod == other.mod && s.size == other.size && s.mode == other.mode
}

// WatchedFilesChanged checks known regular files against this snapshot. The
// directory scan still discovers new files and confirms any metadata changes.
func (s *Snapshot) WatchedFilesChanged(paths []string) bool {
	for _, path := range paths {
		old, ok := s.fingerprint[path]
		if !ok || !old.mode.IsRegular() {
			continue
		}
		info, err := os.Lstat(path)
		if errors.Is(err, fs.ErrNotExist) || err == nil && !old.matches(fileStamp(info)) {
			return true
		}
	}
	return false
}

// scanChanges compares metadata during the walk. It materializes an inventory
// only for a changed tree, using a bitmap to distinguish removals from edits.
func scanChanges(dir string, previous Fingerprint, slots int) (Fingerprint, []string, error) {
	return scanChangesWith(func(visit func([]byte, stamp)) error {
		return walkInventory(dir, visit)
	}, previous, slots)
}

func scanWorkspaceChanges(root string, previous Fingerprint, slots int) (Fingerprint, []string, error) {
	return scanChangesWith(func(visit func([]byte, stamp)) error {
		return walkWorkspaceInventory(root, visit)
	}, previous, slots)
}

func scanChangesWith(walk func(func([]byte, stamp)) error, previous Fingerprint, slots int) (Fingerprint, []string, error) {
	visited := make([]uint64, (slots+63)/64)
	seen := 0
	updates := Fingerprint{}
	err := walk(func(path []byte, entry stamp) {
		if old, ok := previous[string(path)]; ok {
			word, bit := old.slot/64, uint64(1)<<(old.slot%64)
			if visited[word]&bit == 0 {
				visited[word] |= bit
				seen++
			}
			if old.matches(entry) {
				return
			}
		}
		updates[string(path)] = entry
	})
	if err != nil || len(updates) == 0 && seen == len(previous) {
		return nil, nil, err
	}
	next, changed := applyScan(previous, updates, visited)
	return next, changed, nil
}

func applyScan(previous, updates Fingerprint, visited []uint64) (Fingerprint, []string) {
	next := make(Fingerprint, len(previous)+len(updates))
	changed := make([]string, 0, len(updates))
	for path, old := range previous {
		if _, updated := updates[path]; updated {
			continue
		}
		if visited[old.slot/64]&(uint64(1)<<(old.slot%64)) == 0 {
			changed = append(changed, path)
			continue
		}
		old.slot = uint32(len(next))
		next[path] = old
	}
	for path, entry := range updates {
		entry.slot = uint32(len(next))
		next[path] = entry
		changed = append(changed, path)
	}
	return next, changed
}

// Changed returns the paths that were added, removed, or modified between
// two fingerprints.
func (fp Fingerprint) Changed(next Fingerprint) []string {
	var paths []string
	for p, s := range next {
		if old, ok := fp[p]; !ok || !old.matches(s) {
			paths = append(paths, p)
		}
	}
	for p := range fp {
		if _, ok := next[p]; !ok {
			paths = append(paths, p)
		}
	}
	return paths
}
