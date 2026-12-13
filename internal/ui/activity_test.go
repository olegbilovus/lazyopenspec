package ui

import (
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/olegbilovus/lazyopenspec/internal/spec"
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
			a.Content += "\n<!-- edited -->\n"
			a.ModTime = a.ModTime.Add(time.Second)
		}
	}
	m = step(t, m, loadedMsg{snap: s1})

	// Focus Activity and select the delta spec's v2 child row (below top, so cursor stays anchored).
	m = step(t, m, key("4"))
	deltaEntryIdx := slices.IndexFunc(m.activity, func(a activityEntry) bool {
		return a.event.ID == "add-csv-export-filters" && a.event.Rel == "specs/data-export/spec.md"
	})
	if deltaEntryIdx < 0 {
		t.Fatalf("missing delta spec entry in %+v", m.activity)
	}
	targetKey := m.activity[deltaEntryIdx].key
	for range 10 {
		id := m.activityRowIDAt(m.cursors[panelActivity])
		if id.key == targetKey && id.versionNum > 0 {
			break
		}
		m = step(t, m, key("j"))
	}
	if id := m.activityRowIDAt(m.cursors[panelActivity]); id.key != targetKey || id.versionNum == 0 {
		t.Fatalf("could not select delta child version row for %q (got %+v)", targetKey, id)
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

	// All pre-archive entries for add-csv-export-filters must now point to ItemArchive.
	foundDelta := false
	foundTasks := false
	for _, a := range m.activity {
		e := a.event
		if spec.ArchiveName(e.ID) != "add-csv-export-filters" {
			continue
		}
		if e.Rel == "specs/data-export/spec.md" {
			foundDelta = true
			if e.Item != spec.ItemArchive || e.ID != "2026-12-13-add-csv-export-filters" {
				t.Errorf("delta entry not relinked: %+v", e)
			}
			if len(a.versions) != 2 {
				t.Errorf("expected 2 preserved versions on relinked delta, got %d", len(a.versions))
			}
		}
		if e.Rel == "tasks.md" {
			foundTasks = true
			if e.Item != spec.ItemArchive || e.ID != "2026-12-13-add-csv-export-filters" {
				t.Errorf("tasks entry not relinked: %+v", e)
			}
		}
	}
	if !foundDelta || !foundTasks {
		t.Fatalf("expected both delta (%v) and tasks (%v) entries", foundDelta, foundTasks)
	}

	// Main pane re-peeked immediately while Activity remained focused.
	if m.focus != panelActivity {
		t.Fatalf("focus = %v, want panelActivity", m.focus)
	}
	if m.lastList != panelArchive || m.target().change.ID != "2026-12-13-add-csv-export-filters" {
		t.Fatalf("after archive peek: lastList=%v target=%q", m.lastList, m.target().change.ID)
	}
	if tab, ok := m.currentTab(m.target()); !ok || tab.key != "specs/data-export/spec.md" {
		t.Errorf("active tab = %q (ok=%v), want specs/data-export/spec.md", tab.key, ok)
	}

	// Pressing enter jumps focus to Archive and clears Activity version view.
	m = step(t, m, key("enter"))
	if m.focus != panelArchive {
		t.Errorf("after enter: focus = %v, want panelArchive", m.focus)
	}
	if m.fromActivity {
		t.Error("expected enter jump to clear fromActivity")
	}
	if m.selected[panelArchive] != "2026-12-13-add-csv-export-filters" {
		t.Errorf("selected archive = %q", m.selected[panelArchive])
	}

	// 3. Reusing the same change name later stays linked to panelChanges without
	// affecting older archived entries.
	s3 := cloneSnapshot(s2)
	s3.Changes = append(s3.Changes, spec.Change{ID: "add-csv-export-filters", Name: "add-csv-export-filters"})
	m = step(t, m, loadedMsg{snap: s3})
	if m.activity[0].event.Item != spec.ItemChange || m.activity[0].event.ID != "add-csv-export-filters" {
		t.Errorf("new change entry = %+v, want ItemChange add-csv-export-filters", m.activity[0].event)
	}
	for _, a := range m.activity[1:] {
		if spec.ArchiveName(a.event.ID) == "add-csv-export-filters" && a.event.Rel == "tasks.md" && (a.event.Item != spec.ItemArchive || a.event.ID != "2026-12-13-add-csv-export-filters") {
			t.Errorf("older tasks entry drifted after name reuse: %+v", a.event)
		}
	}
}

