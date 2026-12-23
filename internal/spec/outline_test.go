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
