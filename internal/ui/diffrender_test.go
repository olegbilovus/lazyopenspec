package ui

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/olegbilovus/lazyopenspec/internal/diffx"
	"github.com/olegbilovus/lazyopenspec/internal/gitx"
)

func TestRenderGitLabDiff(t *testing.T) {
	oldText := "line one\nWhen the user focuses or moves the cursor through Activity\nline three\n"
	newText := "line one\nWhen the user focuses or moves through Activity\nline three\nextra line\n"
	u := diffx.Unified("v1", "v2", oldText, newText, 2)
	parsed := diffx.Parse(u)

	for _, isDark := range []bool{true, false} {
		th := newTheme(isDark)
		out, _ := renderGitLabDiff(parsed, "specs/ui/spec.md", "v1 → v2", 80, th)
		plain := ansi.Strip(out)
		if !strings.Contains(plain, "specs/ui/spec.md") || !strings.Contains(plain, "+2 -1") || !strings.Contains(plain, "[v1 → v2]") {
			t.Errorf("dark=%v header missing details:\n%s", isDark, plain)
		}
		if !strings.Contains(plain, "   1    1 │") || !strings.Contains(plain, "   2      │ - ") || !strings.Contains(plain, "        2 │ + ") {
			t.Errorf("dark=%v missing dual line numbers:\n%s", isDark, plain)
		}
		// Ensure every rendered line fits within exact width.
		for _, w := range []int{120, 60, 30, 16, 4} {
			narrow, _ := renderGitLabDiff(parsed, "specs/ui/spec.md", "HEAD", w, th)
			for i, l := range strings.Split(strings.TrimSuffix(narrow, "\n"), "\n") {
				if lw := ansi.StringWidth(l); lw > w {
					t.Errorf("dark=%v width=%d line %d is %d wide: %q", isDark, w, i, lw, ansi.Strip(l))
				}
			}
		}
	}

	// Verify paired del/add lines get word-level spans.
	th := newTheme(true)
	spans := pairWordDiffs(parsed.Hunks[0].Lines)
	sawChanged := false
	for _, s := range spans[1] {
		if s.Changed && strings.Contains(s.Text, "cursor") {
			sawChanged = true
		}
	}
	if !sawChanged {
		t.Errorf("expected inline changed span for 'cursor', got %+v", spans[1])
	}
	// Highlighted output preserves exact text when ANSI is stripped.
	out, _ := renderGitLabDiff(parsed, "a.md", "v1 → v2", 100, th)
	if !strings.Contains(ansi.Strip(out), "When the user focuses or moves the cursor through Activity") {
		t.Errorf("missing full deleted line text in rendered output")
	}
}

