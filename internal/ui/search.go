package ui

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
	"unicode"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/olegbilovus/lazyopenspec/internal/spec"
	"github.com/rivo/uniseg"
)

type searchState struct {
	input                      textinput.Model
	open, busy, scrollPending  bool
	generation, cursor, offset int
	cancel                     context.CancelFunc
	results                    []searchResult
	highlight                  *searchResult
	cache                      map[string]string
}

type searchDocument struct {
	panel                                     panelID
	id, item, artifact, path, source, content string
	config                                    bool
}
type searchResult struct {
	document             searchDocument
	offset, length       int // rune positions in normalized rendered text
	matchStart, matchLen int // rune offsets within excerpt
	excerpt, text        string
}
type searchResultsMsg struct {
	sessionID, generation int
	results               []searchResult
	cache                 map[string]string
}

// searchDocuments captures only immutable snapshot data on the event loop.
func (m Model) searchDocuments() []searchDocument {
	snap := m.viewSnapshot()
	if snap == nil {
		return nil
	}
	var docs []searchDocument
	addChange := func(p panelID, c spec.Change) {
		for _, a := range c.Artifacts {
			source := ""
			if m.repositoryView != nil {
				source = m.fileSession(a.Path).branchLabel()
			}
			docs = append(docs, searchDocument{panel: p, id: c.ID, item: m.nativeID(c.ID), artifact: a.Rel, path: a.Path, source: source, content: a.Content})
		}
	}
	for _, c := range snap.Changes {
		addChange(panelChanges, c)
	}
	if c := snap.Config; c != nil {
		docs = append(docs, searchDocument{panel: panelSpecs, id: spec.ConfigID, item: c.Name, artifact: c.Name, path: c.Path, content: c.Content, config: true})
	}
	for _, s := range snap.Specs {
		source := ""
		if m.repositoryView != nil {
			source = m.fileSession(s.Path).branchLabel()
		}
		docs = append(docs, searchDocument{panel: panelSpecs, id: s.ID, item: m.nativeID(s.ID), artifact: "spec.md", path: s.Path, source: source, content: s.Content})
	}
	for _, c := range snap.Archive {
		addChange(panelArchive, c)
	}
	slices.SortStableFunc(docs, func(a, b searchDocument) int {
		if c := cmp.Compare(a.panel, b.panel); c != 0 {
			return c
		}
		if a.config != b.config {
			if a.config {
				return -1
			}
			return 1
		}
		if c := cmp.Compare(a.item, b.item); c != 0 {
			return c
		}
		if c := cmp.Compare(a.artifact, b.artifact); c != 0 {
			return c
		}
		return cmp.Compare(a.path, b.path)
	})
	return docs
}

// searchText uses a wide render to remove soft wrapping before matching.
func searchText(doc searchDocument, renderer *mdRenderer, th theme, wm ansi.Method) string {
	width := max(len([]rune(doc.content))*4+40, 100)
	var rendered string
	if doc.config {
		rendered, _ = renderYAML(doc.content, width, th)
	} else {
		rendered = renderer.render(doc.path, time.Time{}, doc.content, 0, th, searchDocMarkdownKind(doc))
		rendered = removeLinkMarkers(rendered, wm)
	}
	if doc.config {
		return ansi.Strip(rendered)
	}
	lines := strings.Split(ansi.Strip(rendered), "\n")
	mask := tableLineMask(lines)
	for i := range lines {
		lines[i] = strings.TrimRight(strings.TrimPrefix(lines[i], "  "), " ")
		if mask[i] && strings.ContainsRune(lines[i], '│') {
			cells := strings.Split(lines[i], "│")
			for j := range cells {
				cells[j] = strings.TrimSpace(cells[j])
			}
			lines[i] = strings.Join(cells, " │ ")
		}
	}
	return strings.Trim(strings.Join(lines, "\n"), "\n")
}

