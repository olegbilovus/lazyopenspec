package ui

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/olegbilovus/lazyopenspec/internal/diffx"
	"github.com/olegbilovus/lazyopenspec/internal/gitx"
	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

// diffDoc renders a unified diff of oldText -> newText the way the main pane
// does and returns its lines together with the per-row selection metadata.
func diffDoc(oldText, newText string, width int) ([]string, []rowMeta) {
	out, rows := renderGitLabDiff(diffx.Parse(diffx.Unified("a", "b", oldText, newText, 3)), "f.md", "HEAD", width, newTheme(true))
	return strings.Split(out, "\n"), rows
}

// rowWith returns the index of the first line whose plain text contains sub.
func rowWith(t *testing.T, lines []string, sub string) int {
	t.Helper()
	for i, l := range lines {
		if strings.Contains(ansi.Strip(l), sub) {
			return i
		}
	}
	t.Fatalf("no row contains %q", sub)
	return -1
}

func TestExtractSelectionDiffCodeOnly(t *testing.T) {
	lines, rows := diffDoc("alpha\nbeta\ngamma\n", "alpha\nBETA\ngamma\ndelta\n", 80)
	last := len(lines) - 1

	t.Run("drag across header, hunk bar, add, del and context rows", func(t *testing.T) {
		sel := selection{active: true, anchor: docPos{0, 0}, head: docPos{last, 500}}
		want := "alpha\nbeta\nBETA\ngamma\ndelta"
		if got := extractSelection(lines, rows, sel); got != want {
			t.Errorf("extract = %q, want %q", got, want)
		}
		// The raw screen text is what used to be copied; make sure the fix matters.
		if old := extractSelection(lines, nil, sel); !strings.Contains(old, "│") {
			t.Fatalf("test premise: nil metadata should still copy the gutter, got %q", old)
		}
	})

	t.Run("drag anchored in the gutter starts at the code", func(t *testing.T) {
		beta, big := rowWith(t, lines, "beta"), rowWith(t, lines, "BETA")
		sel := selection{active: true, anchor: docPos{beta, 3}, head: docPos{big, 500}}
		if got, want := extractSelection(lines, rows, sel), "beta\nBETA"; got != want {
			t.Errorf("extract = %q, want %q", got, want)
		}
		// Backward drag gives the same text.
		bwd := selection{active: true, anchor: sel.head, head: sel.anchor}
		if got, want := extractSelection(lines, rows, bwd), "beta\nBETA"; got != want {
			t.Errorf("backward extract = %q, want %q", got, want)
		}
	})

	t.Run("drag ending in the gutter of the last row omits that row", func(t *testing.T) {
		alpha, big := rowWith(t, lines, "alpha"), rowWith(t, lines, "BETA")
		sel := selection{active: true, anchor: docPos{alpha, 0}, head: docPos{big, 5}}
		if got, want := extractSelection(lines, rows, sel), "alpha\nbeta"; got != want {
			t.Errorf("extract = %q, want %q", got, want)
		}
	})

	t.Run("drag confined to the gutter copies nothing", func(t *testing.T) {
		beta := rowWith(t, lines, "beta")
		sel := selection{active: true, anchor: docPos{beta, 2}, head: docPos{beta, 9}}
		if got := extractSelection(lines, rows, sel); got != "" {
			t.Errorf("extract = %q, want empty", got)
		}
	})

	t.Run("partial code selection keeps only the dragged characters", func(t *testing.T) {
		beta := rowWith(t, lines, "beta")
		start := rows[beta].start
		sel := selection{active: true, anchor: docPos{beta, start + 1}, head: docPos{beta, start + 2}}
		if got, want := extractSelection(lines, rows, sel), "et"; got != want {
			t.Errorf("extract = %q, want %q", got, want)
		}
	})
}

func TestExtractSelectionDiffKeepsBlankSourceLines(t *testing.T) {
	lines, rows := diffDoc("a\n\nb\n", "a\n\nb\nc\n", 80)
	sel := selection{active: true, anchor: docPos{0, 0}, head: docPos{len(lines) - 1, 500}}
	if got, want := extractSelection(lines, rows, sel), "a\n\nb\nc"; got != want {
		t.Errorf("extract = %q, want %q", got, want)
	}
}

