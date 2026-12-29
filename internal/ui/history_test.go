package ui

import (
	"os"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/olegbilovus/lazyopenspec/internal/gitx"
	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

func historyRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeRepoFile(t, root, "openspec/config.yaml", "schema: spec-driven\n")

	// Main spec with two archived changes + one pending delta + no problems.
	writeRepoFile(t, root, "openspec/specs/user-auth/spec.md",
		"# User Auth\n\n## Purpose\nHandles user authentication, password login, and session management cleanly.\n\n"+
			"## Requirements\n### Requirement: Password Login\nUsers SHALL sign in with email and password.\n\n"+
			"#### Scenario: Valid credentials\n- **WHEN** valid credentials are submitted\n- **THEN** a session is created\n")

	// Main spec with one archived change AND a validation warning (TBD purpose).
	writeRepoFile(t, root, "openspec/specs/billing/spec.md",
		"# Billing\n\n## Purpose\nTBD - update purpose.\n\n"+
			"## Requirements\n### Requirement: Invoices\nUsers SHALL view invoices.\n\n"+
			"#### Scenario: View invoice\n- **WHEN** a user opens billing\n- **THEN** invoices appear\n")

	// Main spec with no archived changes.
	writeRepoFile(t, root, "openspec/specs/fresh/spec.md",
		"# Fresh\n\n## Purpose\nA brand new capability without any archived changes targeting it yet.\n\n"+
			"## Requirements\n### Requirement: Start\nUsers SHALL start fresh.\n\n"+
			"#### Scenario: Start\n- **WHEN** started\n- **THEN** it works\n")

	// Active change targeting user-auth (pending delta) and fresh.
	writeRepoFile(t, root, "openspec/changes/add-mfa/proposal.md",
		"## Why\nAdd multi-factor authentication.\n\n## What Changes\n- Add TOTP.\n")
	writeRepoFile(t, root, "openspec/changes/add-mfa/specs/user-auth/spec.md",
		"## ADDED Requirements\n### Requirement: TOTP MFA\nUsers SHALL enroll an authenticator app.\n\n"+
			"#### Scenario: Enroll\n- **WHEN** MFA is enabled\n- **THEN** a TOTP secret is issued\n")

	// Older archived change touching user-auth only.
	writeRepoFile(t, root, "openspec/changes/archive/2026-02-10-init-user-auth/proposal.md",
		"## Why\nEstablish baseline password login for all users.\n\n## What Changes\n- Add login.\n")
	writeRepoFile(t, root, "openspec/changes/archive/2026-02-10-init-user-auth/specs/user-auth/spec.md",
		"## ADDED Requirements\n### Requirement: Password Login\nUsers SHALL sign in with email and password.\n\n"+
			"#### Scenario: Valid credentials\n- **WHEN** valid credentials are submitted\n- **THEN** a session is created\n")

	// Newer archived change touching both user-auth and billing with distinct per-capability counts.
	writeRepoFile(t, root, "openspec/changes/archive/2026-03-15-add-oauth-and-invoices/proposal.md",
		"## Why\nSupport OAuth2 login and automated invoice exports across workspaces.\n\n## What Changes\n- OAuth and invoices.\n")
	writeRepoFile(t, root, "openspec/changes/archive/2026-03-15-add-oauth-and-invoices/specs/user-auth/spec.md",
		"## ADDED Requirements\n### Requirement: OAuth2 Login\nUsers SHALL sign in via OAuth2.\n\n"+
			"#### Scenario: OAuth callback\n- **WHEN** callback succeeds\n- **THEN** user signs in\n\n"+
			"## MODIFIED Requirements\n### Requirement: Password Login\nUsers SHALL sign in with email and password or OAuth.\n\n"+
			"#### Scenario: Valid credentials\n- **WHEN** valid credentials are submitted\n- **THEN** a session is created\n")
	writeRepoFile(t, root, "openspec/changes/archive/2026-03-15-add-oauth-and-invoices/specs/billing/spec.md",
		"## ADDED Requirements\n### Requirement: Invoice Export\nUsers SHALL export invoices as PDF.\n\n"+
			"#### Scenario: Export\n- **WHEN** export is clicked\n- **THEN** PDF downloads\n\n"+
			"## REMOVED Requirements\n### Requirement: Paper Mail\n**Reason**: obsolete.\n\n"+
			"## RENAMED Requirements\n- FROM: `### Requirement: Receipt`\n- TO: `### Requirement: Statement`\n")

	return root
}

