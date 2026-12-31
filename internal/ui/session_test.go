package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/olegbilovus/lazyopenspec/internal/gitx"
	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

func copyFixtureRepo(t *testing.T, parent, name string) string {
	t.Helper()
	src, err := filepath.Abs("../../testdata/fixture")
	if err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(parent, name)
	err = filepath.WalkDir(src, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return dst
}

func multiSessionModel(t *testing.T, w, h int, follow bool) (Model, string, string) {
	t.Helper()
	tmp := t.TempDir()
	rootA := copyFixtureRepo(t, tmp, "repo-alpha")
	rootB := copyFixtureRepo(t, tmp, "repo-beta")
	snapA, err := spec.Load(rootA)
	if err != nil {
		t.Fatal(err)
	}
	snapB, err := spec.Load(rootB)
	if err != nil {
		t.Fatal(err)
	}
	m := New(Options{
		Sessions: []SessionTarget{
			{Root: rootA, Display: rootA},
			{Root: rootB, Display: rootB},
		},
		Follow:   follow,
		Interval: time.Hour,
	})
	m = step(t, m, tea.WindowSizeMsg{Width: w, Height: h})
	m = step(t, m, loadedMsg{sessionID: m.sessions[0].id, snap: snapA})
	m = step(t, m, loadedMsg{sessionID: m.sessions[1].id, snap: snapB})
	return m, rootA, rootB
}

func TestMultiSessionBackgroundPollAndUnread(t *testing.T) {
	m, _, rootB := multiSessionModel(t, 120, 40, true)

	if m.active != 0 {
		t.Fatalf("active = %d, want 0", m.active)
	}
	if got := m.View().WindowTitle; got != "lazyopenspec - repo-alpha" {
		t.Fatalf("WindowTitle = %q, want %q", got, "lazyopenspec - repo-alpha")
	}
	if header := ansi.Strip(m.renderHeader()); !strings.Contains(header, "[1/2]") || strings.Contains(header, "new]") {
		t.Fatalf("initial header = %q, want [1/2] without unread badge", header)
	}
	if m.sessions[0].unreadCount != 0 || m.sessions[1].unreadCount != 0 {
		t.Fatalf("initial unread counts = (%d, %d), want (0, 0)", m.sessions[0].unreadCount, m.sessions[1].unreadCount)
	}

	// Select a specific change on session 0 to ensure background edits don't move it.
	m = step(t, m, key("j"))
	wantSelA := m.selected[panelChanges]

	// Modify a file in background session 1 and deliver its loadedMsg.
	tasksPath := filepath.Join(rootB, "openspec", "changes", "add-csv-export-filters", "tasks.md")
	raw, err := os.ReadFile(tasksPath)
	if err != nil {
		t.Fatal(err)
	}
	updated := strings.Replace(string(raw), "- [ ]", "- [x]", 1)
	if updated == string(raw) {
		updated += "\n- [ ] extra test task\n"
	}
	if err := os.WriteFile(tasksPath, []byte(updated), 0o644); err != nil {
		t.Fatal(err)
	}
	future := time.Now().Add(2 * time.Second)
	if err := os.Chtimes(tasksPath, future, future); err != nil {
		t.Fatal(err)
	}
	snapB2, err := spec.Load(rootB)
	if err != nil {
		t.Fatal(err)
	}
	m = step(t, m, loadedMsg{sessionID: m.sessions[1].id, snap: snapB2})

	if m.active != 0 {
		t.Fatalf("background edit switched active session to %d", m.active)
	}
	if m.selected[panelChanges] != wantSelA {
		t.Fatalf("active session selection changed to %q, want %q", m.selected[panelChanges], wantSelA)
	}
	if m.sessions[1].unreadCount == 0 {
		t.Fatalf("expected background session unreadCount > 0")
	}
	if m.sessions[1].lastActivityAt.IsZero() || m.sessions[1].lastActivityDetail == "" {
		t.Fatalf("expected background session lastActivity metadata, got at=%v detail=%q", m.sessions[1].lastActivityAt, m.sessions[1].lastActivityDetail)
	}
	header := ansi.Strip(m.renderHeader())
	if !strings.Contains(header, "[1/2 · +") || !strings.Contains(header, "new]") {
		t.Fatalf("header = %q, want unread badge [1/2 · +N new]", header)
	}

	// Open switcher and check unread indicator and badge in rendered overlay.
	m = step(t, m, key("x"))
	if !m.showSessions {
		t.Fatal("expected showSessions to be true after pressing x")
	}
	overlay := ansi.Strip(m.View().Content)
	if !strings.Contains(overlay, "Sessions (2)") || !strings.Contains(overlay, "●") || !strings.Contains(overlay, "new") {
		t.Fatalf("overlay missing expected session indicators:\n%s", overlay)
	}

	// Quick-jump to session 2 with "2".
	m = step(t, m, key("2"))
	if m.showSessions {
		t.Fatal("expected overlay to close after quick jump")
	}
	if m.active != 1 {
		t.Fatalf("active = %d, want 1", m.active)
	}
	if m.sessions[1].unreadCount != 0 {
		t.Fatalf("unreadCount after switching = %d, want 0", m.sessions[1].unreadCount)
	}
	if got := m.View().WindowTitle; got != "lazyopenspec - repo-beta" {
		t.Fatalf("WindowTitle = %q, want %q", got, "lazyopenspec - repo-beta")
	}
	if header := ansi.Strip(m.renderHeader()); !strings.Contains(header, "[2/2]") || strings.Contains(header, "new]") {
		t.Fatalf("header after switch = %q, want [2/2] without unread badge", header)
	}
}

func TestSessionSwitcherPreservesPerSessionState(t *testing.T) {
	m, _, _ := multiSessionModel(t, 120, 40, false)

	// Customize session 0: switch to Specs panel and move down.
	m = step(t, m, key("2"))
	m = step(t, m, key("j"))
	wantFocusA := m.focus
	wantCursorA := m.cursors[panelSpecs]

	// Switch to session 1 via x -> j -> enter.
	m = step(t, m, key("x"))
	m = step(t, m, key("j"))
	m = step(t, m, key("enter"))
	if m.active != 1 || m.showSessions {
		t.Fatalf("after j+enter: active=%d showSessions=%v", m.active, m.showSessions)
	}
	if m.focus != panelChanges {
		t.Fatalf("session 1 focus = %v, want panelChanges", m.focus)
	}

	// Open overlay and cancel with esc; active session must stay 1.
	m = step(t, m, key("x"))
	m = step(t, m, key("k"))
	m = step(t, m, key("esc"))
	if m.showSessions || m.active != 1 {
		t.Fatalf("after esc: active=%d showSessions=%v", m.active, m.showSessions)
	}

	// Switch back to session 0 via x -> k -> enter and confirm preserved state.
	m = step(t, m, key("x"))
	m = step(t, m, key("k"))
	m = step(t, m, key("enter"))
	if m.active != 0 {
		t.Fatalf("active = %d, want 0", m.active)
	}
	if m.focus != wantFocusA || m.cursors[panelSpecs] != wantCursorA {
		t.Fatalf("session 0 state lost: focus=%v cursor=%d, want focus=%v cursor=%d", m.focus, m.cursors[panelSpecs], wantFocusA, wantCursorA)
	}
}

func TestSessionSwitcherHeaderPillAndRowClicks(t *testing.T) {
	m, _, _ := multiSessionModel(t, 120, 40, false)

	_, x0, x1 := m.renderHeaderWithPill()
	if x1 <= x0 {
		t.Fatalf("expected non-empty header pill bounds, got [%d, %d)", x0, x1)
	}

	// Clicking the header pill opens the switcher.
	m = step(t, m, tea.MouseClickMsg{X: x0 + 1, Y: 0, Button: tea.MouseLeft})
	if !m.showSessions {
		t.Fatal("clicking header pill did not open session switcher")
	}

	// Clicking the header pill again toggles it closed.
	m = step(t, m, tea.MouseClickMsg{X: x0 + 1, Y: 0, Button: tea.MouseLeft})
	if m.showSessions {
		t.Fatal("clicking header pill while open did not close session switcher")
	}

	// Open again and click the second session, accounting for wrapped paths.
	m = step(t, m, tea.MouseClickMsg{X: x0 + 1, Y: 0, Button: tea.MouseLeft})
	view := ansi.Strip(m.View().Content)
	if !strings.Contains(view, "[1] Changes") {
		t.Fatalf("expected underlying panels to remain visible around centered session modal:\n%s", view)
	}
	r := m.sessionModalRect()
	row := 0
	for i, line := range m.sessionRows(r.w - 2) {
		if line.session == 1 {
			row = i
			break
		}
	}
	m = step(t, m, tea.MouseClickMsg{X: r.x + 5, Y: r.y + 2 + row - m.sessionOffset, Button: tea.MouseLeft})
	if m.showSessions {
		t.Fatal("clicking a session row did not close switcher")
	}
	if m.active != 1 {
		t.Fatalf("clicking row 1 set active = %d, want 1", m.active)
	}

	// Open again and click outside the centered modal -> closes without switching.
	m = step(t, m, key("x"))
	m = step(t, m, tea.MouseClickMsg{X: 1, Y: 2, Button: tea.MouseLeft})
	if m.showSessions {
		t.Fatal("clicking outside session modal did not close it")
	}
	if m.active != 1 {
		t.Fatalf("outside click should not change active session, got %d", m.active)
	}
}

func TestSessionSwitcherAddAndRemoveFlows(t *testing.T) {
	tmp := t.TempDir()
	rootA := copyFixtureRepo(t, tmp, "repo-alpha")
	rootB := copyFixtureRepo(t, tmp, "repo-beta")
	snapA, err := spec.Load(rootA)
	if err != nil {
		t.Fatal(err)
	}

	m := New(Options{Root: rootA, Display: rootA, Interval: time.Hour})
	m = step(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})
	m = step(t, m, loadedMsg{sessionID: m.sessions[0].id, snap: snapA})

	// Single session must not render a session pill.
	if _, x0, x1 := m.renderHeaderWithPill(); x1 > x0 {
		t.Fatalf("single session should not render pill, got [%d, %d)", x0, x1)
	}

	// Open overlay; pressing d with 1 session is a no-op.
	m = step(t, m, key("x"))
	m = step(t, m, key("d"))
	if len(m.sessions) != 1 {
		t.Fatalf("len(sessions) = %d after d on single session, want 1", len(m.sessions))
	}

	// Press a, submit invalid path -> inline error, stays in add mode.
	m = step(t, m, key("a"))
	if !m.addingSession {
		t.Fatal("expected addingSession=true after pressing a")
	}
	m.sessionInput.SetValue(filepath.Join(tmp, "does-not-exist"))
	m = step(t, m, key("enter"))
	if !m.addingSession || m.sessionInputErr == "" {
		t.Fatalf("expected inline error for missing path, adding=%v err=%q", m.addingSession, m.sessionInputErr)
	}

	// Esc cancels add mode without closing overlay.
	m = step(t, m, key("esc"))
	if m.addingSession || !m.showSessions {
		t.Fatalf("after esc from add mode: adding=%v show=%v", m.addingSession, m.showSessions)
	}

	// Add quoted path to repo-beta.
	m = step(t, m, key("a"))
	m.sessionInput.SetValue(`"` + rootB + `"`)
	next, cmd := m.Update(key("enter"))
	m = next.(Model)
	if cmd == nil {
		t.Fatal("expected scan+git cmd when adding a new session")
	}
	if len(m.sessions) != 2 || m.active != 1 || m.showSessions {
		t.Fatalf("after adding repo-beta: len=%d active=%d show=%v", len(m.sessions), m.active, m.showSessions)
	}

	// Switch back to session 0, then add repo-beta again -> deduplicates & switches.
	m = step(t, m, key("x"))
	m = step(t, m, key("1"))
	if m.active != 0 {
		t.Fatalf("active = %d, want 0", m.active)
	}
	m = step(t, m, key("x"))
	m = step(t, m, key("a"))
	m.sessionInput.SetValue(rootB)
	m = step(t, m, key("enter"))
	if len(m.sessions) != 2 || m.active != 1 || m.showSessions {
		t.Fatalf("duplicate add should switch without duplicating: len=%d active=%d show=%v", len(m.sessions), m.active, m.showSessions)
	}

	// Remove active session 1 with d -> falls back cleanly to session 0.
	m = step(t, m, key("x"))
	m = step(t, m, key("d"))
	if len(m.sessions) != 1 || m.active != 0 {
		t.Fatalf("after removing active session: len=%d active=%d", len(m.sessions), m.active)
	}
}

