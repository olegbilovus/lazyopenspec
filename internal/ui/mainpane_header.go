package ui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

// headerHit is a clickable display-column range relative to the inner pane.
type headerHit struct {
	x0, x1        int
	tabKey        string // direct tab key to select
	cycleSpec     bool   // true for '✓ specs' chip: open first or cycle next delta tab
	cycleDiffBase bool   // true for right-aligned '[diff: ...]' badge in diff mode
}

func (m Model) compactDetailMetadata(t target, w int) (string, []headerHit) {
	if !t.ok {
		return "", nil
	}
	conflict, hits := m.conflictChip(t.key(), w)
	line := " " + conflict
	if ps := m.problemsFor(t); len(ps) > 0 {
		chip := m.problemChip(ps)
		x0 := lipgloss.Width(line)
		if x0 < w {
			hits = append(hits, headerHit{x0: x0, x1: min(x0+lipgloss.Width(chip), w), tabKey: problemsTabKey})
			line += chip
		}
	}
	return line, hits
}

func changeHasTab(c spec.Change, rel string) bool {
	if rel == "" {
		return false
	}
	if c.MetaFile != nil && c.MetaFile.Name == rel {
		return true
	}
	for _, a := range c.Artifacts {
		if a.Rel == rel {
			return true
		}
	}
	return false
}

func (m Model) changeHeaderRow3(c spec.Change, w int) (string, []headerHit) {
	th := m.theme
	type chipDef struct {
		label     string
		state     spec.ArtifactState
		clickable bool
		tabKey    string
		cycleSpec bool
	}
	var defs []chipDef
	if len(c.ArtifactStatuses) > 0 {
		defs = make([]chipDef, 0, len(c.ArtifactStatuses))
		for _, st := range c.ArtifactStatuses {
			d := chipDef{label: st.ID, state: st.State}
			if st.State == spec.StateDone {
				switch {
				case st.ID == "specs" && c.Has(spec.KindDelta):
					d.clickable = true
					d.cycleSpec = true
				case changeHasTab(c, st.FirstMatch):
					d.clickable = true
					d.tabKey = st.FirstMatch
				}
			}
			defs = append(defs, d)
		}
	} else {
		for _, fb := range []struct {
			label     string
			ok        bool
			tabKey    string
			cycleSpec bool
		}{
			{"proposal", c.Has(spec.KindProposal), "proposal.md", false},
			{"design", c.Has(spec.KindDesign), "design.md", false},
			{"specs", c.Has(spec.KindDelta), "", true},
			{"tasks", c.Has(spec.KindTasks), "tasks.md", false},
		} {
			st := spec.StateBlocked
			if fb.ok {
				st = spec.StateDone
			} else if fb.label == "proposal" || c.Has(spec.KindProposal) {
				st = spec.StateReady
			}
			defs = append(defs, chipDef{
				label:     fb.label,
				state:     st,
				clickable: fb.ok,
				tabKey:    fb.tabKey,
				cycleSpec: fb.cycleSpec,
			})
		}
	}
	renderChip := func(d chipDef) string {
		switch d.state {
		case spec.StateDone:
			return th.addSt.Render("✓ " + d.label)
		case spec.StateReady:
			return th.modSt.Render("○ " + d.label)
		default:
			return th.subtle.Render("◌ " + d.label)
		}
	}

	prefix, hits := m.conflictChip(targetKey(panelChanges, c.ID), w)
	var parts []string
	col := 1 + lipgloss.Width(prefix)
	for i, d := range defs {
		rendered := renderChip(d)
		pw := lipgloss.Width(rendered)
		if d.clickable && col < w {
			hits = append(hits, headerHit{
				x0:        col,
				x1:        min(col+pw, w),
				tabKey:    d.tabKey,
				cycleSpec: d.cycleSpec,
			})
		}
		parts = append(parts, rendered)
		col += pw
		if i < len(defs)-1 {
			col += 2 // "  " separator
		}
	}
	if c.Tasks.Total > 0 {
		parts = append(parts, m.progressBar(c.Tasks, 12)+" "+m.taskCount(c.Tasks))
	}
	if d := c.Deltas; d.Total() > 0 {
		parts = append(parts, m.deltaSummary(d))
	}
	if ps := m.problemsFor(target{panel: panelChanges, change: c, ok: !c.Archived}); len(ps) > 0 {
		chip := m.problemChip(ps)
		for _, p := range parts[len(defs):] {
			col += 2 + lipgloss.Width(p)
		}
		col += 2
		if col < w {
			hits = append(hits, headerHit{x0: col, x1: min(col+lipgloss.Width(chip), w), tabKey: problemsTabKey})
		}
		parts = append(parts, chip)
	}
	return " " + prefix + strings.Join(parts, "  "), hits
}

