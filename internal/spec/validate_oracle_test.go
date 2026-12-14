package spec

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// The OpenSpec CLI is used here as a test oracle only. The viewer never runs
// it; this test skips when it is not installed.

type cliIssue struct {
	Level   string `json:"level"`
	Message string `json:"message"`
}

type cliItem struct {
	ID     string     `json:"id"`
	Type   string     `json:"type"`
	Issues []cliIssue `json:"issues"`
}

// cliBad reports whether the CLI considers an item broken: it fails
// validation, or it says archive would refuse the delta. The one deliberate
// exception is "Change must have at least one delta", which would make every
// change look broken until its first delta exists (see lifecycle-aware scoping).
func (it cliItem) cliBad() bool {
	for _, is := range it.Issues {
		switch {
		case is.Level == "ERROR" && !strings.HasPrefix(is.Message, "Change must have at least one delta"):
			return true
		case is.Level == "INFO" && strings.HasPrefix(is.Message, "Archive would refuse this delta"):
			return true
		}
	}
	return false
}

func runCLIValidate(t *testing.T, root string) []cliItem {
	t.Helper()
	if _, err := exec.LookPath("openspec"); err != nil {
		t.Skip("openspec CLI not installed; skipping oracle comparison")
	}
	cmd := exec.Command("openspec", "validate", "--all", "--json", "--no-interactive")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "OPENSPEC_TELEMETRY=0", "DO_NOT_TRACK=1")
	out, err := cmd.Output()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		t.Skipf("cannot run openspec: %v", err)
	}
	var res struct {
		Items []cliItem `json:"items"`
	}
	if err := json.Unmarshal(out, &res); err != nil || len(res.Items) == 0 {
		t.Skipf("unexpected openspec output (%v): %.200s", err, out)
	}
	return res.Items
}

func ourBad(s *Snapshot, it cliItem) bool {
	kind := SubjectChange
	if it.Type == "spec" {
		kind = SubjectSpec
	}
	for _, p := range s.ProblemsFor(kind, it.ID) {
		if p.Level == LevelError {
			return true
		}
	}
	return false
}