func TestExpandUserPath(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no user home dir")
	}
	if got := expandUserPath(`  "~/projects/demo"  `); got != filepath.Join(home, "projects", "demo") {
		t.Errorf("expandUserPath quoted tilde = %q", got)
	}
	if got := expandUserPath(`'~'`); got != home {
		t.Errorf("expandUserPath tilde = %q, want %q", got, home)
	}
	if got := expandUserPath("   "); got != "" {
		t.Errorf("expandUserPath blank = %q, want empty", got)
	}
}

func TestSessionsOverlayFitsTerminal(t *testing.T) {
	for _, size := range [][2]int{{160, 45}, {80, 24}, {84, 46}, {40, 10}, {20, 5}, {3, 2}, {1, 1}} {
		m, _, _ := multiSessionModel(t, size[0], size[1], false)
		m.sessions[1].unreadCount = 3
		m.sessions[1].lastActivityAt = time.Now()
		m.sessions[1].lastActivityDetail = "tasks 1/4 → 2/4 in add-due-dates"

		states := []struct {
			name string
			fn   func(Model) Model
		}{
			{"pill", func(m Model) Model { return m }},
			{"switcher", func(m Model) Model { return step(t, m, key("x")) }},
			{"add-input", func(m Model) Model { return step(t, m, key("a")) }},
			{"add-error", func(m Model) Model {
				m.sessionInput.SetValue("nonexistent-dir-xyz")
				return step(t, m, key("enter"))
			}},
		}
		for _, st := range states {
			m = st.fn(m)
			lines := strings.Split(m.View().Content, "\n")
			if len(lines) != size[1] {
				t.Fatalf("%dx%d (%s): %d lines, want %d", size[0], size[1], st.name, len(lines), size[1])
			}
			for i, l := range lines {
				if w := ansi.StringWidth(l); w > size[0] {
					t.Fatalf("%dx%d (%s): line %d is %d wide", size[0], size[1], st.name, i, w)
				}
			}
		}
	}
}