func selectSpec(t *testing.T, m Model, id string) Model {
	t.Helper()
	m = step(t, m, key("2"))
	m = step(t, m, key("g"))
	for range m.count(panelSpecs) {
		if m.target().spec.ID == id {
			return m
		}
		m = step(t, m, key("j"))
	}
	t.Fatalf("spec %q not found", id)
	return m
}

func TestHistoryTabPlacementAndOmission(t *testing.T) {
	m := repoModel(t, historyRepo(t), 140, 40)

	// Main spec with pending delta + 2 archived changes, no problems:
	// spec.md -> Δ add-mfa -> History 2
	m = selectSpec(t, m, "user-auth")
	keys := tabKeys(m)
	want := []string{"spec.md", "Δ add-mfa", historyTabKey}
	if !slices.Equal(keys, want) {
		t.Fatalf("user-auth tabs = %v, want %v", keys, want)
	}
	tabs := m.tabsFor(m.target())
	if tabs[2].label != "History 2" {
		t.Fatalf("history tab label = %q, want %q", tabs[2].label, "History 2")
	}

	// Main spec with archived change AND validation warning:
	// History 1 sits before trailing Problems tab.
	m = selectSpec(t, m, "billing")
	keys = tabKeys(m)
	want = []string{"spec.md", historyTabKey, problemsTabKey}
	if !slices.Equal(keys, want) {
		t.Fatalf("billing tabs = %v, want %v", keys, want)
	}

	// Even with an ad-hoc conflict source tab, History stays before conflictTab and Problems.
	m.conflictTabFor = m.target().key()
	m.conflictTab = tab{key: "conflict-source", label: "source"}
	keys = tabKeys(m)
	want = []string{"spec.md", historyTabKey, "conflict-source", problemsTabKey}
	if !slices.Equal(keys, want) {
		t.Fatalf("billing tabs with conflict = %v, want %v", keys, want)
	}
	m.conflictTabFor = ""

	// Spec with no archived changes: no History tab or chip.
	m = selectSpec(t, m, "fresh")
	if slices.Contains(tabKeys(m), historyTabKey) {
		t.Fatalf("fresh spec should not have History tab: %v", tabKeys(m))
	}
	w, _ := m.mainInner()
	row3, hits := m.specHeaderRow3(m.target().spec, w)
	if strings.Contains(ansi.Strip(row3), "History") ||
		slices.ContainsFunc(hits, func(h headerHit) bool { return h.tabKey == historyTabKey }) {
		t.Fatalf("fresh spec should not have History chip: %q hits=%+v", ansi.Strip(row3), hits)
	}

	// config.yaml: no History tab or chip.
	m = selectSpec(t, m, spec.ConfigID)
	if slices.Contains(tabKeys(m), historyTabKey) {
		t.Fatalf("config.yaml should not have History tab: %v", tabKeys(m))
	}
	row3, hits = m.specHeaderRow3(m.target().spec, w)
	if row3 != "" || len(hits) != 0 {
		t.Fatalf("config.yaml row3 = %q hits = %+v", row3, hits)
	}

	// Changes and Archive items: never have History tab.
	m = step(t, m, key("1"))
	if slices.Contains(tabKeys(m), historyTabKey) {
		t.Fatalf("change should not have History tab: %v", tabKeys(m))
	}
	m = step(t, m, key("3"))
	if slices.Contains(tabKeys(m), historyTabKey) {
		t.Fatalf("archive item should not have History tab: %v", tabKeys(m))
	}
}

