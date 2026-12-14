package spec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testChange(id string, files map[string]string) Change {
	c := Change{ID: id, Name: id}
	for rel, content := range files {
		c.Artifacts = append(c.Artifacts, Artifact{Kind: classify(rel), Rel: rel, Content: content})
	}
	return c
}

func testSpec(id, content string) Spec { return Spec{ID: id, Content: content} }

func testSnap(changes []Change, specs ...Spec) *Snapshot {
	return &Snapshot{Exists: true, Changes: changes, Specs: specs}
}

type want struct {
	level Level
	file  string
	line  int
	sub   string
}

func checkProblems(t *testing.T, got []Problem, wants ...want) {
	t.Helper()
	if len(got) != len(wants) {
		t.Errorf("got %d problems, want %d:\n%s", len(got), len(wants), dump(got))
		return
	}
	for i, w := range wants {
		g := got[i]
		if g.Level != w.level || g.File != w.file || g.Line != w.line || !strings.Contains(g.Message, w.sub) {
			t.Errorf("problem %d = {%s %s:%d %q}, want {%s %s:%d containing %q}",
				i, g.Level, g.File, g.Line, g.Message, w.level, w.file, w.line, w.sub)
		}
	}
}

func dump(ps []Problem) string {
	var sb strings.Builder
	for _, p := range ps {
		sb.WriteString("  " + p.Level.String() + " " + p.Location() + " " + p.Message + "\n")
	}
	return sb.String()
}

const goodMain = "# Auth\n\n## Purpose\nCovers sign-in and session handling for the product, end to end.\n\n## Requirements\n\n" +
	"### Requirement: Login\nUsers SHALL log in.\n\n#### Scenario: ok\n- **WHEN** x\n- **THEN** y\n\n" +
	"### Requirement: Session expiry\nSessions MUST expire.\n\n#### Scenario: idle\n- **WHEN** idle\n- **THEN** expired\n"

func TestValidateLifecycleAware(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
	}{
		{"empty change directory", map[string]string{}},
		{"proposal only", map[string]string{"proposal.md": "## Why\nBecause.\n"}},
		{"tasks without design or specs", map[string]string{"tasks.md": "- [ ] 1.1 a\n"}},
		{"no deltas yet, other markdown ignored", map[string]string{"proposal.md": "x", "README.md": ""}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ps := Validate(testSnap([]Change{testChange("c", tt.files)}))
			if len(ps) != 0 {
				t.Errorf("want no problems, got:\n%s", dump(ps))
			}
		})
	}
}

func TestValidateSkipsArchive(t *testing.T) {
	bad := testChange("2026-01-01-old", map[string]string{"specs/x/spec.md": "## ADDED Requirements\n### Requirement: A\nNo keyword.\n"})
	s := &Snapshot{Exists: true, Archive: []Change{bad}}
	if ps := Validate(s); len(ps) != 0 {
		t.Errorf("archived change produced problems:\n%s", dump(ps))
	}
}

func TestValidateDeltaContent(t *testing.T) {
	delta := md(
		"## ADDED Requirements",
		"",
		"### Requirement: No keyword",
		"Users can export.",
		"#### Scenario: s",
		"",
		"### Requirement: No scenario",
		"Users SHALL export.",
		"",
		"### Requirement: Shallow",
		"This is SHALLOW wording.",
		"#### Scenario: s",
		"",
		"### Requirement: Fine",
		"Users MUST export.",
		"#### Scenario: s",
		"",
		"### Requirement: Fenced example",
		"Users SHALL export.",
		"#### Scenario: s",
		"```",
		"### Requirement: Not real",
		"```",
	)
	c := testChange("c", map[string]string{"specs/new/spec.md": delta})
	ps := Validate(testSnap([]Change{c}))
	checkProblems(t, ps,
		want{LevelError, "specs/new/spec.md", 7, "at least one scenario"},
		want{LevelWarning, "specs/new/spec.md", 3, "should contain SHALL or MUST"},
		want{LevelWarning, "specs/new/spec.md", 10, "should contain SHALL or MUST"},
	)
}

