package ui

import (
	"fmt"
	"strings"
	"unicode"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/rivo/uniseg"

	"github.com/olegbilovus/lazyopenspec/internal/diffx"
)

// rowMeta describes one rendered row of a document so mouse selection can tell
// real content from decoration. The zero value is an ordinary content row whose
// text starts at column 0, which is what markdown and plain text rows use.
type rowMeta struct {
	chrome  bool   // decoration only (header bar, divider, hunk bar): never selectable
	start   int    // first display column of selectable text (gutter and sign are left of it)
	end     int    // exclusive display column of source text before background padding (0 when unset)
	cont    bool   // soft-wrap continuation of the previous row's source line
	wrapSep string // omitted whitespace between the previous row and this continuation row
}

// rowAt returns the metadata for row i, or the zero value when rows is nil or
// shorter than the document.
func rowAt(rows []rowMeta, i int) rowMeta {
	if i >= 0 && i < len(rows) {
		return rows[i]
	}
	return rowMeta{}
}

// renderGitLabDiff formats a parsed unified diff in a GitLab MR Changes style:
// file header bar with +/- stats and source badge, dual old/new line numbers,
// tinted full-width red/green row backgrounds, hunk bands, and word-level
// inline highlights on paired modified lines.
//
// Besides the rendered text it returns one rowMeta per line of that text
// (including the empty line after the final newline), so selection can skip
// the chrome rows and the gutter/sign columns.
func renderGitLabDiff(parsed diffx.ParsedDiff, headerPath, sourceBadge string, width int, th theme) (string, []rowMeta) {
	return renderGitLabDiffWithMethod(parsed, headerPath, sourceBadge, width, th, ansi.WcWidth)
}

func renderGitLabDiffWithMethod(parsed diffx.ParsedDiff, headerPath, sourceBadge string, width int, th theme, wm ansi.Method) (string, []rowMeta) {
	if width <= 0 {
		return "", nil
	}
	var out []string
	var rows []rowMeta
	emit := func(line string, rm rowMeta) {
		out = append(out, line)
		rows = append(rows, rm)
	}
	emit(renderDiffHeader(headerPath, sourceBadge, parsed.Added, parsed.Removed, width, th), rowMeta{chrome: true})
	emit(th.subtle.Render(strings.Repeat("─", width)), rowMeta{chrome: true})

	showGutter := width >= 26
	gutterW := 0
	if showGutter {
		gutterW = 12 // "1234 1234 │ "
	}
	signW := 2 // "+ ", "- ", "  "
	contentW := max(width-gutterW-signW, 1)

	for _, hunk := range parsed.Hunks {
		emit(renderFullWidth(th.diffHunkBar, " "+hunk.Header, width), rowMeta{chrome: true})

		// Precompute inline word diffs for paired contiguous del/add runs.
		spansByLine := pairWordDiffs(hunk.Lines)

		for idx, l := range hunk.Lines {
			var lineSt, wordSt, gutterSt lipgloss.Style
			sign := "  "
			switch l.Kind {
			case diffx.KindAdd:
				lineSt, wordSt, gutterSt = th.diffAddLine, th.diffAddInline, th.diffAddGutter
				sign = "+ "
			case diffx.KindDel:
				lineSt, wordSt, gutterSt = th.diffDelLine, th.diffDelInline, th.diffDelGutter
				sign = "- "
			default:
				lineSt = lipgloss.NewStyle().Foreground(th.text)
				wordSt = lineSt
				gutterSt = th.muted
			}

			spans := spansByLine[idx]
			if spans == nil {
				spans = []diffx.Span{{Text: l.Text}}
			}
			wrapped := wrapSpansWithMethod(spans, contentW, wm)
			if len(wrapped) == 0 {
				wrapped = []wrappedDiffRow{{}}
			}
			for wIdx, row := range wrapped {
				var sb strings.Builder
				used := 0
				if showGutter {
					oldS, newS := "", ""
					if wIdx == 0 {
						if l.OldLine > 0 {
							oldS = fmt.Sprintf("%4d", l.OldLine)
						}
						if l.NewLine > 0 {
							newS = fmt.Sprintf("%4d", l.NewLine)
						}
					}
					g := fmt.Sprintf("%4s %4s │ ", oldS, newS)
					sb.WriteString(gutterSt.Render(g))
					used += gutterW
				}
				if wIdx == 0 {
					sb.WriteString(gutterSt.Render(sign))
				} else {
					sb.WriteString(gutterSt.Render("  "))
				}
				used += signW

				for _, sp := range row.spans {
					if sp.Text == "" {
						continue
					}
					st := lineSt
					if sp.Changed {
						st = wordSt
					}
					sb.WriteString(st.Render(sp.Text))
					used += cellWidth(sp.Text, wm)
				}
				endCol := min(used, width)
				if pad := width - used; pad > 0 {
					sb.WriteString(lineSt.Render(strings.Repeat(" ", pad)))
				}
				emit(truncateWidth(sb.String(), width, "", wm), rowMeta{
					start:   gutterW + signW,
					end:     endCol,
					cont:    wIdx > 0,
					wrapSep: row.wrapSep,
				})
			}
		}
	}
	// The trailing newline yields one more (empty) line when the text is split.
	rows = append(rows, rowMeta{chrome: true})
	return strings.Join(out, "\n") + "\n", rows
}

