package ui

import (
	"maps"
	"path/filepath"
	"slices"

	"github.com/olegbilovus/lazyopenspec/internal/gitx"
	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

type specHistoryEntry struct {
	changeID   string
	name       string
	archivedOn string
	rel        string
	summary    string
	deltas     spec.DeltaStats
}

type snapshotViewIndex struct {
	snapshot *spec.Snapshot
	recent   []spec.Change
	pending  map[string][]tab              // by native capability ID
	history  map[string][]specHistoryEntry // by native capability ID
}

func (m *Model) indexViewSnapshot() {
	snapshot := m.viewSnapshot()
	if m.viewIndex.snapshot != snapshot {
		m.viewIndex = snapshotViewIndex{snapshot: snapshot}
		m.indexPendingDeltas()
		m.indexSpecHistory()
	}
	if m.sortRecent && m.viewIndex.recent == nil && snapshot != nil {
		m.viewIndex.recent = slices.Clone(snapshot.Changes)
		slices.SortStableFunc(m.viewIndex.recent, func(a, b spec.Change) int {
			return b.ModTime.Compare(a.ModTime)
		})
	}
}

func (m *Model) indexPendingDeltas() {
	snapshot := m.viewIndex.snapshot
	if snapshot == nil {
		return
	}
	pending := make(map[string][]tab)
	for _, c := range snapshot.Changes {
		for _, a := range c.Artifacts {
			if a.Kind != spec.KindDelta {
				continue
			}
			label := "Δ " + m.nativeID(c.ID)
			if m.repositoryView != nil {
				label += " [" + m.fileSession(a.Path).branchLabel() + "]"
			}
			capability := a.Capability()
			pending[capability] = append(pending[capability], tab{
				key: "Δ " + c.ID, label: label,
				path: a.Path, mod: a.ModTime, content: a.Content,
			})
		}
	}
	m.viewIndex.pending = pending
}

func (m *Model) indexSpecHistory() {
	snapshot := m.viewIndex.snapshot
	if snapshot == nil {
		return
	}
	history := make(map[string][]specHistoryEntry)
	for _, c := range snapshot.Archive {
		name := c.Name
		if name == "" {
			name = c.ID
		}
		for _, a := range c.Artifacts {
			if a.Kind != spec.KindDelta {
				continue
			}
			capability := a.Capability()
			if capability == "" {
				continue
			}
			history[capability] = append(history[capability], specHistoryEntry{
				changeID:   c.ID,
				name:       name,
				archivedOn: c.ArchivedOn,
				rel:        a.Rel,
				summary:    c.Summary,
				deltas:     spec.ParseDelta(a.Content),
			})
		}
	}
	m.viewIndex.history = history
}

// specHistory lists archived changes whose delta specs targeted specID, newest first.
func (m Model) specHistory(specID string) []specHistoryEntry {
	if specID == spec.ConfigID {
		return nil
	}
	return m.viewIndex.history[m.nativeID(specID)]
}

func (s *sessionState) setGitStatus(status gitx.Status) {
	if !maps.Equal(s.git.Dirty, status.Dirty) {
		s.dirtyDirs = indexDirtyDirs(s.root, status.Dirty)
	}
	s.git = status
}

func indexDirtyDirs(root string, dirty map[string]string) map[string]string {
	if len(dirty) == 0 {
		return nil
	}
	dirs := make(map[string]string)
	for path, code := range dirty {
		mark := "M"
		if code == "??" {
			mark = "+"
		}
		for dir := filepath.Dir(path); dir != path && dir != "."; path, dir = dir, filepath.Dir(dir) {
			// An existing equal or stronger mark has already reached its ancestors.
			if old := dirs[dir]; old == "M" || old == mark {
				break
			}
			dirs[dir] = mark
			if dir == root {
				break
			}
		}
	}
	return dirs
}
