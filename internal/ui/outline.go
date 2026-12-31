package ui

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

type outlineMode int

const (
	outlineNone outlineMode = iota
	outlineMainSpec
	outlineDeltaSpec
	outlineMarkdown
	outlineTasks
)

type outlineOptions struct {
	mode             outlineMode
	defaultCollapsed bool
	activePath       string
	problems         []spec.Problem
	conflicts        []spec.Conflict
}

type outlineBadge struct {
	hasError    bool
	hasWarning  bool
	hasConflict bool
}

type tocSuffixPart struct {
	text  string
	style lipgloss.Style
}

type tocRowSpec struct {
	text      string
	baseStyle lipgloss.Style
	suffix    []tocSuffixPart
	isDivider bool
}

type tocItem struct {
	entry       spec.OutlineEntry
	row, target int
	identity    string
}

func isMarkdownTab(name string) bool {
	return strings.HasSuffix(strings.ToLower(name), ".md")
}

func (m Model) mainOutlineOptions(t target, tb tab) (outlineOptions, bool) {
	if !t.ok || tb.yaml || tb.problems || tb.history || tb.deletion {
		return outlineOptions{}, false
	}
	if t.panel == panelSpecs && t.spec.ID == spec.ConfigID {
		return outlineOptions{}, false
	}
	snapshot := m.viewSnapshot()
	switch {
	case t.panel == panelSpecs && tb.key == "spec.md":
		var ps []spec.Problem
		for _, p := range m.problemsFor(t) {
			if p.File == "spec.md" {
				ps = append(ps, p)
			}
		}
		return outlineOptions{
			mode:       outlineMainSpec,
			activePath: tb.path,
			problems:   ps,
			conflicts:  m.conflictsByItem[t.key()],
		}, true
	case t.panel == panelSpecs && strings.HasPrefix(tb.key, "Δ "):
		var ps []spec.Problem
		if snapshot != nil {
			changeID := strings.TrimPrefix(tb.key, "Δ ")
			wantFile := "specs/" + m.nativeID(t.spec.ID) + "/spec.md"
			for _, p := range snapshot.ProblemsFor(spec.SubjectChange, changeID) {
				if p.File == wantFile {
					ps = append(ps, p)
				}
			}
		}
		return outlineOptions{
			mode:       outlineDeltaSpec,
			activePath: tb.path,
			problems:   ps,
			conflicts:  m.conflictsByItem[t.key()],
		}, true
	case strings.HasPrefix(tb.key, "!source:"):
		if !isMarkdownTab(tb.path) {
			return outlineOptions{}, false
		}
		mode := outlineMainSpec
		if strings.HasPrefix(tb.label, "Δ ") {
			mode = outlineDeltaSpec
		}
		return outlineOptions{
			mode:       mode,
			activePath: tb.path,
			conflicts:  m.conflictsByItem[t.key()],
		}, true
	}

	if _, isDelta := deltaCapability(tb.key); isDelta {
		opts := outlineOptions{mode: outlineDeltaSpec, activePath: tb.path}
		if t.panel == panelChanges {
			for _, p := range m.problemsFor(t) {
				if p.File == tb.key {
					opts.problems = append(opts.problems, p)
				}
			}
			opts.conflicts = m.conflictsByItem[t.key()]
		}
		return opts, true
	}

	if !isMarkdownTab(tb.key) {
		return outlineOptions{}, false
	}
	mode := outlineMarkdown
	if strings.EqualFold(tb.key, "tasks.md") {
		mode = outlineTasks
	}
	return outlineOptions{
		mode:             mode,
		defaultCollapsed: true,
		activePath:       tb.path,
	}, true
}

func (m Model) activityOutlineOptions(entry activityEntry) (outlineOptions, bool) {
	if entry.event.Item == spec.ItemSpec && entry.event.ID == spec.ConfigID {
		return outlineOptions{}, false
	}
	if _, isDelta := deltaCapability(entry.event.Rel); isDelta {
		return outlineOptions{mode: outlineDeltaSpec}, true
	}
	if entry.event.Item == spec.ItemSpec {
		return outlineOptions{mode: outlineMainSpec}, true
	}
	if !isMarkdownTab(entry.event.Rel) {
		return outlineOptions{}, false
	}
	mode := outlineMarkdown
	if strings.EqualFold(entry.event.Rel, "tasks.md") {
		mode = outlineTasks
	}
	return outlineOptions{mode: mode, defaultCollapsed: true}, true
}

