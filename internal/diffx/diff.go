// Package diffx provides a pure-Go unified diff generator, unified diff
// parser, and token-level inline word diff helper for rendering GitLab MR-style
// diffs without external diff binaries.
package diffx

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// LineKind classifies a line inside a unified diff hunk.
type LineKind int

const (
	KindContext LineKind = iota
	KindAdd
	KindDel
)

// Line is one line inside a diff hunk with 1-based old/new line numbers
// (0 when not applicable).
type Line struct {
	Kind    LineKind
	OldLine int
	NewLine int
	Text    string
}

// Hunk is one contiguous diff hunk.
type Hunk struct {
	Header   string
	OldStart int
	OldCount int
	NewStart int
	NewCount int
	Lines    []Line
}

// ParsedDiff is a structured representation of a unified diff.
type ParsedDiff struct {
	Hunks   []Hunk
	Added   int
	Removed int
}

// Span is a contiguous slice of text on a modified line, marked Changed when
// it differs from its paired line.
type Span struct {
	Text    string
	Changed bool
}

type editOp struct {
	kind LineKind
	text string
	oldN int // 1-based
	newN int // 1-based
}

const maxDPCells = 2_000_000

// Unified computes a standard unified diff between oldText and newText with
// contextLines lines of context around changes. Identical inputs return "".
func Unified(oldLabel, newLabel, oldText, newText string, contextLines int) string {
	if contextLines < 0 {
		contextLines = 3
	}
	oldLines := splitLines(oldText)
	newLines := splitLines(newText)
	if slices.Equal(oldLines, newLines) {
		return ""
	}
	ops := diffLines(oldLines, newLines)

	// Find indices of non-context ops and group into hunks.
	type span struct{ lo, hi int }
	var ranges []span
	for i, op := range ops {
		if op.kind == KindContext {
			continue
		}
		lo := max(i-contextLines, 0)
		hi := min(i+contextLines+1, len(ops))
		if len(ranges) > 0 && lo <= ranges[len(ranges)-1].hi {
			ranges[len(ranges)-1].hi = hi
		} else {
			ranges = append(ranges, span{lo, hi})
		}
	}
	if len(ranges) == 0 {
		return ""
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "--- %s\n+++ %s\n", oldLabel, newLabel)
	for _, r := range ranges {
		oldStart, oldCount, newStart, newCount := 0, 0, 0, 0
		for _, op := range ops[r.lo:r.hi] {
			switch op.kind {
			case KindContext:
				if oldStart == 0 {
					oldStart = op.oldN
				}
				if newStart == 0 {
					newStart = op.newN
				}
				oldCount++
				newCount++
			case KindDel:
				if oldStart == 0 {
					oldStart = op.oldN
				}
				oldCount++
			case KindAdd:
				if newStart == 0 {
					newStart = op.newN
				}
				newCount++
			}
		}
		fmt.Fprintf(&sb, "@@ -%s +%s @@\n", formatRange(oldStart, oldCount), formatRange(newStart, newCount))
		for _, op := range ops[r.lo:r.hi] {
			switch op.kind {
			case KindContext:
				sb.WriteByte(' ')
			case KindDel:
				sb.WriteByte('-')
			case KindAdd:
				sb.WriteByte('+')
			}
			sb.WriteString(op.text)
			sb.WriteByte('\n')
		}
	}
	return sb.String()
}

func formatRange(start, count int) string {
	if count == 0 {
		return fmt.Sprintf("%d,0", start)
	}
	if count == 1 {
		return strconv.Itoa(start)
	}
	return fmt.Sprintf("%d,%d", start, count)
}

func splitLines(s string) []string {
	if s == "" {
		return nil
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.TrimSuffix(s, "\n")
	if s == "" {
		return []string{""}
	}
	return strings.Split(s, "\n")
}

func diffLines(a, b []string) []editOp {
	prefix := 0
	for prefix < len(a) && prefix < len(b) && a[prefix] == b[prefix] {
		prefix++
	}
	suffix := 0
	for suffix < len(a)-prefix && suffix < len(b)-prefix && a[len(a)-1-suffix] == b[len(b)-1-suffix] {
		suffix++
	}

	var ops []editOp
	for i := range prefix {
		ops = append(ops, editOp{kind: KindContext, text: a[i], oldN: i + 1, newN: i + 1})
	}

	midA := a[prefix : len(a)-suffix]
	midB := b[prefix : len(b)-suffix]
	ops = append(ops, diffSlice(midA, midB, prefix+1, prefix+1)...)

	aTail := len(a) - suffix
	bTail := len(b) - suffix
	for i := range suffix {
		ops = append(ops, editOp{kind: KindContext, text: a[aTail+i], oldN: aTail + i + 1, newN: bTail + i + 1})
	}
	return ops
}

func diffSlice(a, b []string, oldBase, newBase int) []editOp {
	n, m := len(a), len(b)
	if n == 0 && m == 0 {
		return nil
	}
	if int64(n)*int64(m) > maxDPCells {
		ops := make([]editOp, 0, n+m)
		for i, s := range a {
			ops = append(ops, editOp{kind: KindDel, text: s, oldN: oldBase + i})
		}
		for j, s := range b {
			ops = append(ops, editOp{kind: KindAdd, text: s, newN: newBase + j})
		}
		return ops
	}

	// Bottom-up LCS table so backtracking walks forward naturally.
	dp := make([]int, (n+1)*(m+1))
	stride := m + 1
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if a[i] == b[j] {
				dp[i*stride+j] = dp[(i+1)*stride+(j+1)] + 1
			} else {
				dp[i*stride+j] = max(dp[(i+1)*stride+j], dp[i*stride+(j+1)])
			}
		}
	}

	ops := make([]editOp, 0, n+m)
	i, j := 0, 0
	for i < n && j < m {
		switch {
		case a[i] == b[j]:
			ops = append(ops, editOp{kind: KindContext, text: a[i], oldN: oldBase + i, newN: newBase + j})
			i++
			j++
		case dp[(i+1)*stride+j] >= dp[i*stride+(j+1)]:
			ops = append(ops, editOp{kind: KindDel, text: a[i], oldN: oldBase + i})
			i++
		default:
			ops = append(ops, editOp{kind: KindAdd, text: b[j], newN: newBase + j})
			j++
		}
	}
	for ; i < n; i++ {
		ops = append(ops, editOp{kind: KindDel, text: a[i], oldN: oldBase + i})
	}
	for ; j < m; j++ {
		ops = append(ops, editOp{kind: KindAdd, text: b[j], newN: newBase + j})
	}
	return ops
}

