package spec

import (
	"errors"
	"io/fs"
	"path/filepath"
	"sync"
)

const fileReaders = 4

var defaultFileLoader = newFileLoader(fileReaders)

// fileLoader shares its reader budget across concurrent session refreshes.
type fileLoader struct {
	slots chan struct{}
}

func newFileLoader(readers int) fileLoader {
	return fileLoader{slots: make(chan struct{}, max(readers, 1))}
}

type fileRead struct {
	path, name string
	change     *Change // nil for a main spec
	file       *loadedFile
	config     bool
	view       bool
	vanished   bool
}

type inventoryFiles struct {
	snapshot *Snapshot
	previous *Snapshot
	pending  []fileRead
	viewFile *Config
}

func (files *inventoryFiles) collect(path, name string, change *Change) {
	read := fileRead{path: path, name: name, change: change}
	if prev := files.previous; prev != nil && prev.fingerprint[path].matches(files.snapshot.fingerprint[path]) {
		if read.file = prev.files[path]; read.file != nil {
			files.accept(read)
			return
		}
	}
	files.pending = append(files.pending, read)
}

func (files *inventoryFiles) collectConfig(path string) {
	read := fileRead{path: path, name: filepath.Base(path), config: true}
	if prev := files.previous; prev != nil && prev.fingerprint[path].matches(files.snapshot.fingerprint[path]) {
		if read.file = prev.files[path]; read.file != nil {
			files.accept(read)
			return
		}
	}
	files.pending = append(files.pending, read)
}

func (files *inventoryFiles) collectView(path string) {
	read := fileRead{path: path, name: filepath.Base(path), view: true}
	if prev := files.previous; prev != nil && prev.fingerprint[path].matches(files.snapshot.fingerprint[path]) {
		if read.file = prev.files[path]; read.file != nil {
			files.accept(read)
			return
		}
	}
	files.pending = append(files.pending, read)
}

func (files *inventoryFiles) accept(read fileRead) {
	s := files.snapshot
	if read.vanished {
		// If it reappears with the same timestamp and size, still retry the read.
		delete(s.fingerprint, read.path)
	}
	if read.file == nil {
		return
	}
	s.files[read.path] = read.file
	switch {
	case read.config:
		a := read.file.artifact
		s.Config = &Config{Path: a.Path, Name: read.name, Content: a.Content, ModTime: a.ModTime}
	case read.view:
		a := read.file.artifact
		files.viewFile = &Config{Path: a.Path, Name: read.name, Content: a.Content, ModTime: a.ModTime}
	case read.change == nil:
		s.Specs = append(s.Specs, read.file.spec)
	default:
		read.change.addFile(read.file, read.name)
	}
}

func (l fileLoader) readFiles(pending []fileRead) {
	if len(pending) == 0 {
		return
	}
	readers := l.reserve(min(len(pending), cap(l.slots)))
	var workers sync.WaitGroup
	for reader := 1; reader < readers; reader++ {
		workers.Go(func() { l.readStride(pending, reader, readers) })
	}
	// The calling goroutine reads too. A single edited file needs no new worker.
	l.readStride(pending, 0, readers)
	workers.Wait()
}

func (l fileLoader) reserve(limit int) int {
	l.slots <- struct{}{}
	for readers := 1; readers < limit; readers++ {
		select {
		case l.slots <- struct{}{}:
		default:
			return readers
		}
	}
	return limit
}

// Readers own disjoint result slots. Only the caller applies those results to
// the snapshot after all reads finish.
func (l fileLoader) readStride(pending []fileRead, start, stride int) {
	defer func() { <-l.slots }()
	for i := start; i < len(pending); i += stride {
		read := &pending[i]
		file, err := loadInventoryFile(read.path, read.name, read.change == nil && !read.config && !read.view)
		read.file = file
		read.vanished = errors.Is(err, fs.ErrNotExist)
	}
}