func TestHistoryUpdatesLiveWhenChangeArchived(t *testing.T) {
	root := historyRepo(t)
	m := repoModel(t, root, 140, 40)

	// Open History on user-auth (2 entries) and select the second (older) entry.
	m = selectSpec(t, m, "user-auth")
	m = step(t, m, key("H"))
	if !m.onHistoryTab() || m.focus != panelMain {
		t.Fatalf("expected History tab focused, focus=%v onHistory=%v", m.focus, m.onHistoryTab())
	}
	m = step(t, m, key("j"))
	if m.historyCursor != 1 || m.historySelectedID != "2026-02-10-init-user-auth" {
		t.Fatalf("cursor=%d selected=%q", m.historyCursor, m.historySelectedID)
	}

	// Archive add-mfa on disk (targeting user-auth and fresh).
	writeRepoFile(t, root, "openspec/changes/archive/2026-04-01-add-mfa/proposal.md",
		"## Why\nAdd multi-factor authentication.\n\n## What Changes\n- Add TOTP.\n")
	writeRepoFile(t, root, "openspec/changes/archive/2026-04-01-add-mfa/specs/user-auth/spec.md",
		"## ADDED Requirements\n### Requirement: TOTP MFA\nUsers SHALL enroll an authenticator app.\n\n"+
			"#### Scenario: Enroll\n- **WHEN** MFA is enabled\n- **THEN** a TOTP secret is issued\n")
	writeRepoFile(t, root, "openspec/changes/archive/2026-04-01-add-mfa/specs/fresh/spec.md",
		"## ADDED Requirements\n### Requirement: Fresh Update\nUsers SHALL see fresh updates.\n\n"+
			"#### Scenario: Update\n- **WHEN** updated\n- **THEN** visible\n")
	if err := os.RemoveAll(root + "/openspec/changes/add-mfa"); err != nil {
		t.Fatal(err)
	}

	snap, err := spec.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	m = step(t, m, loadedMsg{snap: snap})

	// Count increments to History 3, newly archived change is listed first,
	// and selection stays anchored to 2026-02-10-init-user-auth (now index 2).
	w, _ := m.mainInner()
	if bar := ansi.Strip(m.tabBar(m.target(), w)); !strings.Contains(bar, "History 3") {
		t.Fatalf("tab bar after archive = %q, want History 3", bar)
	}
	if row3, _ := m.specHeaderRow3(m.target().spec, w); !strings.Contains(ansi.Strip(row3), "History 3") {
		t.Fatalf("header row3 after archive = %q, want History 3", ansi.Strip(row3))
	}
	hs := m.specHistory("user-auth")
	if len(hs) != 3 || hs[0].changeID != "2026-04-01-add-mfa" {
		t.Fatalf("history after archive = %+v", hs)
	}
	if m.historyCursor != 2 || m.historySelectedID != "2026-02-10-init-user-auth" {
		t.Fatalf("after live reload cursor=%d selected=%q, want 2 / 2026-02-10-init-user-auth", m.historyCursor, m.historySelectedID)
	}
	body := ansi.Strip(strings.Join(m.docLines, "\n"))
	if strings.Index(body, "add-mfa") > strings.Index(body, "add-oauth-and-invoices") {
		t.Fatalf("newly archived change not listed first:\n%s", body)
	}

	// Spec that previously had 0 archived deltas now gains History 1.
	m = selectSpec(t, m, "fresh")
	if !slices.Contains(tabKeys(m), historyTabKey) {
		t.Fatalf("fresh spec did not gain History tab after archive: %v", tabKeys(m))
	}
}

