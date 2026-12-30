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
	input                     textinput.Model
	open, busy, scrollPending bool
	generation, cursor        int
	cancel                    context.CancelFunc
	results                   []searchResult
	highlight                 *searchResult
	cache                     map[string]string
}

type searchDocument struct {
	panel                                     panelID
	id, item, artifact, path, source, content string
	config                                    bool
}
type searchResult struct {
	document       searchDocument
	offset, length int // rune positions in normalized rendered text
	excerpt, text  string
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
				results = append(results, searchResult{document: doc, offset: i, length: len(needle), excerpt: excerpt, text: rendered})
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
func (m *Model) openSearch() tea.Cmd {
	m.showLinks = false
	s := &m.search
	if s.input.CharLimit == 0 {
		s.input = newSessionInput()
		s.input.Placeholder = "search rendered content"
	}
	s.open = true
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
		s.open = false
		s.input.Blur()
		return nil
	case "up":
		s.cursor = clamp(s.cursor-1, 0, max(len(s.results)-1, 0))
		return nil
	case "down":
		s.cursor = clamp(s.cursor+1, 0, max(len(s.results)-1, 0))
		return nil
	case "enter":
		if !s.busy && s.cursor < len(s.results) {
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
	m.search.open = false
	m.search.input.Blur()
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
	s := m.search
	w := max(r.w-2, 0)
	h := max(r.h-2, 0)
	ti := s.input
	ti.SetWidth(max(w-3, 1))
	rows := []string{"/ " + ti.View()}
	if s.busy {
		rows = append(rows, " searching…")
	} else if len(s.results) == 0 {
		rows = append(rows, " no results")
	} else {
		listH := max(h-2, 0)
		offset := clamp(s.cursor-listH+1, 0, max(len(s.results)-listH, 0))
		for i := offset; i < min(len(s.results), offset+listH); i++ {
			hit := s.results[i]
			prefix := "  "
			if i == s.cursor {
				prefix = "▌ "
			}
			label := hit.document.item + " / " + hit.document.artifact
			if hit.document.source != "" {
				label += " [" + hit.document.source + "]"
			}
			row := fitWidth(prefix+label+": "+hit.excerpt, w, m.widthMethod)
			if i == s.cursor {
				row = searchHighlightStyle().Render(row)
			}
			rows = append(rows, row)
		}
	}
	for len(rows) < max(h-1, 0) {
		rows = append(rows, "")
	}
	if h > 0 {
		rows = append(rows, " ↑/↓ move  enter open  esc close")
	}
	if len(rows) > h {
		rows = rows[:h]
	}
	return m.box("Search", fmt.Sprintf("%d results", len(s.results)), strings.Join(rows, "\n"), r.w, r.h, true)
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