func TestRenderGitLabDiffRowMeta(t *testing.T) {
	th := newTheme(true)
	long := strings.Repeat("abcdefghij", 4) // 40 cells: wraps at contentW=18 below
	oldText := "keep\nold\n"
	newText := "keep\n" + long + "\n"
	parsed := diffx.Parse(diffx.Unified("a", "b", oldText, newText, 3))

	t.Run("wide pane has gutter and sign before code", func(t *testing.T) {
		const width = 32 // gutter 12 + sign 2 -> contentW 18
		out, rows := renderGitLabDiff(parsed, "f.md", "HEAD", width, th)
		lines := strings.Split(out, "\n")
		if len(rows) != len(lines) {
			t.Fatalf("rows = %d, lines = %d", len(rows), len(lines))
		}
		// header bar, rule, hunk bar and the empty line after the final newline.
		for _, i := range []int{0, 1, 2, len(rows) - 1} {
			if !rows[i].chrome {
				t.Errorf("row %d (%q) should be chrome", i, ansi.Strip(lines[i]))
			}
		}
		wrapped := 0
		for i := 3; i < len(rows)-1; i++ {
			rm := rows[i]
			if rm.chrome || rm.start != 14 {
				t.Errorf("code row %d = %+v, want start 14", i, rm)
			}
			if rm.cont {
				wrapped++
			}
			// Everything left of start is gutter or sign (digits, "│", "+"/"-"): no code text.
			if left := ansi.Strip(ansi.Cut(lines[i], 0, rm.start)); strings.ContainsAny(left, "abcdefghijkeolpd") {
				t.Errorf("row %d: text before start %q contains code text", i, left)
			}
		}
		// 40 cells over 18-cell rows -> 3 rows -> 2 continuation rows.
		if wrapped != 2 {
			t.Errorf("continuation rows = %d, want 2", wrapped)
		}
		// The first continuation row follows the row that holds the first segment.
		firstCont := -1
		for i, rm := range rows {
			if rm.cont {
				firstCont = i
				break
			}
		}
		if firstCont < 1 || rows[firstCont-1].cont || rows[firstCont-1].chrome {
			t.Errorf("continuation row %d should follow a non-continuation code row", firstCont)
		}
	})

	t.Run("narrow pane has no gutter", func(t *testing.T) {
		const width = 20 // < 26: only the 2-cell sign precedes the code
		out, rows := renderGitLabDiff(parsed, "f.md", "HEAD", width, th)
		if len(rows) != len(strings.Split(out, "\n")) {
			t.Fatalf("rows = %d, lines = %d", len(rows), len(strings.Split(out, "\n")))
		}
		saw := false
		for i := 3; i < len(rows)-1; i++ {
			saw = true
			if rows[i].chrome || rows[i].start != 2 {
				t.Errorf("code row %d = %+v, want start 2", i, rows[i])
			}
		}
		if !saw {
			t.Fatal("expected code rows")
		}
	})

	t.Run("non-positive width yields nothing", func(t *testing.T) {
		out, rows := renderGitLabDiff(parsed, "f.md", "HEAD", 0, th)
		if out != "" || rows != nil {
			t.Errorf("got %q, %v", out, rows)
		}
	})
}