func TestSessionSwitcherLocalVsActiveCounts(t *testing.T) {
	base := t.TempDir()
	wtMain := filepath.Join(base, "alpha-main")
	wtFeat := filepath.Join(base, "alpha-feat")
	standalone := filepath.Join(base, "beta-standalone")

	m := New(Options{Sessions: []SessionTarget{
		{Root: wtMain, Display: wtMain},
		{Root: wtFeat, Display: wtFeat},
		{Root: standalone, Display: standalone},
	}})
	m = step(t, m, tea.WindowSizeMsg{Width: 140, Height: 40})
	m = step(t, m, gitMsg{sessionID: m.sessions[0].id, worktrees: gitx.Worktrees{
		Key: "repo-alpha",
		Roots: []gitx.Worktree{
			{Root: wtMain, Branch: "main"},
			{Root: wtFeat, Branch: "feat"},
		},
	}})
	m = step(t, m, loadedMsg{sessionID: m.sessions[0].id, snap: &spec.Snapshot{
		Root: wtMain, Exists: true, Changes: []spec.Change{{ID: "c1"}, {ID: "c2"}},
	}})
	m = step(t, m, loadedMsg{sessionID: m.sessions[1].id, snap: &spec.Snapshot{
		Root: wtFeat, Exists: true, Changes: []spec.Change{{ID: "c3"}},
	}})
	m = step(t, m, loadedMsg{sessionID: m.sessions[2].id, snap: &spec.Snapshot{
		Root: standalone, Exists: true, Changes: []spec.Change{{ID: "s1"}, {ID: "s2"}, {ID: "s3"}},
	}})

	row0 := ansi.Strip(strings.Join(m.renderSessionRow(0, 100), "\n"))
	row1 := ansi.Strip(strings.Join(m.renderSessionRow(1, 100), "\n"))
	row2 := ansi.Strip(strings.Join(m.renderSessionRow(2, 100), "\n"))

	if !strings.Contains(row0, "2 local") || strings.Contains(row0, "2 active") {
		t.Errorf("linked worktree row 0 = %q, want %q", row0, "2 local")
	}
	if !strings.Contains(row1, "1 local") || strings.Contains(row1, "1 active") {
		t.Errorf("linked worktree row 1 = %q, want %q", row1, "1 local")
	}
	if !strings.Contains(row2, "3 active") || strings.Contains(row2, "3 local") {
		t.Errorf("standalone session row 2 = %q, want %q", row2, "3 active")
	}
}