func (m Model) changeHeader(c spec.Change, w int) []string {
	th := m.theme
	right := ""
	if c.Archived {
		right = "archived " + c.ArchivedOn
	} else {
		right = "edited " + m.ageLabel(c.ModTime)
	}
	schemaLabel := c.EffectiveSchema
	if schemaLabel == "" {
		schemaLabel = c.Schema
	}
	if schemaLabel != "" {
		right = schemaLabel + "  " + right
	}
	left1 := " " + th.bold.Render(c.Name)
	if c.Breaking {
		left1 += "  " + th.errBold.Render("BREAKING")
	}
	if c.Title != "" && !strings.EqualFold(c.Title, c.Name) && !strings.EqualFold(c.Title, "Proposal") {
		left1 += th.muted.Render(" · " + c.Title)
	}
	line1 := spread(left1, th.muted.Render(right)+" ", w)

	summary := c.Summary
	switch {
	case summary != "":
	case c.Meta.Goal != "":
		summary = c.Meta.Goal
	case c.Has(spec.KindProposal):
		summary = "(proposal is empty so far)"
	default:
		summary = "(no proposal yet)"
	}
	line2 := " " + th.mutedItalic.Render(summary)
	originAvail := w - 1
	if summary != "" {
		originAvail -= ansi.StringWidth(summary) + 2
	}
	if origin := m.originLabel(c.ID, originAvail); origin != "" {
		line2 = " " + th.muted.Render(origin+"  ") + th.mutedItalic.Render(summary)
	}
	if meta := changeHeaderMeta(c.Meta, w, th); meta != "" {
		line2 = spread(line2, meta+" ", w)
	}
	line3, _ := m.changeHeaderRow3(c, w)
	return []string{line1, line2, line3}
}

func changeHeaderMeta(meta spec.ChangeMeta, w int, th theme) string {
	var parts []string
	if len(meta.AffectedAreas) > 0 {
		parts = append(parts, "areas: "+strings.Join(meta.AffectedAreas, ", "))
	}
	if meta.Initiative != nil {
		id := meta.Initiative.ID
		switch {
		case meta.Initiative.Store != "" && id != "":
			id = meta.Initiative.Store + "/" + id
		case meta.Initiative.Store != "":
			id = meta.Initiative.Store
		}
		if id != "" {
			parts = append(parts, "initiative: "+id)
		}
	}
	if len(parts) == 0 {
		return ""
	}
	const minSummaryCols = 16
	full := strings.Join(parts, "  ")
	if ansi.StringWidth(full)+minSummaryCols+3 <= w {
		return th.muted.Render(full)
	}
	if len(parts) > 1 && ansi.StringWidth(parts[0])+minSummaryCols+3 <= w {
		return th.muted.Render(parts[0])
	}
	return ""
}

