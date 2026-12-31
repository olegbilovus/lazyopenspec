package ui

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/olegbilovus/lazyopenspec/internal/diffx"
	"github.com/olegbilovus/lazyopenspec/internal/gitx"
	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

func TestCompactStatusControls(t *testing.T) {
	root, other := problemRepo(t), t.TempDir()
	snap, err := spec.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	m := New(Options{Sessions: []SessionTarget{
		{Root: root, Display: filepath.Join(root, "開発", "検証-repository")},
		{Root: other, Display: other},
	}})
	m = step(t, m, tea.WindowSizeMsg{Width: 60, Height: 16})
	m = step(t, m, loadedMsg{sessionID: m.sessions[0].id, snap: snap})
	m.conflictCount = 3
	header, x0, x1 := m.renderHeaderWithPill()
	for _, want := range []string{"検証-repository", "3 conflicts", "✗ 1 error"} {
		if !strings.Contains(ansi.Strip(header), want) {
			t.Errorf("header %q missing %q", ansi.Strip(header), want)
		}
	}
	if got := ansi.Strip(ansi.Cut(header, x0, x1)); got != "[1/2]" {
		t.Fatalf("session hit [%d,%d) covers %q in %q", x0, x1, got, ansi.Strip(header))
	}
	m = step(t, m, tea.MouseClickMsg{X: x0, Y: 0, Button: tea.MouseLeft})
	if !m.showSessions {
		t.Fatal("clicking the compact session badge should open the switcher")
	}
	m = step(t, m, key("esc"))
	m = selectChange(t, m, "bad")
	m.tabs[m.target().key()] = problemsTabKey
	m = step(t, m, key("0"))
	m = step(t, m, tea.WindowSizeMsg{Width: 30, Height: 16})
	if got := ansi.Strip(m.renderFooter()); !strings.Contains(got, "enter open file") ||
		!strings.Contains(got, "? help") || strings.Contains(got, "…") {
		t.Fatalf("expected whole Problems and Help hints, got %q", got)
	}
	m.copyNotice = "Copied 5 chars"
	if got := ansi.Strip(m.renderFooter()); !strings.Contains(got, "Copied 5 chars") || !strings.Contains(got, "? help") {
		t.Fatalf("expected copy feedback and Help, got %q", got)
	}
	m.err = errors.New("reload failed")
	if got := ansi.Strip(m.renderFooter()); !strings.Contains(got, "reload failed") {
		t.Fatalf("expected error feedback, got %q", got)
	}

	// Ultra-narrow compact status header switches conflicts to ⇄N alongside ✗N errors.
	m = step(t, m, tea.WindowSizeMsg{Width: 28, Height: 16})
	narrowHeader, _, _ := m.renderHeaderWithPill()
	plainNarrow := ansi.Strip(narrowHeader)
	if w := ansi.StringWidth(narrowHeader); w > 28 {
		t.Fatalf("ultra-narrow header width = %d > 28: %q", w, plainNarrow)
	}
	if !strings.Contains(plainNarrow, "⇄3") || !strings.Contains(plainNarrow, "✗1") {
		t.Fatalf("ultra-narrow header = %q, want ⇄3 and ✗1", plainNarrow)
	}
	if strings.Contains(plainNarrow, "!3") {
		t.Fatalf("ultra-narrow header still used !3 for conflicts: %q", plainNarrow)
	}
}

