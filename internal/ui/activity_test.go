package ui

import (
	"slices"
	"testing"
	"time"

	"src.rest/cat/lazyopenspec/internal/spec"
)

func cloneSnapshot(s *spec.Snapshot) *spec.Snapshot {
	cp := *s
	cp.Changes = append([]spec.Change(nil), s.Changes...)
	for i := range cp.Changes {
		cp.Changes[i].Artifacts = append([]spec.Artifact(nil), cp.Changes[i].Artifacts...)
	}
	cp.Archive = append([]spec.Change(nil), s.Archive...)
	for i := range cp.Archive {
		cp.Archive[i].Artifacts = append([]spec.Artifact(nil), cp.Archive[i].Artifacts...)
	}
	cp.Specs = append([]spec.Spec(nil), s.Specs...)
	return &cp
}

func TestArchivedChangeRelinksPriorActivityEvents(t *testing.T) {
	m := fixtureModel(t, 120, 40)

	// 1. Edit tasks.md and specs/data-export/spec.md on active change add-csv-export-filters.
	s1 := cloneSnapshot(m.snap)
	idx := slices.IndexFunc(s1.Changes, func(c spec.Change) bool { return c.ID == "add-csv-export-filters" })
	if idx < 0 {
		t.Fatal("fixture missing add-csv-export-filters")
	}
	for i := range s1.Changes[idx].Artifacts {
		a := &s1.Changes[idx].Artifacts[i]
		if a.Rel == "tasks.md" || a.Rel == "specs/data-export/spec.md" {
			a.ModTime = a.ModTime.Add(time.Second)
		}
	}
	m = step(t, m, loadedMsg{snap: s1})

	// Focus Activity and select the delta spec event.
	m = step(t, m, key("4"))
	deltaIdx := slices.IndexFunc(m.events, func(e spec.Event) bool {
		return e.ID == "add-csv-export-filters" && e.Rel == "specs/data-export/spec.md"
	})
	if deltaIdx < 0 {
		t.Fatalf("missing delta spec event in %+v", m.events)
	}
	for range deltaIdx {
		m = step(t, m, key("j"))
	}
	if m.lastList != panelChanges || m.target().change.ID != "add-csv-export-filters" {
		t.Fatalf("before archive: lastList=%v target=%+v", m.lastList, m.target())
	}

	// 2. Archive add-csv-export-filters -> 2026-12-13-add-csv-export-filters.
	s2 := cloneSnapshot(s1)
	archived := s2.Changes[idx]
	archived.ID = "2026-12-13-add-csv-export-filters"
	archived.Name = "add-csv-export-filters"
	archived.Archived = true
	archived.ArchivedOn = "2026-12-13"
	s2.Changes = slices.Delete(s2.Changes, idx, idx+1)
	s2.Archive = append([]spec.Change{archived}, s2.Archive...)

	m = step(t, m, loadedMsg{snap: s2})

	// All pre-archive events for add-csv-export-filters must now point to ItemArchive.
	foundDelta := false
	foundTasks := false
	for _, e := range m.events {
		if e.Rel == "specs/data-export/spec.md" {
			foundDelta = true
			if e.Item != spec.ItemArchive || e.ID != "2026-12-13-add-csv-export-filters" {
				t.Errorf("delta event not relinked: %+v", e)
			}
		}
		if e.Rel == "tasks.md" {
			foundTasks = true
			if e.Item != spec.ItemArchive || e.ID != "2026-12-13-add-csv-export-filters" {
				t.Errorf("tasks event not relinked: %+v", e)
			}
		}
	}
	if !foundDelta || !foundTasks {
		t.Fatalf("expected both delta (%v) and tasks (%v) events", foundDelta, foundTasks)
	}

	// Main pane re-peeked immediately while Activity remained focused on the delta event.
	if m.focus != panelActivity {
		t.Fatalf("focus = %v, want panelActivity", m.focus)
	}
	if m.lastList != panelArchive || m.target().change.ID != "2026-12-13-add-csv-export-filters" {
		t.Fatalf("after archive peek: lastList=%v target=%q", m.lastList, m.target().change.ID)
	}
	if tab, ok := m.currentTab(m.target()); !ok || tab.key != "specs/data-export/spec.md" {
		t.Errorf("active tab = %q (ok=%v), want specs/data-export/spec.md", tab.key, ok)
	}

	// Pressing enter jumps focus to Archive with the archived change and exact tab.
	m = step(t, m, key("enter"))
	if m.focus != panelArchive {
		t.Errorf("after enter: focus = %v, want panelArchive", m.focus)
	}
	if m.selected[panelArchive] != "2026-12-13-add-csv-export-filters" {
		t.Errorf("selected archive = %q", m.selected[panelArchive])
	}

	// 3. Reusing the same change name later stays linked to panelChanges without
	// affecting older archived events.
	s3 := cloneSnapshot(s2)
	s3.Changes = append(s3.Changes, spec.Change{ID: "add-csv-export-filters", Name: "add-csv-export-filters"})
	m = step(t, m, loadedMsg{snap: s3})
	if m.events[0].Item != spec.ItemChange || m.events[0].ID != "add-csv-export-filters" {
		t.Errorf("new change event = %+v, want ItemChange add-csv-export-filters", m.events[0])
	}
	for _, e := range m.events[1:] {
		if e.Rel == "tasks.md" && (e.Item != spec.ItemArchive || e.ID != "2026-12-13-add-csv-export-filters") {
			t.Errorf("older tasks event drifted after name reuse: %+v", e)
		}
	}
}