func TestHistoryHeaderChipAndShortcut(t *testing.T) {
	m := repoModel(t, historyRepo(t), 140, 40)
	g := m.geometry()
	w, _ := m.mainInner()

	// Verify chip placement and exact hit coordinates alongside pending delta and problems chips.
	m = selectSpec(t, m, "user-auth")
	row3, hits := m.specHeaderRow3(m.target().spec, w)
	plain := ansi.Strip(row3)
	if !strings.Contains(plain, "History 2") || !strings.Contains(plain, "Δ pending: add-mfa") {
		t.Fatalf("user-auth row3 = %q", plain)
	}
	if strings.Index(plain, "History 2") > strings.Index(plain, "Δ pending:") {
		t.Fatalf("History chip should appear before pending deltas: %q", plain)
	}
	histHitIdx := slices.IndexFunc(hits, func(h headerHit) bool { return h.tabKey == historyTabKey })
	pendHitIdx := slices.IndexFunc(hits, func(h headerHit) bool { return h.tabKey == "Δ add-mfa" })
	if histHitIdx < 0 || pendHitIdx < 0 {
		t.Fatalf("expected History and pending delta hits, got %+v", hits)
	}
	if got := ansi.Strip(ansi.Cut(row3, hits[histHitIdx].x0, hits[histHitIdx].x1)); got != "History 2" {
		t.Fatalf("History chip hit covers %q, want %q", got, "History 2")
	}
	if got := ansi.Strip(ansi.Cut(row3, hits[pendHitIdx].x0, hits[pendHitIdx].x1)); got != "add-mfa" {
		t.Fatalf("pending delta hit covers %q, want %q", got, "add-mfa")
	}

	// Clicking the History chip focuses Main and opens History.
	m = step(t, m, tea.MouseClickMsg{X: g.main.x + 1 + hits[histHitIdx].x0, Y: g.main.y + 3, Button: tea.MouseLeft})
	if m.focus != panelMain || !m.onHistoryTab() {
		t.Fatalf("clicking History chip: focus=%v onHistory=%v", m.focus, m.onHistoryTab())
	}

	// Clicking pending delta still opens Δ add-mfa cleanly (verifying hit coordinates didn't shift).
	m = step(t, m, tea.MouseClickMsg{X: g.main.x + 1 + hits[pendHitIdx].x0, Y: g.main.y + 3, Button: tea.MouseLeft})
	if cur, _ := m.currentTab(m.target()); cur.key != "Δ add-mfa" {
		t.Fatalf("clicking pending delta opened %q, want Δ add-mfa", cur.key)
	}

	// Pressing H from panelMain (outside Activity) opens History, and pressing H again closes it back to spec.md while keeping panelMain focus.
	m = step(t, m, key("H"))
	if m.focus != panelMain || !m.onHistoryTab() {
		t.Fatalf("H from panelMain: focus=%v onHistory=%v", m.focus, m.onHistoryTab())
	}
	m = step(t, m, key("H"))
	if cur, _ := m.currentTab(m.target()); m.focus != panelMain || m.onHistoryTab() || cur.key != "spec.md" {
		t.Fatalf("second H from panelMain: focus=%v onHistory=%v tab=%q, want panelMain/spec.md", m.focus, m.onHistoryTab(), cur.key)
	}

	// Open History again, return to Specs with lowercase h, and verify pressing H from Specs toggles preview back to spec.md while keeping panelSpecs focus.
	m = step(t, m, key("H"))
	if m.focus != panelMain || !m.onHistoryTab() {
		t.Fatalf("re-open H from panelMain: focus=%v onHistory=%v", m.focus, m.onHistoryTab())
	}
	m = step(t, m, key("h"))
	if m.focus != panelSpecs || !m.onHistoryTab() {
		t.Fatalf("lowercase h from History: focus=%v onHistory=%v, want panelSpecs/History", m.focus, m.onHistoryTab())
	}
	m = step(t, m, key("H"))
	if cur, _ := m.currentTab(m.target()); m.focus != panelSpecs || m.onHistoryTab() || cur.key != "spec.md" {
		t.Fatalf("H from Specs while on History: focus=%v onHistory=%v tab=%q, want panelSpecs/spec.md", m.focus, m.onHistoryTab(), cur.key)
	}

	// Verify History + Problem chip hit accuracy together on billing.
	m = selectSpec(t, m, "billing")
	row3, hits = m.specHeaderRow3(m.target().spec, w)
	histHitIdx = slices.IndexFunc(hits, func(h headerHit) bool { return h.tabKey == historyTabKey })
	probHitIdx := slices.IndexFunc(hits, func(h headerHit) bool { return h.tabKey == problemsTabKey })
	if histHitIdx < 0 || probHitIdx < 0 {
		t.Fatalf("billing expected History and Problems hits, got %+v", hits)
	}
	if got := ansi.Strip(ansi.Cut(row3, hits[histHitIdx].x0, hits[histHitIdx].x1)); got != "History 1" {
		t.Fatalf("billing History hit covers %q", got)
	}
	if got := ansi.Strip(ansi.Cut(row3, hits[probHitIdx].x0, hits[probHitIdx].x1)); got != "! 1" {
		t.Fatalf("billing Problem hit covers %q", got)
	}

	// Pressing H from Specs opens History and focuses Main.
	m = step(t, m, key("H"))
	if m.focus != panelMain || !m.onHistoryTab() {
		t.Fatalf("H from Specs: focus=%v onHistory=%v", m.focus, m.onHistoryTab())
	}

	// No-op contexts for H:
	// 1. Spec without archived deltas.
	m = selectSpec(t, m, "fresh")
	beforeTab := m.tabs[m.target().key()]
	m = step(t, m, key("H"))
	if m.focus != panelSpecs || m.tabs[m.target().key()] != beforeTab {
		t.Fatalf("H on spec without history changed state: focus=%v tab=%q", m.focus, m.tabs[m.target().key()])
	}

	// 2. config.yaml.
	m = selectSpec(t, m, spec.ConfigID)
	beforeTab = m.tabs[m.target().key()]
	m = step(t, m, key("H"))
	if m.focus != panelSpecs || m.tabs[m.target().key()] != beforeTab {
		t.Fatalf("H on config.yaml changed state: focus=%v tab=%q", m.focus, m.tabs[m.target().key()])
	}

	// 3. Active change in Changes.
	m = step(t, m, key("1"))
	beforeTab = m.tabs[m.target().key()]
	m = step(t, m, key("H"))
	if m.focus != panelChanges || m.tabs[m.target().key()] != beforeTab {
		t.Fatalf("H on Changes changed state: focus=%v tab=%q", m.focus, m.tabs[m.target().key()])
	}

	// 4. Archive panel.
	m = step(t, m, key("3"))
	beforeTab = m.tabs[m.target().key()]
	m = step(t, m, key("H"))
	if m.focus != panelArchive || m.tabs[m.target().key()] != beforeTab {
		t.Fatalf("H on Archive changed state: focus=%v tab=%q", m.focus, m.tabs[m.target().key()])
	}

	// 5. Activity view (fromActivity == true) even if lastList is Specs with history.
	m = selectSpec(t, m, "user-auth")
	m = step(t, m, key("4"))
	if !m.fromActivity {
		t.Fatal("expected fromActivity=true after focusing Activity")
	}
	m.focus = panelMain
	m = step(t, m, key("H"))
	if !m.fromActivity || m.onHistoryTab() {
		t.Fatalf("H in Activity view should be a no-op: fromActivity=%v onHistory=%v", m.fromActivity, m.onHistoryTab())
	}
}

