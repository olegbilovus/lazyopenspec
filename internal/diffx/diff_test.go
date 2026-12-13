package diffx

import (
	"strings"
	"testing"
)

func TestUnifiedAndParse(t *testing.T) {
	t.Run("identical inputs return empty", func(t *testing.T) {
		if got := Unified("a", "b", "hello\nworld\n", "hello\nworld\n", 3); got != "" {
			t.Errorf("got %q, want empty", got)
		}
	})

	t.Run("brand new file from empty", func(t *testing.T) {
		u := Unified("/dev/null", "proposal.md", "", "# Title\n\nBody\n", 3)
		p := Parse(u)
		if p.Added != 3 || p.Removed != 0 {
			t.Fatalf("stats = +%d -%d, want +3 -0\n%s", p.Added, p.Removed, u)
		}
		if len(p.Hunks) != 1 || len(p.Hunks[0].Lines) != 3 {
			t.Fatalf("hunks = %+v", p.Hunks)
		}
		if p.Hunks[0].Lines[0].NewLine != 1 || p.Hunks[0].Lines[2].NewLine != 3 {
			t.Errorf("line numbers = %+v", p.Hunks[0].Lines)
		}
	})

	t.Run("modify line in middle with context", func(t *testing.T) {
		oldText := "l1\nl2\nl3\nl4\nold line\nl6\nl7\nl8\n"
		newText := "l1\nl2\nl3\nl4\nnew line\nl6\nl7\nl8\n"
		u := Unified("v1", "v2", oldText, newText, 2)
		p := Parse(u)
		if p.Added != 1 || p.Removed != 1 {
			t.Fatalf("stats = +%d -%d, want +1 -1\n%s", p.Added, p.Removed, u)
		}
		if len(p.Hunks) != 1 {
			t.Fatalf("expected 1 hunk, got %d", len(p.Hunks))
		}
		h := p.Hunks[0]
		if h.OldStart != 3 || h.NewStart != 3 {
			t.Errorf("hunk start = (-%d, +%d), want (-3, +3)", h.OldStart, h.NewStart)
		}
		var sawDel, sawAdd bool
		for _, l := range h.Lines {
			if l.Kind == KindDel && l.OldLine == 5 && l.Text == "old line" {
				sawDel = true
			}
			if l.Kind == KindAdd && l.NewLine == 5 && l.Text == "new line" {
				sawAdd = true
			}
		}
		if !sawDel || !sawAdd {
			t.Errorf("missing expected del/add lines in %+v", h.Lines)
		}
	})

	t.Run("parse real git diff output", func(t *testing.T) {
		gitOut := strings.Join([]string{
			"diff --git a/openspec/specs/a/spec.md b/openspec/specs/a/spec.md",
			"index 1234567..89abcdef 100644",
			"--- a/openspec/specs/a/spec.md",
			"+++ b/openspec/specs/a/spec.md",
			"@@ -10,3 +10,4 @@ ## Requirements",
			" context line",
			"-old requirement",
			"+new requirement",
			"+extra line",
			`\ No newline at end of file`,
			"",
		}, "\n")
		p := Parse(gitOut)
		if p.Added != 2 || p.Removed != 1 {
			t.Fatalf("stats = +%d -%d, want +2 -1", p.Added, p.Removed)
		}
		if len(p.Hunks) != 1 || len(p.Hunks[0].Lines) != 4 {
			t.Fatalf("hunks = %+v", p.Hunks)
		}
		lines := p.Hunks[0].Lines
		if lines[0].OldLine != 10 || lines[0].NewLine != 10 {
			t.Errorf("context line nums = %d/%d", lines[0].OldLine, lines[0].NewLine)
		}
		if lines[1].OldLine != 11 || lines[1].NewLine != 0 {
			t.Errorf("del line nums = %d/%d", lines[1].OldLine, lines[1].NewLine)
		}
		if lines[2].OldLine != 0 || lines[2].NewLine != 11 {
			t.Errorf("add1 line nums = %d/%d", lines[2].OldLine, lines[2].NewLine)
		}
		if lines[3].OldLine != 0 || lines[3].NewLine != 12 {
			t.Errorf("add2 line nums = %d/%d", lines[3].OldLine, lines[3].NewLine)
		}
	})
}

func TestWordDiff(t *testing.T) {
	delSpans, addSpans := WordDiff(
		"When the user focuses or moves the cursor through Activity",
		"When the user focuses or moves through Activity",
	)
	var delChanged, addChanged []string
	var delFull, addFull strings.Builder
	for _, s := range delSpans {
		delFull.WriteString(s.Text)
		if s.Changed {
			delChanged = append(delChanged, s.Text)
		}
	}
	for _, s := range addSpans {
		addFull.WriteString(s.Text)
		if s.Changed {
			addChanged = append(addChanged, s.Text)
		}
	}
	if delFull.String() != "When the user focuses or moves the cursor through Activity" {
		t.Errorf("delFull = %q", delFull.String())
	}
	if addFull.String() != "When the user focuses or moves through Activity" {
		t.Errorf("addFull = %q", addFull.String())
	}
	if len(delChanged) == 0 || !strings.Contains(strings.Join(delChanged, ""), "cursor") {
		t.Errorf("expected 'cursor' marked changed in delSpans: %+v", delSpans)
	}
	if len(addChanged) != 0 {
		t.Errorf("expected no changed tokens in addSpans, got %+v", addSpans)
	}
}