var hunkHeaderRe = regexp.MustCompile(`^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@`)

// Parse parses standard unified diff text (from git diff or Unified) into
// hunks with old/new line numbers and total added/removed counts.
func Parse(unified string) ParsedDiff {
	var out ParsedDiff
	if strings.TrimSpace(unified) == "" {
		return out
	}
	unified = strings.ReplaceAll(unified, "\r\n", "\n")
	var cur *Hunk
	oldN, newN := 0, 0
	for raw := range strings.SplitSeq(strings.TrimSuffix(unified, "\n"), "\n") {
		if m := hunkHeaderRe.FindStringSubmatch(raw); m != nil {
			oldStart, _ := strconv.Atoi(m[1])
			oldCount := 1
			if m[2] != "" {
				oldCount, _ = strconv.Atoi(m[2])
			}
			newStart, _ := strconv.Atoi(m[3])
			newCount := 1
			if m[4] != "" {
				newCount, _ = strconv.Atoi(m[4])
			}
			out.Hunks = append(out.Hunks, Hunk{
				Header:   raw,
				OldStart: oldStart,
				OldCount: oldCount,
				NewStart: newStart,
				NewCount: newCount,
			})
			cur = &out.Hunks[len(out.Hunks)-1]
			oldN, newN = oldStart, newStart
			continue
		}
		if cur == nil {
			continue
		}
		if strings.HasPrefix(raw, `\`) {
			// "\ No newline at end of file"
			continue
		}
		switch {
		case strings.HasPrefix(raw, "+"):
			cur.Lines = append(cur.Lines, Line{Kind: KindAdd, NewLine: newN, Text: raw[1:]})
			newN++
			out.Added++
		case strings.HasPrefix(raw, "-"):
			cur.Lines = append(cur.Lines, Line{Kind: KindDel, OldLine: oldN, Text: raw[1:]})
			oldN++
			out.Removed++
		case strings.HasPrefix(raw, " "):
			cur.Lines = append(cur.Lines, Line{Kind: KindContext, OldLine: oldN, NewLine: newN, Text: raw[1:]})
			oldN++
			newN++
		case raw == "":
			cur.Lines = append(cur.Lines, Line{Kind: KindContext, OldLine: oldN, NewLine: newN, Text: ""})
			oldN++
			newN++
		}
	}
	return out
}

const maxWordDPCells = 200_000

// WordDiff computes inline token-level diff spans for a paired deleted line
// and added line.
func WordDiff(delLine, addLine string) (delSpans, addSpans []Span) {
	if delLine == addLine {
		if delLine == "" {
			return nil, nil
		}
		return []Span{{Text: delLine}}, []Span{{Text: addLine}}
	}
	a := tokenize(delLine)
	b := tokenize(addLine)
	if int64(len(a))*int64(len(b)) > maxWordDPCells {
		if delLine != "" {
			delSpans = []Span{{Text: delLine, Changed: true}}
		}
		if addLine != "" {
			addSpans = []Span{{Text: addLine, Changed: true}}
		}
		return delSpans, addSpans
	}

	ops := diffLines(a, b)
	for _, op := range ops {
		switch op.kind {
		case KindContext:
			delSpans = appendSpan(delSpans, op.text, false)
			addSpans = appendSpan(addSpans, op.text, false)
		case KindDel:
			delSpans = appendSpan(delSpans, op.text, true)
		case KindAdd:
			addSpans = appendSpan(addSpans, op.text, true)
		}
	}
	return delSpans, addSpans
}

func appendSpan(spans []Span, text string, changed bool) []Span {
	if text == "" {
		return spans
	}
	if n := len(spans); n > 0 && spans[n-1].Changed == changed {
		spans[n-1].Text += text
		return spans
	}
	return append(spans, Span{Text: text, Changed: changed})
}

func tokenize(s string) []string {
	var tokens []string
	var cur strings.Builder
	kind := 0 // 0=none, 1=word, 2=space
	flush := func() {
		if cur.Len() > 0 {
			tokens = append(tokens, cur.String())
			cur.Reset()
		}
		kind = 0
	}
	for _, r := range s {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_':
			if kind != 1 {
				flush()
				kind = 1
			}
			cur.WriteRune(r)
		case unicode.IsSpace(r):
			if kind != 2 {
				flush()
				kind = 2
			}
			cur.WriteRune(r)
		default:
			flush()
			tokens = append(tokens, string(r))
		}
	}
	flush()
	return tokens
}