func writeTree(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

const (
	oracleProposal = "## Why\nA reason that is long enough to satisfy the minimum length check.\n\n## What Changes\n- Something.\n"
	oracleScenario = "#### Scenario: s\n- **WHEN** x\n- **THEN** y\n"
	oraclePurpose  = "## Purpose\nCovers things in enough words to pass the fifty character minimum, fully.\n\n"
)

func TestValidateMatchesCLI(t *testing.T) {
	root := copyFixture(t)

	type tc struct {
		name string
		cap  string
		src  string
		bad  bool
	}
	req := func(name string) string {
		return "### Requirement: " + name + "\nUsers SHALL do it.\n" + oracleScenario
	}
	deltas := []tc{
		{"added-ok", "user-auth", "## ADDED Requirements\n" + req("Brand new"), false},
		{"added-no-keyword", "user-auth", "## ADDED Requirements\n### Requirement: Brand new\nUsers can do it.\n" + oracleScenario, false},
		{"added-shallow", "user-auth", "## ADDED Requirements\n### Requirement: Brand new\nThis is SHALLOW.\n" + oracleScenario, false},
		{"added-lowercase-shall", "user-auth", "## ADDED Requirements\n### Requirement: Brand new\nusers shall do it.\n" + oracleScenario, false},
		{"added-no-scenario", "user-auth", "## ADDED Requirements\n### Requirement: Brand new\nUsers SHALL do it.\n", true},
		{"added-no-text", "user-auth", "## ADDED Requirements\n### Requirement: Brand new\n" + oracleScenario, true},
		{"added-duplicate", "user-auth", "## ADDED Requirements\n" + req("Brand new") + req("Brand new"), true},
		{"modified-and-removed", "user-auth", "## MODIFIED Requirements\n" + req("Session expiry") + "## REMOVED Requirements\n### Requirement: Session expiry\n**Reason**: r\n**Migration**: m\n", true},
		{"no-operations", "user-auth", "Just prose.\n", true},
		{"empty-section", "user-auth", "## ADDED Requirements\n\nprose only\n", true},
		{"rename-without-to", "user-auth", "## RENAMED Requirements\n- FROM: `### Requirement: Session expiry`\n", true},
		{"modified-not-found", "user-auth", "## MODIFIED Requirements\n" + req("Nope"), true},
		{"modified-near-miss", "user-auth", "## MODIFIED Requirements\n" + req("session expiry"), true},
		{"added-exists", "user-auth", "## ADDED Requirements\n" + req("Session expiry"), true},
		{"removed-not-found-is-harmless", "user-auth", "## REMOVED Requirements\n### Requirement: Nope\n**Reason**: r\n**Migration**: m\n", false},
		{"removed-near-miss", "user-auth", "## REMOVED Requirements\n### Requirement: session expiry\n**Reason**: r\n**Migration**: m\n", true},
		{"rename-source-missing", "user-auth", "## RENAMED Requirements\n- FROM: `### Requirement: Nope`\n- TO: `### Requirement: Other`\n", true},
		{"rename-target-exists", "user-auth", "## RENAMED Requirements\n- FROM: `### Requirement: Session expiry`\n- TO: `### Requirement: Password login`\n", true},
		{"new-capability-added", "brand-new", "## ADDED Requirements\n" + req("A"), false},
		{"new-capability-modified", "brand-new", "## MODIFIED Requirements\n" + req("A"), true},
		{"new-capability-removed", "brand-new", "## REMOVED Requirements\n### Requirement: A\n**Reason**: r\n**Migration**: m\n", false},
		{"new-capability-renamed", "brand-new", "## RENAMED Requirements\n- FROM: `### Requirement: A`\n- TO: `### Requirement: B`\n", true},
	}
	for _, d := range deltas {
		id := "o-" + d.name
		writeTree(t, root, "openspec/changes/"+id+"/proposal.md", oracleProposal)
		writeTree(t, root, "openspec/changes/"+id+"/specs/"+d.cap+"/spec.md", d.src)
	}

	specs := []tc{
		{"main-ok", "", oraclePurpose + "## Requirements\n" + req("A"), false},
		{"main-no-keyword", "", oraclePurpose + "## Requirements\n### Requirement: A\nUsers can.\n" + oracleScenario, false},
		{"main-shallow", "", oraclePurpose + "## Requirements\n### Requirement: A\nThis is SHALLOW.\n" + oracleScenario, false},
		{"main-no-text", "", oraclePurpose + "## Requirements\n### Requirement: A\n" + oracleScenario, true},
		{"main-no-scenario", "", oraclePurpose + "## Requirements\n### Requirement: A\nUsers SHALL.\n", true},
		{"main-no-purpose", "", "## Requirements\n" + req("A"), true},
		{"main-empty-purpose", "", "## Purpose\n\n## Requirements\n" + req("A"), true},
		{"main-short-purpose", "", "## Purpose\nShort.\n\n## Requirements\n" + req("A"), false},
		{"main-tbd-purpose", "", "## Purpose\nTBD - created by archiving change add-x. Update Purpose after archive.\n\n## Requirements\n" + req("A"), false},
		{"main-no-requirements", "", oraclePurpose + "## Requirements\n", true},
		{"main-no-requirements-section", "", oraclePurpose, true},
		{"main-stray-requirement", "", oraclePurpose + "## Requirements\n" + req("A") + "## Other\n" + req("B"), true},
		{"main-delta-header", "", oraclePurpose + "## Requirements\n" + req("A") + "## ADDED Requirements\n" + req("B"), true},
	}
	for _, s := range specs {
		writeTree(t, root, "openspec/specs/o-"+s.name+"/spec.md", s.src)
	}

	items := runCLIValidate(t, root)
	snap := mustLoad(t, root)

	expect := map[string]bool{}
	for _, d := range deltas {
		expect["change:o-"+d.name] = d.bad
	}
	for _, s := range specs {
		expect["spec:o-"+s.name] = s.bad
	}

	seen := 0
	sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
	for _, it := range items {
		key := it.Type + ":" + it.ID
		cli, ours := it.cliBad(), ourBad(snap, it)
		if cli != ours {
			t.Errorf("%s: CLI bad=%v, viewer bad=%v\n  CLI issues: %+v\n  viewer problems:\n%s",
				key, cli, ours, it.Issues, dump(snap.ProblemsFor(subjectOf(it), it.ID)))
		}
		if want, ok := expect[key]; ok {
			seen++
			if cli != want {
				t.Errorf("%s: table expects bad=%v but the CLI reports bad=%v (%+v); the table or CLI version has drifted", key, want, cli, it.Issues)
			}
		}
	}
	if seen != len(expect) {
		t.Errorf("CLI reported %d of %d generated cases", seen, len(expect))
	}
}

func subjectOf(it cliItem) SubjectKind {
	if it.Type == "spec" {
		return SubjectSpec
	}
	return SubjectChange
}