func outlineDiagnosticDigest(opts outlineOptions) string {
	if len(opts.problems) == 0 && len(opts.conflicts) == 0 {
		return ""
	}
	var sb strings.Builder
	for _, p := range opts.problems {
		fmt.Fprintf(&sb, "p:%d:%d;", p.Level, p.Line)
	}
	for _, c := range opts.conflicts {
		fmt.Fprintf(&sb, "c:%s:%s:%d:%s:%d;", c.Requirement, c.Sources[0].File, c.Sources[0].Line, c.Sources[1].File, c.Sources[1].Line)
	}
	return sb.String()
}

func (m Model) tocIsCollapsed(key string) bool {
	if m.tocCollapsed != nil {
		if collapsed, ok := m.tocCollapsed[key]; ok {
			return collapsed
		}
	}
	return m.tocDefaultCollapsed
}

func findOutlineEntryByLine(src string, entries []spec.OutlineEntry, line int) int {
	if line <= 0 || len(entries) == 0 {
		return -1
	}
	for i, e := range entries {
		if e.Line == line || (e.DestinationLine > 0 && e.DestinationLine == line) {
			return i
		}
	}
	best := -1
	for i, e := range entries {
		if e.Line < line {
			best = i
		}
	}
	if best < 0 || (entries[best].Kind != "requirement" && entries[best].Kind != "scenario") {
		return -1
	}
	if hasSectionBreakBetween(src, entries[best].Line, line) {
		return -1
	}
	return best
}

func hasSectionBreakBetween(src string, startLine, endLine int) bool {
	if endLine <= startLine+1 {
		return false
	}
	fence := ""
	for n := 1; src != "" && n <= endLine; n++ {
		var line string
		line, src, _ = strings.Cut(src, "\n")
		line = strings.TrimSuffix(strings.TrimSuffix(line, "\r"), "\r")
		trimmed := strings.TrimLeft(line, " ")
		indent := len(line) - len(trimmed)
		if indent <= 3 && (strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~")) {
			ch := trimmed[0]
			run := 0
			for run < len(trimmed) && trimmed[run] == ch {
				run++
			}
			marker := trimmed[:run]
			switch {
			case fence == "":
				fence = marker
			case ch == fence[0] && run >= len(fence) && strings.TrimSpace(trimmed[run:]) == "":
				fence = ""
			}
			continue
		}
		if fence != "" || n <= startLine {
			continue
		}
		if strings.HasPrefix(line, "## ") || strings.HasPrefix(line, "### ") {
			return true
		}
	}
	return false
}

func markRequirementConflict(entries []spec.OutlineEntry, badges []outlineBadge, requirement string) {
	if requirement == "" {
		return
	}
	for i, e := range entries {
		switch e.Kind {
		case "requirement":
			if strings.EqualFold(e.Name, requirement) {
				badges[i].hasConflict = true
			}
		case "rename":
			if strings.EqualFold(e.Name, requirement) || strings.EqualFold(e.Destination, requirement) {
				badges[i].hasConflict = true
			}
		}
	}
}

func outlineEntryBadges(src string, entries []spec.OutlineEntry, opts outlineOptions) []outlineBadge {
	if len(entries) == 0 || (len(opts.problems) == 0 && len(opts.conflicts) == 0) {
		return nil
	}
	badges := make([]outlineBadge, len(entries))
	for _, p := range opts.problems {
		if idx := findOutlineEntryByLine(src, entries, p.Line); idx >= 0 {
			if p.Level == spec.LevelError {
				badges[idx].hasError = true
			} else {
				badges[idx].hasWarning = true
			}
		}
	}
	wantPath := ""
	if opts.activePath != "" {
		wantPath = normRootKey(filepath.Clean(opts.activePath))
	}
	for _, c := range opts.conflicts {
		matchedSource := false
		for _, source := range c.Sources {
			if source.File == "" || wantPath == "" {
				continue
			}
			if normRootKey(filepath.Clean(source.File)) != wantPath {
				continue
			}
			matchedSource = true
			if source.Line > 0 {
				if idx := findOutlineEntryByLine(src, entries, source.Line); idx >= 0 {
					badges[idx].hasConflict = true
				}
			} else {
				markRequirementConflict(entries, badges, c.Requirement)
			}
		}
		if !matchedSource && opts.mode == outlineMainSpec {
			markRequirementConflict(entries, badges, c.Requirement)
		}
	}
	return badges
}

