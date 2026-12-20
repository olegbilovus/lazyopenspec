package ui

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/charmbracelet/x/ansi"
)

type yamlSpan struct {
	text string
	kind chroma.TokenType
}

// renderYAML highlights YAML tokens without parsing the config or altering its
// logical text, normalizing line endings to LF for terminal rendering and
// soft-wrapping lines to width (> 0) with continuation metadata for selection.
// A lexer failure falls back to safe plain text, including for incomplete edits.
func renderYAML(src string, width int, th theme) (out string, rows []rowMeta) {
	normalized := normalizeYAMLLineEndings(ansi.Strip(src))
	plainLines := strings.Split(normalized, "\n")
	plainSpans := make([][]yamlSpan, len(plainLines))
	for i, line := range plainLines {
		if line != "" {
			plainSpans[i] = []yamlSpan{{text: line, kind: chroma.Text}}
		}
	}
	defer func() {
		if recover() != nil {
			out, rows = renderYAMLLines(plainSpans, width, th)
		}
	}()
	spans, ok := lexYAMLLines(normalized)
	if !ok {
		return renderYAMLLines(plainSpans, width, th)
	}
	return renderYAMLLines(spans, width, th)
}

func lexYAMLLines(normalized string) ([][]yamlSpan, bool) {
	lexer := lexers.Get("yaml")
	if lexer == nil {
		return nil, false
	}
	tokens, err := lexer.Tokenise(&chroma.TokeniseOptions{State: "root"}, normalized)
	if err != nil {
		return nil, false
	}
	var raw strings.Builder
	lines := [][]yamlSpan{{}}
	pos := 0
	for token := tokens(); token != chroma.EOF; token = tokens() {
		// Some Chroma YAML rules emit duplicate indentation after block scalars.
		// Ignore tokens that do not match the next source bytes; the final check
		// falls back to plain text if the remaining tokens cannot cover the file.
		if !strings.HasPrefix(normalized[pos:], token.Value) {
			continue
		}
		pos += len(token.Value)
		raw.WriteString(token.Value)
		parts := strings.Split(token.Value, "\n")
		for i, part := range parts {
			if i > 0 {
				lines = append(lines, nil)
			}
			if part != "" {
				lines[len(lines)-1] = append(lines[len(lines)-1], yamlSpan{text: part, kind: token.Type})
			}
		}
	}
	if raw.String() != normalized {
		return nil, false
	}
	return lines, true
}

func yamlTokenStyle(kind chroma.TokenType, th theme) lipgloss.Style {
	switch {
	case kind.InCategory(chroma.Comment):
		return th.muted
	case kind.InCategory(chroma.Name):
		return lipgloss.NewStyle().Foreground(th.accent)
	case kind.InCategory(chroma.Keyword), kind.InSubCategory(chroma.LiteralNumber):
		return th.modSt
	case kind.InCategory(chroma.Literal):
		return th.addSt
	case kind.InCategory(chroma.Operator), kind == chroma.Punctuation:
		return th.renSt
	default:
		return lipgloss.NewStyle()
	}
}

func normalizeYAMLLineEndings(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.ReplaceAll(s, "\r", "\n")
}

func renderYAMLLines(lines [][]yamlSpan, width int, th theme) (string, []rowMeta) {
	out := make([]string, 0, len(lines))
	rows := make([]rowMeta, 0, len(lines))
	for _, line := range lines {
		wrapped := wrapYAMLSpans(line, width)
		for wIdx, rowSpans := range wrapped {
			var sb strings.Builder
			for _, sp := range rowSpans {
				if sp.text == "" {
					continue
				}
				sb.WriteString(yamlTokenStyle(sp.kind, th).Render(sp.text))
			}
			out = append(out, sb.String())
			rows = append(rows, rowMeta{cont: wIdx > 0})
		}
	}
	return strings.Join(out, "\n"), rows
}

type styledCell struct {
	text  string
	width int
	kind  chroma.TokenType
}

// wrapYAMLSpans wraps styled YAML spans into rows of at most width cells
// (expanding tabs to 4 spaces). When width <= 0, no wrapping is performed.
// Soft-wrapping prefers breaking after a space (after non-space text on the
// row) without dropping it so extractSelection rejoins wrapped continuation
// rows verbatim.
func wrapYAMLSpans(spans []yamlSpan, width int) [][]yamlSpan {
	if len(spans) == 0 {
		return [][]yamlSpan{{}}
	}
	if width <= 0 {
		return [][]yamlSpan{spans}
	}
	var cells []styledCell
	for _, sp := range spans {
		text := strings.ReplaceAll(sp.text, "\t", "    ")
		for _, r := range text {
			rs := string(r)
			cells = append(cells, styledCell{text: rs, width: ansi.StringWidth(rs), kind: sp.kind})
		}
	}
	if len(cells) == 0 {
		return [][]yamlSpan{{}}
	}

	var rows [][]yamlSpan
	start := 0
	for start < len(cells) {
		col := 0
		end := start
		lastBreak := -1
		seenNonSpace := false
		for end < len(cells) {
			cw := cells[end].width
			if cw > 0 && col+cw > width && end > start {
				break
			}
			col += cw
			if cells[end].text == " " {
				if seenNonSpace {
					lastBreak = end + 1
				}
			} else {
				seenNonSpace = true
			}
			end++
		}
		if end < len(cells) && lastBreak > start {
			end = lastBreak
		}
		rows = append(rows, compactYAMLCells(cells[start:end]))
		start = end
	}
	return rows
}

func compactYAMLCells(cells []styledCell) []yamlSpan {
	var out []yamlSpan
	var cur strings.Builder
	var curKind chroma.TokenType
	hasCur := false
	flush := func() {
		if hasCur && cur.Len() > 0 {
			out = append(out, yamlSpan{text: cur.String(), kind: curKind})
			cur.Reset()
		}
	}
	for _, c := range cells {
		if !hasCur {
			curKind = c.kind
			hasCur = true
		} else if c.kind != curKind {
			flush()
			curKind = c.kind
		}
		cur.WriteString(c.text)
	}
	flush()
	return out
}