func TestValidateRequirementWithoutText(t *testing.T) {
	c := testChange("c", map[string]string{"specs/a/spec.md": md(
		"## ADDED Requirements", "### Requirement: Bare", "#### Scenario: s", "- **WHEN** x",
	)})
	checkProblems(t, Validate(testSnap([]Change{c})),
		want{LevelError, "specs/a/spec.md", 2, "has no text"})
}

func TestValidateDeltaStructure(t *testing.T) {
	t.Run("no operations", func(t *testing.T) {
		c := testChange("c", map[string]string{"specs/a/spec.md": "Just some prose.\n"})
		checkProblems(t, Validate(testSnap([]Change{c})),
			want{LevelError, "specs/a/spec.md", 0, "no delta operations"})
	})
	t.Run("empty section", func(t *testing.T) {
		c := testChange("c", map[string]string{"specs/a/spec.md": md("## ADDED Requirements", "", "text only")})
		checkProblems(t, Validate(testSnap([]Change{c})),
			want{LevelError, "specs/a/spec.md", 1, "ADDED section has no requirements"})
	})
	t.Run("duplicate in one section", func(t *testing.T) {
		src := md(
			"## ADDED Requirements",
			"### Requirement: A", "Users SHALL a.", "#### Scenario: s",
			"### Requirement: A", "Users SHALL a.", "#### Scenario: s",
		)
		c := testChange("c", map[string]string{"specs/a/spec.md": src})
		checkProblems(t, Validate(testSnap([]Change{c})),
			want{LevelError, "specs/a/spec.md", 5, "duplicate requirement"})
	})
	t.Run("duplicate added is reported once against a main spec", func(t *testing.T) {
		src := md(
			"## ADDED Requirements",
			"### Requirement: A", "Users SHALL a.", "#### Scenario: s",
			"### Requirement: A", "Users SHALL a.", "#### Scenario: s",
		)
		c := testChange("c", map[string]string{"specs/auth/spec.md": src})
		ps := Validate(testSnap([]Change{c}, testSpec("auth", goodMain)))
		checkProblems(t, ps, want{LevelError, "specs/auth/spec.md", 5, "duplicate requirement"})
	})
	t.Run("modified and removed", func(t *testing.T) {
		src := md(
			"## MODIFIED Requirements",
			"### Requirement: Login", "Users SHALL log in.", "#### Scenario: s",
			"## REMOVED Requirements",
			"### Requirement: Login", "**Reason**: gone",
		)
		c := testChange("c", map[string]string{"specs/auth/spec.md": src})
		ps := Validate(testSnap([]Change{c}, testSpec("auth", goodMain)))
		checkProblems(t, ps, want{LevelError, "specs/auth/spec.md", 6, "more than one section"})
	})
	t.Run("added and modified", func(t *testing.T) {
		src := md(
			"## ADDED Requirements",
			"### Requirement: Fresh", "Users SHALL a.", "#### Scenario: s",
			"## MODIFIED Requirements",
			"### Requirement: Fresh", "Users SHALL a.", "#### Scenario: s",
		)
		c := testChange("c", map[string]string{"specs/auth/spec.md": src})
		ps := Validate(testSnap([]Change{c}, testSpec("auth", goodMain)))
		checkProblems(t, ps, want{LevelError, "specs/auth/spec.md", 6, "more than one section"})
	})
	t.Run("modified uses old rename name", func(t *testing.T) {
		src := md(
			"## RENAMED Requirements",
			"- FROM: `### Requirement: Login`",
			"- TO: `### Requirement: Sign in`",
			"## MODIFIED Requirements",
			"### Requirement: Login", "Users SHALL sign in.", "#### Scenario: s",
		)
		c := testChange("c", map[string]string{"specs/auth/spec.md": src})
		ps := Validate(testSnap([]Change{c}, testSpec("auth", goodMain)))
		checkProblems(t, ps, want{LevelError, "specs/auth/spec.md", 5, "new name"})
	})
	t.Run("rename collides with added", func(t *testing.T) {
		src := md(
			"## ADDED Requirements",
			"### Requirement: Sign in", "Users SHALL sign in.", "#### Scenario: s",
			"## RENAMED Requirements",
			"- FROM: `### Requirement: Login`",
			"- TO: `### Requirement: Sign in`",
		)
		c := testChange("c", map[string]string{"specs/auth/spec.md": src})
		ps := Validate(testSnap([]Change{c}, testSpec("auth", goodMain)))
		if len(ps) == 0 || !strings.Contains(dump(ps), "collides with an ADDED") {
			t.Errorf("want a collision error, got:\n%s", dump(ps))
		}
	})
	t.Run("unpaired rename entries", func(t *testing.T) {
		src := md(
			"## RENAMED Requirements",
			"- FROM: `### Requirement: Login`",
			"- FROM: `### Requirement: Session expiry`",
			"- TO: `### Requirement: Expiry`",
			"- TO: `### Requirement: Orphan`",
		)
		c := testChange("c", map[string]string{"specs/auth/spec.md": src})
		ps := Validate(testSnap([]Change{c}, testSpec("auth", goodMain)))
		checkProblems(t, ps,
			want{LevelError, "specs/auth/spec.md", 2, "no matching TO"},
			want{LevelError, "specs/auth/spec.md", 5, "no matching FROM"},
		)
	})
}