func TestHistoryContentAndArchiveNavigation(t *testing.T) {
	m := repoModel(t, historyRepo(t), 140, 40)
	m = selectSpec(t, m, "user-auth")
	m = step(t, m, key("d")) // enable diffMode to verify jumping clears it
	m = step(t, m, key("H"))

	body := ansi.Strip(strings.Join(m.docLines, "\n"))
	for _, want := range []string{
		"2 archived changes",
		"2026-03-15",
		"add-oauth-and-invoices",
		"+1 ~1",
		"Support OAuth2 login and automated invoice exports across workspaces.",
		"2026-02-10",
		"init-user-auth",
		"+1",
		"Establish baseline password login for all users.",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("History body missing %q:\n%s", want, body)
		}
	}
	if strings.Index(body, "2026-03-15") > strings.Index(body, "2026-02-10") {
		t.Fatalf("History entries not newest-first:\n%s", body)
	}

	// Verify billing shows its own per-capability delta counts (+1 -1 →1), not user-auth's.
	m = selectSpec(t, m, "billing")
	m = step(t, m, key("H"))
	billingBody := ansi.Strip(strings.Join(m.docLines, "\n"))
	if !strings.Contains(billingBody, "+1 -1 →1") {
		t.Fatalf("billing History body missing per-capability delta stats '+1 -1 →1':\n%s", billingBody)
	}

	// Back to user-auth (which remembers its History tab): focus Main and test j/k/arrows/g/G/home/end navigation.
	m = selectSpec(t, m, "user-auth")
	m = step(t, m, key("0"))
	if !m.onHistoryTab() {
		t.Fatal("expected user-auth to remember its History tab")
	}
	if m.historyCursor != 0 {
		t.Fatalf("initial cursor = %d, want 0", m.historyCursor)
	}
	m = step(t, m, key("j"))
	if m.historyCursor != 1 {
		t.Fatalf("after j cursor = %d, want 1", m.historyCursor)
	}
	m = step(t, m, key("j"))
	if m.historyCursor != 1 {
		t.Fatalf("cursor ran past end: %d", m.historyCursor)
	}
	m = step(t, m, key("k"))
	if m.historyCursor != 0 {
		t.Fatalf("after k cursor = %d, want 0", m.historyCursor)
	}
	m = step(t, m, key("G"))
	if m.historyCursor != 1 {
		t.Fatalf("after G cursor = %d, want 1", m.historyCursor)
	}
	m = step(t, m, key("g"))
	if m.historyCursor != 0 {
		t.Fatalf("after g cursor = %d, want 0", m.historyCursor)
	}
	m = step(t, m, key("end"))
	if m.historyCursor != 1 {
		t.Fatalf("after end cursor = %d, want 1", m.historyCursor)
	}
	m = step(t, m, key("home"))
	if m.historyCursor != 0 {
		t.Fatalf("after home cursor = %d, want 0", m.historyCursor)
	}
	m = step(t, m, key("down"))
	if m.historyCursor != 1 {
		t.Fatalf("after down cursor = %d, want 1", m.historyCursor)
	}

	// Press Enter -> jumps to [3] Archive on 2026-02-10-init-user-auth, Δ user-auth tab, Markdown view, focus Main.
	m = step(t, m, key("enter"))
	if m.focus != panelMain {
		t.Fatalf("after enter focus = %v, want panelMain", m.focus)
	}
	if m.lastList != panelArchive {
		t.Fatalf("after enter lastList = %v, want panelArchive", m.lastList)
	}
	if m.diffMode {
		t.Fatal("jumping from History should open archived delta in Markdown view (diffMode=false)")
	}
	if m.target().panel != panelArchive || m.target().change.ID != "2026-02-10-init-user-auth" {
		t.Fatalf("after enter target = %+v", m.target())
	}
	cur, ok := m.currentTab(m.target())
	if !ok || cur.key != "specs/user-auth/spec.md" || cur.label != "Δ user-auth" {
		t.Fatalf("after enter tab = %+v (ok=%v)", cur, ok)
	}

	// Pressing Esc returns focus to Archive panel.
	m = step(t, m, key("esc"))
	if m.focus != panelArchive {
		t.Fatalf("after esc focus = %v, want panelArchive", m.focus)
	}
}

