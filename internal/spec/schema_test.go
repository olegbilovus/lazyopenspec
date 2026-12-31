package spec

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestArtifactReadinessSpecDriven(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	t.Run("proposal only: proposal done, design/specs ready, tasks blocked", func(t *testing.T) {
		root := t.TempDir()
		writeFile(t, filepath.Join(root, "openspec", "changes", "draft", ".openspec.yaml"), "schema: spec-driven\n")
		writeFile(t, filepath.Join(root, "openspec", "changes", "draft", "proposal.md"), "## Why\nReason.\n")

		s := mustLoad(t, root)
		c, ok := s.FindChange("draft")
		if !ok {
			t.Fatal("change draft not found")
		}
		if c.EffectiveSchema != "spec-driven" {
			t.Fatalf("EffectiveSchema = %q, want spec-driven", c.EffectiveSchema)
		}
		want := []ArtifactStatus{
			{ID: "proposal", Generates: "proposal.md", State: StateDone, FirstMatch: "proposal.md", MatchCount: 1, IsGlob: false},
			{ID: "design", Generates: "design.md", State: StateReady, IsGlob: false},
			{ID: "specs", Generates: "specs/**/*.md", State: StateReady, IsGlob: true},
			{ID: "tasks", Generates: "tasks.md", State: StateBlocked, MissingDeps: []string{"design", "specs"}, IsGlob: false},
		}
		if !reflect.DeepEqual(c.ArtifactStatuses, want) {
			t.Fatalf("ArtifactStatuses =\n  %+v\nwant:\n  %+v", c.ArtifactStatuses, want)
		}
	})

	t.Run("dependencies do not gate done status", func(t *testing.T) {
		root := t.TempDir()
		writeFile(t, filepath.Join(root, "openspec", "changes", "skip-design", "proposal.md"), "## Why\nReason.\n")
		writeFile(t, filepath.Join(root, "openspec", "changes", "skip-design", "specs", "data-export", "spec.md"), "## ADDED Requirements\n")
		writeFile(t, filepath.Join(root, "openspec", "changes", "skip-design", "tasks.md"), "- [ ] 1.1 do\n")

		s := mustLoad(t, root)
		c, _ := s.FindChange("skip-design")
		wantStates := map[string]ArtifactState{
			"proposal": StateDone,
			"design":   StateReady,
			"specs":    StateDone,
			"tasks":    StateDone,
		}
		for _, st := range c.ArtifactStatuses {
			if st.State != wantStates[st.ID] {
				t.Errorf("%s: State = %v, want %v", st.ID, st.State, wantStates[st.ID])
			}
		}
	})

	t.Run("dotfiles excluded from glob patterns", func(t *testing.T) {
		root := t.TempDir()
		writeFile(t, filepath.Join(root, "openspec", "changes", "dot-only", "proposal.md"), "## Why\nReason.\n")
		writeFile(t, filepath.Join(root, "openspec", "changes", "dot-only", "specs", ".hidden", "spec.md"), "## ADDED Requirements\n")
		writeFile(t, filepath.Join(root, "openspec", "changes", "dot-only", "specs", ".draft.md"), "hidden\n")

		s := mustLoad(t, root)
		c, _ := s.FindChange("dot-only")
		for _, st := range c.ArtifactStatuses {
			if st.ID == "specs" && st.State != StateReady {
				t.Errorf("specs state = %v (matches=%d first=%q), want StateReady (dotfiles must not match glob)", st.State, st.MatchCount, st.FirstMatch)
			}
		}
	})
}