func TestExtractSelectionDiffJoinsWrappedRows(t *testing.T) {
	const width = 32 // gutter 12 + sign 2 -> 18 code cells per row
	long := strings.Repeat("abcdefghij", 4)
	lines, rows := diffDoc("x\n", "x\n"+long+"\n", width)
	first := rowWith(t, lines, "abcdefghij")
	if !rows[first+1].cont || !rows[first+2].cont || rows[first+3].cont && !rows[first+3].chrome {
		t.Fatalf("test premise: expected rows %d,%d to continue the wrapped line: %+v", first+1, first+2, rows)
	}
	start := rows[first].start

	t.Run("all wrapped rows copy as one line", func(t *testing.T) {
		sel := selection{active: true, anchor: docPos{first, 0}, head: docPos{first + 2, 500}}
		if got := extractSelection(lines, rows, sel); got != long {
			t.Errorf("extract = %q, want %q", got, long)
		}
	})

	t.Run("whole document keeps the line apart from its neighbours", func(t *testing.T) {
		sel := selection{active: true, anchor: docPos{0, 0}, head: docPos{len(lines) - 1, 500}}
		if got, want := extractSelection(lines, rows, sel), "x\n"+long; got != want {
			t.Errorf("extract = %q, want %q", got, want)
		}
	})

	t.Run("selection ending mid-wrap stops there without a newline", func(t *testing.T) {
		sel := selection{active: true, anchor: docPos{first, 0}, head: docPos{first + 1, start + 4}}
		want := long[:18+5]
		if got := extractSelection(lines, rows, sel); got != want {
			t.Errorf("extract = %q, want %q", got, want)
		}
	})

	t.Run("selection starting on a continuation row begins a fresh line", func(t *testing.T) {
		sel := selection{active: true, anchor: docPos{first + 1, 0}, head: docPos{first + 2, 500}}
		if got, want := extractSelection(lines, rows, sel), long[18:]; got != want {
			t.Errorf("extract = %q, want %q", got, want)
		}
	})
}

func TestExtractSelectionNarrowDiffSkipsSign(t *testing.T) {
	lines, rows := diffDoc("alpha\n", "alpha\nbeta\n", 20) // < 26 cells: no gutter, sign only
	beta := rowWith(t, lines, "beta")
	if rows[beta].start != 2 {
		t.Fatalf("start = %d, want 2", rows[beta].start)
	}
	sel := selection{active: true, anchor: docPos{beta, 0}, head: docPos{beta, 500}}
	if got, want := extractSelection(lines, rows, sel), "beta"; got != want {
		t.Errorf("extract = %q, want %q", got, want)
	}
}

func TestApplySelectionDiffSkipsChromeGutterAndSign(t *testing.T) {
	th := newTheme(true)
	lines, rows := diffDoc("alpha\nbeta\n", "alpha\nBETA\n", 80)
	beta, big := rowWith(t, lines, "beta"), rowWith(t, lines, "BETA")
	sel := selection{active: true, anchor: docPos{0, 0}, head: docPos{big, 500}}

	got := strings.Split(applySelection(lines, rows, sel, th.docSel), "\n")
	if len(got) != len(lines) {
		t.Fatalf("line count changed: %d vs %d", len(got), len(lines))
	}
	for i := range got {
		if ansi.Strip(got[i]) != ansi.Strip(lines[i]) {
			t.Errorf("row %d text changed: %q vs %q", i, ansi.Strip(got[i]), ansi.Strip(lines[i]))
		}
		if ansi.StringWidth(got[i]) != ansi.StringWidth(lines[i]) {
			t.Errorf("row %d width changed", i)
		}
	}
	// Chrome rows (header, rule, hunk bar) are untouched.
	for _, i := range []int{0, 1, 2} {
		if got[i] != lines[i] {
			t.Errorf("chrome row %d was restyled", i)
		}
	}
	// Code rows keep their gutter and sign byte-for-byte and restyle only the code.
	for _, i := range []int{beta, big} {
		// The original gutter+sign text must lead the row verbatim: the highlight
		// only begins after it.
		if prefix := ansi.Cut(lines[i], 0, rows[i].start); !strings.HasPrefix(got[i], prefix) {
			t.Errorf("row %d gutter/sign restyled: %q does not start with %q", i, got[i], prefix)
		}
		if got[i] == lines[i] {
			t.Errorf("row %d code text was not highlighted", i)
		}
	}

	// A drag that begins in the gutter highlights from the first code column.
	sel = selection{active: true, anchor: docPos{beta, 3}, head: docPos{beta, 500}}
	got = strings.Split(applySelection(lines, rows, sel, th.docSel), "\n")
	if prefix := ansi.Cut(lines[beta], 0, rows[beta].start); !strings.HasPrefix(got[beta], prefix) {
		t.Errorf("gutter-anchored drag restyled the gutter: %q does not start with %q", got[beta], prefix)
	}
	if got[beta] == lines[beta] {
		t.Error("gutter-anchored drag highlighted nothing")
	}

	// A drag confined to the gutter highlights nothing.
	sel = selection{active: true, anchor: docPos{beta, 2}, head: docPos{beta, 9}}
	got = strings.Split(applySelection(lines, rows, sel, th.docSel), "\n")
	if got[beta] != lines[beta] {
		t.Error("gutter-only drag should not highlight")
	}
}