func TestHistoryJumpRevealsFilteredArchive(t *testing.T) {
	m := repoModel(t, historyRepo(t), 140, 40)

	// Filter Archive so 2026-02-10-init-user-auth is hidden.
	m = step(t, m, key("3"))
	m.setFilter(panelArchive, "oauth")
	if m.indexOf(panelArchive, "2026-02-10-init-user-auth") >= 0 {
		t.Fatal("test premise: init-user-auth should be hidden by Archive filter")
	}

	// Jump from user-auth History to the hidden archived change.
	m = selectSpec(t, m, "user-auth")
	m = step(t, m, key("H"))
	m = step(t, m, key("j"))
	m = step(t, m, key("enter"))

	if m.filterReveal[panelArchive] != "2026-02-10-init-user-auth" {
		t.Fatalf("filterReveal[Archive] = %q, want 2026-02-10-init-user-auth", m.filterReveal[panelArchive])
	}
	if m.focus != panelMain || m.lastList != panelArchive {
		t.Fatalf("focus=%v lastList=%v", m.focus, m.lastList)
	}
	if m.target().change.ID != "2026-02-10-init-user-auth" {
		t.Fatalf("selected archive change = %q, want 2026-02-10-init-user-auth", m.target().change.ID)
	}
	if cur, _ := m.currentTab(m.target()); cur.key != "specs/user-auth/spec.md" {
		t.Fatalf("active tab = %q, want specs/user-auth/spec.md", cur.key)
	}
}

func TestHistoryNarrowWrappingAndClickTargets(t *testing.T) {
	root := t.TempDir()
	writeRepoFile(t, root, "openspec/specs/auth/spec.md",
		"# Auth\n\n## Purpose\nHandles authentication.\n\n## Requirements\n### Requirement: R\nUsers SHALL r.\n\n#### Scenario: s\n- **WHEN** x\n- **THEN** y\n")
	writeRepoFile(t, root, "openspec/changes/archive/2026-05-01-implement-enterprise-federated-single-sign-on-workflow/proposal.md",
		"## Why\nProvide enterprise SAML and OIDC federation with automatic group synchronization and detailed audit logging across tenants.\n")
	writeRepoFile(t, root, "openspec/changes/archive/2026-05-01-implement-enterprise-federated-single-sign-on-workflow/specs/auth/spec.md",
		validDelta)
	writeRepoFile(t, root, "openspec/changes/archive/2026-04-01-initial-auth/proposal.md",
		"## Why\nInitial auth setup.\n")
	writeRepoFile(t, root, "openspec/changes/archive/2026-04-01-initial-auth/specs/auth/spec.md",
		validDelta)

	for _, size := range [][2]int{{140, 40}, {80, 24}, {60, 24}, {40, 20}, {30, 15}} {
		m := repoModel(t, root, size[0], size[1])
		m = selectSpec(t, m, "auth")
		m = step(t, m, key("H"))
		lines := strings.Split(m.render(), "\n")
		if len(lines) != size[1] {
			t.Errorf("%dx%d: rendered %d lines, want %d", size[0], size[1], len(lines), size[1])
		}
		for i, l := range lines {
			if w := ansi.StringWidth(l); w > size[0] {
				t.Errorf("%dx%d: line %d is %d cells wide (> %d): %q", size[0], size[1], i, w, size[0], ansi.Strip(l))
			}
		}
	}

	// Verify wrapped lines of entry 0 all map to entry 0 and clicking the last wrapped line opens Archive.
	m := repoModel(t, root, 48, 28)
	m = selectSpec(t, m, "auth")
	m = step(t, m, key("H"))
	var entry0Rows []int
	for row, idx := range m.historyRows {
		if idx == 0 {
			entry0Rows = append(entry0Rows, row)
		}
	}
	if len(entry0Rows) < 4 {
		t.Fatalf("expected entry 0 to wrap onto >=4 lines at width 48, got %d rows:\n%s",
			len(entry0Rows), ansi.Strip(strings.Join(m.docLines, "\n")))
	}

	// Clicking the non-entry header line (row 0) should be a no-op and not start drag selection.
	vp := m.mainViewportRect()
	m = step(t, m, tea.MouseClickMsg{X: vp.x + 2, Y: vp.y, Button: tea.MouseLeft})
	if !m.onHistoryTab() || m.sel.dragging {
		t.Fatalf("clicking header row changed view or started drag: onHistory=%v dragging=%v", m.onHistoryTab(), m.sel.dragging)
	}

	// Clicking the LAST wrapped summary line of entry 0 opens entry 0's archived delta.
	lastRow := entry0Rows[len(entry0Rows)-1]
	m = step(t, m, tea.MouseClickMsg{X: vp.x + 4, Y: vp.y + lastRow - m.vp.YOffset(), Button: tea.MouseLeft})
	if m.sel.dragging {
		t.Error("clicking a history row should not start text selection")
	}
	if m.target().panel != panelArchive || m.target().change.ID != "2026-05-01-implement-enterprise-federated-single-sign-on-workflow" {
		t.Fatalf("clicking wrapped line opened %+v", m.target())
	}
	if cur, _ := m.currentTab(m.target()); cur.key != "specs/auth/spec.md" {
		t.Fatalf("clicking wrapped line opened tab %q, want specs/auth/spec.md", cur.key)
	}
}