func TestResolveEventFallbacksAndRemovedTarget(t *testing.T) {
	m := fixtureModel(t, 120, 40)

	t.Run("unrelinked ItemChange falls back to newest matching Archive by name", func(t *testing.T) {
		// Fixture has archived 2026-08-19-add-user-auth (Name: add-user-auth).
		e := spec.Event{Item: spec.ItemChange, ID: "add-user-auth", Rel: "design.md"}
		p, id, rel, ok := m.resolveEvent(e)
		if !ok || p != panelArchive || id != "2026-08-19-add-user-auth" || rel != "design.md" {
			t.Errorf("resolve = (%v, %q, %q, %v), want (panelArchive, 2026-08-19-add-user-auth, design.md, true)", p, id, rel, ok)
		}
	})

	t.Run("missing delta artifact falls back to main spec in Specs", func(t *testing.T) {
		// Change does not exist in Changes or Archive, but data-export exists in Specs.
		e := spec.Event{Item: spec.ItemChange, ID: "gone-change", Rel: "specs/data-export/spec.md"}
		m2 := m
		m2.events = []spec.Event{e}
		m2 = step(t, m2, key("4"))
		if m2.lastList != panelSpecs || m2.target().spec.ID != "data-export" {
			t.Fatalf("peek fallback: lastList=%v spec=%q", m2.lastList, m2.target().spec.ID)
		}
		m2 = step(t, m2, key("enter"))
		if m2.focus != panelSpecs {
			t.Errorf("jump fallback: focus=%v, want panelSpecs", m2.focus)
		}
	})

	t.Run("archived change missing delta artifact falls back to Specs", func(t *testing.T) {
		// 2026-08-19-add-user-auth exists in Archive, but has no specs/data-export/spec.md.
		e := spec.Event{Item: spec.ItemArchive, ID: "2026-08-19-add-user-auth", Rel: "specs/data-export/spec.md"}
		p, id, rel, ok := m.resolveEvent(e)
		if !ok || p != panelSpecs || id != "data-export" || rel != "spec.md" {
			t.Errorf("resolve = (%v, %q, %q, %v), want (panelSpecs, data-export, spec.md, true)", p, id, rel, ok)
		}
	})

	t.Run("jump on removed target keeps focus in Activity", func(t *testing.T) {
		e := spec.Event{Item: spec.ItemChange, ID: "completely-deleted", Rel: "tasks.md"}
		m2 := m
		m2.events = []spec.Event{e}
		m2 = step(t, m2, key("4"))
		if m2.focus != panelActivity {
			t.Fatalf("focus = %v, want panelActivity", m2.focus)
		}
		m2 = step(t, m2, key("enter"))
		if m2.focus != panelActivity {
			t.Errorf("enter on missing target moved focus to %v, want panelActivity", m2.focus)
		}
	})
}