func TestValidateDeltaAgainstMain(t *testing.T) {
	main := testSpec("auth", goodMain)
	run := func(delta string, specs ...Spec) []Problem {
		c := testChange("c", map[string]string{"specs/auth/spec.md": delta})
		return Validate(testSnap([]Change{c}, specs...))
	}

	t.Run("valid modify remove rename add", func(t *testing.T) {
		src := md(
			"## ADDED Requirements",
			"### Requirement: Lockout", "Users SHALL be locked out.", "#### Scenario: s",
			"## MODIFIED Requirements",
			"### Requirement: Login", "Users SHALL log in with MFA.", "#### Scenario: ok",
			"## REMOVED Requirements",
			"### Requirement: Session expiry", "**Reason**: gone",
		)
		if ps := run(src, main); len(ps) != 0 {
			t.Errorf("want no problems, got:\n%s", dump(ps))
		}
	})
	t.Run("modify uses new name after rename", func(t *testing.T) {
		src := md(
			"## RENAMED Requirements",
			"- FROM: `### Requirement: Login`",
			"- TO: `### Requirement: Sign in`",
			"## MODIFIED Requirements",
			"### Requirement: Sign in", "Users SHALL sign in.", "#### Scenario: ok",
		)
		if ps := run(src, main); len(ps) != 0 {
			t.Errorf("want no problems, got:\n%s", dump(ps))
		}
	})
	t.Run("modified omits existing scenarios", func(t *testing.T) {
		src := md("## MODIFIED Requirements", "### Requirement: Login", "Users SHALL log in.", "#### Scenario: brand new")
		checkProblems(t, run(src, main),
			want{LevelError, "specs/auth/spec.md", 2, `omits scenario(s) the main spec still has: "ok"`})
	})
	t.Run("modified keeping scenarios may add more and reorder", func(t *testing.T) {
		src := md("## MODIFIED Requirements", "### Requirement: Login", "Users SHALL log in.",
			"#### Scenario: extra", "#### Scenario: OK")
		if ps := run(src, main); len(ps) != 0 {
			t.Errorf("want no problems, got:\n%s", dump(ps))
		}
	})
	t.Run("renamed then modified compares against the renamed requirement", func(t *testing.T) {
		src := md(
			"## RENAMED Requirements",
			"- FROM: `### Requirement: Login`",
			"- TO: `### Requirement: Sign in`",
			"## MODIFIED Requirements",
			"### Requirement: Sign in", "Users SHALL sign in.", "#### Scenario: other",
		)
		checkProblems(t, run(src, main),
			want{LevelError, "specs/auth/spec.md", 5, `omits scenario(s) the main spec still has: "ok"`})
	})
	t.Run("modified not found", func(t *testing.T) {
		src := md("## MODIFIED Requirements", "### Requirement: Nope", "Users SHALL x.", "#### Scenario: s")
		checkProblems(t, run(src, main), want{LevelError, "specs/auth/spec.md", 2, `"Nope" was not found in main spec auth`})
	})
	t.Run("near miss differing in case", func(t *testing.T) {
		src := md("## MODIFIED Requirements", "### Requirement: session expiry", "Sessions SHALL x.", "#### Scenario: s")
		checkProblems(t, run(src, main), want{LevelError, "specs/auth/spec.md", 2, `did you mean "Session expiry"`})
	})
	t.Run("surrounding whitespace is ignored", func(t *testing.T) {
		src := md("## MODIFIED Requirements", "### Requirement:   Login   ", "Users SHALL x.", "#### Scenario: ok")
		if ps := run(src, main); len(ps) != 0 {
			t.Errorf("want no problems, got:\n%s", dump(ps))
		}
	})
	t.Run("removing something absent is harmless", func(t *testing.T) {
		src := md("## REMOVED Requirements", "### Requirement: Nope", "**Reason**: x")
		if ps := run(src, main); len(ps) != 0 {
			t.Errorf("want no problems, got:\n%s", dump(ps))
		}
	})
	t.Run("removed near miss", func(t *testing.T) {
		src := md("## REMOVED Requirements", "### Requirement: session expiry", "**Reason**: x")
		checkProblems(t, run(src, main), want{LevelError, "specs/auth/spec.md", 2, `did you mean "Session expiry"`})
	})
	t.Run("rename source not found", func(t *testing.T) {
		src := md("## RENAMED Requirements", "- FROM: `### Requirement: Nope`", "- TO: `### Requirement: Other`")
		checkProblems(t, run(src, main), want{LevelError, "specs/auth/spec.md", 2, "RENAMED requirement"})
	})
	t.Run("rename target exists", func(t *testing.T) {
		src := md("## RENAMED Requirements", "- FROM: `### Requirement: Login`", "- TO: `### Requirement: Session expiry`")
		checkProblems(t, run(src, main), want{LevelError, "specs/auth/spec.md", 3, "already exists"})
	})
	t.Run("added already exists", func(t *testing.T) {
		src := md("## ADDED Requirements", "### Requirement: Login", "Users SHALL x.", "#### Scenario: s")
		checkProblems(t, run(src, main), want{LevelError, "specs/auth/spec.md", 2, "use MODIFIED"})
	})
	t.Run("new capability with MODIFIED", func(t *testing.T) {
		src := md("## MODIFIED Requirements", "### Requirement: Login", "Users SHALL x.", "#### Scenario: s")
		checkProblems(t, run(src), want{LevelError, "specs/auth/spec.md", 2, "only ADDED is allowed"})
	})
	t.Run("new capability with RENAMED", func(t *testing.T) {
		src := md("## RENAMED Requirements", "- FROM: `### Requirement: B`", "- TO: `### Requirement: C`")
		checkProblems(t, run(src), want{LevelError, "specs/auth/spec.md", 2, "only ADDED is allowed"})
	})
	t.Run("new capability with REMOVED is allowed", func(t *testing.T) {
		src := md("## REMOVED Requirements", "### Requirement: A", "**Reason**: x")
		if ps := run(src); len(ps) != 0 {
			t.Errorf("want no problems, got:\n%s", dump(ps))
		}
	})
	t.Run("new capability with only ADDED", func(t *testing.T) {
		src := md("## ADDED Requirements", "### Requirement: Login", "Users SHALL x.", "#### Scenario: s")
		if ps := run(src); len(ps) != 0 {
			t.Errorf("want no problems, got:\n%s", dump(ps))
		}
	})
}

