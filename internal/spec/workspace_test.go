package spec

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func touchChtimes(path string, ts time.Time) error {
	return os.Chtimes(path, ts, ts)
}

func TestFindRootWorkspaceDiscovery(t *testing.T) {
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	t.Run("inside workspace without openspec dir", func(t *testing.T) {
		ws := filepath.Join(base, "ws-only")
		writeFile(t, filepath.Join(ws, ".openspec-workspace", "view.yaml"), "version: 1\nname: platform\n")
		nested := filepath.Join(ws, "changes", "add-sso")
		if err := os.MkdirAll(nested, 0o755); err != nil {
			t.Fatal(err)
		}
		got, err := FindRoot(nested)
		if err != nil || got != ws {
			t.Fatalf("FindRoot(%q) = %q, %v; want %q", nested, got, err, ws)
		}
	})

	t.Run("workspace wins over shallower openspec dir", func(t *testing.T) {
		parent := filepath.Join(base, "parent-repo")
		if err := os.MkdirAll(filepath.Join(parent, "openspec"), 0o755); err != nil {
			t.Fatal(err)
		}
		ws := filepath.Join(parent, "ws")
		writeFile(t, filepath.Join(ws, ".openspec-workspace", "view.yaml"), "version: 1\nname: nested-ws\n")
		start := filepath.Join(ws, "changes", "demo")
		if err := os.MkdirAll(start, 0o755); err != nil {
			t.Fatal(err)
		}
		got, err := FindRoot(start)
		if err != nil || got != ws {
			t.Fatalf("FindRoot(%q) = %q, %v; want %q", start, got, err, ws)
		}
	})

	t.Run("workspace wins at equal depth with openspec dir", func(t *testing.T) {
		both := filepath.Join(base, "both")
		if err := os.MkdirAll(filepath.Join(both, "openspec"), 0o755); err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(both, ".openspec-workspace", "view.yaml"), "version: 1\nname: dual\n")
		got, err := FindRoot(both)
		if err != nil || got != both {
			t.Fatalf("FindRoot(%q) = %q, %v; want %q", both, got, err, both)
		}
		s := mustLoad(t, both)
		if s.Workspace == nil || s.Workspace.Name != "dual" {
			t.Fatalf("expected workspace mode at equal depth, got Workspace=%+v", s.Workspace)
		}
	})

	t.Run("linked repo inside workspace resolves to repo root", func(t *testing.T) {
		ws := filepath.Join(base, "outer-ws")
		writeFile(t, filepath.Join(ws, ".openspec-workspace", "view.yaml"), "version: 1\nname: outer\n")
		repo := filepath.Join(ws, "repos", "web")
		if err := os.MkdirAll(filepath.Join(repo, "openspec"), 0o755); err != nil {
			t.Fatal(err)
		}
		src := filepath.Join(repo, "src")
		if err := os.MkdirAll(src, 0o755); err != nil {
			t.Fatal(err)
		}
		got, err := FindRoot(src)
		if err != nil || got != repo {
			t.Fatalf("FindRoot(%q) = %q, %v; want %q", src, got, err, repo)
		}
	})

	t.Run("global app-data dir containing workspace marker is skipped", func(t *testing.T) {
		globalParent := filepath.Join(base, "xdg-data-ws")
		writeFile(t, filepath.Join(globalParent, ".openspec-workspace", "view.yaml"), "version: 1\nname: global\n")
		t.Setenv("XDG_DATA_HOME", globalParent)
		child := filepath.Join(globalParent, "scratch")
		if err := os.MkdirAll(child, 0o755); err != nil {
			t.Fatal(err)
		}
		got, err := FindRoot(child)
		if err != nil || got != child {
			t.Fatalf("FindRoot(%q) = %q, %v; want %q", child, got, err, child)
		}
	})
}