func searchRun(ctx context.Context, docs []searchDocument, query string, th theme, wm ansi.Method) []searchResult {
	results, _ := searchRunCached(ctx, docs, query, th, wm, nil)
	return results
}
func searchRunCached(ctx context.Context, docs []searchDocument, query string, th theme, wm ansi.Method, cache map[string]string) ([]searchResult, map[string]string) {
	if cache == nil {
		cache = make(map[string]string)
	}
	needle := []rune(query)
	for i := range needle {
		needle[i] = unicode.ToLower(needle[i])
	}
	if len(needle) == 0 {
		return nil, cache
	}
	renderer := newMDRenderer()
	var results []searchResult
	for _, doc := range docs {
		if ctx.Err() != nil {
			return nil, cache
		}
		kind := searchDocMarkdownKind(doc)
		key := fmt.Sprintf("%s|%s|%d|%d|%t|%s", doc.path, th.glamourStyle(), kind, wm, doc.config, doc.content)
		rendered, ok := cache[key]
		if !ok {
			rendered = searchText(doc, renderer, th, wm)
			if len(cache) >= 256 {
				clear(cache)
			}
			cache[key] = rendered
		}
		text := []rune(rendered)
		excluded := searchLayoutPositions(rendered)
		folded := make([]rune, len(text))
		for i, r := range text {
			folded[i] = unicode.ToLower(r)
		}
		for i := 0; i+len(needle) <= len(text); i++ {
			if i%1024 == 0 && ctx.Err() != nil {
				return nil, cache
			}
			match := true
			for j := range needle {
				if excluded[i+j] || folded[i+j] != needle[j] {
					match = false
					break
				}
			}
			if match {
				lo, hi := max(0, i-30), min(len(text), i+len(needle)+30)
				excerpt := strings.ReplaceAll(string(text[lo:hi]), "\n", " ")
				results = append(results, searchResult{
					document:   doc,
					offset:     i,
					length:     len(needle),
					matchStart: i - lo,
					matchLen:   len(needle),
					excerpt:    excerpt,
					text:       rendered,
				})
			}
		}
	}
	return results, cache
}

func searchCmd(ctx context.Context, sid, generation int, docs []searchDocument, query string, th theme, wm ansi.Method, cache map[string]string) tea.Cmd {
	return func() tea.Msg {
		results, cache := searchRunCached(ctx, docs, query, th, wm, cache)
		if ctx.Err() != nil {
			return nil
		}
		return searchResultsMsg{sessionID: sid, generation: generation, results: results, cache: cache}
	}
}
func searchExcerptMatchRange(hit searchResult, query string) (start, length int, ok bool) {
	runes := []rune(hit.excerpt)
	if hit.matchLen > 0 && hit.matchStart >= 0 && hit.matchStart+hit.matchLen <= len(runes) {
		return hit.matchStart, hit.matchLen, true
	}
	needle := []rune(query)
	if len(needle) == 0 || len(needle) > len(runes) {
		return 0, 0, false
	}
	for i := range needle {
		needle[i] = unicode.ToLower(needle[i])
	}
	for i := 0; i+len(needle) <= len(runes); i++ {
		matched := true
		for j := range needle {
			if unicode.ToLower(runes[i+j]) != needle[j] {
				matched = false
				break
			}
		}
		if matched {
			return i, len(needle), true
		}
	}
	return 0, 0, false
}

type searchModalLayout struct {
	listStartRow   int
	listHeight     int
	hasDivider     bool
	hasFooterBlank bool
	hasFooter      bool
}

func searchLayout(r rect) searchModalLayout {
	h := max(r.h-2, 0)
	if h == 0 {
		return searchModalLayout{listStartRow: r.y + 1}
	}
	l := searchModalLayout{
		hasDivider:     h >= 5,
		hasFooterBlank: h >= 6,
		hasFooter:      h >= 2,
	}
	topRows := 1
	if l.hasDivider {
		topRows++
	}
	bottomRows := 0
	if l.hasFooter {
		bottomRows++
	}
	if l.hasFooterBlank {
		bottomRows++
	}
	l.listStartRow = r.y + 1 + topRows
	l.listHeight = max(h-topRows-bottomRows, 0)
	return l
}