func (m Model) outlineBadgeSuffix(b outlineBadge) []tocSuffixPart {
	var parts []tocSuffixPart
	add := func(sym string, st lipgloss.Style) {
		prefix := " "
		if len(parts) == 0 {
			prefix = "  "
		}
		parts = append(parts, tocSuffixPart{text: prefix + sym, style: st})
	}
	if b.hasError {
		add("✗", m.theme.errBold)
	}
	if b.hasWarning {
		add("!", m.theme.modSt)
	}
	if b.hasConflict {
		add("⇄", m.theme.errBold)
	}
	return parts
}

func (m Model) renderOutlineRow(row tocRowSpec, width int, selected, isHeader bool) string {
	if row.isDivider {
		return row.baseStyle.Render(strings.Repeat("─", max(width, 1)))
	}
	label := row.text
	if selected {
		if isHeader {
			label = "> " + label
		} else if len(label) > 0 {
			label = ">" + label[1:]
		}
	}
	if len(row.suffix) == 0 {
		st := row.baseStyle
		if selected {
			st = m.theme.sel
		}
		return st.Render(truncateWidth(label, width, "", m.widthMethod))
	}
	var suffixPlain strings.Builder
	for _, p := range row.suffix {
		suffixPlain.WriteString(p.text)
	}
	suffixStr := suffixPlain.String()
	suffixW := cellWidth(suffixStr, m.widthMethod)
	if width <= suffixW {
		st := row.baseStyle
		if selected {
			st = m.theme.sel
		}
		return st.Render(truncateWidth(label+suffixStr, width, "", m.widthMethod))
	}
	avail := width - suffixW
	if cellWidth(label, m.widthMethod) > avail {
		label = truncateWidth(label, avail, "…", m.widthMethod)
	}
	if selected {
		return m.theme.sel.Render(label + suffixStr)
	}
	var out strings.Builder
	out.WriteString(row.baseStyle.Render(label))
	for _, p := range row.suffix {
		out.WriteString(p.style.Render(p.text))
	}
	return out.String()
}

