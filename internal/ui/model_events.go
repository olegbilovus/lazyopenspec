package ui

import (
	"strings"

	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

func deltaCapability(rel string) (string, bool) {
	inner, ok := strings.CutPrefix(rel, "specs/")
	if !ok {
		return "", false
	}
	capID, ok := strings.CutSuffix(inner, "/spec.md")
	if !ok || capID == "" {
		return "", false
	}
	return capID, true
}

func changeHasArtifact(c spec.Change, rel string) bool {
	for _, a := range c.Artifacts {
		if a.Rel == rel {
			return true
		}
	}
	return false
}

// resolveEvent maps an activity event to a currently viewable panel, item ID,
// and tab key, falling back from archived/removed active changes to Archive
// and (for delta specs) to Specs.
func (m Model) resolveEvent(e spec.Event) (panelID, string, string, bool) {
	if m.snap == nil {
		return 0, "", "", false
	}
	raw := m.unfilteredView()
	resolveArchiveOrSpec := func(c spec.Change, wantRel string) (panelID, string, string, bool) {
		if wantRel != "" {
			if capID, isDelta := deltaCapability(wantRel); isDelta && !changeHasArtifact(c, wantRel) {
				capID = m.viewID(itemOrigin{m.id, capID, panelSpecs})
				if raw.indexOf(panelSpecs, capID) >= 0 {
					return panelSpecs, capID, "spec.md", true
				}
			}
		}
		return panelArchive, c.ID, wantRel, true
	}

	switch e.Item {
	case spec.ItemChange:
		if id := m.viewID(itemOrigin{m.id, e.ID, panelChanges}); raw.indexOf(panelChanges, id) >= 0 {
			return panelChanges, id, e.Rel, true
		}
		for _, c := range m.snap.Archive {
			if c.Name == e.ID {
				return resolveArchiveOrSpec(c, e.Rel)
			}
		}
		if capID, isDelta := deltaCapability(e.Rel); isDelta {
			if id := m.viewID(itemOrigin{m.id, capID, panelSpecs}); raw.indexOf(panelSpecs, id) >= 0 {
				return panelSpecs, id, "spec.md", true
			}
		}
	case spec.ItemArchive:
		if i := raw.indexOf(panelArchive, e.ID); i >= 0 {
			return resolveArchiveOrSpec(raw.archiveAt(i), e.Rel)
		}
		if capID, isDelta := deltaCapability(e.Rel); isDelta {
			if id := m.viewID(itemOrigin{m.id, capID, panelSpecs}); raw.indexOf(panelSpecs, id) >= 0 {
				return panelSpecs, id, "spec.md", true
			}
		}
	case spec.ItemSpec:
		if id := m.viewID(itemOrigin{m.id, e.ID, panelSpecs}); raw.indexOf(panelSpecs, id) >= 0 {
			return panelSpecs, id, e.Rel, true
		}
	}
	return 0, "", "", false
}

// peekEvent shows an activity item in the main pane without moving focus.
// It reports whether the event resolved to an existing item.
func (m *Model) peekEvent(e spec.Event) bool {
	p, id, rel, ok := m.resolveEvent(e)
	if !ok {
		return false
	}
	if m.indexOf(p, id) < 0 {
		m.filterReveal[p] = id
		m.filterCache[p] = filterIndexCache{}
	}
	i := m.indexOf(p, id)
	if i < 0 {
		return false
	}
	m.cursors[p] = i
	m.selected[p] = id
	m.lastList = p
	if rel != "" {
		m.tabs[targetKey(p, id)] = rel
	}
	m.clampAll()
	return true
}

// jumpTo focuses the list containing an event's item.
func (m *Model) jumpTo(e spec.Event) {
	if m.peekEvent(e) {
		m.fromActivity = false
		m.activeActivity = activityRowID{}
		m.focus = m.lastList
	}
}