func TestLoadWorkspaceScopedInventoryAreaSpecsAndLinks(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	ws := t.TempDir()

	writeFile(t, filepath.Join(ws, ".openspec-workspace", "view.yaml"), md(
		"version: 1",
		"name: platform",
		"links:",
		"  web: ./repos/web",
		"  api: ./repos/api",
		"  legacy: null",
	))
	writeFile(t, filepath.Join(ws, "changes", "add-sso", ".openspec.yaml"), md(
		"created: 2026-10-13",
		"goal: Unified SSO login across web and api",
		"affected_areas: [web, api]",
		"initiative: { store: core, id: q4-auth }",
	))
	writeFile(t, filepath.Join(ws, "changes", "add-sso", "proposal.md"), md(
		"# Change: Unified SSO",
		"",
		"## Why",
		"Teams need one login.",
		"",
		"## What Changes",
		"- **BREAKING** Require SSO token on API calls.",
	))
	writeFile(t, filepath.Join(ws, "specs", "web", "auth", "spec.md"), md(
		"# Web Auth Specification",
		"",
		"## Purpose",
		"Handles browser authentication and session cookies for the web application.",
		"",
		"## Requirements",
		"### Requirement: SSO redirect",
		"The system SHALL redirect unauthenticated requests to the identity provider.",
		"",
		"#### Scenario: Unauthenticated request",
		"- **WHEN** a user opens the app",
		"- **THEN** the app redirects to SSO",
	))
	// Unrelated sibling directories must NOT be walked or appear in the fingerprint.
	unrelated := filepath.Join(ws, "repos", "web", "openspec", "changes", "repo-only", "proposal.md")
	writeFile(t, unrelated, "## Why\nRepo change.\n")
	nodeMod := filepath.Join(ws, "node_modules", "pkg", "index.js")
	writeFile(t, nodeMod, "module.exports = {};\n")

	s := mustLoad(t, ws)
	if !s.Exists || s.Dir != ws {
		t.Fatalf("Exists=%v Dir=%q, want true / %q", s.Exists, s.Dir, ws)
	}
	if s.Workspace == nil {
		t.Fatal("Workspace = nil")
	}
	if s.Workspace.Name != "platform" || s.Workspace.ViewPath != filepath.Join(ws, ".openspec-workspace", "view.yaml") {
		t.Fatalf("Workspace = %+v", s.Workspace)
	}
	wantLinks := []WorkspaceLink{
		{Name: "api", Path: filepath.Join(ws, "repos", "api")},
		{Name: "web", Path: filepath.Join(ws, "repos", "web")},
	}
	if !reflect.DeepEqual(s.Workspace.Links, wantLinks) {
		t.Fatalf("Links = %+v, want %+v", s.Workspace.Links, wantLinks)
	}
	// Fallback config exposes view.yaml when config.yaml is absent.
	if s.Config == nil || s.Config.Name != "view.yaml" || s.Config.Path != s.Workspace.ViewPath {
		t.Fatalf("Config = %+v, want view.yaml fallback", s.Config)
	}
	// Change defaults to workspace-planning schema and parses metadata/title/breaking.
	c, ok := s.FindChange("add-sso")
	if !ok {
		t.Fatal("add-sso change missing")
	}
	if c.EffectiveSchema != "workspace-planning" {
		t.Errorf("EffectiveSchema = %q, want workspace-planning", c.EffectiveSchema)
	}
	if c.Title != "Unified SSO" || !c.Breaking {
		t.Errorf("Title=%q Breaking=%v, want Unified SSO / true", c.Title, c.Breaking)
	}
	if c.Meta.Goal != "Unified SSO login across web and api" ||
		!reflect.DeepEqual(c.Meta.AffectedAreas, []string{"web", "api"}) ||
		c.Meta.Initiative == nil || c.Meta.Initiative.Store != "core" || c.Meta.Initiative.ID != "q4-auth" {
		t.Errorf("Meta = %+v", c.Meta)
	}
	if c.MetaFile == nil || c.MetaFile.Name != ".openspec.yaml" {
		t.Errorf("MetaFile = %+v", c.MetaFile)
	}
	// Area spec loaded with ID "web/auth".
	sp, ok := s.FindSpec("web/auth")
	if !ok || sp.Requirements != 1 || sp.Scenarios != 1 {
		t.Fatalf("area spec web/auth = %+v, ok=%v", sp, ok)
	}
	// Unrelated directories must not be present in fingerprint.
	for _, p := range []string{unrelated, nodeMod, filepath.Join(ws, "repos"), filepath.Join(ws, "node_modules")} {
		if _, found := s.fingerprint[p]; found {
			t.Errorf("unrelated path %q unexpectedly walked into workspace fingerprint", p)
		}
	}

	// Incremental unchanged refresh returns identical snapshot pointer.
	same, err := Refresh(ws, s)
	if err != nil || same != s {
		t.Fatalf("unchanged workspace Refresh returned new snapshot or err %v", err)
	}

	// Adding config.yaml takes precedence over view.yaml fallback on refresh.
	cfgPath := filepath.Join(ws, "config.yaml")
	writeFile(t, cfgPath, "schema: spec-driven\n")
	afterCfg := requireRefresh(t, s)
	if afterCfg.Config == nil || afterCfg.Config.Name != "config.yaml" {
		t.Fatalf("after adding config.yaml: Config = %+v", afterCfg.Config)
	}
	c2, _ := afterCfg.FindChange("add-sso")
	if c2.EffectiveSchema != "spec-driven" {
		t.Errorf("after adding config.yaml: EffectiveSchema = %q, want spec-driven", c2.EffectiveSchema)
	}

	// Unreadable unrelated directory does not interfere with workspace scan on POSIX.
	if runtime.GOOS != "windows" && os.Geteuid() != 0 {
		locked := filepath.Join(ws, "secret-unrelated")
		if err := os.MkdirAll(locked, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(locked, 0); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
		if _, err := Load(ws); err != nil {
			t.Fatalf("Load(ws) failed with unreadable unrelated dir: %v", err)
		}
	}
}
