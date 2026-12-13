package main

import (
	"flag"
	"os"
	"path/filepath"
	"testing"
)

func TestResolveSessionsDeduplicatesAndPreservesOrder(t *testing.T) {
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	repoA := filepath.Join(base, "repo-a")
	repoB := filepath.Join(base, "repo-b")
	nestedA := filepath.Join(repoA, "internal", "pkg")
	for _, d := range []string{
		filepath.Join(repoA, "openspec"),
		nestedA,
		filepath.Join(repoB, "openspec"),
	} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	targets, err := resolveSessions([]string{repoA, nestedA, repoB, repoA})
	if err != nil {
		t.Fatalf("resolveSessions: %v", err)
	}
	if len(targets) != 2 {
		t.Fatalf("got %d targets (%+v), want 2", len(targets), targets)
	}
	if targets[0].Root != repoA || targets[1].Root != repoB {
		t.Errorf("targets = %+v, want [%s, %s]", targets, repoA, repoB)
	}
}

func TestParseArgsMixedFlagsAndMultiplePaths(t *testing.T) {
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	follow := fs.Bool("follow", false, "")
	portrait := fs.String("portrait", "auto", "")

	pos, err := parseArgs([]string{"/repo-a", "--follow", "/repo-b", "--portrait", "always"}, fs)
	if err != nil {
		t.Fatalf("parseArgs: %v", err)
	}
	if !*follow || *portrait != "always" {
		t.Errorf("flags: follow=%v portrait=%q", *follow, *portrait)
	}
	if len(pos) != 2 || pos[0] != "/repo-a" || pos[1] != "/repo-b" {
		t.Errorf("positional = %v, want [/repo-a /repo-b]", pos)
	}
}

func TestResolveTheme(t *testing.T) {
	if got, err := resolveTheme("", ""); err != nil || got != "default" {
		t.Fatalf("empty -> (%q, %v), want (default, nil)", got, err)
	}
	if got, err := resolveTheme("", "nord"); err != nil || got != "nord" {
		t.Fatalf("env fallback -> (%q, %v), want (nord, nil)", got, err)
	}
	if got, err := resolveTheme("Matte-Industrial", "nord"); err != nil || got != "matte-industrial" {
		t.Fatalf("flag precedence -> (%q, %v), want (matte-industrial, nil)", got, err)
	}
	if _, err := resolveTheme("neon-vapor", ""); err == nil {
		t.Fatal("expected error for unknown theme name")
	}
}