func TestSessionSwitcherFooterHintsResponsive(t *testing.T) {
	hintLine := func(modal string) string {
		lines := strings.Split(ansi.Strip(modal), "\n")
		if len(lines) < 2 {
			t.Fatalf("unexpected short modal:\n%s", ansi.Strip(modal))
		}
		return lines[len(lines)-2]
	}

	// 60x16 with 2 sessions: priority hints fit whole with no ellipsis.
	m2, _, _ := multiSessionModel(t, 60, 16, false)
	m2 = step(t, m2, key("x"))
	narrow2 := hintLine(m2.renderSessionsOverlay(m2.sessionModalRect()))
	if strings.Contains(narrow2, "…") {
		t.Fatalf("60x16 (2 sessions) footer truncated mid-token: %q", narrow2)
	}
	for _, want := range []string{"enter switch", "a add dir", "d close", "esc/x close"} {
		if !strings.Contains(narrow2, want) {
			t.Errorf("60x16 (2 sessions) footer %q missing %q", narrow2, want)
		}
	}

	// 60x16 with 1 session: omits d close and retains j/k move with no ellipsis.
	m1 := fixtureModel(t, 60, 16)
	m1 = step(t, m1, key("x"))
	narrow1 := hintLine(m1.renderSessionsOverlay(m1.sessionModalRect()))
	if strings.Contains(narrow1, "…") {
		t.Fatalf("60x16 (1 session) footer truncated mid-token: %q", narrow1)
	}
	for _, want := range []string{"enter switch", "a add dir", "j/k move", "esc/x close"} {
		if !strings.Contains(narrow1, want) {
			t.Errorf("60x16 (1 session) footer %q missing %q", narrow1, want)
		}
	}
	if strings.Contains(narrow1, "d close") {
		t.Errorf("60x16 (1 session) footer %q should omit d close", narrow1)
	}

	// 140x40 with 2 sessions: renders full wide hints without truncation.
	mWide, _, _ := multiSessionModel(t, 140, 40, false)
	mWide = step(t, mWide, key("x"))
	wide := hintLine(mWide.renderSessionsOverlay(mWide.sessionModalRect()))
	if strings.Contains(wide, "…") {
		t.Fatalf("140x40 footer truncated: %q", wide)
	}
	for _, want := range []string{"j/k move", "PgUp/PgDn scroll", "enter/click switch", "1-9 jump", "a add dir", "d close", "esc/x close"} {
		if !strings.Contains(wide, want) {
			t.Errorf("140x40 footer %q missing %q", wide, want)
		}
	}

	// Ultra-narrow add-session prompt keeps esc cancel whole without mid-token truncation.
	mAdd := fixtureModel(t, 24, 16)
	mAdd = step(t, mAdd, key("x"))
	mAdd = step(t, mAdd, key("a"))
	addLine := hintLine(mAdd.renderSessionsOverlay(mAdd.sessionModalRect()))
	if strings.Contains(addLine, "…") || !strings.Contains(addLine, "esc cancel") {
		t.Errorf("24x16 add-session footer = %q, want whole esc cancel without ellipsis", addLine)
	}
}