// withOutline prepends non-copyable viewport chrome and shifts link coordinates.
func (m *Model) withOutline(content, src, identity string, mod time.Time, width int, opts outlineOptions) (string, []rowMeta) {
	if m.tocCollapsed == nil {
		m.tocCollapsed = make(map[string]bool)
	}
	var entries []spec.OutlineEntry
	isSpec := opts.mode == outlineMainSpec || opts.mode == outlineDeltaSpec
	switch opts.mode {
	case outlineMainSpec:
		entries = spec.ParseOutline(src, false)
	case outlineDeltaSpec:
		entries = spec.ParseOutline(src, true)
	case outlineMarkdown:
		entries = spec.ParseMarkdownOutline(src, false)
	case outlineTasks:
		entries = spec.ParseMarkdownOutline(src, true)
	default:
		return content, nil
	}
	if !isSpec && len(entries) == 0 {
		return content, nil
	}

	positions := m.renderer.outlineRows(identity, mod, src, width, m.theme, outlineModeMarkdownKind(opts.mode), entries, m.widthMethod)
	badges := outlineEntryBadges(src, entries, opts)
	m.tocKey = identity
	m.tocDefaultCollapsed = opts.defaultCollapsed
	collapsed := m.tocIsCollapsed(identity)

	title := "▾ Table of contents"
	if collapsed {
		title = "▸ Table of contents"
	}
	rowSpecs := []tocRowSpec{{text: title, baseStyle: m.theme.title}}

	var items, anchors []tocItem
	counts := make(map[string]int)
	requirements := 0
	for idx, e := range entries {
		var suffix []tocSuffixPart
		if len(badges) > idx {
			suffix = m.outlineBadgeSuffix(badges[idx])
		}
		if e.Kind == "group" {
			if !collapsed {
				rowSpecs = append(rowSpecs, tocRowSpec{
					text:      "  " + strings.ToUpper(e.Name[:1]) + strings.ToLower(e.Name[1:]),
					baseStyle: m.outlineGroupStyle(e.Operation),
					suffix:    suffix,
				})
			}
			continue
		}
		if e.Kind == "requirement" || e.Kind == "rename" {
			requirements++
		}
		label := "  " + e.Name
		if e.Kind == "scenario" || e.Kind == "subsection" {
			label = "    " + e.Name
		}
		if e.Kind == "rename" {
			label += " → " + e.Destination
		}
		if opts.mode == outlineTasks && e.Kind == "section" && e.TasksTotal > 0 {
			st := m.theme.muted
			if e.TasksDone == e.TasksTotal {
				st = m.theme.addSt
			}
			suffix = append(suffix, tocSuffixPart{
				text:  fmt.Sprintf(" %d/%d", e.TasksDone, e.TasksTotal),
				style: st,
			})
		}
		key := e.Kind + "|" + e.Operation + "|" + e.Name + "|" + e.Destination
		counts[key]++
		key = fmt.Sprintf("%s|%d", key, counts[key])
		target, found := positions[e.Line]
		if !found {
			target = 0
		}
		item := tocItem{entry: e, row: len(rowSpecs), target: target, identity: key}
		anchors = append(anchors, item)
		if !collapsed {
			items = append(items, item)
			style := m.theme.bold
			if e.Kind == "scenario" || e.Kind == "subsection" {
				style = m.theme.muted
			}
			rowSpecs = append(rowSpecs, tocRowSpec{text: label, baseStyle: style, suffix: suffix})
		}
	}
	if !collapsed && isSpec && requirements == 0 {
		rowSpecs = append(rowSpecs, tocRowSpec{text: "  No requirements", baseStyle: m.theme.muted})
	}
	rowSpecs = append(rowSpecs, tocRowSpec{baseStyle: m.theme.subtle, isDivider: true})

	if m.tocFocused && m.tocSelected > 0 && len(m.tocPreviousEntries) >= m.tocSelected {
		old := m.tocPreviousEntries[m.tocSelected-1].identity
		for i, item := range items {
			if item.identity == old {
				m.tocSelected = i + 1
				break
			}
		}
	}
	m.tocSelected = clamp(m.tocSelected, 0, len(items))
	selectedRow := -1
	if m.tocFocused {
		selectedRow = 0
		if m.tocSelected > 0 {
			selectedRow = items[m.tocSelected-1].row
		}
	}

	lines := make([]string, len(rowSpecs))
	for i, rs := range rowSpecs {
		lines[i] = m.renderOutlineRow(rs, width, i == selectedRow, i == 0)
	}
	n := len(lines)
	m.tocEntries, m.tocAnchors, m.tocRows = items, anchors, n
	for i := range m.docLinks {
		m.docLinks[i].line += n
	}
	for i := range m.docLinkItems {
		m.docLinkItems[i].line += n
	}
	if m.tocHasReturn && m.tocPreviousRows > 0 && m.tocReturnY >= m.tocPreviousRows {
		m.tocReturnY = max(n+(m.tocReturnY-m.tocPreviousRows), 0)
	}
	if m.tocPreviousRows > 0 && m.scroll[m.viewKey] >= m.tocPreviousRows {
		oldOffset := m.scroll[m.viewKey] - m.tocPreviousRows
		newOffset := oldOffset
		// Anchor to the closest preceding surviving entry when edits or reflow
		// change the number of document rows above the reader.
		for i := len(m.tocPreviousAnchors) - 1; i >= 0; i-- {
			old := m.tocPreviousAnchors[i]
			if old.target > oldOffset {
				continue
			}
			found := false
			for _, current := range anchors {
				if current.identity == old.identity {
					newOffset = current.target + oldOffset - old.target
					found = true
					break
				}
			}
			if found {
				break
			}
		}
		m.scroll[m.viewKey] = max(n+newOffset, 0)
	}
	rows := make([]rowMeta, n)
	for i := range rows {
		rows[i].chrome = true
	}
	return strings.Join(lines, "\n") + "\n" + content, rows
}

