package spec

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type loadedFile struct {
	spec     Spec
	artifact Artifact
	schema   string
	summary  string
	tasks    TaskStats
	delta    DeltaStats
}

// Load reads a fresh snapshot of the OpenSpec tree.
func Load(root string) (*Snapshot, error) {
	return Refresh(root, nil)
}

// Refresh returns previous when the tree is unchanged. Otherwise it builds a
// new snapshot from one scan, reusing files with matching metadata. Published
// snapshots and their cached files are immutable.
func Refresh(root string, previous *Snapshot) (*Snapshot, error) {
	return defaultFileLoader.refresh(root, previous)
}

func (l fileLoader) refresh(root string, previous *Snapshot) (*Snapshot, error) {
	dir := filepath.Join(root, DirName)
	if previous != nil && previous.Root == root && previous.fingerprint != nil {
		fp, changed, err := scanChanges(dir, previous.fingerprint, previous.fingerprintSlots)
		if err != nil {
			return nil, err
		}
		if fp == nil {
			return previous, nil
		}
		return l.snapshotFromInventory(root, dir, fp, previous, changed)
	}
	fp, err := scanInventory(dir)
	if err != nil {
		return nil, err
	}
	return l.snapshotFromInventory(root, dir, fp, nil, nil)
}

func (l fileLoader) snapshotFromInventory(root, dir string, fp Fingerprint, prev *Snapshot, changed []string) (*Snapshot, error) {
	// The slot count includes any files later removed from the inventory after
	// they disappear during loading. Their slots stay unused until the next scan.
	s := &Snapshot{Root: root, Dir: dir, fingerprint: fp, fingerprintSlots: len(fp)}
	entry, exists := fp[dir]
	if !exists {
		return s, nil
	}
	if !entry.mode.IsDir() {
		return nil, fmt.Errorf("%s is not a directory", dir)
	}
	s.Exists = true
	s.Config = configPath(dir, fp)
	s.files = make(map[string]*loadedFile)
	prefix := dir + string(filepath.Separator)
	clean := unchangedChanges(prev, prefix, changed)
	updated := make(map[string]*Change)
	files := inventoryFiles{snapshot: s, previous: prev}
	for path, entry := range fp {
		rel := filepath.ToSlash(strings.TrimPrefix(path, prefix))
		group, artifact := changeLocation(rel)
		if group != "" {
			files.collectChange(clean, updated, group, artifact, path, entry)
		} else if entry.mode.IsRegular() && strings.HasPrefix(rel, "specs/") && filepath.Base(path) == "spec.md" {
			id := strings.TrimSuffix(strings.TrimPrefix(rel, "specs/"), "/spec.md")
			if rel == "specs/spec.md" {
				id = "."
			}
			files.collect(path, id, nil)
		}
	}
	l.readFiles(files.pending)
	for _, file := range files.pending {
		files.accept(file)
	}
	s.finishChanges(clean, updated)
	s.Problems = validateSnapshot(s, prev)
	return s, nil
}

func configPath(dir string, fp Fingerprint) string {
	for _, name := range []string{"config.yaml", "project.md"} {
		path := filepath.Join(dir, name)
		if entry, ok := fp[path]; ok && !entry.mode.IsDir() {
			if info, err := os.Stat(path); err == nil && !info.IsDir() {
				return path
			}
		}
	}
	return ""
}

// changeLocation returns a group relative to changes/ and the path within it.
func changeLocation(rel string) (group, artifact string) {
	tail, ok := strings.CutPrefix(rel, "changes/")
	if !ok || tail == "archive" {
		return "", ""
	}
	var archive string
	if rest, archived := strings.CutPrefix(tail, "archive/"); archived {
		archive, tail = "archive/", rest
	}
	id, artifact, _ := strings.Cut(tail, "/")
	if id == "" || strings.HasPrefix(id, ".") {
		return "", ""
	}
	return archive + id, artifact
}

func unchangedChanges(prev *Snapshot, prefix string, changed []string) map[string]Change {
	clean := make(map[string]Change)
	if prev == nil {
		return clean
	}
	for _, c := range prev.Changes {
		clean[c.ID] = c
	}
	for _, c := range prev.Archive {
		clean["archive/"+c.ID] = c
	}
	for _, path := range changed {
		group, _ := changeLocation(filepath.ToSlash(strings.TrimPrefix(path, prefix)))
		delete(clean, group)
	}
	return clean
}