func (m *Model) clampSearchCursorFor(s *sessionState) {
	if s == nil {
		return
	}
	n := len(s.search.results)
	if n == 0 {
		s.search.cursor, s.search.offset = 0, 0
		return
	}
	s.search.cursor = clamp(s.search.cursor, 0, n-1)
	h := searchLayout(m.searchRect()).listHeight
	if h <= 0 {
		s.search.offset = s.search.cursor
		return
	}
	if s.search.cursor < s.search.offset {
		s.search.offset = s.search.cursor
	}
	if s.search.cursor >= s.search.offset+h {
		s.search.offset = s.search.cursor - h + 1
	}
	s.search.offset = clamp(s.search.offset, 0, max(n-h, 0))
}

func (m *Model) clampSearchCursor() {
	m.clampSearchCursorFor(m.sessionState)
}

func (m *Model) closeSearch() {
	m.search.open = false
	m.search.input.Blur()
}

func (m *Model) openSearch() tea.Cmd {
	m.resizingSplit = false
	if m.showThemes {
		m.closeThemesOverlay(true)
	}
	m.closeSessionsOverlay()
	m.showHelp = false
	m.showLinks = false
	s := &m.search
	if s.input.CharLimit == 0 {
		s.input = newSessionInput()
		s.input.Placeholder = "search rendered content"
	}
	s.open = true
	m.clampSearchCursor()
	return tea.Batch(s.input.Focus(), m.runSearch())
}
func (m *Model) runSearch() tea.Cmd {
	s := &m.search
	if s.cancel != nil {
		s.cancel()
	}
	s.generation++
	query := s.input.Value()
	if query == "" {
		s.busy = false
		s.results = nil
		s.cursor = 0
		s.offset = 0
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	s.busy = true
	return searchCmd(ctx, m.id, s.generation, m.searchDocuments(), query, m.theme, m.widthMethod, maps.Clone(s.cache))
}
func (m *Model) handleSearchKey(msg tea.KeyPressMsg) tea.Cmd {
	s := &m.search
	switch msg.String() {
	case "esc":
		m.closeSearch()
		return nil
	case "up":
		s.cursor--
		m.clampSearchCursor()
		return nil
	case "down":
		s.cursor++
		m.clampSearchCursor()
		return nil
	case "pgup":
		s.cursor -= max(searchLayout(m.searchRect()).listHeight, 1)
		m.clampSearchCursor()
		return nil
	case "pgdown":
		s.cursor += max(searchLayout(m.searchRect()).listHeight, 1)
		m.clampSearchCursor()
		return nil
	case "enter":
		if !s.busy && s.cursor >= 0 && s.cursor < len(s.results) {
			m.openSearchResult(s.results[s.cursor])
		}
		return nil
	}
	before := s.input.Value()
	var cmd tea.Cmd
	s.input, cmd = s.input.Update(msg)
	if s.input.Value() != before {
		m.clearSearchHighlight()
		return tea.Batch(cmd, m.runSearch())
	}
	return cmd
}
func (m *Model) handleSearchWheel(delta int) {
	m.search.cursor += delta
	m.clampSearchCursor()
}
func (m *Model) handleSearchClick(mouse tea.Mouse) {
	r := m.searchRect()
	if !r.contains(mouse.X, mouse.Y) {
		m.closeSearch()
		return
	}
	s := &m.search
	if s.busy || len(s.results) == 0 {
		return
	}
	layout := searchLayout(r)
	row := mouse.Y - layout.listStartRow
	if row < 0 || row >= layout.listHeight {
		return
	}
	if idx := s.offset + row; idx >= 0 && idx < len(s.results) {
		m.openSearchResult(s.results[idx])
	}
}
func (m *Model) openSearchResult(hit searchResult) {
	p := hit.document.panel
	id := hit.document.id
	if m.unfilteredView().indexOf(p, id) < 0 {
		return
	}
	if m.indexOf(p, id) < 0 {
		m.filterReveal[p] = id
		m.filterCache[p] = filterIndexCache{}
	}
	i := m.indexOf(p, id)
	if i < 0 {
		return
	}
	m.cursors[p] = i
	m.selected[p] = id
	m.lastList = p
	m.focus = panelMain
	m.fromActivity = false
	m.activeActivity = activityRowID{}
	m.diffMode = false
	m.tabs[targetKey(p, id)] = hit.document.artifact
	m.closeSearch()
	m.search.highlight = &hit
	m.search.scrollPending = true
	m.mainKey = ""
}
func (m Model) searchRect() rect {
	g := m.geometry()
	w := max(min(g.body.w-4, 100), 0)
	h := max(min(g.body.h-2, 18), 0)
	if g.body.w < 12 {
		w = g.body.w
	}
	if g.body.h < 6 {
		h = g.body.h
	}
	return rect{x: g.body.x + (g.body.w-w)/2, y: g.body.y + (g.body.h-h)/2, w: w, h: h}
}
func (m Model) renderSearch(r rect) string {
	th := m.theme
	s := m.search
	w := max(r.w-2, 0)
	h := max(r.h-2, 0)
	layout := searchLayout(r)

	ti := s.input
	ti.SetWidth(max(w-3, 1))
	rows := make([]string, 0, h)
	if h > 0 {
		rows = append(rows, th.title.Render("/ ")+ti.View())
	}
	if layout.hasDivider {
		rows = append(rows, th.subtle.Render(strings.Repeat("─", w)))
	}

	if layout.listHeight > 0 {
		switch {
		case s.busy:
			rows = append(rows, " "+th.mutedItalic.Render("searching…"))
		case len(s.results) == 0:
			empty := "no results"
			if strings.TrimSpace(s.input.Value()) == "" {
				empty = "type to search…"
			}
			rows = append(rows, " "+th.mutedItalic.Render(empty))
		default:
			cursor := clamp(s.cursor, 0, len(s.results)-1)
			offset := clamp(s.offset, 0, max(len(s.results)-layout.listHeight, 0))
			if cursor < offset {
				offset = cursor
			}
			if cursor >= offset+layout.listHeight {
				offset = cursor - layout.listHeight + 1
			}
			end := min(len(s.results), offset+layout.listHeight)
			for i := offset; i < end; i++ {
				rows = append(rows, m.renderSearchRow(s.results[i], i == cursor, w))
			}
		}
	}

	targetBeforeFooter := h
	if layout.hasFooter {
		targetBeforeFooter--
	}
	if layout.hasFooterBlank {
		targetBeforeFooter--
	}
	for len(rows) < targetBeforeFooter {
		rows = append(rows, "")
	}
	if layout.hasFooterBlank {
		rows = append(rows, "")
	}
	if layout.hasFooter {
		hint := func(k, d string) string { return th.key.Render(k) + " " + th.keyDesc.Render(d) }
		anchor := hint("esc", "close")
		full := []string{
			hint("↑/↓", "move"),
			hint("pgup/pgdn", "page"),
			hint("enter/click", "open"),
			anchor,
		}
		priority := []string{
			hint("enter", "open"),
			hint("↑/↓", "move"),
			hint("pgup/pgdn", "page"),
		}
		rows = append(rows, fitModalHints(full, priority, anchor, w))
	}
	if len(rows) > h {
		rows = rows[:h]
	}

	title := th.title.Render("Search")
	var footer string
	switch {
	case s.busy:
		footer = th.mutedItalic.Render("searching…")
	case len(s.results) > 0:
		footer = th.muted.Render(fmt.Sprintf("%d of %d", clamp(s.cursor, 0, len(s.results)-1)+1, len(s.results)))
	default:
		footer = th.muted.Render("0 results")
	}
	return m.box(title, footer, strings.Join(rows, "\n"), r.w, r.h, true)
}

func (m Model) renderSearchRow(hit searchResult, sel bool, w int) string {
	if w <= 0 {
		return ""
	}
	th := m.theme
	wm := m.widthMethod
	pt := &painter{bg: sel, th: th, w: w, wm: wm}

	cursor := " "
	if sel {
		cursor = "▌"
	}
	pt.put(lipgloss.NewStyle().Foreground(th.accent), cursor)
	if w == 1 {
		return pt.String()
	}
	pt.put(lipgloss.NewStyle(), " ")

	rem := w - 2
	if rem <= 0 {
		return pt.String()
	}

	itemSt := th.bold
	artSt := th.muted
	if sel {
		itemSt = lipgloss.NewStyle().Foreground(th.accent).Bold(true)
		artSt = lipgloss.NewStyle().Foreground(th.text)
	}

	var labelSegs []segment
	item := hit.document.item
	artifact := hit.document.artifact
	if hit.document.config && item != "" && item == artifact {
		labelSegs = append(labelSegs, segment{itemSt, item})
	} else {
		if item != "" {
			labelSegs = append(labelSegs, segment{itemSt, item})
		}
		if item != "" && artifact != "" {
			labelSegs = append(labelSegs, segment{th.subtle, "/"})
		}
		if artifact != "" {
			labelSegs = append(labelSegs, segment{artSt, artifact})
		}
	}
	if hit.document.source != "" {
		labelSegs = append(labelSegs, segment{th.muted, " [" + hit.document.source + "]"})
	}

	labelW := 0
	for _, seg := range labelSegs {
		labelW += cellWidth(seg.s, wm)
	}

	if hit.excerpt == "" {
		putSegmentsTruncated(pt, labelSegs, rem, wm)
		return pt.String()
	}
	if len(labelSegs) == 0 {
		writeSearchExcerpt(pt, hit, m.search.input.Value(), rem, sel)
		return pt.String()
	}
	if rem <= 3 {
		putSegmentsTruncated(pt, labelSegs, rem, wm)
		return pt.String()
	}

	const sepW = 2
	excerptW := cellWidth(hit.excerpt, wm)
	maxLabel := labelW
	if labelW+sepW+excerptW > rem {
		minExcerpt := min(excerptW, max(rem/2, 14))
		if w < 28 {
			minExcerpt = min(excerptW, max(rem/3, 6))
		}
		hiLabel := max(rem-sepW-1, 1)
		loLabel := min(4, hiLabel)
		maxLabel = clamp(rem-sepW-minExcerpt, loLabel, hiLabel)
	}
	usedLabel := putSegmentsTruncated(pt, labelSegs, min(labelW, maxLabel), wm)
	rem -= usedLabel
	if rem >= sepW {
		pt.put(th.subtle, ": ")
		rem -= sepW
	} else if rem > 0 {
		pt.put(th.subtle, ":")
		rem--
	}
	writeSearchExcerpt(pt, hit, m.search.input.Value(), rem, sel)
	return pt.String()
}

func putSegmentsTruncated(pt *painter, segs []segment, maxW int, wm ansi.Method) int {
	if maxW <= 0 || len(segs) == 0 {
		return 0
	}
	total := 0
	for _, seg := range segs {
		total += cellWidth(seg.s, wm)
	}
	if total <= maxW {
		for _, seg := range segs {
			pt.put(seg.st, seg.s)
		}
		return total
	}
	limit := max(maxW-1, 0)
	written := 0
	for _, seg := range segs {
		sw := cellWidth(seg.s, wm)
		if written+sw <= limit {
			pt.put(seg.st, seg.s)
			written += sw
			continue
		}
		if rem := limit - written; rem > 0 {
			part := truncateWidth(seg.s, rem, "", wm)
			pt.put(seg.st, part)
			written += cellWidth(part, wm)
		}
		pt.put(pt.th.subtle, "…")
		written++
		break
	}
	return written
}

func writeSearchExcerpt(pt *painter, hit searchResult, query string, avail int, sel bool) {
	if avail <= 0 || hit.excerpt == "" {
		return
	}
	wm := pt.wm
	textSt := pt.th.muted
	if sel {
		textSt = lipgloss.NewStyle().Foreground(pt.th.text)
	}
	matchStart, matchLen, hasMatch := searchExcerptMatchRange(hit, query)
	if !hasMatch {
		pt.put(textSt, truncateWidth(hit.excerpt, avail, "…", wm))
		return
	}

	runes := []rune(hit.excerpt)
	before := runes[:matchStart]
	matched := runes[matchStart : matchStart+matchLen]
	after := runes[matchStart+matchLen:]

	beforeW := cellWidth(string(before), wm)
	matchedW := cellWidth(string(matched), wm)
	afterW := cellWidth(string(after), wm)

	leadEllipsis := false
	if beforeW+matchedW+afterW > avail {
		if matchedW >= avail {
			before = nil
		} else {
			extra := avail - matchedW
			wantAfter := 0
			if len(after) > 0 {
				if len(before) > 0 {
					wantAfter = min(afterW, max(extra/3, 1))
					if extra-wantAfter < 1 {
						wantAfter = 0
					}
				} else {
					wantAfter = min(afterW, extra)
				}
			}
			beforeBudget := extra - wantAfter
			if beforeW > beforeBudget && len(before) > 0 {
				if beforeBudget <= 0 {
					before = nil
				} else if beforeBudget == 1 {
					before = nil
					leadEllipsis = true
				} else {
					target := beforeBudget - 1
					cut := 0
					for cut < len(before) && cellWidth(string(before[cut:]), wm) > target {
						cut++
					}
					if cut > 0 {
						leadEllipsis = true
						before = before[cut:]
					}
				}
			}
		}
	}

	rem := avail
	if leadEllipsis && rem > 0 {
		pt.put(pt.th.subtle, "…")
		rem--
	}
	if len(before) > 0 && rem > 0 {
		s := truncateWidth(string(before), rem, "", wm)
		pt.put(textSt, s)
		rem -= cellWidth(s, wm)
	}
	if len(matched) > 0 && rem > 0 {
		s := string(matched)
		if cellWidth(s, wm) > rem {
			s = truncateWidth(s, rem, "…", wm)
		}
		pt.out.WriteString(searchHighlightStyle().Render(s))
		rem -= cellWidth(s, wm)
	}
	if len(after) > 0 && rem > 0 {
		s := string(after)
		if cellWidth(s, wm) > rem {
			s = truncateWidth(s, rem, "…", wm)
		}
		pt.put(textSt, s)
	}
}

type searchCell struct {
	r     rune
	pos   docPos
	width int
}

// searchRange maps an unwrapped match to the currently wrapped document.
func (m Model) searchPositions() ([]docPos, []int, []bool, bool) {
	hit := m.search.highlight
	if hit == nil || hit.document.path != m.docSource && !hit.document.config {
		return nil, nil, nil, false
	}
	canonical := []rune(hit.text)
	if hit.offset < 0 || hit.offset+hit.length > len(canonical) {
		return nil, nil, nil, false
	}
	var cells []searchCell
	for line, styled := range m.docLines {
		if rowAt(m.docRows, line).chrome {
			continue
		}
		plain := ansi.Strip(styled)
		col := 0
		graphemes := uniseg.NewGraphemes(plain)
		for graphemes.Next() {
			cluster := graphemes.Str()
			width := cellWidth(cluster, m.widthMethod)
			for _, r := range cluster {
				if !unicode.IsSpace(r) {
					cells = append(cells, searchCell{r: r, pos: docPos{line, col}, width: width})
				}
			}
			col += width
		}
	}
	positions := make([]docPos, len(canonical))
	widths := make([]int, len(canonical))
	valid := make([]bool, len(canonical))
	j := 0
	for i, r := range canonical {
		if unicode.IsSpace(r) {
			continue
		}
		if j >= len(cells) || cells[j].r != r {
			lines := append([]string(nil), m.docLines...)
			for i := range lines {
				if rowAt(m.docRows, i).chrome {
					lines[i] = ""
				}
			}
			if !mapSearchTable(canonical, lines, m.widthMethod, positions, widths, valid) {
				return nil, nil, nil, false
			}
			break
		}
		positions[i] = cells[j].pos
		widths[i] = cells[j].width
		valid[i] = true
		j++
	}
	// Map visible runs of spaces between matched graphemes. A soft wrap can
	// consume a space, in which case it has no display cell to highlight.
	for i := 0; i < len(canonical); {
		if !unicode.IsSpace(canonical[i]) || canonical[i] == '\n' {
			i++
			continue
		}
		start := i
		for i < len(canonical) && unicode.IsSpace(canonical[i]) && canonical[i] != '\n' {
			i++
		}
		prev, next := start-1, i
		if prev >= 0 && next < len(canonical) && valid[prev] && valid[next] && positions[prev].line == positions[next].line {
			col := positions[prev].col + max(widths[prev], 1)
			gap := positions[next].col - col
			for k := start; k < i && k-start < gap; k++ {
				positions[k] = docPos{positions[prev].line, col + k - start}
				widths[k] = 1
				valid[k] = true
			}
		} else if next < len(canonical) && valid[next] && (prev < 0 || canonical[prev] == '\n') {
			col := max(positions[next].col-(i-start), 0)
			for k := start; k < i && col+k-start < positions[next].col; k++ {
				positions[k] = docPos{positions[next].line, col + k - start}
				widths[k] = 1
				valid[k] = true
			}
		}
	}
	return positions, widths, valid, true
}

type searchSpan struct{ line, start, end int }

func (m Model) searchSpans() []searchSpan {
	positions, widths, valid, ok := m.searchPositions()
	if !ok {
		return nil
	}
	hit := m.search.highlight
	var spans []searchSpan
	for i := hit.offset; i < hit.offset+hit.length; i++ {
		if valid[i] && widths[i] > 0 {
			spans = append(spans, searchSpan{positions[i].line, positions[i].col, positions[i].col + widths[i]})
		}
	}
	slices.SortFunc(spans, func(a, b searchSpan) int {
		if c := cmp.Compare(a.line, b.line); c != 0 {
			return c
		}
		return cmp.Compare(a.start, b.start)
	})
	merged := spans[:0]
	for _, span := range spans {
		if len(merged) > 0 && merged[len(merged)-1].line == span.line && span.start <= merged[len(merged)-1].end {
			merged[len(merged)-1].end = max(merged[len(merged)-1].end, span.end)
		} else {
			merged = append(merged, span)
		}
	}
	return merged
}
func (m Model) searchRange() (selection, bool) {
	spans := m.searchSpans()
	if len(spans) == 0 {
		return selection{}, false
	}
	first, last := spans[0], spans[len(spans)-1]
	return selection{active: true, single: true, anchor: docPos{first.line, first.start}, head: docPos{last.line, last.end - 1}}, true
}
func (m Model) highlightedDoc() []string {
	spans := m.searchSpans()
	if len(spans) == 0 {
		return m.docLines
	}
	lines := append([]string(nil), m.docLines...)
	for _, span := range spans {
		one := selection{active: true, single: true, anchor: docPos{0, span.start}, head: docPos{0, span.end - 1}}
		lines[span.line] = applySelectionWithMethod([]string{lines[span.line]}, nil, one, searchHighlightStyle(), m.widthMethod)
	}
	return lines
}

func (m *Model) clearSearchHighlight() {
	if m.search.highlight != nil {
		m.search.highlight = nil
		m.filterReveal = [numLists]string{}
		m.filterCache = [numLists]filterIndexCache{}
		m.clampAll()
		m.mainKey = ""
	}
}

func searchDecoration(r rune) bool { return r >= 0x2500 && r <= 0x257f }
func nearestSearchResult(hits []searchResult, previous searchResult) int {
	if previous.document.path == "" {
		return -1
	}
	best, distance, exact := -1, int(^uint(0)>>1), false
	for i, hit := range hits {
		if hit.document.path != previous.document.path {
			continue
		}
		sameContext := previous.excerpt != "" && hit.excerpt == previous.excerpt
		delta := hit.offset - previous.offset
		if delta < 0 {
			delta = -delta
		}
		if (sameContext && !exact) || (sameContext == exact && delta < distance) {
			best, distance, exact = i, delta, sameContext
		}
	}
	return best
}

func searchHighlightStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color("#000000")).Background(lipgloss.Color("#FFD700")).Bold(true).Underline(true)
}