func TestCompactDetailClickTargets(t *testing.T) {
	m := selectChange(t, repoModel(t, problemRepo(t), 60, 16), "bad")
	m.copyClipboard = func(string) tea.Cmd { return nil }
	d := m.geometry().detail()
	visible := strings.Split(ansi.Strip(m.View().Content), "\n")
	if !d.compact || d.viewport.h != 6 || !strings.Contains(visible[d.metadataRow], "✗") ||
		!strings.Contains(visible[d.tabRow], "proposal.md") {
		t.Fatalf("expected compact diagnostics, tabs and six document rows, got %+v\n%s", d, strings.Join(visible, "\n"))
	}
	_, hits := m.compactDetailMetadata(m.target(), d.viewport.w)
	m = step(t, m, tea.MouseClickMsg{X: d.viewport.x + hits[0].x0, Y: d.metadataRow, Button: tea.MouseLeft})
	if !m.onProblemsTab() || m.focus != panelMain {
		t.Fatal("clicking the visible problem chip should focus Problems")
	}
	row := d.viewport.y + m.problemFirst[0] - m.vp.YOffset()
	m = step(t, m, tea.MouseClickMsg{X: d.viewport.x + 1, Y: row, Button: tea.MouseLeft})
	if m.onProblemsTab() {
		t.Fatal("clicking a problem row should open its artifact")
	}
	before, _ := m.currentTab(m.target())
	m = step(t, m, tea.MouseWheelMsg{X: d.viewport.x + 1, Y: d.tabRow, Button: tea.MouseWheelDown})
	after, _ := m.currentTab(m.target())
	if before.key == after.key {
		t.Fatal("wheel over the compact tab bar should cycle tabs")
	}
	m = step(t, m, key("]"))
	m = step(t, m, tea.MouseClickMsg{X: d.viewport.x + 1, Y: d.viewport.y + m.tocRows, Button: tea.MouseLeft})
	if !m.sel.dragging {
		t.Fatal("the compact document viewport should accept drag selection")
	}

	m = selectChange(t, fixtureModel(t, 60, 16), "harden-session-security")
	d = m.geometry().detail()
	rendered, hits := m.tabBarLayout(m.target(), d.viewport.w)
	plain := ansi.Strip(rendered)
	rightIdx := strings.Index(plain, "›")
	if rightIdx < 0 {
		t.Fatal("test requires compact tab overflow")
	}
	rightCol := ansi.StringWidth(plain[:rightIdx])
	for _, hit := range hits {
		if rightCol >= hit.x0 && rightCol < hit.x1 {
			m = step(t, m, tea.MouseClickMsg{X: d.viewport.x + hit.x0, Y: d.tabRow, Button: tea.MouseLeft})
			if tab, _ := m.currentTab(m.target()); tab.key != hit.tabKey {
				t.Fatalf("compact overflow click activated %q, want %q", tab.key, hit.tabKey)
			}
			return
		}
	}
	t.Fatalf("missing hit for compact overflow arrow at col %d in %+v", rightCol, hits)
}