func (m Model) specHeaderRow3(s spec.Spec, w int) (string, []headerHit) {
	th := m.theme
	if s.ID == spec.ConfigID {
		return "", nil
	}
	stats := fmt.Sprintf("%d requirements  %d scenarios", s.Requirements, s.Scenarios)
	prefix, hits := m.conflictChip(targetKey(panelSpecs, s.ID), w)
	line3 := " " + prefix + th.muted.Render(stats)
	if hs := m.specHistory(s.ID); len(hs) > 0 {
		chip := th.renSt.Render(fmt.Sprintf("History %d", len(hs)))
		col := lipgloss.Width(line3) + 2
		if col < w {
			hits = append(hits, headerHit{x0: col, x1: min(col+lipgloss.Width(chip), w), tabKey: historyTabKey})
		}
		line3 += "  " + chip
	}
	if pending := m.pendingDeltas(s.ID); len(pending) > 0 {
		prefix := "  " + th.modSt.Render("Δ pending: ")
		col := lipgloss.Width(line3) + lipgloss.Width(prefix)
		var sb strings.Builder
		sb.WriteString(line3)
		sb.WriteString(prefix)
		for i, p := range pending {
			if i > 0 {
				sep := th.modSt.Render(", ")
				sb.WriteString(sep)
				col += lipgloss.Width(sep)
			}
			id := strings.TrimPrefix(p.label, "Δ ")
			rendered := th.modSt.Render(id)
			pw := lipgloss.Width(rendered)
			if col < w {
				hits = append(hits, headerHit{
					x0:     col,
					x1:     min(col+pw, w),
					tabKey: p.key,
				})
			}
			sb.WriteString(rendered)
			col += pw
		}
		line3 = sb.String()
	}
	if ps := m.problemsFor(target{panel: panelSpecs, spec: s, ok: true}); len(ps) > 0 {
		chip := m.problemChip(ps)
		col := lipgloss.Width(line3) + 2
		if col < w {
			hits = append(hits, headerHit{x0: col, x1: min(col+lipgloss.Width(chip), w), tabKey: problemsTabKey})
		}
		line3 += "  " + chip
	}
	return line3, hits
}

func (m Model) specHeader(s spec.Spec, w int) []string {
	th := m.theme
	if s.ID == spec.ConfigID {
		return []string{spread(" "+th.bold.Render(s.Title), th.muted.Render("edited "+m.ageLabel(s.ModTime))+" ", w)}
	}
	title := s.Title
	if title == "" {
		title = m.nativeID(s.ID)
	}
	line1 := spread(" "+th.bold.Render(title), th.muted.Render("edited "+m.ageLabel(s.ModTime))+" ", w)
	purpose := s.Purpose
	if purpose == "" {
		purpose = "(no purpose)"
	}
	line2 := " " + th.mutedItalic.Render(purpose)
	originAvail := w - 1
	if purpose != "" {
		originAvail -= ansi.StringWidth(purpose) + 2
	}
	if origin := m.originLabel(s.ID, originAvail); origin != "" {
		line2 = " " + th.muted.Render(origin+"  ") + th.mutedItalic.Render(purpose)
	}
	line3, _ := m.specHeaderRow3(s, w)
	return []string{line1, line2, line3}
}

