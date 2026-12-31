package ui

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/olegbilovus/lazyopenspec/internal/gitx"
	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

func TestCustomSchemaChipsInitialsAndClicks(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	root := t.TempDir()
	writeRepoFile(t, root, "openspec/schemas/rfc-flow/schema.yaml", strings.Join([]string{
		"name: rfc-flow",
		"artifacts:",
		"  - id: rfc",
		"    generates: rfc.md",
		"  - id: architecture",
		"    generates: architecture.md",
		"    requires: [rfc]",
		"  - id: rollout",
		"    generates: rollout.md",
		"    requires: [architecture]",
	}, "\n")+"\n")
	writeRepoFile(t, root, "openspec/config.yaml", "schema: rfc-flow\n")
	writeRepoFile(t, root, "openspec/changes/edge-cache/.openspec.yaml", "schema: rfc-flow\ngoal: Cache hot reads at the edge\n")
	writeRepoFile(t, root, "openspec/changes/edge-cache/rfc.md", "# Edge Cache RFC\n\nDetails.\n")
	writeRepoFile(t, root, "openspec/changes/edge-cache/notes.md", "# Notes\n")

	m := repoModel(t, root, 140, 40)
	w, _ := m.mainInner()
	g := m.geometry()

	// Row 1 shows effective schema; Row 2 falls back to .openspec.yaml goal.
	header := m.changeHeader(m.target().change, w)
	if !strings.Contains(ansi.Strip(header[0]), "rfc-flow") {
		t.Errorf("header row 1 missing schema rfc-flow: %q", ansi.Strip(header[0]))
	}
	if !strings.Contains(ansi.Strip(header[1]), "Cache hot reads at the edge") {
		t.Errorf("header row 2 missing goal fallback: %q", ansi.Strip(header[1]))
	}

	// Row 3 shows topological chips: ✓ rfc (done), ○ architecture (ready), ◌ rollout (blocked).
	row3, hits := m.changeHeaderRow3(m.target().change, w)
	plain3 := ansi.Strip(row3)
	for _, want := range []string{"✓ rfc", "○ architecture", "◌ rollout"} {
		if !strings.Contains(plain3, want) {
			t.Errorf("row 3 missing %q: %q", want, plain3)
		}
	}
	if !(strings.Index(plain3, "✓ rfc") < strings.Index(plain3, "○ architecture") &&
		strings.Index(plain3, "○ architecture") < strings.Index(plain3, "◌ rollout")) {
		t.Errorf("row 3 chips out of topological order: %q", plain3)
	}
	// Only ✓ rfc is clickable.
	if len(hits) != 1 || hits[0].tabKey != "rfc.md" {
		t.Fatalf("hits = %+v, want single hit for rfc.md", hits)
	}

	// Switch to notes.md first, then click ✓ rfc -> switches back to rfc.md.
	m.tabs[m.target().key()] = "notes.md"
	m = step(t, m, tea.MouseClickMsg{X: g.main.x + 1 + hits[0].x0, Y: g.main.y + 3, Button: tea.MouseLeft})
	if cur, _ := m.currentTab(m.target()); cur.key != "rfc.md" {
		t.Fatalf("clicking ✓ rfc opened %q, want rfc.md", cur.key)
	}

	// Clicking ready (○ architecture) or blocked (◌ rollout) leaves tab unchanged.
	archCol := strings.Index(plain3, "○ architecture")
	rollCol := strings.Index(plain3, "◌ rollout")
	m.tabs[m.target().key()] = "notes.md"
	m = step(t, m, tea.MouseClickMsg{X: g.main.x + 1 + archCol, Y: g.main.y + 3, Button: tea.MouseLeft})
	m = step(t, m, tea.MouseClickMsg{X: g.main.x + 1 + rollCol, Y: g.main.y + 3, Button: tea.MouseLeft})
	if cur, _ := m.currentTab(m.target()); cur.key != "notes.md" {
		t.Fatalf("clicking ready/blocked chips changed tab to %q", cur.key)
	}

	// List row shows custom initials "RAR" (rfc, architecture, rollout).
	listRow := ansi.Strip(m.renderRow(panelChanges, 0, 56, false, false))
	if !strings.Contains(listRow, "RAR") {
		t.Errorf("list row missing custom initials RAR: %q", listRow)
	}
}