func TestSelectionNilAndShortRowsMatchPlainBehavior(t *testing.T) {
	th := newTheme(true)
	lines := []string{"  one two  ", "  three   ", "  four"}
	sel := selection{active: true, anchor: docPos{0, 2}, head: docPos{2, 4}}
	wantText := extractSelection(lines, nil, sel)
	wantView := applySelection(lines, nil, sel, th.docSel)
	for name, rows := range map[string][]rowMeta{"empty": {}, "short": {{}}, "zero values": {{}, {}, {}}} {
		if got := extractSelection(lines, rows, sel); got != wantText {
			t.Errorf("%s: extract = %q, want %q", name, got, wantText)
		}
		if got := applySelection(lines, rows, sel, th.docSel); got != wantView {
			t.Errorf("%s: applySelection differs from nil metadata", name)
		}
	}
	if wantText != "one two\n  three\n  fou" {
		t.Errorf("plain extract = %q", wantText)
	}
}

// dragAll drags from the top-left to the bottom-right of the viewport.
func dragAll(t *testing.T, m Model) (Model, tea.Cmd) {
	t.Helper()
	vp := m.mainViewportRect()
	return dragInViewport(t, m, 0, 0, vp.w-1, vp.h-1)
}

func TestGitDiffDragCopiesCodeOnly(t *testing.T) {
	var copied []string
	m := fixtureModel(t, 120, 30)
	m.copyClipboard = func(s string) tea.Cmd {
		copied = append(copied, s)
		return nil
	}

	tb, ok := m.currentTab(m.target())
	if !ok {
		t.Fatal("no current tab")
	}
	const code = " M"
	m = step(t, m, gitMsg{sessionID: m.id, status: gitx.Status{IsRepo: true, Dirty: map[string]string{tb.path: code}}})
	m = step(t, m, key("d"))
	if !m.diffMode {
		t.Fatal("expected diff mode after d")
	}
	unified := diffx.Unified("a", "b", "alpha\nbeta\n", "alpha\nBETA\n", 3)
	m = step(t, m, diffMsg{sessionID: m.id, path: tb.path, key: fmt.Sprintf("%s|%d|%s", tb.path, tb.mod.UnixNano(), code), text: unified})
	if len(m.docRows) == 0 || len(m.docRows) != len(m.docLines) {
		t.Fatalf("docRows = %d, docLines = %d; want matching metadata for the git diff", len(m.docRows), len(m.docLines))
	}
	if m.vp.YOffset() != 0 {
		t.Fatalf("YOffset = %d, want 0", m.vp.YOffset())
	}

	// Doc rows: 0 header, 1 rule, 2 hunk bar, 3 alpha, 4 beta, 5 BETA. Drag across rows 4-5.
	vp := m.mainViewportRect()
	m, _ = dragInViewport(t, m, 0, 4, vp.w-1, 5)
	if len(copied) != 1 || copied[0] != "beta\nBETA" {
		t.Fatalf("release copied %q, want %q", copied, "beta\nBETA")
	}
	if want := "Copied 2 lines"; m.copyNotice != want {
		t.Errorf("copyNotice = %q, want %q", m.copyNotice, want)
	}

	// y re-copies the same cleaned text.
	m = step(t, m, key("y"))
	if len(copied) != 2 || copied[1] != copied[0] {
		t.Errorf("y copied %q, want the same cleaned text again", copied)
	}

	// The whole viewport, header included, still yields only code.
	m = step(t, m, tea.MouseClickMsg{X: vp.x, Y: vp.y, Button: tea.MouseLeft}) // clear
	m, _ = dragAll(t, m)
	if got, want := copied[len(copied)-1], "alpha\nbeta\nBETA"; got != want {
		t.Errorf("full drag copied %q, want %q", got, want)
	}

	// Highlighting leaves the frame the right size.
	lines := strings.Split(m.View().Content, "\n")
	if len(lines) != 30 {
		t.Fatalf("view lines = %d, want 30", len(lines))
	}
	for i, l := range lines {
		if w := ansi.StringWidth(l); w > 120 {
			t.Fatalf("line %d width = %d > 120", i, w)
		}
	}
}