func TestValidateMainSpec(t *testing.T) {
	check := func(t *testing.T, content string, wants ...want) {
		t.Helper()
		ps := Validate(&Snapshot{Exists: true, Specs: []Spec{testSpec("s", content)}})
		checkProblems(t, ps, wants...)
	}
	t.Run("good spec", func(t *testing.T) { check(t, goodMain) })
	t.Run("requirement without scenario or keyword", func(t *testing.T) {
		src := md(
			"## Purpose", "Covers things in enough words to pass the fifty character minimum.",
			"## Requirements",
			"### Requirement: Bare", "Users can do it.",
		)
		check(t, src,
			want{LevelError, "spec.md", 4, "at least one scenario"},
			want{LevelWarning, "spec.md", 4, "should contain SHALL or MUST"},
		)
	})
	t.Run("keyword must be a whole upper-case word", func(t *testing.T) {
		src := md(
			"## Purpose", "Covers things in enough words to pass the fifty character minimum.",
			"## Requirements",
			"### Requirement: Lower", "Users shall do it.", "#### Scenario: s",
			"### Requirement: Shallow", "SHALLOW counts as a substring.", "#### Scenario: s",
		)
		check(t, src,
			want{LevelWarning, "spec.md", 4, "should contain SHALL or MUST"},
			want{LevelWarning, "spec.md", 7, "should contain SHALL or MUST"},
		)
	})
	t.Run("requirement without text is an error", func(t *testing.T) {
		src := md(
			"## Purpose", "Covers things in enough words to pass the fifty character minimum.",
			"## Requirements", "### Requirement: Bare", "#### Scenario: s",
		)
		check(t, src, want{LevelError, "spec.md", 4, "has no text"})
	})
	t.Run("missing sections", func(t *testing.T) {
		check(t, "# Title\n\nJust text.\n",
			want{LevelError, "spec.md", 0, "missing ## Purpose"},
			want{LevelError, "spec.md", 0, "missing ## Requirements"},
		)
	})
	t.Run("no requirements", func(t *testing.T) {
		check(t, md("## Purpose", "Covers things in enough words to pass the fifty character minimum.", "## Requirements"),
			want{LevelError, "spec.md", 3, "at least one requirement"})
	})
	t.Run("empty purpose", func(t *testing.T) {
		check(t, md("## Purpose", "", "## Requirements", "### Requirement: A", "Users SHALL a.", "#### Scenario: s"),
			want{LevelError, "spec.md", 1, "Purpose section is empty"})
	})
	t.Run("short purpose warns", func(t *testing.T) {
		check(t, md("## Purpose", "Too short.", "## Requirements", "### Requirement: A", "Users SHALL a.", "#### Scenario: s"),
			want{LevelWarning, "spec.md", 1, "too brief"})
	})
	t.Run("archive placeholder warns", func(t *testing.T) {
		src := md(
			"## Purpose", "TBD - created by archiving change add-x. Update Purpose after archive.",
			"## Requirements", "### Requirement: A", "Users SHALL a.", "#### Scenario: s",
		)
		check(t, src, want{LevelWarning, "spec.md", 1, "placeholder"})
	})
	t.Run("delta headers and stray requirements", func(t *testing.T) {
		src := md(
			"## Purpose", "Covers things in enough words to pass the fifty character minimum.",
			"## Requirements", "### Requirement: A", "Users SHALL a.", "#### Scenario: s",
			"## ADDED Requirements", "### Requirement: B", "Users SHALL b.", "#### Scenario: s",
		)
		check(t, src,
			want{LevelError, "spec.md", 7, "belongs in a change's delta spec"},
			want{LevelError, "spec.md", 8, "outside the ## Requirements"},
		)
	})
}