func TestCustomSchemaResolutionAndLiveInvalidation(t *testing.T) {
	xdg := t.TempDir()
	t.Setenv("XDG_DATA_HOME", xdg)

	// User-level XDG schema.
	writeFile(t, filepath.Join(xdg, "openspec", "schemas", "user-flow", "schema.yml"), md(
		"name: user-flow",
		"artifacts:",
		"  - id: brief",
		"    generates: brief.md",
		"  - id: plan",
		"    generates: plan.md",
		"    requires: [brief]",
	))

	root := t.TempDir()
	// Project-local custom schema.
	projectSchemaPath := filepath.Join(root, "openspec", "schemas", "rfc-flow", "schema.yaml")
	writeFile(t, projectSchemaPath, md(
		"name: rfc-flow",
		"artifacts:",
		"  - id: rollout",
		"    generates: rollout.md",
		"    requires: [architecture]",
		"  - id: rfc",
		"    generates: rfc.md",
		"  - id: architecture",
		"    generates: architecture.md",
		"    requires: [rfc]",
	))
	// Project config defaults to rfc-flow.
	writeFile(t, filepath.Join(root, "openspec", "config.yaml"), "schema: rfc-flow\n")

	// Change inheriting schema from config.yaml.
	writeFile(t, filepath.Join(root, "openspec", "changes", "inherit-config", "rfc.md"), "# RFC\n")
	// Change explicitly selecting user XDG schema.
	writeFile(t, filepath.Join(root, "openspec", "changes", "uses-user", ".openspec.yaml"), "schema: user-flow\n")
	writeFile(t, filepath.Join(root, "openspec", "changes", "uses-user", "brief.md"), "# Brief\n")
	// Change selecting unknown schema falls back to spec-driven graph.
	writeFile(t, filepath.Join(root, "openspec", "changes", "uses-unknown", ".openspec.yaml"), "schema: nonexistent\n")
	writeFile(t, filepath.Join(root, "openspec", "changes", "uses-unknown", "proposal.md"), "## Why\nFallback.\n")

	before := mustLoad(t, root)

	// Inherited project schema: rfc=done, architecture=ready, rollout=blocked([architecture]).
	c1, _ := before.FindChange("inherit-config")
	if c1.EffectiveSchema != "rfc-flow" {
		t.Fatalf("inherit-config EffectiveSchema = %q, want rfc-flow", c1.EffectiveSchema)
	}
	wantC1 := []ArtifactStatus{
		{ID: "rfc", Generates: "rfc.md", State: StateDone, FirstMatch: "rfc.md", MatchCount: 1},
		{ID: "architecture", Generates: "architecture.md", State: StateReady},
		{ID: "rollout", Generates: "rollout.md", State: StateBlocked, MissingDeps: []string{"architecture"}},
	}
	if !reflect.DeepEqual(c1.ArtifactStatuses, wantC1) {
		t.Fatalf("inherit-config statuses =\n  %+v\nwant:\n  %+v", c1.ArtifactStatuses, wantC1)
	}

	// User XDG schema.
	c2, _ := before.FindChange("uses-user")
	if c2.EffectiveSchema != "user-flow" {
		t.Fatalf("uses-user EffectiveSchema = %q, want user-flow", c2.EffectiveSchema)
	}
	if len(c2.ArtifactStatuses) != 2 || c2.ArtifactStatuses[0].ID != "brief" || c2.ArtifactStatuses[0].State != StateDone ||
		c2.ArtifactStatuses[1].ID != "plan" || c2.ArtifactStatuses[1].State != StateReady {
		t.Fatalf("uses-user statuses = %+v", c2.ArtifactStatuses)
	}

	// Unknown schema falls back to spec-driven while keeping declared name.
	c3, _ := before.FindChange("uses-unknown")
	if c3.EffectiveSchema != "nonexistent" || len(c3.ArtifactStatuses) != 4 || c3.ArtifactStatuses[0].ID != "proposal" {
		t.Fatalf("uses-unknown: schema=%q statuses=%+v", c3.EffectiveSchema, c3.ArtifactStatuses)
	}

	// Live edit to project schema.yaml invalidates cached changes on Refresh!
	writeFile(t, projectSchemaPath, md(
		"name: rfc-flow",
		"artifacts:",
		"  - id: rfc",
		"    generates: rfc.md",
		"  - id: checklist",
		"    generates: checklist.md",
		"    requires: [rfc]",
	))
	later := time.Now().Add(2 * time.Second)
	_ = bumpTime(t, projectSchemaPath, later)

	after := requireRefresh(t, before)
	c1After, _ := after.FindChange("inherit-config")
	if len(c1After.ArtifactStatuses) != 2 || c1After.ArtifactStatuses[1].ID != "checklist" || c1After.ArtifactStatuses[1].State != StateReady {
		t.Fatalf("after schema edit, inherit-config statuses = %+v, want [rfc(done), checklist(ready)]", c1After.ArtifactStatuses)
	}

	// Live edit to config.yaml invalidates cached changes on Refresh!
	cfgPath := filepath.Join(root, "openspec", "config.yaml")
	writeFile(t, cfgPath, "schema: user-flow\n")
	_ = bumpTime(t, cfgPath, later.Add(2*time.Second))
	afterCfg := requireRefresh(t, after)
	c1Cfg, _ := afterCfg.FindChange("inherit-config")
	if c1Cfg.EffectiveSchema != "user-flow" || len(c1Cfg.ArtifactStatuses) != 2 || c1Cfg.ArtifactStatuses[0].ID != "brief" {
		t.Fatalf("after config edit, inherit-config = schema %q statuses %+v", c1Cfg.EffectiveSchema, c1Cfg.ArtifactStatuses)
	}
}

func TestTopoSortCycleRemnantsNeverHang(t *testing.T) {
	in := []ArtifactSpec{
		{ID: "a", Generates: "a.md", Requires: []string{"b"}},
		{ID: "b", Generates: "b.md", Requires: []string{"a"}},
		{ID: "root", Generates: "root.md"},
	}
	got := topoSortArtifacts(in)
	ids := []string{got[0].ID, got[1].ID, got[2].ID}
	want := []string{"root", "a", "b"}
	if !reflect.DeepEqual(ids, want) {
		t.Fatalf("topoSortArtifacts(cycle) = %v, want %v", ids, want)
	}
}

func TestMatchSchemaPattern(t *testing.T) {
	tests := []struct {
		pat, rel string
		want     bool
	}{
		{"proposal.md", "proposal.md", true},
		{"proposal.md", "design.md", false},
		{"specs/**/*.md", "specs/auth/spec.md", true},
		{"specs/**/*.md", "specs/web/auth/spec.md", true},
		{"specs/**/*.md", "specs/foo.md", true},
		{"specs/**/*.md", "specs/.hidden/spec.md", false},
		{"specs/**/*.md", "specs/.draft.md", false},
		{"docs/*.md", "docs/a.md", true},
		{"docs/*.md", "docs/sub/a.md", false},
		{"**/*.md", "a.md", true},
		{"**/*.md", "a/b/c.md", true},
	}
	for _, tt := range tests {
		if got := matchSchemaPattern(tt.pat, tt.rel); got != tt.want {
			t.Errorf("matchSchemaPattern(%q, %q) = %v, want %v", tt.pat, tt.rel, got, tt.want)
		}
	}
}

func bumpTime(t *testing.T, p string, ts time.Time) time.Time {
	t.Helper()
	if err := touchChtimes(p, ts); err != nil {
		t.Fatal(err)
	}
	return ts
}
