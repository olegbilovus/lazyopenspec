package spec

import (
	"reflect"
	"testing"
)

func TestParseChangeMeta(t *testing.T) {
	t.Run("inline forms with comments and quotes", func(t *testing.T) {
		src := "" +
			"# comment\r\n" +
			"schema: \"workspace-planning\" # inline comment\r\n" +
			"created: '2026-10-13'\r\n" +
			"goal: \"Add #hash support & 'quotes'\" # trailing\r\n" +
			"affected_areas: [web, \"api\", 'mobile'] # areas\r\n" +
			"initiative: { store: core, id: q4-search } # init\r\n"
		got := ParseChangeMeta(src)
		want := ChangeMeta{
			Schema:        "workspace-planning",
			Created:       "2026-10-13",
			Goal:          "Add #hash support & 'quotes'",
			AffectedAreas: []string{"web", "api", "mobile"},
			Initiative:    &InitiativeRef{Store: "core", ID: "q4-search"},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("ParseChangeMeta() =\n  %+v\nwant:\n  %+v", got, want)
		}
	})

	t.Run("block forms for affected_areas and initiative", func(t *testing.T) {
		src := md(
			"schema: spec-driven",
			"created: 2026-11-01",
			"goal: >-",
			"  Coordinate rollout",
			"  across services",
			"affected_areas:",
			"  - web",
			"  - api # backend",
			"initiative:",
			"  store: platform-store",
			"  id: unified-auth",
		)
		got := ParseChangeMeta(src)
		want := ChangeMeta{
			Schema:        "spec-driven",
			Created:       "2026-11-01",
			Goal:          "Coordinate rollout across services",
			AffectedAreas: []string{"web", "api"},
			Initiative:    &InitiativeRef{Store: "platform-store", ID: "unified-auth"},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("ParseChangeMeta() =\n  %+v\nwant:\n  %+v", got, want)
		}
	})

	t.Run("zero-indented block sequence for affected_areas", func(t *testing.T) {
		src := md(
			"schema: spec-driven",
			"affected_areas:",
			"- web",
			"- cli",
		)
		got := ParseChangeMeta(src)
		if !reflect.DeepEqual(got.AffectedAreas, []string{"web", "cli"}) {
			t.Fatalf("AffectedAreas = %v, want [web cli]", got.AffectedAreas)
		}
	})

	t.Run("empty or null initiative stays nil", func(t *testing.T) {
		src := md(
			"schema: spec-driven",
			"initiative: null",
			"goal: ~",
		)
		got := ParseChangeMeta(src)
		if got.Initiative != nil || got.Goal != "" || got.Schema != "spec-driven" {
			t.Fatalf("got %+v", got)
		}
	})
}

func TestParseConfigSchema(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"empty", "", ""},
		{"standard", "schema: spec-driven\ncontext: |\n  schema: nested-ignored\n", "spec-driven"},
		{"custom with malformed lines", ":::broken\n  [unclosed\nschema: 'rfc-flow' # custom\nrules: {bad\n", "rfc-flow"},
		{"CRLF and double quotes", "context: |\r\n  hello\r\nschema: \"team-flow\"\r\n", "team-flow"},
		{"commented out", "# schema: spec-driven\n", ""},
		{"null value", "schema: null\n", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ParseConfigSchema(tt.src); got != tt.want {
				t.Errorf("ParseConfigSchema() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseSchemaYAML(t *testing.T) {
	t.Run("mixed inline and block requires with apply", func(t *testing.T) {
		src := "" +
			"name: rfc-flow\r\n" +
			"description: \"RFC #1 workflow\" # comment\r\n" +
			"artifacts:\r\n" +
			"  - id: rfc\r\n" +
			"    generates: rfc.md\r\n" +
			"    requires: []\r\n" +
			"  - id: architecture\r\n" +
			"    generates: architecture.md\r\n" +
			"    requires: [rfc]\r\n" +
			"  - id: rollout\r\n" +
			"    generates: \"rollout/**/*.md\"\r\n" +
			"    requires:\r\n" +
			"      - rfc\r\n" +
			"      - architecture # needs arch\r\n" +
			"apply:\r\n" +
			"  requires:\r\n" +
			"    - rollout\r\n" +
			"  tracks: rollout.md\r\n"
		got, ok := ParseSchemaYAML(src)
		if !ok {
			t.Fatal("ParseSchemaYAML() ok = false")
		}
		want := SchemaSpec{
			Name:        "rfc-flow",
			Description: "RFC #1 workflow",
			Artifacts: []ArtifactSpec{
				{ID: "rfc", Generates: "rfc.md"},
				{ID: "architecture", Generates: "architecture.md", Requires: []string{"rfc"}},
				{ID: "rollout", Generates: "rollout/**/*.md", Requires: []string{"rfc", "architecture"}},
			},
			Apply: ApplySpec{
				Requires: []string{"rollout"},
				Tracks:   "rollout.md",
			},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("ParseSchemaYAML() =\n  %+v\nwant:\n  %+v", got, want)
		}
	})

	t.Run("empty or artifact-less returns false", func(t *testing.T) {
		if _, ok := ParseSchemaYAML("name: broken\n"); ok {
			t.Fatal("expected ok=false when no artifacts present")
		}
	})
}

func TestParseWorkspaceView(t *testing.T) {
	t.Run("block links with null, tilde, empty, quotes, and Windows path", func(t *testing.T) {
		src := "" +
			"version: 1\r\n" +
			"name: \"platform\" # main workspace\r\n" +
			"links:\r\n" +
			"  web: ./repos/web # frontend\r\n" +
			"  api: '../services/api'\r\n" +
			"  win: C:\\repos\\win-app\r\n" +
			"  legacy: null\r\n" +
			"  tilde_skip: ~\r\n" +
			"  empty_skip: \"\"\r\n"
		got := ParseWorkspaceView(src)
		want := WorkspaceView{
			Version: 1,
			Name:    "platform",
			Links: []WorkspaceLink{
				{Name: "api", Path: "../services/api"},
				{Name: "web", Path: "./repos/web"},
				{Name: "win", Path: `C:\repos\win-app`},
			},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("ParseWorkspaceView() =\n  %+v\nwant:\n  %+v", got, want)
		}
	})

	t.Run("inline links map", func(t *testing.T) {
		src := "version: 1\nname: mono\nlinks: { zed: ./z, alpha: ./a, gone: null }\n"
		got := ParseWorkspaceView(src)
		want := WorkspaceView{
			Version: 1,
			Name:    "mono",
			Links: []WorkspaceLink{
				{Name: "alpha", Path: "./a"},
				{Name: "zed", Path: "./z"},
			},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("ParseWorkspaceView() =\n  %+v\nwant:\n  %+v", got, want)
		}
	})
}