// gitDiffModel returns a model showing a git diff of alpha/beta -> alpha/BETA
// (doc rows: 0 header, 1 rule, 2 hunk bar, 3 alpha, 4 beta, 5 BETA) whose
// clipboard writes are appended to *copied.
func gitDiffModel(t *testing.T, copied *[]string) Model {
	t.Helper()
	m := fixtureModel(t, 120, 30)
	m.copyClipboard = func(s string) tea.Cmd {
		*copied = append(*copied, s)
		return nil
	}
	tb, ok := m.currentTab(m.target())
	if !ok {
		t.Fatal("no current tab")
	}
	const code = " M"
	m = step(t, m, gitMsg{sessionID: m.id, status: gitx.Status{IsRepo: true, Dirty: map[string]string{tb.path: code}}})
	m = step(t, m, key("d"))
	unified := diffx.Unified("a", "b", "alpha\nbeta\n", "alpha\nBETA\n", 3)
	m = step(t, m, diffMsg{sessionID: m.id, path: tb.path, key: fmt.Sprintf("%s|%d|%s", tb.path, tb.mod.UnixNano(), code), text: unified})
	if len(m.docRows) == 0 {
		t.Fatal("expected diff row metadata")
	}
	return m
}

func TestDragWithNothingToCopyLeavesNoSelection(t *testing.T) {
	cases := []struct {
		name                               string
		startCol, startRow, endCol, endRow int
	}{
		{"inside one row's gutter", 2, 4, 9, 4},
		{"inside right-hand background padding", 30, 4, 45, 4},
		{"inside the file header bar", 2, 0, 20, 0},
		{"across only header, rule and hunk bar", 2, 0, 30, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var copied []string
			m := gitDiffModel(t, &copied)
			m, cmd := dragInViewport(t, m, tc.startCol, tc.startRow, tc.endCol, tc.endRow)
			if m.sel.hasRange() || m.sel.active || m.sel.dragging {
				t.Errorf("selection should be cleared, got %+v", m.sel)
			}
			if len(copied) != 0 || cmd != nil || m.copyNotice != "" {
				t.Errorf("nothing should be copied: copied=%q cmd=%v notice=%q", copied, cmd != nil, m.copyNotice)
			}
			if footer := ansi.Strip(m.renderFooter()); strings.Contains(footer, "esc clear") {
				t.Errorf("footer still offers clearing a selection: %q", footer)
			}
			// With no selection left, the first esc leaves the main pane.
			m = step(t, m, key("esc"))
			if m.focus != panelChanges {
				t.Errorf("first esc: focus = %v, want panelChanges", m.focus)
			}
		})
	}

	t.Run("blank markdown area", func(t *testing.T) {
		var copied []string
		m := fixtureModel(t, 120, 30)
		m.copyClipboard = func(s string) tea.Cmd {
			copied = append(copied, s)
			return nil
		}
		blankRow := m.tocRows
		if strings.TrimSpace(ansi.Strip(m.docLines[blankRow])) != "" {
			t.Fatalf("test premise: first markdown row should be blank, got %q", ansi.Strip(m.docLines[blankRow]))
		}
		m, _ = dragInViewport(t, m, 1, blankRow, 6, blankRow)
		if m.sel.hasRange() || m.sel.active {
			t.Errorf("selection over blank cells should be cleared, got %+v", m.sel)
		}
		if len(copied) != 0 {
			t.Errorf("nothing should be copied, got %q", copied)
		}
	})

	t.Run("drag with code keeps its selection", func(t *testing.T) {
		var copied []string
		m := gitDiffModel(t, &copied)
		vp := m.mainViewportRect()
		m, _ = dragInViewport(t, m, 0, 4, vp.w-1, 5)
		if !m.sel.hasRange() || len(copied) != 1 {
			t.Errorf("hasRange=%v copied=%q, want an active selection and one copy", m.sel.hasRange(), copied)
		}
	})
}