func TestResizeKeepsCurrentDiff(t *testing.T) {
	m := fixtureModel(t, 85, 24)
	m = selectChange(t, m, "harden-session-security")
	m = step(t, m, key("]"))
	m = step(t, m, key("0"))
	current, ok := m.currentTab(m.target())
	if !ok {
		t.Fatal("test requires a selected artifact")
	}
	const dirty = " M"
	m = step(t, m, gitMsg{sessionID: m.id, status: gitx.Status{IsRepo: true, Dirty: map[string]string{current.path: dirty}}})
	m = step(t, m, key("d"))
	if !m.diffMode {
		t.Fatal("test requires a diff for a selected artifact")
	}
	diff := diffx.Unified("a", "b", "before\n", strings.Repeat("changed line with enough content to wrap in side-by-side mode\n", 50), 3)
	m = step(t, m, diffMsg{sessionID: m.id, path: current.path, key: fmt.Sprintf("%s|%d|%s", current.path, current.mod.UnixNano(), dirty), text: diff})
	m.vp.GotoBottom()
	if m.vp.YOffset() == 0 {
		t.Fatal("test requires a nonzero offset in the rendered diff")
	}
	item := m.target().key()
	for _, size := range [][2]int{{84, 24}, {60, 16}, {85, 24}} {
		oldOffset := m.vp.YOffset()
		m = step(t, m, tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		tab, _ := m.currentTab(m.target())
		if m.focus != panelMain || m.target().key() != item || tab.key != current.key || !m.diffMode {
			t.Fatalf("resize to %v changed the current view", size)
		}
		want := min(oldOffset, max(m.vp.TotalLineCount()-m.vp.Height(), 0))
		if m.vp.YOffset() != want {
			t.Fatalf("resize to %v gave offset %d, want %d", size, m.vp.YOffset(), want)
		}
	}
}

func TestConfigResponsiveAndHelp(t *testing.T) {
	for _, size := range [][2]int{{60, 90}, {40, 10}} {
		m := fixtureModel(t, size[0], size[1])
		m = step(t, m, key("2"))
		row := ansi.Strip(m.renderRow(panelSpecs, 0, size[0]-2, true, true))
		if !strings.Contains(row, "config.yaml") || strings.Contains(row, "req") {
			t.Fatalf("%dx%d row: %q", size[0], size[1], row)
		}
	}
	m := fixtureModel(t, 120, 60)
	m = step(t, m, key("?"))
	help := ansi.Strip(m.renderHelpOverlay(rect{x: 0, y: 0, w: 120, h: 60}))
	if !strings.Contains(help, "project config appears first") {
		t.Fatalf("missing config legend: %s", help)
	}
}

func TestWideAndCompactStatusHeaderWithFollowAndUnread(t *testing.T) {
	root := problemRepo(t)
	snap, err := spec.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	// Add ready-to-archive and active changes so the stats segment is long.
	for i := range 6 {
		snap.Changes = append(snap.Changes, spec.Change{
			ID:    fmt.Sprintf("change-%d", i),
			Name:  fmt.Sprintf("change-%d", i),
			Tasks: spec.TaskStats{Done: 2, Total: 2},
		})
	}
	base := t.TempDir()
	display := filepath.Join(base, "deep", "workspace", "project-alpha")
	m := New(Options{
		Follow: true,
		Sessions: []SessionTarget{
			{Root: root, Display: display},
			{Root: filepath.Join(base, "wt-1"), Display: filepath.Join(base, "wt-1")},
			{Root: filepath.Join(base, "wt-2"), Display: filepath.Join(base, "wt-2")},
			{Root: filepath.Join(base, "other"), Display: filepath.Join(base, "other")},
		},
	})
	m = step(t, m, tea.WindowSizeMsg{Width: 175, Height: 40})
	m = step(t, m, loadedMsg{sessionID: m.sessions[0].id, snap: snap})
	m.sessions[1].unreadCount = 1
	m.conflictCount = 2
	m.repositoryView = &repositoryView{snap: *snap, count: 3}
	m.git = gitx.Status{
		IsRepo: true,
		Branch: "main",
		Dirty: map[string]string{
			"a": " M", "b": " M", "c": " M", "d": " M", "e": " M", "f": " M", "g": "??",
		},
	}
	m.lastSeen = m.now.Add(-12 * time.Second)

	header, x0, x1 := m.renderHeaderWithPill()
	plain := ansi.Strip(header)
	if w := ansi.StringWidth(header); w > 175 {
		t.Fatalf("175-col header width = %d > 175: %q", w, plain)
	}
	for _, want := range []string{"lazyopenspec", "[1/4 · +1 new]", "2 conflicts", "✗ 1 error", "project-alpha", "3 worktrees", "main +7 uncommitted", "FOLLOW", "last edit", "│"} {
		if !strings.Contains(plain, want) {
			t.Errorf("175-col header %q missing %q", plain, want)
		}
	}
	if strings.Index(plain, "FOLLOW") < strings.Index(plain, "main +7 uncommitted") ||
		strings.Index(plain, "FOLLOW") < strings.Index(plain, "3 worktrees") {
		t.Fatalf("FOLLOW scrambled before worktrees/branch at 175 cols: %q", plain)
	}
	if got := ansi.Strip(ansi.Cut(header, x0, x1)); got != "[1/4 · +1 new]" {
		t.Fatalf("175-col pill hit [%d,%d) = %q in %q", x0, x1, got, plain)
	}

	// Narrower compact widths keep right-side status at the end (never ahead of worktrees/branch)
	// and preserve exact clickable pill coordinates.
	for _, width := range []int{110, 90, 60} {
		m = step(t, m, tea.WindowSizeMsg{Width: width, Height: 20})
		h, px0, px1 := m.renderHeaderWithPill()
		p := ansi.Strip(h)
		if w := ansi.StringWidth(h); w > width {
			t.Errorf("%d-col header width = %d > %d: %q", width, w, width, p)
		}
		if fi, wi := strings.Index(p, "FOLLOW"), strings.Index(p, "worktree"); fi >= 0 && wi >= 0 && fi < wi {
			t.Errorf("%d-col header placed FOLLOW before worktrees: %q", width, p)
		}
		if fi, bi := strings.Index(p, "FOLLOW"), strings.Index(p, "main"); fi >= 0 && bi >= 0 && fi < bi {
			t.Errorf("%d-col header placed FOLLOW before branch: %q", width, p)
		}
		if px1 <= px0 {
			t.Errorf("%d-col header lost clickable pill coordinates: [%d,%d) in %q", width, px0, px1, p)
		} else if got := ansi.Strip(ansi.Cut(h, px0, px1)); !strings.HasPrefix(got, "[1/4") || !strings.HasSuffix(got, "]") {
			t.Errorf("%d-col header pill hit [%d,%d) = %q in %q", width, px0, px1, got, p)
		}
	}
}

func TestCompactProblemsDeduplicatesConflictSummaryAndResizesCleanly(t *testing.T) {
	main, linked, _ := linkedConflictFixture(t)
	m := uiConflictModel(t, fixtureConflictInputs(t, main, linked))
	m = selectConflictChange(t, m, 0, "expire-early")

	// Non-compact (140x44): Problems body includes top "1 conflict" summary line.
	if m.detailLayout().compact {
		t.Fatal("expected non-compact layout at 140x44")
	}
	fullDoc := ansi.Strip(strings.Join(m.docLines, "\n"))
	if !strings.HasPrefix(strings.TrimSpace(fullDoc), "1 conflict") {
		t.Fatalf("non-compact Problems body missing top conflict summary:\n%s", fullDoc)
	}

	// Resize to compact 60x16: compact header shows "1 conflict", body omits duplicate summary line.
	m = step(t, m, tea.WindowSizeMsg{Width: 60, Height: 16})
	d := m.detailLayout()
	if !d.compact {
		t.Fatal("expected compact layout at 60x16")
	}
	metaLine, _ := m.compactDetailMetadata(m.target(), d.viewport.w)
	if !strings.Contains(ansi.Strip(metaLine), "1 conflict") {
		t.Fatalf("compact metadata missing conflict count: %q", ansi.Strip(metaLine))
	}
	compactDoc := ansi.Strip(strings.Join(m.docLines, "\n"))
	if strings.Contains(compactDoc, "1 conflict") {
		t.Fatalf("compact conflict-only Problems body repeated summary line:\n%s", compactDoc)
	}
	if !strings.HasPrefix(strings.TrimSpace(compactDoc), "auth > Session expiry") {
		t.Fatalf("compact Problems body should begin directly with conflict title:\n%s", compactDoc)
	}

	// Resize back to 140x44: contentKey includes compact, so "1 conflict" summary reappears.
	m = step(t, m, tea.WindowSizeMsg{Width: 140, Height: 44})
	if m.detailLayout().compact {
		t.Fatal("expected non-compact layout after resizing back to 140x44")
	}
	restoredDoc := ansi.Strip(strings.Join(m.docLines, "\n"))
	if !strings.HasPrefix(strings.TrimSpace(restoredDoc), "1 conflict") {
		t.Fatalf("resizing out of compact did not restore conflict summary line:\n%s", restoredDoc)
	}

	// When both conflicts and validation problems exist in 60x16, keep the breakdown headers.
	m = step(t, m, tea.WindowSizeMsg{Width: 60, Height: 16})
	m.viewSnapshot().Problems = append(m.viewSnapshot().Problems, spec.Problem{
		Level:   spec.LevelError,
		Subject: spec.SubjectChange,
		ID:      m.target().change.ID,
		File:    "proposal.md",
		Message: "broken",
	})
	m.mainKey = ""
	m.syncMain()
	mixedDoc := ansi.Strip(strings.Join(m.docLines, "\n"))
	if !strings.Contains(mixedDoc, "1 conflict") || !strings.Contains(mixedDoc, "1 error, 0 warnings") {
		t.Fatalf("compact Problems with both conflicts and validation problems should retain breakdown headers:\n%s", mixedDoc)
	}

	// Selecting the second source with keyboard navigation in compact 60x16 opens the linked checkout.
	m.viewSnapshot().Problems = nil
	m.mainKey = ""
	m.syncMain()
	m = step(t, m, key("j"))
	m = step(t, m, key("enter"))
	if tb, ok := m.currentTab(m.target()); !ok || !strings.HasPrefix(tb.path, linked) {
		t.Fatalf("compact Problems keyboard open = %+v (ok=%v)", tb, ok)
	}
}

func TestSidebarSplitKeyboardResizeResetAndNoOps(t *testing.T) {
	m := fixtureModel(t, 120, 40)
	defaultMainX := m.geometry().main.x
	if m.sidebarPct != 0 || defaultMainX != 45 {
		t.Fatalf("default landscape split = pct:%d mainX:%d, want 0 and 45", m.sidebarPct, defaultMainX)
	}

	// Grow with '>'.
	m = step(t, m, key(">"))
	if m.sidebarPct != 40 || m.geometry().main.x != 48 {
		t.Fatalf("after '>': pct=%d mainX=%d, want 40 and 48", m.sidebarPct, m.geometry().main.x)
	}
	if m.copyNotice != "Sidebar: 40%" {
		t.Fatalf("after '>' notice = %q, want %q", m.copyNotice, "Sidebar: 40%")
	}

	// Shrink with '<'.
	m = step(t, m, key("<"))
	if m.sidebarPct != 37 || m.copyNotice != "Sidebar: 37%" {
		t.Fatalf("after '<': pct=%d notice=%q", m.sidebarPct, m.copyNotice)
	}

	// Clamp at min (25%).
	for range 10 {
		m = step(t, m, key("<"))
	}
	if m.sidebarPct != minSidebarPct || m.geometry().main.x != 30 || m.copyNotice != "Sidebar: 25%" {
		t.Fatalf("min clamp: pct=%d mainX=%d notice=%q", m.sidebarPct, m.geometry().main.x, m.copyNotice)
	}

	// Clamp at max (55%).
	for range 20 {
		m = step(t, m, key(">"))
	}
	if m.sidebarPct != maxSidebarPct || m.geometry().main.x != 66 || m.copyNotice != "Sidebar: 55%" {
		t.Fatalf("max clamp: pct=%d mainX=%d notice=%q", m.sidebarPct, m.geometry().main.x, m.copyNotice)
	}

	// Reset with '='.
	m = step(t, m, key("="))
	if m.sidebarPct != 0 || m.geometry().main.x != defaultMainX || m.copyNotice != "Sidebar: default" {
		t.Fatalf("reset '=': pct=%d mainX=%d notice=%q", m.sidebarPct, m.geometry().main.x, m.copyNotice)
	}

	// No-op in zoom mode.
	m = step(t, m, key("z"))
	m.copyNotice = ""
	for _, k := range []string{">", "<", "="} {
		m = step(t, m, key(k))
		if m.sidebarPct != 0 || m.copyNotice != "" {
			t.Fatalf("zoom mode %q mutated split: pct=%d notice=%q", k, m.sidebarPct, m.copyNotice)
		}
	}
	m = step(t, m, key("z"))

	// No-op in portrait mode.
	m = step(t, m, tea.WindowSizeMsg{Width: 60, Height: 40})
	m.copyNotice = ""
	for _, k := range []string{">", "<", "="} {
		m = step(t, m, key(k))
		if m.sidebarPct != 0 || m.copyNotice != "" {
			t.Fatalf("portrait mode %q mutated split: pct=%d notice=%q", k, m.sidebarPct, m.copyNotice)
		}
	}

	// Help overlay documents the new filter, sidebar resize, and session completion controls.
	m = step(t, m, tea.WindowSizeMsg{Width: 120, Height: 60})
	help := ansi.Strip(strings.Join(m.helpLines(), "\n"))
	for _, want := range []string{"< > / =", "drag split border", "clears active list filter", "tab completion"} {
		if !strings.Contains(help, want) {
			t.Errorf("help overlay missing %q:\n%s", want, help)
		}
	}
}

func TestSidebarSplitMouseBorderDrag(t *testing.T) {
	m := fixtureModel(t, 120, 40)
	g := m.geometry()
	startFocus := m.focus
	startCursor := m.cursors[panelChanges]

	// Click on the right edge of the sidebar (g.main.x - 1) and release without moving:
	// should not start text selection, change focus/row, or emit a bogus "Sidebar: 0%" notice.
	m = step(t, m, tea.MouseClickMsg{X: g.main.x - 1, Y: g.body.y + 4, Button: tea.MouseLeft})
	if !m.resizingSplit || m.sel.dragging || m.focus != startFocus || m.cursors[panelChanges] != startCursor {
		t.Fatalf("border click state: resizing=%v dragging=%v focus=%v cursor=%d", m.resizingSplit, m.sel.dragging, m.focus, m.cursors[panelChanges])
	}
	m = step(t, m, tea.MouseReleaseMsg{X: g.main.x - 1, Y: g.body.y + 4, Button: tea.MouseLeft})
	if m.resizingSplit || m.sidebarPct != 0 || m.copyNotice != "" {
		t.Fatalf("click-release without drag: resizing=%v pct=%d notice=%q", m.resizingSplit, m.sidebarPct, m.copyNotice)
	}

	// Click on g.main.x (left border of main pane), drag horizontally, verify clamping & release notice.
	m = step(t, m, tea.MouseClickMsg{X: g.main.x, Y: g.body.y + 5, Button: tea.MouseLeft})
	if !m.resizingSplit || m.sel.dragging {
		t.Fatalf("expected resizingSplit without text selection, got resizing=%v dragging=%v", m.resizingSplit, m.sel.dragging)
	}
	m = step(t, m, tea.MouseMotionMsg{X: 60, Y: g.body.y + 5, Button: tea.MouseLeft})
	if m.sidebarPct != 50 || m.geometry().main.x != 60 || m.sel.dragging {
		t.Fatalf("drag to x=60: pct=%d mainX=%d dragging=%v", m.sidebarPct, m.geometry().main.x, m.sel.dragging)
	}
	m = step(t, m, tea.MouseMotionMsg{X: 5, Y: g.body.y + 5, Button: tea.MouseLeft})
	if m.sidebarPct != minSidebarPct {
		t.Fatalf("drag far left pct = %d, want %d", m.sidebarPct, minSidebarPct)
	}
	m = step(t, m, tea.MouseMotionMsg{X: 115, Y: g.body.y + 5, Button: tea.MouseLeft})
	if m.sidebarPct != maxSidebarPct {
		t.Fatalf("drag far right pct = %d, want %d", m.sidebarPct, maxSidebarPct)
	}
	m = step(t, m, tea.MouseMotionMsg{X: 54, Y: g.body.y + 5, Button: tea.MouseLeft})
	m = step(t, m, tea.MouseReleaseMsg{X: 54, Y: g.body.y + 5, Button: tea.MouseLeft})
	if m.resizingSplit || m.sidebarPct != 45 || m.copyNotice != "Sidebar: 45%" {
		t.Fatalf("after release at x=54: resizing=%v pct=%d notice=%q", m.resizingSplit, m.sidebarPct, m.copyNotice)
	}

	// Clicking inside main pane viewport (below TOC) still starts text selection, not split resize.
	vp := m.mainViewportRect()
	m = step(t, m, tea.MouseClickMsg{X: vp.x + 2, Y: vp.y + m.tocRows + 1, Button: tea.MouseLeft})
	if m.resizingSplit || !m.sel.dragging {
		t.Fatalf("viewport click: resizing=%v dragging=%v", m.resizingSplit, m.sel.dragging)
	}
}
