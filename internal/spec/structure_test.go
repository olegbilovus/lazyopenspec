package spec

import (
	"reflect"
	"strings"
	"testing"
)

func TestNumberedLinesCountsFencedLines(t *testing.T) {
	src := md("a", "```", "### Requirement: hidden", "```", "b")
	var got []int
	numberedLines(src, func(n int, _ string) { got = append(got, n) })
	if want := []int{1, 5}; !reflect.DeepEqual(got, want) {
		t.Errorf("numbered lines = %v, want %v (fenced lines are skipped but counted)", got, want)
	}
}

func TestNumberedLinesPreservesLineBoundaries(t *testing.T) {
	long := strings.Repeat("x", 4*1024*1024)
	for _, tc := range []struct {
		src  string
		want []string
	}{
		{"", nil},
		{"a\r\n\r\nb\r", []string{"a", "", "b"}},
		{"a\n\n", []string{"a", ""}},
		{"a\n" + long + "\nb", []string{"a"}},
	} {
		var got []string
		numberedLines(tc.src, func(_ int, line string) { got = append(got, line) })
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("numbered lines for input of length %d = %q, want %q", len(tc.src), got, tc.want)
		}
	}
}

func TestParseDeltaDocRequirements(t *testing.T) {
	src := md(
		"## ADDED Requirements",
		"",
		"### Requirement: Session revocation",
		"**Priority**: high",
		"Users SHALL revoke sessions.",
		"",
		"#### Scenario: one",
		"- **WHEN** x",
		"#### Scenario: two",
		"",
		"### Requirement: No text",
		"#### Scenario: only",
		"",
		"## MODIFIED Requirements",
		"### Requirement: Session expiry ###",
		"Sessions MUST expire.",
	)
	d := parseDeltaDoc(src)
	wantAdded := []reqInfo{
		{Name: "Session revocation", Line: 3, Text: "Users SHALL revoke sessions.", Scenarios: 2, ScenarioNames: []string{"one", "two"}},
		{Name: "No text", Line: 11, Text: "", Scenarios: 1, ScenarioNames: []string{"only"}},
	}
	if !reflect.DeepEqual(d.Added, wantAdded) {
		t.Errorf("Added = %+v, want %+v", d.Added, wantAdded)
	}
	wantMod := []reqInfo{{Name: "Session expiry", Line: 15, Text: "Sessions MUST expire."}}
	if !reflect.DeepEqual(d.Modified, wantMod) {
		t.Errorf("Modified = %+v, want %+v", d.Modified, wantMod)
	}
	if got := d.Sections["ADDED"]; got == nil || got.Line != 1 || got.Entries != 2 {
		t.Errorf("ADDED section = %+v", got)
	}
}

func TestParseDeltaDocIgnoresFences(t *testing.T) {
	src := md(
		"## ADDED Requirements",
		"### Requirement: Real",
		"Users SHALL x.",
		"#### Scenario: s",
		"```markdown",
		"### Requirement: Example only",
		"#### Scenario: fake",
		"```",
	)
	d := parseDeltaDoc(src)
	if len(d.Added) != 1 || d.Added[0].Name != "Real" || d.Added[0].Scenarios != 1 {
		t.Errorf("Added = %+v, want only Real with one scenario", d.Added)
	}
}

func TestParseDeltaDocRemovedAndRenamed(t *testing.T) {
	src := md(
		"## REMOVED Requirements",
		"### Requirement: Remember me",
		"**Reason**: gone",
		"- `### Requirement: Legacy login`",
		"",
		"## RENAMED Requirements",
		"- FROM: `### Requirement: Old`",
		"- TO: `### Requirement: New`",
		"- FROM: `### Requirement: Dangling`",
		"- TO: `### Requirement: Orphan`",
		"- FROM: `### Requirement: Last`",
	)
	d := parseDeltaDoc(src)
	if want := []nameAt{{"Remember me", 2}, {"Legacy login", 4}}; !reflect.DeepEqual(d.Removed, want) {
		t.Errorf("Removed = %+v, want %+v", d.Removed, want)
	}
	wantRen := []renamePairAt{
		{From: "Old", To: "New", FromLine: 7, ToLine: 8},
		{From: "Dangling", To: "Orphan", FromLine: 9, ToLine: 10},
	}
	if !reflect.DeepEqual(d.Renamed, wantRen) {
		t.Errorf("Renamed = %+v, want %+v", d.Renamed, wantRen)
	}
	if want := []nameAt{{"Last", 11}}; !reflect.DeepEqual(d.LoneFrom, want) {
		t.Errorf("LoneFrom = %+v, want %+v", d.LoneFrom, want)
	}
	if len(d.LoneTo) != 0 {
		t.Errorf("LoneTo = %+v, want none", d.LoneTo)
	}
}