func renderDiffHeader(path, badge string, added, removed, width int, th theme) string {
	bg := th.diffHeaderBar
	addSt := lipgloss.NewStyle().Background(th.diffHeaderBg).Foreground(th.added).Bold(true)
	delSt := lipgloss.NewStyle().Background(th.diffHeaderBg).Foreground(th.removed).Bold(true)
	mutedSt := lipgloss.NewStyle().Background(th.diffHeaderBg).Foreground(th.dim)
	boldSt := lipgloss.NewStyle().Background(th.diffHeaderBg).Foreground(th.text).Bold(true)

	stats := addSt.Render(fmt.Sprintf("+%d", added)) + bg.Render(" ") + delSt.Render(fmt.Sprintf("-%d", removed))
	right := stats
	if badge != "" {
		right += bg.Render("  ") + mutedSt.Render("["+badge+"]")
	}
	right += bg.Render(" ")
	rightW := lipgloss.Width(right)

	availLeft := max(width-rightW-2, 0)
	label := ansi.Truncate(path, availLeft, "…")
	left := bg.Render(" ") + boldSt.Render(label)
	leftW := lipgloss.Width(left)

	gap := width - leftW - rightW
	if gap < 1 {
		// Ultra-narrow terminal: truncate combined line cleanly.
		return ansi.Truncate(left+bg.Render(" ")+right, width, "")
	}
	return left + bg.Render(strings.Repeat(" ", gap)) + right
}

func renderFullWidth(st lipgloss.Style, text string, width int) string {
	text = ansi.Truncate(text, width, "…")
	if pad := width - ansi.StringWidth(text); pad > 0 {
		text += strings.Repeat(" ", pad)
	}
	return st.Render(text)
}

// pairWordDiffs detects contiguous blocks of KindDel followed immediately by
// KindAdd lines and computes inline word-diff spans for 1-to-1 pairs.
func pairWordDiffs(lines []diffx.Line) [][]diffx.Span {
	res := make([][]diffx.Span, len(lines))
	i := 0
	for i < len(lines) {
		if lines[i].Kind != diffx.KindDel {
			i++
			continue
		}
		delStart := i
		for i < len(lines) && lines[i].Kind == diffx.KindDel {
			i++
		}
		delEnd := i
		addStart := i
		for i < len(lines) && lines[i].Kind == diffx.KindAdd {
			i++
		}
		addEnd := i
		pairs := min(delEnd-delStart, addEnd-addStart)
		for k := range pairs {
			dSpans, aSpans := diffx.WordDiff(lines[delStart+k].Text, lines[addStart+k].Text)
			res[delStart+k] = dSpans
			res[addStart+k] = aSpans
		}
	}
	return res
}

type wrappedDiffRow struct {
	spans   []diffx.Span
	wrapSep string
}

type diffCell struct {
	text    string
	width   int
	changed bool
	isSpace bool
}

type diffToken struct {
	cells   []diffCell
	width   int
	isSpace bool
}

func isSpaceGrapheme(gs string) bool {
	if gs == "" {
		return false
	}
	for _, r := range gs {
		if r == '\u00a0' || !unicode.IsSpace(r) {
			return false
		}
	}
	return true
}