func TestBreakingBadgeTitleMetadataAndAlignment(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	root := t.TempDir()
	writeRepoFile(t, root, "openspec/changes/alpha-breaking/.openspec.yaml", strings.Join([]string{
		"schema: spec-driven",
		"affected_areas: [web, api]",
		"initiative: { store: core, id: search-v2 }",
	}, "\n")+"\n")
	writeRepoFile(t, root, "openspec/changes/alpha-breaking/proposal.md", strings.Join([]string{
		"# Change: Full-text task search",
		"",
		"## Why",
		"Faster search for large teams.",
		"",
		"## What Changes",
		"- **BREAKING** Replace v1 search endpoint",
	}, "\n")+"\n")
	writeRepoFile(t, root, "openspec/changes/beta-normal/proposal.md", "## Why\nNormal change.\n\n## What Changes\n- Safe edit.\n")
	writeRepoFile(t, root, "openspec/changes/archive/2026-10-01-old-breaking/proposal.md", "## Why\nOld.\n\n## What Changes\n- **BREAKING** Dropped v0\n")

	m := repoModel(t, root, 140, 40)
	w, _ := m.mainInner()

	// Header shows distinct title, bold red BREAKING badge, areas, and initiative.
	header := m.changeHeader(m.target().change, w)
	plain0 := ansi.Strip(header[0])
	plain1 := ansi.Strip(header[1])
	if !strings.Contains(plain0, "alpha-breaking") || !strings.Contains(plain0, "BREAKING") || !strings.Contains(plain0, "Full-text task search") {
		t.Errorf("header row 1 = %q", plain0)
	}
	if !hasSGRParam(header[0], "1") {
		t.Errorf("header row 1 missing bold SGR for BREAKING: %q", header[0])
	}
	if !strings.Contains(plain1, "areas: web, api") || !strings.Contains(plain1, "initiative: core/search-v2") {
		t.Errorf("header row 2 missing metadata: %q", plain1)
	}
	if !hasSGRParam(header[1], "3") {
		t.Errorf("header row 2 missing italic SGR for summary: %q", header[1])
	}

	// Row 3 shows spec-driven readiness: ✓ proposal, ○ design, ○ specs, ◌ tasks.
	row3, _ := m.changeHeaderRow3(m.target().change, w)
	plain3 := ansi.Strip(row3)
	for _, want := range []string{"✓ proposal", "○ design", "○ specs", "◌ tasks"} {
		if !strings.Contains(plain3, want) {
			t.Errorf("row 3 missing %q: %q", want, plain3)
		}
	}

	// List rows: BRK appears left of PDST, keeping PDST aligned across breaking and non-breaking rows.
	displayCol := func(s, sub string) int {
		idx := strings.Index(s, sub)
		if idx < 0 {
			return -1
		}
		return ansi.StringWidth(s[:idx])
	}
	for _, rowW := range []int{56, 36, 34} {
		brkRow := ansi.Strip(m.renderRow(panelChanges, 0, rowW, false, false))
		normRow := ansi.Strip(m.renderRow(panelChanges, 1, rowW, false, false))
		brkCol := displayCol(brkRow, "BRK")
		pdstBrk := displayCol(brkRow, "PDST")
		pdstNorm := displayCol(normRow, "PDST")
		if brkCol < 0 || brkCol >= pdstBrk {
			t.Fatalf("width %d: expected BRK left of PDST in %q", rowW, brkRow)
		}
		if pdstBrk != pdstNorm {
			t.Fatalf("width %d: PDST misaligned: breaking=%d (%q) vs normal=%d (%q)", rowW, pdstBrk, brkRow, pdstNorm, normRow)
		}
	}

	// Archive row also shows BRK badge.
	archRow := ansi.Strip(m.renderRow(panelArchive, 0, 56, false, false))
	if !strings.Contains(archRow, "BRK PDST") {
		t.Errorf("archive breaking row = %q, want 'BRK PDST'", archRow)
	}

	// Breaking change with a validation warning keeps clickable badge span aligned on "!1".
	writeRepoFile(t, root, "openspec/changes/alpha-breaking/design.md", "")
	m2 := repoModel(t, root, 120, 40)
	content := m2.geometry().listContent(panelChanges)
	_, _, _, spans := m2.listRowRight(panelChanges, 0, content.w)
	if len(spans) != 1 {
		t.Fatalf("expected 1 diagnostic span on breaking+warning row, got %+v", spans)
	}
	rendered := ansi.Strip(m2.renderRow(panelChanges, 0, content.w, false, false))
	if got := cutWidth(rendered, spans[0].x0, spans[0].x1, m2.widthMethod); got != "!1" {
		t.Fatalf("span %+v covers %q in %q, want '!1'", spans[0], got, rendered)
	}
	if !strings.Contains(rendered, "!1 BRK PDST") {
		t.Errorf("expected '!1 BRK PDST' in %q", rendered)
	}
}

