package spec

import "testing"

func TestParseOutline(t *testing.T) {
	src := "## Requirements\n### Requirement: Same\n#### Scenario: One\n```\n### Requirement: Hidden\n```\n### Requirement: Same\n#### Scenario: Two\n"
	got := ParseOutline(src, false)
	if len(got) != 4 || got[0].Line != 2 || got[2].Line != 7 || got[3].Name != "Two" {
		t.Fatalf("outline: %#v", got)
	}
	if meta := ParseSpec(src); meta.Requirements != 2 || meta.Scenarios != 2 {
		t.Fatalf("counts: %#v", meta)
	}
	if len(ParseOutline("", false)) != 0 {
		t.Fatal("empty outline")
	}
}

func TestParseDeltaOutline(t *testing.T) {
	src := "## RENAMED Requirements\n- FROM: `### Requirement: Old`\n- TO: `### Requirement: New`\n## ADDED Requirements\n### Requirement: Added\n#### Scenario: Works\n## REMOVED Requirements\n- `### Requirement: Gone`\n"
	got := ParseOutline(src, true)
	if len(got) != 7 || got[1].Name != "Old" || got[1].Destination != "New" || got[1].DestinationLine != 3 || got[6].Name != "Gone" {
		t.Fatalf("outline: %#v", got)
	}
	if counts := ParseDelta(src); counts.Renamed != 1 || counts.Added != 1 || counts.Removed != 1 {
		t.Fatalf("counts: %#v", counts)
	}
}

func TestParseOutlineMalformed(t *testing.T) {
	for _, src := range []string{"### Requirement:\n", "```\n## Requirements\n### Requirement: Hidden\n", "## Other\n### Requirement: Misplaced\n"} {
		if got := ParseOutline(src, false); len(got) != 0 {
			t.Fatalf("%q: %#v", src, got)
		}
	}
}

func TestOutlineMarkdownHeadingsAndFences(t *testing.T) {
	src := "# Design\n\n## Context ##\nIntro\n\n```markdown\n## Ignored Backtick Heading\n### Ignored Subsection\n```\n\n~~~text\n## Ignored Tilde Heading\n```\n## Still Ignored\n~~~\n\n## Decisions\n### 1. First Choice\n#### Ignored H4\n### 2. Second Choice\n- [x] Not counted when withTasks is false\n"
	got := ParseMarkdownOutline(src, false)
	want := []OutlineEntry{
		{Kind: "section", Name: "Context", Line: 3},
		{Kind: "section", Name: "Decisions", Line: 17},
		{Kind: "subsection", Name: "1. First Choice", Line: 18},
		{Kind: "subsection", Name: "2. Second Choice", Line: 20},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d entries: %#v", len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("entry %d = %#v, want %#v", i, got[i], want[i])
		}
	}
	if got := ParseMarkdownOutline("# Title only\nPlain prose without h2 or h3.\n", false); len(got) != 0 {
		t.Fatalf("expected empty outline, got %#v", got)
	}
}

func TestOutlineTasksSectionCounts(t *testing.T) {
	src := "# Tasks\n\n## 1. Setup\n- [x] 1.1 Init\n  - [ ] Indented subtask ignored\n* [X] 1.2 Star uppercase done\n### 1.a Details\n- [ ] 1.3 Pending under subsection\n```\n## Fake Heading Inside Fence\n- [x] 1.4 Counted inside fence like ParseTasks\n```\n\n## 2. Notes Only\nNo checkboxes here.\n\n## 3. Final\n- [ ] 3.1 Verify\n"
	got := ParseMarkdownOutline(src, true)
	if len(got) != 4 {
		t.Fatalf("got %d entries: %#v", len(got), got)
	}
	if got[0].Kind != "section" || got[0].Name != "1. Setup" || got[0].Line != 3 || got[0].TasksDone != 3 || got[0].TasksTotal != 4 {
		t.Fatalf("section 1: %#v", got[0])
	}
	if got[1].Kind != "subsection" || got[1].Name != "1.a Details" || got[1].Line != 7 || got[1].TasksTotal != 0 {
		t.Fatalf("subsection: %#v", got[1])
	}
	if got[2].Kind != "section" || got[2].Name != "2. Notes Only" || got[2].Line != 14 || got[2].TasksDone != 0 || got[2].TasksTotal != 0 {
		t.Fatalf("section 2: %#v", got[2])
	}
	if got[3].Kind != "section" || got[3].Name != "3. Final" || got[3].Line != 17 || got[3].TasksDone != 0 || got[3].TasksTotal != 1 {
		t.Fatalf("section 3: %#v", got[3])
	}
	// Verify parity with ParseTasks.
	stats := ParseTasks(src)
	done, total := 0, 0
	for _, e := range got {
		done += e.TasksDone
		total += e.TasksTotal
	}
	if done != stats.Done || total != stats.Total {
		t.Fatalf("section sums %d/%d != ParseTasks %d/%d", done, total, stats.Done, stats.Total)
	}
}