func TestRelPathAndGitDiffUseForwardSlashes(t *testing.T) {
	root := t.TempDir()
	m := New(Options{Root: root})
	m.git = gitx.Status{IsRepo: true}

	cfgPath := filepath.Join(root, "openspec", "config.yaml")
	designPath := filepath.Join(root, "openspec", "changes", "alpha-complete-ready", "design.md")
	if got := m.relPath(cfgPath); got != "openspec/config.yaml" {
		t.Fatalf("relPath(config) = %q, want %q", got, "openspec/config.yaml")
	}
	if got := m.relPath(designPath); got != "openspec/changes/alpha-complete-ready/design.md" {
		t.Fatalf("relPath(design) = %q, want %q", got, "openspec/changes/alpha-complete-ready/design.md")
	}

	cleanMsg, _, _, _ := m.diffContent(tab{path: cfgPath}, "", 100)
	if plain := ansi.Strip(cleanMsg); !strings.Contains(plain, "openspec/config.yaml") || strings.Contains(plain, `\`) {
		t.Fatalf("clean diff message used non-slash path: %q", plain)
	}

	mod := time.Now()
	const dirty = " M"
	key := fmt.Sprintf("%s|%d|%s", designPath, mod.UnixNano(), dirty)
	m.diffs[designPath] = diffMsg{
		sessionID: m.id,
		path:      designPath,
		key:       key,
		text:      diffx.Unified("a", "b", "old\n", "new\n", 3),
	}
	diffOut, _, _, _ := m.diffContent(tab{path: designPath, mod: mod}, dirty, 100)
	headerLine := strings.Split(ansi.Strip(diffOut), "\n")[0]
	if !strings.Contains(headerLine, "openspec/changes/alpha-complete-ready/design.md") || strings.Contains(headerLine, `\`) {
		t.Fatalf("git diff header used non-slash path: %q", headerLine)
	}
}

func rowText(row wrappedDiffRow) string {
	var sb strings.Builder
	for _, sp := range row.spans {
		sb.WriteString(sp.Text)
	}
	return sb.String()
}

func TestWrapSpansWordBoundaries(t *testing.T) {
	t.Run("prose wraps flush-left at whitespace boundaries", func(t *testing.T) {
		rows := wrapSpansWithMethod([]diffx.Span{{Text: "alpha beta gamma delta"}}, 12, ansi.WcWidth)
		wantText := []string{"alpha beta", "gamma delta"}
		wantSep := []string{"", " "}
		if len(rows) != len(wantText) {
			t.Fatalf("got %d rows (%+v), want %d", len(rows), rows, len(wantText))
		}
		for i := range wantText {
			if got := rowText(rows[i]); got != wantText[i] {
				t.Errorf("row %d text = %q, want %q", i, got, wantText[i])
			}
			if rows[i].wrapSep != wantSep[i] {
				t.Errorf("row %d wrapSep = %q, want %q", i, rows[i].wrapSep, wantSep[i])
			}
		}
	})

	t.Run("cross-span changed token stays atomic and keeps highlight", func(t *testing.T) {
		spans := []diffx.Span{
			{Text: "hello ", Changed: false},
			{Text: "wor", Changed: false},
			{Text: "ld", Changed: true},
		}
		rows := wrapSpansWithMethod(spans, 8, ansi.WcWidth)
		if len(rows) != 2 {
			t.Fatalf("got %d rows (%+v), want 2", len(rows), rows)
		}
		if got := rowText(rows[0]); got != "hello" {
			t.Errorf("row 0 = %q, want %q", got, "hello")
		}
		if rows[1].wrapSep != " " {
			t.Errorf("row 1 wrapSep = %q, want %q", rows[1].wrapSep, " ")
		}
		wantSpans := []diffx.Span{{Text: "wor", Changed: false}, {Text: "ld", Changed: true}}
		if len(rows[1].spans) != len(wantSpans) {
			t.Fatalf("row 1 spans = %+v, want %+v", rows[1].spans, wantSpans)
		}
		for i, want := range wantSpans {
			if rows[1].spans[i] != want {
				t.Errorf("row 1 span[%d] = %+v, want %+v", i, rows[1].spans[i], want)
			}
		}
	})

	t.Run("leading indentation preserved and oversized indentation grapheme-wraps", func(t *testing.T) {
		rows := wrapSpansWithMethod([]diffx.Span{{Text: "    alpha beta"}}, 10, ansi.WcWidth)
		if len(rows) != 2 {
			t.Fatalf("got %d rows (%+v), want 2", len(rows), rows)
		}
		if got := rowText(rows[0]); got != "    alpha" {
			t.Errorf("row 0 = %q, want %q", got, "    alpha")
		}
		if got := rowText(rows[1]); got != "beta" || rows[1].wrapSep != " " {
			t.Errorf("row 1 = (%q, sep=%q), want (%q, %q)", got, rows[1].wrapSep, "beta", " ")
		}

		// Tab expands to 4 spaces; 10 leading spaces in width 6 wrap by grapheme.
		deep := wrapSpansWithMethod([]diffx.Span{{Text: "\t\t  x"}}, 6, ansi.WcWidth)
		if len(deep) != 2 {
			t.Fatalf("deep indent got %d rows (%+v), want 2", len(deep), deep)
		}
		if got := rowText(deep[0]); got != "      " {
			t.Errorf("deep row 0 = %q, want 6 spaces", got)
		}
		if got := rowText(deep[1]); got != "    x" || deep[1].wrapSep != "" {
			t.Errorf("deep row 1 = (%q, sep=%q), want (%q, %q)", got, deep[1].wrapSep, "    x", "")
		}
	})

	t.Run("oversized token starts on a fresh row after earlier text and grapheme-wraps", func(t *testing.T) {
		token := "https://example.com/very/long/path"
		rows := wrapSpansWithMethod([]diffx.Span{{Text: "see " + token + " ok"}}, 14, ansi.WcWidth)
		wantText := []string{"see", "https://exampl", "e.com/very/lon", "g/path ok"}
		wantSep := []string{"", " ", "", ""}
		if len(rows) != len(wantText) {
			t.Fatalf("got %d rows (%+v), want %d", len(rows), rows, len(wantText))
		}
		for i := range wantText {
			if got := rowText(rows[i]); got != wantText[i] {
				t.Errorf("row %d = %q, want %q", i, got, wantText[i])
			}
			if rows[i].wrapSep != wantSep[i] {
				t.Errorf("row %d wrapSep = %q, want %q", i, rows[i].wrapSep, wantSep[i])
			}
		}

		// Oversized token at column 0 wraps directly across rows with empty wrapSep.
		direct := wrapSpansWithMethod([]diffx.Span{{Text: "abcdefghijklmno"}}, 6, ansi.WcWidth)
		wantDirect := []string{"abcdef", "ghijkl", "mno"}
		if len(direct) != len(wantDirect) {
			t.Fatalf("direct got %d rows (%+v), want %d", len(direct), direct, len(wantDirect))
		}
		for i, want := range wantDirect {
			if got := rowText(direct[i]); got != want || direct[i].wrapSep != "" {
				t.Errorf("direct row %d = (%q, sep=%q), want (%q, %q)", i, got, direct[i].wrapSep, want, "")
			}
		}
	})

	t.Run("trailing whitespace never overflows content width", func(t *testing.T) {
		rows := wrapSpansWithMethod([]diffx.Span{{Text: "hello     "}}, 7, ansi.WcWidth)
		if len(rows) != 1 {
			t.Fatalf("got %d rows (%+v), want 1", len(rows), rows)
		}
		if got := rowText(rows[0]); got != "hello  " {
			t.Errorf("row 0 = %q, want %q", got, "hello  ")
		}
	})
}

func TestRenderGitLabDiffWordWrapAndWidthMethods(t *testing.T) {
	th := newTheme(true)
	oldText := "When the user clicks an old button it moves one tab\n"
	newText := "When the user clicks a shiny-new-button it jumps straight to the hidden tab https://example.com/a/b/c/d/e/f 日本語\n"
	parsed := diffx.Parse(diffx.Unified("a", "b", oldText, newText, 3))

	for _, wm := range []ansi.Method{ansi.WcWidth, ansi.GraphemeWidth} {
		for _, width := range []int{60, 36, 26, 20, 12, 4} {
			out, rows := renderGitLabDiffWithMethod(parsed, "specs/nav/spec.md", "HEAD", width, th, wm)
			lines := strings.Split(out, "\n")
			if len(rows) != len(lines) {
				t.Fatalf("wm=%v width=%d: rows=%d != lines=%d", wm, width, len(rows), len(lines))
			}
			for i, l := range lines {
				if got := cellWidth(l, wm); got > width {
					t.Errorf("wm=%v width=%d line %d width %d > %d: %q", wm, width, i, got, width, ansi.Strip(l))
				}
				rm := rows[i]
				if !rm.chrome {
					if rm.end < rm.start || rm.end > width {
						t.Errorf("wm=%v width=%d row %d invalid bounds: %+v", wm, width, i, rm)
					}
					// Padding right of rm.end must be spaces only.
					if tail := ansi.Strip(cutWidth(l, rm.end, width, wm)); strings.Trim(tail, " ") != "" {
						t.Errorf("wm=%v width=%d row %d non-space past rm.end=%d: %q", wm, width, i, rm.end, tail)
					}
				}
			}
		}
	}

	// Verify prose wraps without splitting words at width=34 (gutter 12 + sign 2 -> contentW 20).
	out, rows := renderGitLabDiffWithMethod(parsed, "specs/nav/spec.md", "HEAD", 34, th, ansi.WcWidth)
	lines := strings.Split(out, "\n")
	var addedRows []string
	for i, rm := range rows {
		if rm.chrome || i < 3 {
			continue
		}
		plain := ansi.Strip(lines[i])
		if strings.Contains(plain, "│ + ") || (len(addedRows) > 0 && rm.cont) {
			addedRows = append(addedRows, ansi.Strip(cutWidth(plain, rm.start, rm.end, ansi.WcWidth)))
		} else if len(addedRows) > 0 {
			break
		}
	}
	if len(addedRows) < 4 {
		t.Fatalf("expected wrapped added rows, got %q", addedRows)
	}
	if addedRows[0] != "When the user clicks" {
		t.Errorf("first wrapped prose row = %q, want %q", addedRows[0], "When the user clicks")
	}
	// Oversized URL token must start on its own continuation row.
	foundURLStart := false
	for _, r := range addedRows {
		if strings.HasPrefix(r, "https://example.com/") {
			foundURLStart = true
			break
		}
	}
	if !foundURLStart {
		t.Errorf("expected oversized URL token to start on a fresh row; rows = %q", addedRows)
	}
}