func (m Model) tabBarLayout(t target, w int) (string, []headerHit) {
	th := m.theme
	tabs := m.tabsFor(t)
	cur, _ := m.currentTab(t)
	var parts []string
	active := 0
	for i, tb := range tabs {
		// Style each piece separately: underlined styles re-wrap every rune
		// and would mangle an already-styled substring.
		st := th.tabInactive
		if tb.key == cur.key {
			st = th.tabActive
			active = i
		}
		part := st.Render(tb.label)
		if m.renderBefore(tb.mod.Add(freshWindow)) {
			part = th.freshSt.Render("● ") + part
		}
		if mark := m.gitMark(tb.path); mark != "" {
			part += " " + mark
		}
		parts = append(parts, part)
	}
	right := ""
	clickableDiffBadge := false
	if entry, verIdx, ok := m.currentActivityVersion(); ok {
		ver := entry.versions[verIdx]
		if m.diffMode {
			_, _, badge, _ := m.activityDiffTexts(entry, verIdx)
			right = th.modSt.Render("[diff: "+badge+"]") + " "
			clickableDiffBadge = true
		} else {
			label := fmt.Sprintf("[v%d of %d]", ver.num, len(entry.versions))
			if verIdx == len(entry.versions)-1 {
				label = fmt.Sprintf("[v%d of %d · latest]", ver.num, len(entry.versions))
			}
			right = th.renSt.Render(label) + " "
		}
	} else if m.diffMode {
		if bases := m.availableDiffBases(t, cur); len(bases) > 0 {
			eff := m.effectiveDiffBase(t, cur)
			switch eff {
			case diffBaseSpec:
				capID, _ := m.deltaTargetCapability(t, cur)
				right = th.modSt.Render("[diff: vs specs/"+capID+"/spec.md]") + " "
				if w > 0 && lipgloss.Width(right) > w/2 {
					right = th.modSt.Render("[diff: vs main spec]") + " "
				}
			case diffBaseBranch:
				label := "base"
				if owner := m.fileSession(cur.path); owner != nil {
					if prev, ok := owner.branchBaselines[cur.path]; ok && prev.base.Label != "" {
						label = prev.base.Label
					}
				}
				right = th.modSt.Render("[diff: vs "+label+"]") + " "
			default:
				right = th.modSt.Render("[diff vs HEAD]") + " "
			}
			clickableDiffBadge = len(bases) > 1
		}
	}
	rightW := lipgloss.Width(right)
	maxW := max(w-rightW-1, 0)
	left, lo, hi := m.tabWindowRange(parts, active, maxW)

	var hits []headerHit
	if len(parts) > 0 && maxW > 0 {
		col := 1 // leading space
		if lo > 0 {
			hits = append(hits, headerHit{x0: 0, x1: min(col+2, maxW), tabKey: tabs[lo-1].key})
			col += 2 // "‹ "
		}
		for i := lo; i < hi; i++ {
			pw := lipgloss.Width(parts[i])
			if col < maxW {
				hits = append(hits, headerHit{
					x0:     col,
					x1:     min(col+pw, maxW),
					tabKey: tabs[i].key,
				})
			}
			col += pw
			if i < hi-1 {
				col += 3 // " │ "
			}
		}
		if hi < len(parts) && col < maxW {
			hits = append(hits, headerHit{x0: col, x1: min(col+2, maxW), tabKey: tabs[hi].key})
		}
	}
	if clickableDiffBadge && rightW > 1 {
		x0 := max(w-rightW, 0)
		x1 := max(w-1, x0)
		if x1 > x0 {
			hits = append(hits, headerHit{x0: x0, x1: x1, cycleDiffBase: true})
		}
	}
	return spread(left, right, w), hits
}

func (m Model) tabBar(t target, w int) string {
	rendered, _ := m.tabBarLayout(t, w)
	return rendered
}

// tabWindow joins as many tabs as fit in w cells, always including the active
// one, and marks tabs hidden off either edge with an arrow.
func (m Model) tabWindow(parts []string, active, w int) string {
	s, _, _ := m.tabWindowRange(parts, active, w)
	return s
}

func (m Model) tabWindowRange(parts []string, active, w int) (string, int, int) {
	sep := m.theme.subtle.Render(" │ ")
	join := func(lo, hi int) string {
		s := " "
		if lo > 0 {
			s += m.theme.muted.Render("‹ ")
		}
		s += strings.Join(parts[lo:hi], sep)
		if hi < len(parts) {
			s += m.theme.muted.Render(" ›")
		}
		return s
	}
	if len(parts) == 0 {
		return " ", 0, 0
	}
	lo, hi := active, active+1
	for grew := true; grew; {
		grew = false
		if hi < len(parts) && lipgloss.Width(join(lo, hi+1)) <= w {
			hi, grew = hi+1, true
		}
		if lo > 0 && lipgloss.Width(join(lo-1, hi)) <= w {
			lo, grew = lo-1, true
		}
	}
	return join(lo, hi), lo, hi
}