func (m *Model) outlineGroupStyle(operation string) lipgloss.Style {
	switch operation {
	case "ADDED":
		return m.theme.addSt.Bold(true)
	case "MODIFIED":
		return m.theme.modSt.Bold(true)
	case "REMOVED":
		return m.theme.remSt.Bold(true)
	case "RENAMED":
		return m.theme.renSt.Bold(true)
	default:
		return m.theme.title
	}
}

func (m *Model) focusOutline() {
	if m.tocFocused || m.tocKey == "" {
		return
	}
	y := m.vp.YOffset()
	m.tocReturnY = y
	m.tocHasReturn = true

	selected := 0
	targetY := 0
	if !m.tocIsCollapsed(m.tocKey) && len(m.tocEntries) > 0 && y >= m.tocRows {
		for i := len(m.tocEntries) - 1; i >= 0; i-- {
			if m.tocRows+m.tocEntries[i].target <= y {
				selected = i + 1
				row := m.tocEntries[i].row
				if h := m.vp.Height(); h > 0 && row >= h {
					targetY = max(row-h/2, 0)
				}
				break
			}
		}
	}

	m.setFocus(panelMain)
	m.tocFocused = true
	m.tocSelected = selected
	m.vp.SetYOffset(targetY)
	m.mainKey = ""
}

func (m *Model) leaveOutline() {
	m.tocFocused = false
	if m.tocHasReturn {
		m.vp.SetYOffset(m.tocReturnY)
		m.tocHasReturn = false
	}
	m.mainKey = ""
}

func (m *Model) flipOutlineCollapsed() bool {
	if m.tocCollapsed == nil {
		m.tocCollapsed = make(map[string]bool)
	}
	collapsed := !m.tocIsCollapsed(m.tocKey)
	m.tocCollapsed[m.tocKey] = collapsed
	return collapsed
}

func (m *Model) toggleOutline() {
	if m.tocKey == "" {
		return
	}
	collapsed := m.flipOutlineCollapsed()
	if collapsed && m.tocFocused {
		m.tocSelected = 0
		m.leaveOutline()
		return
	}
	m.mainKey = ""
}

func (m *Model) moveOutline(delta int) {
	if delta > 0 && m.tocSelected >= len(m.tocEntries) {
		m.tocFocused = false
		m.tocHasReturn = false
		m.vp.ScrollDown(delta)
		m.mainKey = ""
		return
	}
	m.tocSelected = clamp(m.tocSelected+delta, 0, len(m.tocEntries))
	row := 0
	if m.tocSelected > 0 {
		row = m.tocEntries[m.tocSelected-1].row
	}
	if row < m.vp.YOffset() {
		m.vp.SetYOffset(row)
	}
	if row >= m.vp.YOffset()+m.vp.Height() {
		m.vp.SetYOffset(row - m.vp.Height() + 1)
	}
	m.mainKey = ""
}

func (m *Model) activateOutline(index int) {
	if index == 0 {
		if m.tocKey == "" {
			return
		}
		collapsed := m.flipOutlineCollapsed()
		m.tocSelected = 0
		if collapsed && m.tocFocused {
			m.vp.GotoTop()
		}
		m.mainKey = ""
		return
	}
	if index > len(m.tocEntries) {
		return
	}
	m.vp.SetYOffset(m.tocRows + m.tocEntries[index-1].target)
	m.tocFocused = false
	m.tocHasReturn = false
	m.mainKey = ""
}

func (m *Model) clickOutline(row int) {
	if row == 0 {
		m.activateOutline(0)
		return
	}
	for i, item := range m.tocEntries {
		if item.row == row {
			m.activateOutline(i + 1)
			return
		}
	}
}
