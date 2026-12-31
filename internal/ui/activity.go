package ui

import (
	"fmt"
	"path/filepath"
	"slices"
	"sort"
	"time"

	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

const maxVersionsPerFile = 50

// fileVersion is one captured in-memory snapshot of a file edited during a session.
type fileVersion struct {
	num     int
	time    time.Time
	content string
	detail  string
}

// activityEntry is one top-level item in the Activity panel. File-level events
// are grouped by file and hold captured versions (oldest-first); lifecycle
// events (new change, archived, removed) have no versions.
type activityEntry struct {
	key      string
	event    spec.Event
	source   string
	versions []fileVersion
}

// activityRow is one visible row in the flattened Activity list.
type activityRow struct {
	entryIdx   int
	versionIdx int // -1 for parent row; >= 0 for child row (index into entry.versions)
}

// activityRowID uniquely identifies a parent or child row across reloads.
type activityRowID struct {
	key        string
	versionNum int // 0 for parent row; > 0 for child version row
}

func activityFileKey(item spec.ItemKind, id, rel string) string {
	if item == spec.ItemSpec && id == spec.ConfigID {
		rel = ""
	}
	return fmt.Sprintf("file:%d:%s:%s", item, id, rel)
}

func snapshotFileContent(snap *spec.Snapshot, item spec.ItemKind, id, rel string) (string, time.Time, bool) {
	if snap == nil || rel == "" {
		return "", time.Time{}, false
	}
	if item == spec.ItemSpec && id == spec.ConfigID {
		if c := snap.Config; c != nil {
			return c.Content, c.ModTime, true
		}
		return "", time.Time{}, false
	}
	if item == spec.ItemSpec {
		if sp, ok := snap.FindSpec(id); ok {
			return sp.Content, sp.ModTime, true
		}
		return "", time.Time{}, false
	}
	if c, ok := snap.FindChange(id); ok {
		for _, a := range c.Artifacts {
			if a.Rel == rel {
				return a.Content, a.ModTime, true
			}
		}
	}
	return "", time.Time{}, false
}

// seedActiveChanges populates Activity on initial load with all artifacts of
// active (unarchived) changes as v1, ordered newest-first by ModTime, so users
// can immediately read and diff them without waiting for a new edit.
func (s *sessionState) seedActiveChanges(snap *spec.Snapshot) {
	if snap == nil || len(s.activity) > 0 {
		return
	}
	type item struct {
		changeID string
		art      spec.Artifact
	}
	var items []item
	for _, c := range snap.Changes {
		for _, a := range c.Artifacts {
			items = append(items, item{changeID: c.ID, art: a})
		}
	}
	sort.SliceStable(items, func(i, j int) bool {
		if !items[i].art.ModTime.Equal(items[j].art.ModTime) {
			return items[i].art.ModTime.After(items[j].art.ModTime)
		}
		if items[i].changeID != items[j].changeID {
			return items[i].changeID < items[j].changeID
		}
		return items[i].art.Rel < items[j].art.Rel
	})
	if len(items) > maxEvents {
		items = items[:maxEvents]
	}
	s.activity = make([]activityEntry, 0, len(items))
	for _, it := range items {
		ev := spec.Event{
			Time:   it.art.ModTime,
			Kind:   spec.EventEdited,
			Item:   spec.ItemChange,
			ID:     it.changeID,
			Rel:    it.art.Rel,
			Detail: it.art.Rel,
		}
		s.activity = append(s.activity, activityEntry{
			key:    activityFileKey(spec.ItemChange, it.changeID, it.art.Rel),
			event:  ev,
			source: it.art.Path,
			versions: []fileVersion{
				{num: 1, time: it.art.ModTime, content: it.art.Content, detail: "initial"},
			},
		})
	}
}

// recordActivity folds incoming diff events into grouped Activity entries,
// capturing in-memory file versions and re-linking archived change entries.
func (s *sessionState) recordActivity(prev, next *spec.Snapshot, events []spec.Event, anchor *activityRowID) bool {
	baseDir := filepath.Join(s.root, spec.DirName)
	if next != nil && next.Dir != "" {
		baseDir = next.Dir
	} else if prev != nil && prev.Dir != "" {
		baseDir = prev.Dir
	}
	relinked := false
	for _, e := range events {
		if e.Kind == spec.EventArchived && e.Item == spec.ItemArchive {
			name := spec.ArchiveName(e.ID)
			for i := range s.activity {
				ev := &s.activity[i].event
				if ev.Item == spec.ItemChange && ev.ID == name {
					oldKey := s.activity[i].key
					ev.Item = spec.ItemArchive
					ev.ID = e.ID
					s.activity[i].source = activitySourcePath(baseDir, *ev)
					if ev.Rel != "" {
						newKey := activityFileKey(spec.ItemArchive, e.ID, ev.Rel)
						s.activity[i].key = newKey
						if s.expandedActivity == oldKey {
							s.expandedActivity = newKey
						}
						if s.activeActivity.key == oldKey {
							s.activeActivity.key = newKey
						}
						for j := range s.navBack {
							if s.navBack[j].fromActivity && s.navBack[j].activeActivity.key == oldKey {
								s.navBack[j].activeActivity.key = newKey
							}
						}
						for j := range s.navForward {
							if s.navForward[j].fromActivity && s.navForward[j].activeActivity.key == oldKey {
								s.navForward[j].activeActivity.key = newKey
							}
						}
						if anchor != nil && anchor.key == oldKey {
							anchor.key = newKey
						}
					}
					relinked = true
				}
			}
		}
	}

	for _, e := range events {
		if e.Rel != "" && (e.Kind != spec.EventRemoved || e.Item == spec.ItemSpec && e.ID == spec.ConfigID) {
			nextContent, _, hasNext := snapshotFileContent(next, e.Item, e.ID, e.Rel)
			fk := activityFileKey(e.Item, e.ID, e.Rel)
			idx := slices.IndexFunc(s.activity, func(a activityEntry) bool { return a.key == fk })
			if idx < 0 {
				entry := activityEntry{key: fk, event: e, source: activitySourcePath(baseDir, e)}
				prevContent, prevMod, hasPrev := snapshotFileContent(prev, e.Item, e.ID, e.Rel)
				switch {
				case hasPrev && hasNext && prevContent != nextContent:
					t0 := prevMod
					if t0.IsZero() {
						t0 = e.Time
					}
					entry.versions = []fileVersion{
						{num: 1, time: t0, content: prevContent, detail: "before edit"},
						{num: 2, time: e.Time, content: nextContent, detail: e.Detail},
					}
				case hasPrev && !hasNext:
					entry.versions = []fileVersion{{num: 1, time: prevMod, content: prevContent, detail: "before removal"}}
				case hasNext:
					entry.versions = []fileVersion{
						{num: 1, time: e.Time, content: nextContent, detail: e.Detail},
					}
				}
				s.activity = append([]activityEntry{entry}, s.activity...)
			} else {
				entry := s.activity[idx]
				entry.event = e
				entry.source = activitySourcePath(baseDir, e)
				if hasNext {
					n := len(entry.versions)
					if n == 0 {
						entry.versions = append(entry.versions, fileVersion{
							num: 1, time: e.Time, content: nextContent, detail: e.Detail,
						})
					} else if entry.versions[n-1].content != nextContent {
						nextNum := entry.versions[n-1].num + 1
						entry.versions = append(entry.versions, fileVersion{
							num: nextNum, time: e.Time, content: nextContent, detail: e.Detail,
						})
						if len(entry.versions) > maxVersionsPerFile {
							entry.versions = entry.versions[len(entry.versions)-maxVersionsPerFile:]
						}
					} else {
						entry.versions[n-1].time = e.Time
						entry.versions[n-1].detail = e.Detail
					}
				}
				s.activity = slices.Delete(s.activity, idx, idx+1)
				s.activity = append([]activityEntry{entry}, s.activity...)
			}
			continue
		}

		s.activitySeq++
		entry := activityEntry{
			key:   fmt.Sprintf("ev:%d", s.activitySeq),
			event: e,
		}
		s.activity = append([]activityEntry{entry}, s.activity...)
	}

	if len(s.activity) > maxEvents {
		s.activity = s.activity[:maxEvents]
	}
	return relinked
}

// activityRows returns the flattened list of parent rows plus the expanded
// entry's child version rows (newest-first: vN..v1).
func (s *sessionState) activityRows() []activityRow {
	rows := make([]activityRow, 0, len(s.activity)+8)
	for i, entry := range s.activity {
		rows = append(rows, activityRow{entryIdx: i, versionIdx: -1})
		if entry.key == s.expandedActivity && len(entry.versions) > 0 {
			for v := len(entry.versions) - 1; v >= 0; v-- {
				rows = append(rows, activityRow{entryIdx: i, versionIdx: v})
			}
		}
	}
	return rows
}

func (s *sessionState) activityRowAt(i int) (activityRow, bool) {
	rows := s.activityRows()
	if i < 0 || i >= len(rows) {
		return activityRow{}, false
	}
	return rows[i], true
}

func (s *sessionState) activityRowIDAt(i int) activityRowID {
	row, ok := s.activityRowAt(i)
	if !ok {
		return activityRowID{}
	}
	entry := s.activity[row.entryIdx]
	if row.versionIdx < 0 {
		return activityRowID{key: entry.key}
	}
	return activityRowID{key: entry.key, versionNum: entry.versions[row.versionIdx].num}
}

func (s *sessionState) findActivityRow(id activityRowID) int {
	if id.key == "" {
		return -1
	}
	for i, row := range s.activityRows() {
		entry := s.activity[row.entryIdx]
		if entry.key != id.key {
			continue
		}
		if id.versionNum == 0 && row.versionIdx < 0 {
			return i
		}
		if id.versionNum > 0 && row.versionIdx >= 0 && entry.versions[row.versionIdx].num == id.versionNum {
			return i
		}
	}
	return -1
}

// activateActivityRow expands/collapses the selected Activity row, updates the
// active historical version context, and previews the referenced item.
func (m *Model) activateActivityRow(idx int) {
	row, ok := m.activityRowAt(idx)
	if !ok {
		m.fromActivity = false
		m.activeActivity = activityRowID{}
		return
	}
	rowID := m.activityRowIDAt(idx)
	entry := m.activity[row.entryIdx]

	if row.versionIdx < 0 {
		if len(entry.versions) > 0 {
			m.expandedActivity = entry.key
			latest := entry.versions[len(entry.versions)-1]
			m.fromActivity = true
			m.activeActivity = activityRowID{key: entry.key, versionNum: latest.num}
		} else {
			m.expandedActivity = ""
			m.fromActivity = false
			m.activeActivity = activityRowID{}
		}
		if newIdx := m.findActivityRow(rowID); newIdx >= 0 {
			m.cursors[panelActivity] = newIdx
		}
	} else {
		ver := entry.versions[row.versionIdx]
		m.fromActivity = true
		m.activeActivity = activityRowID{key: entry.key, versionNum: ver.num}
	}

	m.peekEvent(entry.event)
	m.clampAll()
}

// currentActivityVersion returns the captured version currently driving the
// main pane when viewing from Activity.
func (m Model) currentActivityVersion() (activityEntry, int, bool) {
	if !m.fromActivity || m.activeActivity.key == "" {
		return activityEntry{}, -1, false
	}
	for _, entry := range m.activity {
		if entry.key != m.activeActivity.key {
			continue
		}
		if len(entry.versions) == 0 {
			return activityEntry{}, -1, false
		}
		for i, v := range entry.versions {
			if v.num == m.activeActivity.versionNum {
				return entry, i, true
			}
		}
		return entry, len(entry.versions) - 1, true
	}
	return activityEntry{}, -1, false
}