// wrapSpansWithMethod wraps styled text spans into display rows of at most
// width cells at whitespace boundaries, moving oversized tokens onto a fresh
// row before falling back to grapheme wrapping. Tabs are expanded to 4 spaces
// so terminal widths match cell math.
func wrapSpansWithMethod(spans []diffx.Span, width int, wm ansi.Method) []wrappedDiffRow {
	if width <= 0 {
		return nil
	}
	var cells []diffCell
	for _, sp := range spans {
		text := strings.ReplaceAll(sp.Text, "\t", "    ")
		gr := uniseg.NewGraphemes(text)
		for gr.Next() {
			gs := gr.Str()
			cells = append(cells, diffCell{
				text:    gs,
				width:   cellWidth(gs, wm),
				changed: sp.Changed,
				isSpace: isSpaceGrapheme(gs),
			})
		}
	}
	if len(cells) == 0 {
		return []wrappedDiffRow{{}}
	}

	var tokens []diffToken
	for i := 0; i < len(cells); {
		isSpace := cells[i].isSpace
		j := i + 1
		w := cells[i].width
		for j < len(cells) && cells[j].isSpace == isSpace {
			w += cells[j].width
			j++
		}
		tokens = append(tokens, diffToken{
			cells:   cells[i:j],
			width:   w,
			isSpace: isSpace,
		})
		i = j
	}

	var rows []wrappedDiffRow
	var cur []diffx.Span
	var curWrapSep string
	col := 0
	hasWordOnRow := false

	pushCell := func(c diffCell) {
		if c.text == "" {
			return
		}
		if n := len(cur); n > 0 && cur[n-1].Changed == c.changed {
			cur[n-1].Text += c.text
		} else {
			cur = append(cur, diffx.Span{Text: c.text, Changed: c.changed})
		}
		col += c.width
	}

	flushRow := func(nextWrapSep string) {
		rows = append(rows, wrappedDiffRow{spans: cur, wrapSep: curWrapSep})
		cur = nil
		col = 0
		hasWordOnRow = false
		curWrapSep = nextWrapSep
	}

	emitGraphemes := func(tok diffToken) {
		for _, c := range tok.cells {
			if c.width > 0 && col+c.width > width && col > 0 {
				flushRow("")
			}
			pushCell(c)
		}
	}

	tokenText := func(tok diffToken) string {
		var sb strings.Builder
		for _, c := range tok.cells {
			sb.WriteString(c.text)
		}
		return sb.String()
	}

	var pendingSpace *diffToken
	for i := range tokens {
		tok := tokens[i]
		if tok.isSpace {
			if i == 0 {
				// Preserve real source indentation on the first row, wrapping by
				// grapheme only when indentation itself exceeds width.
				emitGraphemes(tok)
			} else {
				t := tok
				pendingSpace = &t
			}
			continue
		}

		spaceW := 0
		spaceStr := ""
		if pendingSpace != nil {
			spaceW = pendingSpace.width
			spaceStr = tokenText(*pendingSpace)
		}

		if col+spaceW+tok.width <= width {
			if pendingSpace != nil {
				for _, c := range pendingSpace.cells {
					pushCell(c)
				}
				pendingSpace = nil
			}
			for _, c := range tok.cells {
				pushCell(c)
			}
			hasWordOnRow = true
			continue
		}

		if col > 0 && (hasWordOnRow || tok.width <= width) {
			flushRow(spaceStr)
			pendingSpace = nil
		} else if len(cur) > 0 && pendingSpace != nil {
			flushRow(spaceStr)
			pendingSpace = nil
		} else if pendingSpace != nil {
			emitGraphemes(*pendingSpace)
			pendingSpace = nil
		}

		emitGraphemes(tok)
		hasWordOnRow = true
	}

	if pendingSpace != nil {
		for _, c := range pendingSpace.cells {
			if c.width > 0 && col+c.width > width {
				break
			}
			pushCell(c)
		}
	}

	if len(cur) > 0 || len(rows) == 0 {
		rows = append(rows, wrappedDiffRow{spans: cur, wrapSep: curWrapSep})
	}
	return rows
}