func TestValidateEmptyArtifacts(t *testing.T) {
	c := testChange("c", map[string]string{
		"design.md":        "",
		"tasks.md":         "  \n\t\n",
		"specs/a/spec.md":  "\n",
		"proposal.md":      "## Why\nReal.\n",
		"notes/scratch.md": "",
	})
	ps := Validate(testSnap([]Change{c}, testSpec("empty", "")))
	if len(ps) != 4 {
		t.Fatalf("want 4 warnings, got:\n%s", dump(ps))
	}
	for _, p := range ps {
		if p.Level != LevelWarning || !strings.Contains(p.Message, "empty") {
			t.Errorf("unexpected problem %+v", p)
		}
	}
}

func TestValidateOrdering(t *testing.T) {
	c := testChange("c", map[string]string{
		"design.md": "",
		"specs/auth/spec.md": md(
			"## ADDED Requirements",
			"### Requirement: A", "Users SHALL a.",
			"### Requirement: B", "Users SHALL b.",
			"### Requirement: C", "Users SHALL c.", "#### Scenario: s",
		),
	})
	ps := Validate(testSnap([]Change{c}))
	var lines []int
	for i, p := range ps {
		if i > 0 && ps[i-1].Level == LevelWarning && p.Level == LevelError {
			t.Errorf("warning listed before an error:\n%s", dump(ps))
		}
		if p.Level == LevelError {
			lines = append(lines, p.Line)
		}
	}
	for i := 1; i < len(lines); i++ {
		if lines[i] < lines[i-1] {
			t.Errorf("errors not ordered by line: %v", lines)
		}
	}
	if last := ps[len(ps)-1]; last.Level != LevelWarning || last.File != "design.md" {
		t.Errorf("last = %+v, want the design.md warning", last)
	}
}