func TestSessionTabDirectoryCompletion(t *testing.T) {
	tmp := t.TempDir()
	for _, rel := range []string{
		"alpha-repo/nested-dir",
		"app-a",
		"app-b",
		"app-c",
		".hidden-dir",
	} {
		if err := os.MkdirAll(filepath.Join(tmp, rel), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(tmp, "app-file.txt"), []byte("not a dir"), 0o644); err != nil {
		t.Fatal(err)
	}
	symlinkCreated := os.Symlink(filepath.Join(tmp, "alpha-repo"), filepath.Join(tmp, "sym-repo")) == nil

	slashRoot := filepath.ToSlash(tmp)
	if !strings.HasSuffix(slashRoot, "/") {
		slashRoot += "/"
	}

	// Unique match appends separator and allows descending on next Tab.
	m := fixtureModel(t, 120, 40)
	m = step(t, m, key("x"))
	m = step(t, m, key("a"))

	// Prompt footer advertises "tab complete".
	overlay := ansi.Strip(m.renderSessionsOverlay(m.sessionModalRect()))
	if !strings.Contains(overlay, "tab complete") {
		t.Fatalf("add-directory prompt missing 'tab complete' hint:\n%s", overlay)
	}

	m.sessionInput.SetValue(slashRoot + "alp")
	m = step(t, m, key("tab"))
	if got, want := m.sessionInput.Value(), slashRoot+"alpha-repo/"; got != want {
		t.Fatalf("unique match = %q, want %q", got, want)
	}
	m = step(t, m, key("tab"))
	if got, want := m.sessionInput.Value(), slashRoot+"alpha-repo/nested-dir/"; got != want {
		t.Fatalf("descend unique match = %q, want %q", got, want)
	}

	// Symlink to directory is included when OS supports symlinks.
	if symlinkCreated {
		cands := completeDirectoryCandidates(slashRoot + "sym")
		if len(cands) != 1 || cands[0] != slashRoot+"sym-repo" {
			t.Fatalf("symlink completion = %v, want [%s]", cands, slashRoot+"sym-repo")
		}
	}

	// Multiple matches cycle forward with Tab, backward with Shift+Tab, and skip regular files.
	shiftTab := tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}
	m.sessionInput.SetValue(slashRoot + "app-")
	m.resetSessionTabCompletion()
	wantCycle := []string{slashRoot + "app-a", slashRoot + "app-b", slashRoot + "app-c", slashRoot + "app-a"}
	for i, want := range wantCycle {
		m = step(t, m, key("tab"))
		if got := m.sessionInput.Value(); got != want {
			t.Fatalf("Tab step %d = %q, want %q", i, got, want)
		}
	}
	// Overlay shows match progress while cycling.
	cycleOverlay := ansi.Strip(m.renderSessionsOverlay(m.sessionModalRect()))
	if !strings.Contains(cycleOverlay, "(1/3)") {
		t.Fatalf("cycling overlay missing (1/3) counter:\n%s", cycleOverlay)
	}

	// Shift+Tab cycles backward and wraps around.
	m = step(t, m, shiftTab)
	if got, want := m.sessionInput.Value(), slashRoot+"app-c"; got != want {
		t.Fatalf("Shift+Tab wrap = %q, want %q", got, want)
	}
	m = step(t, m, shiftTab)
	if got, want := m.sessionInput.Value(), slashRoot+"app-b"; got != want {
		t.Fatalf("Shift+Tab step 2 = %q, want %q", got, want)
	}

	// Editing resets completion cycle.
	m = step(t, m, key("/"))
	if len(m.sessionTabMatches) != 0 {
		t.Fatalf("typing '/' did not reset sessionTabMatches: %v", m.sessionTabMatches)
	}

	// Hidden dot-directories are omitted unless '.' is typed.
	if cands := completeDirectoryCandidates(slashRoot); strings.Contains(strings.Join(cands, ","), ".hidden-dir") {
		t.Fatalf("dot-dir leaked into default candidates: %v", cands)
	}
	if cands := completeDirectoryCandidates(slashRoot + "."); len(cands) != 1 || cands[0] != slashRoot+".hidden-dir" {
		t.Fatalf("dot-prefix candidates = %v, want [%s.hidden-dir]", cands, slashRoot)
	}

	// Leading '~' prefix is preserved without expanding to an absolute home path.
	t.Setenv("HOME", tmp)
	t.Setenv("USERPROFILE", tmp)
	t.Setenv("HOMEDRIVE", "")
	t.Setenv("HOMEPATH", "")
	tildeCands := completeDirectoryCandidates("~/app-")
	wantTilde := []string{"~/app-a", "~/app-b", "~/app-c"}
	if strings.Join(tildeCands, ",") != strings.Join(wantTilde, ",") {
		t.Fatalf("tilde candidates = %v, want %v", tildeCands, wantTilde)
	}
	bareTilde := completeDirectoryCandidates("~")
	if len(bareTilde) == 0 || !strings.HasPrefix(bareTilde[0], "~/") || strings.Contains(strings.Join(bareTilde, ","), ".hidden-dir") {
		t.Fatalf("bare tilde candidates = %v, want ~/... without dot-dirs", bareTilde)
	}

	// Non-existent directory is a clean no-op with no spurious error.
	m.sessionInput.SetValue(slashRoot + "does-not-exist/sub")
	m.resetSessionTabCompletion()
	m = step(t, m, key("tab"))
	if m.sessionInputErr != "" || m.sessionInput.Value() != slashRoot+"does-not-exist/sub" {
		t.Fatalf("missing dir Tab should be no-op: val=%q err=%q", m.sessionInput.Value(), m.sessionInputErr)
	}
}