func TestParseDeltaDocLoneTo(t *testing.T) {
	d := parseDeltaDoc(md("## RENAMED Requirements", "- TO: `### Requirement: New`"))
	if want := []nameAt{{"New", 2}}; !reflect.DeepEqual(d.LoneTo, want) {
		t.Errorf("LoneTo = %+v, want %+v", d.LoneTo, want)
	}
}

func TestParseDeltaDocCRLF(t *testing.T) {
	src := "## ADDED Requirements\r\n### Requirement: A\r\nUsers SHALL a.\r\n#### Scenario: s\r\n"
	d := parseDeltaDoc(src)
	if len(d.Added) != 1 || d.Added[0].Text != "Users SHALL a." || d.Added[0].Scenarios != 1 {
		t.Errorf("Added = %+v", d.Added)
	}
}

func TestParseDeltaDocEmptySection(t *testing.T) {
	d := parseDeltaDoc(md("## ADDED Requirements", "", "Some prose only."))
	if got := d.Sections["ADDED"]; got == nil || got.Entries != 0 {
		t.Errorf("ADDED section = %+v, want present with no entries", got)
	}
}

func TestParseMainDoc(t *testing.T) {
	src := md(
		"# Auth Specification",
		"",
		"## Purpose",
		"Covers sign-in and session handling for the product.",
		"",
		"## Requirements",
		"",
		"### Requirement: Login",
		"Users SHALL log in.",
		"",
		"#### Scenario: ok",
		"- **WHEN** x",
		"",
		"### Requirement: Logout",
		"Users can log out.",
		"",
		"## Notes",
		"### Requirement: Stray",
		"Users SHALL stray.",
	)
	d := parseMainDoc(src)
	if d.PurposeLine != 3 || d.PurposeText != "Covers sign-in and session handling for the product." {
		t.Errorf("purpose = %d %q", d.PurposeLine, d.PurposeText)
	}
	if d.RequirementsLine != 6 {
		t.Errorf("RequirementsLine = %d, want 6", d.RequirementsLine)
	}
	want := []reqInfo{
		{Name: "Login", Line: 8, Text: "Users SHALL log in.", Scenarios: 1, ScenarioNames: []string{"ok"}},
		{Name: "Logout", Line: 14, Text: "Users can log out."},
	}
	if !reflect.DeepEqual(d.Reqs, want) {
		t.Errorf("Reqs = %+v, want %+v", d.Reqs, want)
	}
	if wantM := []nameAt{{"Stray", 18}}; !reflect.DeepEqual(d.Misplaced, wantM) {
		t.Errorf("Misplaced = %+v, want %+v", d.Misplaced, wantM)
	}
}

func TestParseMainDocDeltaHeadersAndNestedPurpose(t *testing.T) {
	src := md(
		"### Purpose",
		"Short.",
		"",
		"## ADDED Requirements",
		"### Requirement: X",
	)
	d := parseMainDoc(src)
	if d.PurposeLine != 1 || d.PurposeText != "Short." {
		t.Errorf("purpose = %d %q", d.PurposeLine, d.PurposeText)
	}
	if want := []nameAt{{"ADDED Requirements", 4}}; !reflect.DeepEqual(d.DeltaHeaders, want) {
		t.Errorf("DeltaHeaders = %+v, want %+v", d.DeltaHeaders, want)
	}
	if len(d.Misplaced) != 1 {
		t.Errorf("Misplaced = %+v, want the stray requirement", d.Misplaced)
	}
}

func TestParseMainDocNonRequirementHeaderEndsBlock(t *testing.T) {
	src := md(
		"## Requirements",
		"### Requirement: A",
		"Users SHALL a.",
		"### Background",
		"#### Scenario: belongs to nothing",
	)
	d := parseMainDoc(src)
	if len(d.Reqs) != 1 || d.Reqs[0].Scenarios != 0 {
		t.Errorf("Reqs = %+v, want one requirement with no scenarios", d.Reqs)
	}
}

func TestCleanName(t *testing.T) {
	tests := map[string]string{
		"Foo":        "Foo",
		"  Foo  ":    "Foo",
		"Foo ###":    "Foo",
		"Foo#":       "Foo#",
		"C# support": "C# support",
	}
	for in, want := range tests {
		if got := cleanName(in); got != want {
			t.Errorf("cleanName(%q) = %q, want %q", in, got, want)
		}
	}
}