func TestOpenSpecYAMLTabScaffoldAndInAppLinks(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", exe)

	root := t.TempDir()
	// Scaffold-only change with only .openspec.yaml.
	writeRepoFile(t, root, "openspec/changes/aaa-scaffold/.openspec.yaml",
		"schema: spec-driven\ncreated: 2026-10-13\ngoal: Scaffold only goal\n"+strings.Repeat("note: line\n", 40))
	// Change with proposal linking to .openspec.yaml and a problem (empty design.md).
	writeRepoFile(t, root, "openspec/changes/bbb-with-docs/.openspec.yaml", "schema: spec-driven\ncreated: 2026-10-13\n")
	writeRepoFile(t, root, "openspec/changes/bbb-with-docs/proposal.md", "## Why\nSee [meta](./.openspec.yaml).\n")
	writeRepoFile(t, root, "openspec/changes/bbb-with-docs/design.md", "")

	m := repoModel(t, root, 120, 20)

	// Scaffold-only change opens .openspec.yaml immediately with YAML rendering and no TOC.
	cur, ok := m.currentTab(m.target())
	if !ok || cur.key != ".openspec.yaml" || !cur.yaml {
		t.Fatalf("scaffold currentTab = %+v, want .openspec.yaml", cur)
	}
	if m.tocKey != "" {
		t.Errorf("YAML tab unexpectedly created TOC: %q", m.tocKey)
	}
	if !m.docSelectable {
		t.Error("expected .openspec.yaml to be selectable")
	}
	if !strings.Contains(ansi.Strip(strings.Join(m.docLines, "\n")), "Scaffold only goal") {
		t.Errorf("YAML content missing from viewport")
	}
	if m.editCmd() == nil {
		t.Error("expected editor command for .openspec.yaml")
	}

	// Scroll memory preserved across reload.
	m.vp.SetYOffset(4)
	next := cloneSnapshot(m.snap)
	mf := *next.Changes[0].MetaFile
	mf.Content += "extra: value\n"
	mf.ModTime = mf.ModTime.Add(time.Second)
	next.Changes[0].MetaFile = &mf
	m = step(t, m, loadedMsg{snap: next})
	if m.vp.YOffset() != 4 {
		t.Errorf("scroll offset = %d, want 4", m.vp.YOffset())
	}

	// Diff mode works on .openspec.yaml.
	m = step(t, m, gitMsg{sessionID: m.id, status: gitx.Status{IsRepo: true, Dirty: map[string]string{cur.path: " M"}}})
	m = step(t, m, key("d"))
	if !m.diffMode {
		t.Error("diff mode not enabled on .openspec.yaml")
	}
	m = step(t, m, key("d"))

	// On bbb-with-docs, tab order places .openspec.yaml after Markdown artifacts and before Problems.
	m = selectChange(t, m, "bbb-with-docs")
	keys := tabKeys(m)
	wantKeys := []string{"proposal.md", "design.md", ".openspec.yaml", problemsTabKey}
	if !slices.Equal(keys, wantKeys) {
		t.Fatalf("tab keys = %v, want %v", keys, wantKeys)
	}

	// In-app link resolution targets .openspec.yaml directly.
	metaPath := filepath.Join(root, "openspec", "changes", "bbb-with-docs", ".openspec.yaml")
	dst, ok := m.resolveOpenSpecTarget(metaPath)
	if !ok || dst.panel != panelChanges || dst.itemID != "bbb-with-docs" || dst.tabKey != ".openspec.yaml" {
		t.Fatalf("resolveOpenSpecTarget(.openspec.yaml) = %+v, ok=%v", dst, ok)
	}
}