func TestResolveEventFallbacksAndRemovedTarget(t *testing.T) {
	m := fixtureModel(t, 120, 40)

	t.Run("unrelinked ItemChange falls back to newest matching Archive by name", func(t *testing.T) {
		e := spec.Event{Item: spec.ItemChange, ID: "add-user-auth", Rel: "design.md"}
		p, id, rel, ok := m.resolveEvent(e)
		if !ok || p != panelArchive || id != "2026-08-19-add-user-auth" || rel != "design.md" {
			t.Errorf("resolve = (%v, %q, %q, %v), want (panelArchive, 2026-08-19-add-user-auth, design.md, true)", p, id, rel, ok)
		}
	})

	t.Run("missing delta artifact falls back to main spec in Specs", func(t *testing.T) {
		e := spec.Event{Item: spec.ItemChange, ID: "gone-change", Rel: "specs/data-export/spec.md"}
		m2 := m
		m2.activity = []activityEntry{{key: "ev:1", event: e}}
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
		e := spec.Event{Item: spec.ItemArchive, ID: "2026-08-19-add-user-auth", Rel: "specs/data-export/spec.md"}
		p, id, rel, ok := m.resolveEvent(e)
		if !ok || p != panelSpecs || id != "data-export" || rel != "spec.md" {
			t.Errorf("resolve = (%v, %q, %q, %v), want (panelSpecs, data-export, spec.md, true)", p, id, rel, ok)
		}
	})

	t.Run("jump on removed target keeps focus in Activity", func(t *testing.T) {
		e := spec.Event{Item: spec.ItemChange, ID: "completely-deleted", Rel: "tasks.md"}
		m2 := m
		m2.activity = []activityEntry{{key: "ev:1", event: e}}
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

func TestActivityVersionHistoryAccordionAndDiffs(t *testing.T) {
	m := fixtureModel(t, 120, 40)

	// Startup seeds all artifacts of active (unarchived) changes as v1, excluding archives,
	// without marking lastSeen as edited.
	wantSeeded := 0
	for _, c := range m.snap.Changes {
		wantSeeded += len(c.Artifacts)
	}
	if len(m.activity) != wantSeeded {
		t.Fatalf("startup seeded %d entries, want %d active change artifacts", len(m.activity), wantSeeded)
	}
	if !m.lastSeen.IsZero() {
		t.Errorf("expected lastSeen zero after initial seed, got %v", m.lastSeen)
	}
	for _, a := range m.activity {
		if a.event.Item != spec.ItemChange {
			t.Errorf("expected only active ItemChange seeded at startup, got %+v", a.event)
		}
		if len(a.versions) != 1 || a.versions[0].num != 1 {
			t.Errorf("expected seeded v1 on %q, got %+v", a.key, a.versions)
		}
	}

	// Edit existing proposal.md on add-due-dates twice -> seeded v1 + v2 + v3.
	editProposal := func(snap *spec.Snapshot, content string, dt time.Duration) *spec.Snapshot {
		next := cloneSnapshot(snap)
		idx := slices.IndexFunc(next.Changes, func(c spec.Change) bool { return c.ID == "add-due-dates" })
		for i := range next.Changes[idx].Artifacts {
			if next.Changes[idx].Artifacts[i].Rel == "proposal.md" {
				next.Changes[idx].Artifacts[i].Content = content
				next.Changes[idx].Artifacts[i].ModTime = next.Changes[idx].Artifacts[i].ModTime.Add(dt)
			}
		}
		return next
	}

	s1 := editProposal(m.snap, "# Proposal v2\n\nSecond draft line.\n", time.Second)
	m = step(t, m, loadedMsg{snap: s1})
	if len(m.activity) != wantSeeded || len(m.activity[0].versions) != 2 {
		t.Fatalf("after 1st edit: activity=%d versions=%d, want %d entries and top entry with 2 versions", len(m.activity), len(m.activity[0].versions), wantSeeded)
	}

	s2 := editProposal(s1, "# Proposal v3\n\nThird draft line.\n", 2*time.Second)
	m = step(t, m, loadedMsg{snap: s2})
	if len(m.activity) != wantSeeded || len(m.activity[0].versions) != 3 {
		t.Fatalf("after 2nd edit: grouped activity=%d versions=%d, want %d entries and top entry with 3 versions", len(m.activity), len(m.activity[0].versions), wantSeeded)
	}

	// Add a brand-new delta spec for existing capability "data-export" on add-due-dates.
	s3 := cloneSnapshot(s2)
	idx := slices.IndexFunc(s3.Changes, func(c spec.Change) bool { return c.ID == "add-due-dates" })
	s3.Changes[idx].Artifacts = append(s3.Changes[idx].Artifacts, spec.Artifact{
		Kind:    spec.KindDelta,
		Rel:     "specs/data-export/spec.md",
		Path:    "/tmp/specs/data-export/spec.md",
		ModTime: time.Now(),
		Content: "## ADDED Requirements\n\n### Requirement: Due-date column in CSV\nExports SHALL include due dates.\n",
	})
	m = step(t, m, loadedMsg{snap: s3})
	if len(m.activity) != wantSeeded+1 {
		t.Fatalf("expected %d grouped entries, got %d", wantSeeded+1, len(m.activity))
	}
	if m.activity[0].event.Rel != "specs/data-export/spec.md" || len(m.activity[0].versions) != 1 {
		t.Fatalf("newest entry = %+v (versions=%d), want delta spec with 1 version", m.activity[0].event, len(m.activity[0].versions))
	}

	// Focus Activity: top entry (delta spec) auto-expands with its 1 child version.
	m = step(t, m, key("4"))
	if m.expandedActivity != m.activity[0].key {
		t.Fatalf("expected top entry expanded, got %q", m.expandedActivity)
	}
	// Rows: (wantSeeded+1) parent rows + 1 expanded child row.
	if got := len(m.activityRows()); got != wantSeeded+2 {
		t.Fatalf("rows = %d, want %d", got, wantSeeded+2)
	}

	// Press 'd' on v1 of delta spec -> projects delta onto openspec/specs/data-export/spec.md
	// with zero false deletions of untouched requirements!
	m = step(t, m, key("d"))
	vpText := ansi.Strip(m.vp.View())
	if !strings.Contains(vpText, "[vs specs/data-export/spec.md]") {
		t.Errorf("expected delta v1 diff against main spec, got:\n%s", vpText)
	}
	if !strings.Contains(vpText, "-0") {
		t.Errorf("expected ADDED-only delta diff to have -0 deletions (untouched requirements preserved), got:\n%s", vpText)
	}
	if !strings.Contains(vpText, "Due-date column in CSV") {
		t.Errorf("expected added requirement in projected diff, got:\n%s", vpText)
	}
	// Verify full rendered frame still fits terminal size.
	for i, l := range strings.Split(m.View().Content, "\n") {
		if w := ansi.StringWidth(l); w > 120 {
			t.Fatalf("line %d width = %d > 120", i, w)
		}
	}

	// Navigate down to proposal.md parent (step past delta v1 onto proposal parent).
	m = step(t, m, key("j")) // delta v1
	m = step(t, m, key("j")) // proposal parent -> collapses delta, expands proposal (v3, v2, v1)
	if m.expandedActivity != m.activity[1].key {
		t.Fatalf("expected proposal entry expanded, got %q", m.expandedActivity)
	}
	// Rows now: [delta parent, proposal parent, proposal v3, proposal v2, proposal v1] -> 5 rows, cursor on index 1.
	if m.cursors[panelActivity] != 1 {
		t.Fatalf("cursor = %d, want 1 (proposal parent)", m.cursors[panelActivity])
	}
	// Diff mode is still ON -> proposal parent shows latest (v3) diffed against v2!
	vpText = ansi.Strip(m.vp.View())
	if !strings.Contains(vpText, "[v2 → v3]") || !strings.Contains(vpText, "Second draft") || !strings.Contains(vpText, "Third draft") {
		t.Errorf("expected v2 -> v3 diff on proposal parent, got:\n%s", vpText)
	}

	// Step down into v3, then v2!
	m = step(t, m, key("j")) // v3
	m = step(t, m, key("j")) // v2
	vpText = ansi.Strip(m.vp.View())
	if !strings.Contains(vpText, "[v1 → v2]") {
		t.Errorf("expected v1 -> v2 diff on v2 child row, got:\n%s", vpText)
	}

	// Toggle diff OFF -> renders v2 markdown content (not v3)!
	m = step(t, m, key("d"))
	vpText = ansi.Strip(m.vp.View())
	if !strings.Contains(vpText, "Second draft line") || strings.Contains(vpText, "Third draft line") {
		t.Errorf("expected v2 markdown content, got:\n%s", vpText)
	}
	if !strings.Contains(ansi.Strip(m.View().Content), "[v2 of 3]") {
		t.Errorf("expected [v2 of 3] badge in tab bar")
	}

	// Anchoring: when a new unrelated change arrives while cursor is on v2, cursor stays on v2!
	s4 := cloneSnapshot(s3)
	s4.Changes = append(s4.Changes, spec.Change{ID: "zzz-other", Name: "zzz-other"})
	m = step(t, m, loadedMsg{snap: s4})
	if cur := m.activityRowIDAt(m.cursors[panelActivity]); cur.versionNum != 2 {
		t.Errorf("after new event, cursor drifted from v2 to %+v", cur)
	}

	// Switching to Specs panel clears Activity version context so 'd' uses git diff.
	m = step(t, m, key("2"))
	if m.fromActivity {
		t.Error("switching to Specs panel should clear fromActivity")
	}

	// Clicking Activity parent row expands it and activates latest version.
	g := m.geometry()
	actRect := g.panels[panelActivity]
	m = step(t, m, tea.MouseClickMsg{X: actRect.x + 2, Y: actRect.y + 1, Button: tea.MouseLeft})
	if m.focus != panelActivity {
		t.Errorf("click on Activity did not focus panelActivity")
	}

	// Clearing Activity with 'c' clears entries, expanded state, and versions.
	m = step(t, m, key("c"))
	if len(m.activity) != 0 || m.expandedActivity != "" || m.fromActivity {
		t.Errorf("after clear: entries=%d expanded=%q fromActivity=%v", len(m.activity), m.expandedActivity, m.fromActivity)
	}
}