// selectSpecDeltaTab opens the first delta spec tab on t, or cycles to the next
// delta spec tab when already viewing one.
func (m *Model) selectSpecDeltaTab(t target) bool {
	if !t.ok || t.panel == panelSpecs {
		return false
	}
	var deltas []tab
	for _, tb := range m.tabsFor(t) {
		if _, isDelta := deltaCapability(tb.key); isDelta {
			deltas = append(deltas, tb)
		}
	}
	if len(deltas) == 0 {
		return false
	}
	cur, _ := m.currentTab(t)
	next := deltas[0].key
	for i, d := range deltas {
		if d.key == cur.key {
			next = deltas[(i+1)%len(deltas)].key
			break
		}
	}
	m.tabs[t.key()] = next
	return true
}

func (m *Model) clickMainHeader(layout detailLayout, y, relX int) bool {
	t := m.target()
	if !t.ok || relX < 0 {
		return false
	}
	w := layout.viewport.w
	if w <= 0 || relX >= w {
		return false
	}
	var hits []headerHit
	switch y {
	case layout.metadataRow:
		if layout.compact {
			_, hits = m.compactDetailMetadata(t, w)
		} else if t.panel == panelSpecs {
			_, hits = m.specHeaderRow3(t.spec, w)
		} else {
			_, hits = m.changeHeaderRow3(t.change, w)
		}
	case layout.tabRow:
		_, hits = m.tabBarLayout(t, w)
	default:
		return false
	}
	for _, h := range hits {
		if relX < h.x0 || relX >= h.x1 {
			continue
		}
		if h.cycleDiffBase {
			if _, _, ok := m.currentActivityVersion(); ok {
				m.diffTotal = !m.diffTotal
			} else {
				m.cycleDiffBase()
			}
			return true
		}
		m.fromActivity = false
		m.activeActivity = activityRowID{}
		switch {
		case h.tabKey != "":
			m.tabs[t.key()] = h.tabKey
		case h.cycleSpec:
			m.selectSpecDeltaTab(t)
		}
		return true
	}
	return false
}

func (m Model) gitMark(path string) string {
	code, ok := m.fileSession(path).git.Dirty[path]
	if !ok {
		return ""
	}
	switch strings.TrimSpace(code) {
	case "??", "A":
		return m.theme.addSt.Render("+")
	case "D":
		return m.theme.remSt.Render("-")
	default:
		return m.theme.modSt.Render("M")
	}
}

func (m Model) progressBar(ts spec.TaskStats, width int) string {
	if ts.Total == 0 || width <= 0 {
		return m.theme.subtle.Render(strings.Repeat("▱", max(width, 0)))
	}
	filled := ts.Done * width / ts.Total
	st := m.theme.title
	if ts.Complete() {
		st = m.theme.addSt
	}
	return st.Render(strings.Repeat("▰", filled)) + m.theme.subtle.Render(strings.Repeat("▱", width-filled))
}

func (m Model) taskCount(ts spec.TaskStats) string {
	s := fmt.Sprintf("%d/%d", ts.Done, ts.Total)
	if ts.Complete() {
		return m.theme.addSt.Render(s)
	}
	return m.theme.muted.Render(s)
}

func (m Model) deltaSummary(d spec.DeltaStats) string {
	th := m.theme
	var parts []string
	if d.Added > 0 {
		parts = append(parts, th.addSt.Render(fmt.Sprintf("+%d", d.Added)))
	}
	if d.Modified > 0 {
		parts = append(parts, th.modSt.Render(fmt.Sprintf("~%d", d.Modified)))
	}
	if d.Removed > 0 {
		parts = append(parts, th.remSt.Render(fmt.Sprintf("-%d", d.Removed)))
	}
	if d.Renamed > 0 {
		parts = append(parts, th.renSt.Render(fmt.Sprintf("→%d", d.Renamed)))
	}
	return th.muted.Render("Δ ") + strings.Join(parts, " ")
}
