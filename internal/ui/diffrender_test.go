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
