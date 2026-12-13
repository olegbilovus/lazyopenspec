package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/olegbilovus/lazyopenspec/internal/diffx"
)

func TestRenderGitLabDiff(t *testing.T) {
	oldText := "line one\nWhen the user focuses or moves the cursor through Activity\nline three\n"
	newText := "line one\nWhen the user focuses or moves through Activity\nline three\nextra line\n"
	u := diffx.Unified("v1", "v2", oldText, newText, 2)
	parsed := diffx.Parse(u)

	for _, isDark := range []bool{true, false} {
		th := newTheme(isDark)
		out := renderGitLabDiff(parsed, "specs/ui/spec.md", "v1 → v2", 80, th)
		plain := ansi.Strip(out)
		if !strings.Contains(plain, "specs/ui/spec.md") || !strings.Contains(plain, "+2 -1") || !strings.Contains(plain, "[v1 → v2]") {
			t.Errorf("dark=%v header missing details:\n%s", isDark, plain)
		}
		if !strings.Contains(plain, "   1    1 │") || !strings.Contains(plain, "   2      │ - ") || !strings.Contains(plain, "        2 │ + ") {
			t.Errorf("dark=%v missing dual line numbers:\n%s", isDark, plain)
		}
		// Ensure every rendered line fits within exact width.
		for _, w := range []int{120, 60, 30, 16, 4} {
			narrow := renderGitLabDiff(parsed, "specs/ui/spec.md", "HEAD", w, th)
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
	out := renderGitLabDiff(parsed, "a.md", "v1 → v2", 100, th)
	if !strings.Contains(ansi.Strip(out), "When the user focuses or moves the cursor through Activity") {
		t.Errorf("missing full deleted line text in rendered output")
	}
}