func TestHistoryCompactPortraitNavigation(t *testing.T) {
	m := repoModel(t, historyRepo(t), 60, 16)
	if !m.detailLayout().compact {
		t.Fatal("expected compact layout at 60x16")
	}
	m = selectSpec(t, m, "user-auth")
	m = step(t, m, key("H"))
	if m.focus != panelMain || !m.onHistoryTab() {
		t.Fatalf("60x16 H failed: focus=%v onHistory=%v", m.focus, m.onHistoryTab())
	}
	m = step(t, m, key("j"))
	if m.historyCursor != 1 {
		t.Fatalf("60x16 after j cursor = %d, want 1", m.historyCursor)
	}
	m = step(t, m, key("enter"))
	if m.focus != panelMain || m.lastList != panelArchive || m.target().change.ID != "2026-02-10-init-user-auth" {
		t.Fatalf("60x16 enter target = %+v focus=%v", m.target(), m.focus)
	}
	if cur, _ := m.currentTab(m.target()); cur.key != "specs/user-auth/spec.md" {
		t.Fatalf("60x16 enter tab = %q, want specs/user-auth/spec.md", cur.key)
	}
}

func TestHistoryWorksWithoutGit(t *testing.T) {
	m := repoModel(t, historyRepo(t), 120, 30)
	m = step(t, m, gitMsg{sessionID: m.id, status: gitx.Status{IsRepo: false}})
	m = selectSpec(t, m, "user-auth")
	m = step(t, m, key("H"))
	if !m.onHistoryTab() {
		t.Fatal("History tab should open in non-Git repo")
	}
	body := ansi.Strip(strings.Join(m.docLines, "\n"))
	if !strings.Contains(body, "add-oauth-and-invoices") {
		t.Fatalf("non-Git History body missing entry:\n%s", body)
	}
	m = step(t, m, key("enter"))
	if m.target().panel != panelArchive || m.target().change.ID != "2026-03-15-add-oauth-and-invoices" {
		t.Fatalf("non-Git History jump target = %+v", m.target())
	}
}

func TestHistoryViewBoundaries(t *testing.T) {
	m := repoModel(t, historyRepo(t), 140, 40)
	m = selectSpec(t, m, "user-auth")
	m = step(t, m, key("H"))

	// No TOC on History; pressing o is a no-op.
	if m.tocKey != "" {
		t.Fatalf("tocKey = %q on History tab, want empty", m.tocKey)
	}
	m = step(t, m, key("o"))
	if m.tocFocused || !m.onHistoryTab() {
		t.Fatalf("pressing o on History changed state: tocFocused=%v onHistory=%v", m.tocFocused, m.onHistoryTab())
	}

	// Not selectable; pressing V is a no-op.
	if m.docSelectable {
		t.Fatal("docSelectable should be false on History tab")
	}
	m = step(t, m, key("V"))
	if m.keySel.active || !m.onHistoryTab() {
		t.Fatalf("pressing V on History changed state: keySel=%v onHistory=%v", m.keySel.active, m.onHistoryTab())
	}

	// Diff toggle does not replace History entries with a diff view.
	m = step(t, m, key("d"))
	if !strings.Contains(ansi.Strip(strings.Join(m.docLines, "\n")), "add-oauth-and-invoices") {
		t.Fatalf("diff mode corrupted History tab:\n%s", ansi.Strip(strings.Join(m.docLines, "\n")))
	}

	// External editor launch is a no-op on History even with a valid executable.
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("VISUAL", exe)
	if cmd := m.editCmd(); cmd != nil {
		t.Fatal("editCmd should return nil on History tab")
	}

	// Search indexes only real artifacts, never synthetic History tabs.
	for _, doc := range m.searchDocuments() {
		if doc.artifact == historyTabKey || strings.HasPrefix(doc.artifact, "History ") {
			t.Fatalf("searchDocuments included synthetic history doc: %+v", doc)
		}
	}
}