func TestWorkspaceHeaderSpecsViewAndLinkedSessions(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ws := filepath.Join(base, "platform-ws")
	repoWeb := filepath.Join(ws, "repos", "web")
	repoAPI := filepath.Join(ws, "repos", "api")

	writeRepoFile(t, ws, ".openspec-workspace/view.yaml", strings.Join([]string{
		"version: 1",
		"name: platform",
		"links:",
		"  web: ./repos/web",
		"  api: ./repos/api",
		"  missing: ./repos/missing",
		"  disabled: null",
	}, "\n")+"\n")
	writeRepoFile(t, ws, "changes/add-sso/proposal.md", "## Why\nUnified SSO.\n")
	writeRepoFile(t, ws, "specs/web/auth/spec.md", "# Web Auth\n\n## Purpose\nHandles browser authentication sessions across the platform web app.\n\n## Requirements\n### Requirement: Login\nThe system SHALL log users in.\n\n#### Scenario: Valid\n- **WHEN** valid\n- **THEN** ok\n")
	writeRepoFile(t, repoWeb, "openspec/changes/web-ui/proposal.md", "## Why\nWeb UI.\n")
	writeRepoFile(t, repoAPI, "openspec/changes/api-auth/proposal.md", "## Why\nAPI auth.\n")

	snap, err := spec.Load(ws)
	if err != nil {
		t.Fatal(err)
	}
	m := New(Options{Root: ws, Display: ws, Interval: time.Hour})
	m = step(t, m, tea.WindowSizeMsg{Width: 140, Height: 40})
	m = step(t, m, loadedMsg{sessionID: m.id, snap: snap})

	// Status header displays workspace: platform.
	header := ansi.Strip(m.renderHeader())
	if !strings.Contains(header, "workspace: platform") {
		t.Errorf("workspace header = %q, want workspace: platform", header)
	}

	// Specs panel exposes view.yaml first as read-only YAML, followed by area spec web/auth.
	m = step(t, m, key("2"))
	if sp, ok := m.specAt(0); !ok || sp.ID != spec.ConfigID || sp.Title != "view.yaml" {
		t.Fatalf("Specs[0] = %+v, ok=%v; want view.yaml", sp, ok)
	}
	if sp, ok := m.specAt(1); !ok || sp.ID != "web/auth" {
		t.Fatalf("Specs[1] = %+v, ok=%v; want web/auth", sp, ok)
	}
	if !strings.Contains(ansi.Strip(strings.Join(m.docLines, "\n")), "platform") {
		t.Error("view.yaml content not rendered in main pane")
	}

	// Auto-registered linked repos: workspace + api + web = 3 sessions (missing/null ignored).
	if len(m.sessions) != 3 {
		t.Fatalf("len(sessions) = %d, want 3 (ws + api + web)", len(m.sessions))
	}
	if m.active != 0 {
		t.Fatalf("active = %d, want 0 (workspace stays active)", m.active)
	}

	// Open Session Switcher (x) and verify [workspace] and [link: ...] badges.
	m = step(t, m, key("x"))
	overlay := ansi.Strip(m.renderSessionsOverlay(m.sessionModalRect()))
	for _, want := range []string{"[workspace]", "[link: api]", "[link: web]"} {
		if !strings.Contains(overlay, want) {
			t.Errorf("session overlay missing %q:\n%s", want, overlay)
		}
	}

	// Close linked session "api" (index 1) via d -> stays closed on subsequent workspace reload.
	m = step(t, m, key("j")) // cursor to session 1 (api)
	closedRoot := m.sessions[1].root
	m = step(t, m, key("d"))
	if len(m.sessions) != 2 {
		t.Fatalf("after closing api: len(sessions) = %d, want 2", len(m.sessions))
	}
	// Trigger another workspace snapshot load -> dismissed link must not reopen.
	snap2 := cloneSnapshot(snap)
	m = step(t, m, loadedMsg{sessionID: m.sessions[0].id, snap: snap2})
	if len(m.sessions) != 2 {
		t.Fatalf("dismissed linked session reopened on poll: len(sessions) = %d", len(m.sessions))
	}

	// Manually re-adding closedRoot via 'a' in x opens it again.
	m = step(t, m, key("a"))
	m.sessionInput.SetValue(closedRoot)
	m = step(t, m, key("enter"))
	if len(m.sessions) != 3 || normRootKey(m.root) != normRootKey(closedRoot) {
		t.Fatalf("manual re-add failed: len=%d active root=%q want %q", len(m.sessions), m.root, closedRoot)
	}

	// Help legend documents BRK and ✓ / ○ / ◌ chips.
	helpText := ansi.Strip(strings.Join(m.helpLines(), "\n"))
	for _, want := range []string{"BRK", "✓", "○", "◌", "ready", "blocked"} {
		if !strings.Contains(helpText, want) {
			t.Errorf("help legend missing %q:\n%s", want, helpText)
		}
	}
}

func TestChangeHeaderSuppressesGenericProposalTitle(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	root := t.TempDir()
	writeRepoFile(t, root, "openspec/changes/aaa-generic-title/proposal.md", "# Proposal\n\n## Why\nStandard heading.\n")
	writeRepoFile(t, root, "openspec/changes/bbb-custom-title/proposal.md", "# Change: Semantic Search v2\n\n## Why\nCustom heading.\n")

	m := repoModel(t, root, 140, 40)
	w, _ := m.mainInner()

	m = selectChange(t, m, "aaa-generic-title")
	if m.target().change.Title != "Proposal" {
		t.Fatalf("aaa-generic-title Title = %q, want %q", m.target().change.Title, "Proposal")
	}
	genericHeader := ansi.Strip(m.changeHeader(m.target().change, w)[0])
	if strings.Contains(genericHeader, "· Proposal") {
		t.Errorf("generic # Proposal should not render '· Proposal': %q", genericHeader)
	}

	m = selectChange(t, m, "bbb-custom-title")
	customHeader := ansi.Strip(m.changeHeader(m.target().change, w)[0])
	if !strings.Contains(customHeader, "· Semantic Search v2") {
		t.Errorf("custom title missing '· Semantic Search v2': %q", customHeader)
	}
}
