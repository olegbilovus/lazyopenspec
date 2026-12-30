package main

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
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

func TestResolveOLEDBlack(t *testing.T) {
	tests := []struct {
		name    string
		flagSet bool
		flagVal bool
		envVal  string
		want    bool
		wantErr bool
	}{
		{name: "default off", want: false},
		{name: "flag on", flagSet: true, flagVal: true, want: true},
		{name: "env 1", envVal: "1", want: true},
		{name: "env true", envVal: "true", want: true},
		{name: "env trimmed true", envVal: "  TRUE  ", want: true},
		{name: "env 0", envVal: "0", want: false},
		{name: "env false", envVal: "false", want: false},
		{name: "explicit flag false overrides env 1", flagSet: true, flagVal: false, envVal: "1", want: false},
		{name: "explicit flag true overrides invalid env", flagSet: true, flagVal: true, envVal: "maybe", want: true},
		{name: "invalid env rejected", envVal: "maybe", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := resolveOLEDBlack(tc.flagSet, tc.flagVal, tc.envVal)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("resolveOLEDBlack(%v, %v, %q) = (%v, nil), want error", tc.flagSet, tc.flagVal, tc.envVal, got)
				}
				if !strings.Contains(err.Error(), "LAZYOPENSPEC_OLED") {
					t.Errorf("error %q should mention LAZYOPENSPEC_OLED", err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("resolveOLEDBlack(%v, %v, %q) unexpected error: %v", tc.flagSet, tc.flagVal, tc.envVal, err)
			}
			if got != tc.want {
				t.Errorf("resolveOLEDBlack(%v, %v, %q) = %v, want %v", tc.flagSet, tc.flagVal, tc.envVal, got, tc.want)
			}
		})
	}
}

func TestParseArgsOLEDFlagVisit(t *testing.T) {
	check := func(args []string, envVal string, want bool) {
		t.Helper()
		fs := flag.NewFlagSet("test", flag.ContinueOnError)
		oledFlag := fs.Bool("oled-black", false, "")
		if _, err := parseArgs(args, fs); err != nil {
			t.Fatalf("parseArgs(%v): %v", args, err)
		}
		visited := false
		fs.Visit(func(f *flag.Flag) {
			if f.Name == "oled-black" {
				visited = true
			}
		})
		got, err := resolveOLEDBlack(visited, *oledFlag, envVal)
		if err != nil {
			t.Fatalf("resolveOLEDBlack(%v, %v, %q): %v", visited, *oledFlag, envVal, err)
		}
		if got != want {
			t.Errorf("args=%v env=%q -> %v, want %v", args, envVal, got, want)
		}
	}

	check([]string{"/repo"}, "", false)
	check([]string{"/repo", "--oled-black"}, "", true)
	check([]string{"/repo"}, "1", true)
	check([]string{"/repo", "--oled-black=false"}, "1", false)
}