func TestPlainDiffFallbackKeepsRawSelection(t *testing.T) {
	var copied []string
	m := fixtureModel(t, 120, 30)
	m.copyClipboard = func(s string) tea.Cmd {
		copied = append(copied, s)
		return nil
	}
	tb, _ := m.currentTab(m.target())
	const code = " M"
	m = step(t, m, gitMsg{sessionID: m.id, status: gitx.Status{IsRepo: true, Dirty: map[string]string{tb.path: code}}})
	m = step(t, m, key("d"))
	// No hunks: the plain fallback prints raw unified-diff lines without a gutter.
	raw := "diff --git a/x b/x\n+added raw line\n-removed raw line\n"
	m = step(t, m, diffMsg{sessionID: m.id, path: tb.path, key: fmt.Sprintf("%s|%d|%s", tb.path, tb.mod.UnixNano(), code), text: raw})
	if m.docRows != nil {
		t.Fatalf("plain fallback should have no row metadata, got %v", m.docRows)
	}
	m, _ = dragAll(t, m)
	if len(copied) != 1 || !strings.Contains(copied[0], "+added raw line") || !strings.Contains(copied[0], "-removed raw line") {
		t.Errorf("copied %q, want the raw diff lines", copied)
	}
}

func TestActivityDiffDragCopiesCodeOnly(t *testing.T) {
	var copied []string
	m := fixtureModel(t, 120, 40)
	m.copyClipboard = func(s string) tea.Cmd {
		copied = append(copied, s)
		return nil
	}

	edit := func(snap *spec.Snapshot, content string, dt time.Duration) *spec.Snapshot {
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
	s1 := edit(m.snap, "# Proposal\n\nMiddle v2 line.\n", time.Second)
	m = step(t, m, loadedMsg{snap: s1})
	s2 := edit(s1, "# Proposal\n\nFinal v3 line.\n", 2*time.Second)
	m = step(t, m, loadedMsg{snap: s2})

	m = step(t, m, key("4"))
	m = step(t, m, key("D")) // total diff v1 -> v3
	m = step(t, m, key("D")) // step diff v2 -> v3: short enough to fit the viewport
	if !m.diffMode || m.diffTotal {
		t.Fatalf("expected Activity step diff, got diffMode=%v diffTotal=%v", m.diffMode, m.diffTotal)
	}
	if len(m.docRows) == 0 || len(m.docRows) != len(m.docLines) {
		t.Fatalf("docRows = %d, docLines = %d; want matching metadata for the Activity diff", len(m.docRows), len(m.docLines))
	}

	m, _ = dragAll(t, m)
	if len(copied) != 1 {
		t.Fatalf("expected one copy on release, got %q", copied)
	}
	got := copied[0]
	if !slices.Contains(strings.Split(got, "\n"), "Final v3 line.") {
		t.Errorf("copied text lacks the added line as plain code:\n%s", got)
	}
	for _, chrome := range []string{"│", "@@", "[v2", "+ Final", "- Middle"} {
		if strings.Contains(got, chrome) {
			t.Errorf("copied text contains chrome %q:\n%s", chrome, got)
		}
	}

	m = step(t, m, key("y"))
	if len(copied) != 2 || copied[1] != copied[0] {
		t.Errorf("y copied %q, want the same text again", copied)
	}
}

func TestExtractAndApplySelectionWordWrappedDiff(t *testing.T) {
	th := newTheme(true)
	const width = 28 // gutter 12 + sign 2 -> contentW 14

	t.Run("full and partial drags across word-wrapped prose", func(t *testing.T) {
		src := "hello wonderful world today"
		lines, rows := diffDoc("x\n", "x\n"+src+"\n", width)
		first := rowWith(t, lines, "hello")
		// Expected wrap at contentW=14:
		// row first:   "hello" (end = 14+5 = 19)
		// row first+1: "wonderful" (wrapSep=" ", end = 14+9 = 23)
		// row first+2: "world today" (wrapSep=" ", end = 14+11 = 25)
		if !rows[first+1].cont || rows[first+1].wrapSep != " " || !rows[first+2].cont || rows[first+2].wrapSep != " " {
			t.Fatalf("unexpected wrap metadata: %+v", rows[first:first+3])
		}
		start := rows[first].start

		// Full drag across all wrapped rows reconstructs exact line with no padding spaces.
		fullSel := selection{active: true, anchor: docPos{first, 0}, head: docPos{first + 2, 500}}
		if got := extractSelection(lines, rows, fullSel); got != src {
			t.Errorf("full drag = %q, want %q", got, src)
		}

		// Partial drag starting mid-Row 0 ("llo") and ending mid-Row 1 ("wond").
		midSel := selection{active: true, anchor: docPos{first, start + 2}, head: docPos{first + 1, start + 3}}
		if got, want := extractSelection(lines, rows, midSel), "llo wond"; got != want {
			t.Errorf("mid-to-mid drag = %q, want %q", got, want)
		}

		// Drag starting on Row 1 has no stray leading space.
		fromRow1 := selection{active: true, anchor: docPos{first + 1, 0}, head: docPos{first + 2, 500}}
		if got, want := extractSelection(lines, rows, fromRow1), "wonderful world today"; got != want {
			t.Errorf("start on row 1 = %q, want %q", got, want)
		}

		// Drag ending before Row 0's end has no stray trailing space.
		beforeEnd := selection{active: true, anchor: docPos{first, start}, head: docPos{first, start + 2}}
		if got, want := extractSelection(lines, rows, beforeEnd), "hel"; got != want {
			t.Errorf("end before row 0 end = %q, want %q", got, want)
		}

		// Drag starting inside Row 0's right-hand padding into Row 1 has no stray leading space.
		fromPad := selection{active: true, anchor: docPos{first, rows[first].end + 2}, head: docPos{first + 1, start + 3}}
		if got, want := extractSelection(lines, rows, fromPad), "wond"; got != want {
			t.Errorf("start in row 0 padding = %q, want %q", got, want)
		}

		// Drag strictly inside right-hand background padding highlights nothing and copies nothing.
		padOnly := selection{active: true, anchor: docPos{first, rows[first].end + 1}, head: docPos{first, width - 1}}
		if got := extractSelection(lines, rows, padOnly); got != "" {
			t.Errorf("padding-only extract = %q, want empty", got)
		}
		highlighted := strings.Split(applySelection(lines, rows, padOnly, th.docSel), "\n")
		if highlighted[first] != lines[first] {
			t.Errorf("padding-only drag should not highlight row %d", first)
		}
	})

	t.Run("multi-space break whitespace preserved across wrap", func(t *testing.T) {
		src := "hello   wonderful"
		lines, rows := diffDoc("x\n", "x\n"+src+"\n", width)
		first := rowWith(t, lines, "hello")
		if !rows[first+1].cont || rows[first+1].wrapSep != "   " {
			t.Fatalf("expected 3-space wrapSep on row %d, got %+v", first+1, rows[first+1])
		}
		sel := selection{active: true, anchor: docPos{first, 0}, head: docPos{first + 1, 500}}
		if got := extractSelection(lines, rows, sel); got != src {
			t.Errorf("multi-space extract = %q, want %q", got, src)
		}
	})

	t.Run("oversized grapheme-wrapped token joins with empty separator after word break", func(t *testing.T) {
		src := "url https://example.com/alpha/beta"
		lines, rows := diffDoc("x\n", "x\n"+src+"\n", width)
		first := rowWith(t, lines, "url")
		if rows[first+1].wrapSep != " " || rows[first+2].wrapSep != "" {
			t.Fatalf("unexpected oversized wrapSeps: row+1=%+v row+2=%+v", rows[first+1], rows[first+2])
		}
		sel := selection{active: true, anchor: docPos{first, 0}, head: docPos{first + 3, 500}}
		if got := extractSelection(lines, rows, sel); got != src {
			t.Errorf("oversized token extract = %q, want %q", got, src)
		}
	})

	t.Run("multi-line selection preserves blank diff source lines alongside wrapped lines", func(t *testing.T) {
		wrapped := "hello wonderful world"
		lines, rows := diffDoc("a\n\nb\n", "a\n\n"+wrapped+"\n\nc\n", width)
		sel := selection{active: true, anchor: docPos{0, 0}, head: docPos{len(lines) - 1, 500}}
		want := "a\n\nb\n" + wrapped + "\n\nc"
		if got := extractSelection(lines, rows, sel); got != want {
			t.Errorf("multi-line extract = %q, want %q", got, want)
		}
	})
}