func (files *inventoryFiles) collectChange(clean map[string]Change, updated map[string]*Change, group, rel, path string, entry stamp) {
	dir := path
	if rel != "" {
		// rel differs from the native path suffix only in its separators.
		dir = path[:len(path)-len(rel)-1]
	}
	if !files.snapshot.fingerprint[dir].mode.IsDir() || rel != "" && !entry.mode.IsRegular() {
		return
	}
	if _, ok := clean[group]; ok {
		if file, ok := files.previous.files[path]; ok {
			files.snapshot.files[path] = file
		}
		return
	}
	c := updated[group]
	if c == nil {
		c = newInventoryChange(dir, strings.HasPrefix(group, "archive/"))
		updated[group] = c
	}
	if rel == "" {
		return
	}
	if rel != ".openspec.yaml" && !strings.HasSuffix(rel, ".md") {
		if entry.mod.After(c.ModTime) {
			c.ModTime = entry.mod
		}
		return
	}
	files.collect(path, rel, c)
}

func newInventoryChange(dir string, archived bool) *Change {
	id := filepath.Base(dir)
	c := &Change{ID: id, Name: id, Dir: dir, Archived: archived}
	if archived {
		if m := archivePrefixRe.FindStringSubmatch(id); m != nil {
			c.ArchivedOn, c.Name = m[1], m[2]
		}
	}
	if info, err := os.Stat(dir); err == nil {
		c.ModTime = info.ModTime()
	}
	return c
}

func loadInventoryFile(path, name string, mainSpec bool) (*loadedFile, error) {
	// An entry can disappear or be replaced between the scan and the read.
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	content, mod := string(data), info.ModTime()
	if mainSpec {
		meta := ParseSpec(content)
		return &loadedFile{spec: Spec{ID: name, Path: path, Title: meta.Title, Purpose: meta.Purpose,
			Requirements: meta.Requirements, Scenarios: meta.Scenarios, ModTime: mod, Content: content}}, nil
	}
	file := &loadedFile{artifact: Artifact{Kind: classify(name), Rel: name, Path: path, ModTime: mod, Content: content}}
	switch file.artifact.Kind {
	case KindProposal:
		file.summary = ParseSummary(content)
	case KindTasks:
		file.tasks = ParseTasks(content)
	case KindDelta:
		file.delta = ParseDelta(content)
	case KindOther:
		if name == ".openspec.yaml" {
			file.schema = ParseSchema(content)
		}
	}
	return file, nil
}

func (c *Change) addFile(file *loadedFile, rel string) {
	if file.artifact.ModTime.After(c.ModTime) {
		c.ModTime = file.artifact.ModTime
	}
	if rel == ".openspec.yaml" {
		c.Schema = file.schema
		return
	}
	c.Artifacts = append(c.Artifacts, file.artifact)
	switch file.artifact.Kind {
	case KindProposal:
		c.Summary = file.summary
	case KindTasks:
		c.Tasks = file.tasks
	case KindDelta:
		c.Deltas = c.Deltas.add(file.delta)
	}
}

func (s *Snapshot) finishChanges(clean map[string]Change, updated map[string]*Change) {
	for group, c := range updated {
		sort.Slice(c.Artifacts, func(i, j int) bool {
			a, b := c.Artifacts[i], c.Artifacts[j]
			if a.Kind != b.Kind {
				return a.Kind < b.Kind
			}
			return a.Rel < b.Rel
		})
		clean[group] = *c
	}
	for _, c := range clean {
		if c.Archived {
			s.Archive = append(s.Archive, c)
		} else {
			s.Changes = append(s.Changes, c)
		}
	}
	sort.Slice(s.Specs, func(i, j int) bool { return s.Specs[i].ID < s.Specs[j].ID })
	sort.Slice(s.Changes, func(i, j int) bool { return s.Changes[i].ID < s.Changes[j].ID })
	sort.Slice(s.Archive, func(i, j int) bool {
		a, b := s.Archive[i], s.Archive[j]
		if a.ArchivedOn != b.ArchivedOn {
			return a.ArchivedOn > b.ArchivedOn
		}
		if !a.ModTime.Equal(b.ModTime) {
			return a.ModTime.After(b.ModTime)
		}
		return a.ID > b.ID
	})
}