func TestHistoryFooterHintsAndHelp(t *testing.T) {
	m := repoModel(t, historyRepo(t), 140, 40)

	// Main spec with history in Specs and Main shows "H history".
	m = selectSpec(t, m, "user-auth")
	if footer := ansi.Strip(m.renderFooter()); !strings.Contains(footer, "H history") {
		t.Fatalf("Specs footer missing 'H history': %q", footer)
	}
	m = step(t, m, key("0"))
	if footer := ansi.Strip(m.renderFooter()); !strings.Contains(footer, "H history") {
		t.Fatalf("Main spec.md footer missing 'H history': %q", footer)
	}

	// Active History tab prioritizes enter open archive, j/k select, [ ] tab, and H spec, and hides H history.
	m = step(t, m, key("H"))
	footer := ansi.Strip(m.renderFooter())
	for _, want := range []string{"enter open archive", "j/k select", "[ ] tab", "H spec"} {
		if !strings.Contains(footer, want) {
			t.Errorf("History footer missing %q: %q", want, footer)
		}
	}
	if strings.Contains(footer, "H history") {
		t.Errorf("History footer should not repeat 'H history': %q", footer)
	}
	// Returning focus to Specs while History remains active shows "H spec" as the toggle hint.
	m = step(t, m, key("esc"))
	if specsFooter := ansi.Strip(m.renderFooter()); !strings.Contains(specsFooter, "H spec") {
		t.Errorf("Specs footer while History active missing 'H spec': %q", specsFooter)
	}
	m = step(t, m, key("0"))

	// Narrow width (32 cols) still shows whole priority History hint and ? help without truncation.
	m = step(t, m, tea.WindowSizeMsg{Width: 32, Height: 16})
	narrow := ansi.Strip(m.renderFooter())
	if !strings.Contains(narrow, "enter open archive") || !strings.Contains(narrow, "? help") || strings.Contains(narrow, "…") {
		t.Fatalf("narrow History footer = %q, want whole 'enter open archive' and '? help'", narrow)
	}

	// Spec with both History and Problems keeps primary tab action visible at narrow width.
	m = selectSpec(t, m, "billing")
	m = step(t, m, key("H"))
	if got := ansi.Strip(m.renderFooter()); !strings.Contains(got, "enter open archive") || !strings.Contains(got, "? help") {
		t.Fatalf("narrow billing History footer = %q", got)
	}
	m = step(t, m, key("p"))
	if got := ansi.Strip(m.renderFooter()); !strings.Contains(got, "enter open file") || !strings.Contains(got, "? help") {
		t.Fatalf("narrow billing Problems footer = %q", got)
	}

	// Spec without history and config.yaml do not show H history.
	m = step(t, m, tea.WindowSizeMsg{Width: 140, Height: 40})
	m = selectSpec(t, m, "fresh")
	if footer := ansi.Strip(m.renderFooter()); strings.Contains(footer, "H history") {
		t.Fatalf("fresh spec footer should omit 'H history': %q", footer)
	}
	m = selectSpec(t, m, spec.ConfigID)
	if footer := ansi.Strip(m.renderFooter()); strings.Contains(footer, "H history") {
		t.Fatalf("config.yaml footer should omit 'H history': %q", footer)
	}

	// Help overlay documents H and enter (History) at both standard and narrow widths.
	for _, size := range [][2]int{{120, 60}, {60, 24}} {
		m = step(t, m, tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		helpText := ansi.Strip(strings.Join(m.helpLines(), "\n"))
		for _, want := range []string{"enter (History)", "open the archived change's delta in Archive", "toggle History for the selected spec"} {
			if !strings.Contains(helpText, want) {
				t.Errorf("%dx%d help missing %q:\n%s", size[0], size[1], want, helpText)
			}
		}
	}
}