func TestProblemLocation(t *testing.T) {
	if got := (Problem{File: "a/spec.md", Line: 4}).Location(); got != "a/spec.md:4" {
		t.Errorf("Location = %q", got)
	}
	if got := (Problem{File: "design.md"}).Location(); got != "design.md" {
		t.Errorf("Location = %q", got)
	}
}

func TestSnapshotProblemQueries(t *testing.T) {
	s := &Snapshot{Problems: []Problem{
		{Level: LevelError, Subject: SubjectChange, ID: "a"},
		{Level: LevelWarning, Subject: SubjectChange, ID: "a"},
		{Level: LevelWarning, Subject: SubjectChange, ID: "b"},
		{Level: LevelError, Subject: SubjectSpec, ID: "a"},
	}}
	if n := len(s.ProblemsFor(SubjectChange, "a")); n != 2 {
		t.Errorf("ProblemsFor(change a) = %d, want 2", n)
	}
	if n := len(s.ProblemsFor(SubjectSpec, "a")); n != 1 {
		t.Errorf("ProblemsFor(spec a) = %d, want 1", n)
	}
	if s.ErrorCount() != 2 {
		t.Errorf("ErrorCount = %d, want 2", s.ErrorCount())
	}
	if !s.ChangeHasErrors("a") || s.ChangeHasErrors("b") || s.ChangeHasErrors("spec-only") {
		t.Error("ChangeHasErrors wrong")
	}
}

func TestLoadRecordsProblems(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "openspec", "changes", "c", "specs", "auth")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "spec.md"),
		[]byte("## ADDED Requirements\n### Requirement: A\nNo keyword.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := mustLoad(t, root)
	ps := s.ProblemsFor(SubjectChange, "c")
	if len(ps) != 2 {
		t.Fatalf("want 2 problems, got:\n%s", dump(ps))
	}
	for _, p := range ps {
		if p.File != "specs/auth/spec.md" {
			t.Errorf("file = %q, want forward-slash relative path", p.File)
		}
	}
}
