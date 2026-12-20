package ui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

func fixtureModel(t *testing.T, w, h int) Model {
	t.Helper()
	root, err := filepath.Abs("../../testdata/fixture")
	if err != nil {
		t.Fatal(err)
	}
	snap, err := spec.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	m := New(Options{Root: root, Interval: time.Hour})
	return step(t, step(t, m, tea.WindowSizeMsg{Width: w, Height: h}), loadedMsg{snap: snap})
}

func step(t *testing.T, m Model, msg tea.Msg) Model {
	t.Helper()
	next, _ := m.Update(msg)
	return next.(Model)
}

func key(s string) tea.KeyPressMsg {
	switch s {
	case "tab":
		return tea.KeyPressMsg{Code: tea.KeyTab}
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	}
	return tea.KeyPressMsg{Code: rune(s[0]), Text: s}
}

// Every frame must be exactly the terminal size, at any size, in any panel.
func TestViewFitsTerminal(t *testing.T) {
	for _, size := range [][2]int{{160, 45}, {80, 24}, {84, 46}, {60, 90}, {40, 10}, {20, 5}, {3, 2}, {1, 1}} {
		m := fixtureModel(t, size[0], size[1])
		for _, k := range []string{"", "tab", "j", "]", "z", "?", "j", "G", "esc", "t", "j", "enter", "x", "a", "esc", "x", "2", "enter", "d", "v", "tab", "v"} {
			if k != "" {
				m = step(t, m, key(k))
			}
			lines := strings.Split(m.View().Content, "\n")
			if len(lines) != size[1] {
				t.Fatalf("%dx%d after %q: %d lines, want %d", size[0], size[1], k, len(lines), size[1])
			}
			for i, l := range lines {
				if w := ansi.StringWidth(l); w > size[0] {
					t.Fatalf("%dx%d after %q: line %d is %d wide", size[0], size[1], k, i, w)
				}
			}
		}
	}
}

func TestSelectionFollowsIDAcrossReloads(t *testing.T) {
	m := fixtureModel(t, 120, 40)
	m = step(t, m, key("j")) // add-due-dates
	if got := m.selected[panelChanges]; got != "add-due-dates" {
		t.Fatalf("selected %q", got)
	}
	beforeAct := len(m.activity)
	// A change sorting before it appears; the cursor should stay on add-due-dates.
	next := *m.snap
	next.Changes = append([]spec.Change{{ID: "aaa-new", Name: "aaa-new"}}, next.Changes...)
	m = step(t, m, loadedMsg{snap: &next})
	if got := m.idAt(panelChanges, m.cursors[panelChanges]); got != "add-due-dates" {
		t.Errorf("after reload cursor on %q, want add-due-dates", got)
	}
	if len(m.activity) != beforeAct+1 || m.activity[0].event.ID != "aaa-new" {
		t.Errorf("activity = %+v", m.activity)
	}
}

func TestResizeKeepsCursorVisible(t *testing.T) {
	m := fixtureModel(t, 120, 60)
	for range 4 {
		m = step(t, m, key("j"))
	}
	m = step(t, m, tea.WindowSizeMsg{Width: 120, Height: 16})
	h := m.geometry().panels[panelChanges].h - 2
	c, off := m.cursors[panelChanges], m.offsets[panelChanges]
	if c < off || c >= off+h {
		t.Errorf("cursor %d not within visible rows [%d,%d)", c, off, off+h)
	}
}

func TestAllocateFillsTotal(t *testing.T) {
	share := [numLists]int{35, 25, 15, 25}
	for _, total := range []int{4, 10, 37, 100} {
		rows := allocate([numLists]int{50, 3, 2, 1}, share, total)
		sum := 0
		for _, r := range rows {
			if r < 1 {
				t.Errorf("total %d: panel got %d rows", total, r)
			}
			sum += r
		}
		if sum != total {
			t.Errorf("total %d: allocated %d (%v)", total, sum, rows)
		}
	}
}

func TestAllocateProportionalAndFocusStable(t *testing.T) {
	share := [numLists]int{35, 25, 15, 25}

	cases := []struct {
		name  string
		want  [numLists]int
		total int
		exp   [numLists]int
	}{
		{
			name:  "empty repo surplus distributed proportionally",
			want:  [numLists]int{1, 1, 1, 1},
			total: 37,
			exp:   [numLists]int{13, 9, 6, 9},
		},
		{
			name:  "one-change repo surplus distributed proportionally",
			want:  [numLists]int{1, 2, 1, 5},
			total: 37,
			exp:   [numLists]int{11, 9, 5, 12},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := allocate(tc.want, share, tc.total)
			if got != tc.exp {
				t.Fatalf("allocate(%v, %v, %d) = %v, want %v", tc.want, share, tc.total, got, tc.exp)
			}
			sum := 0
			for i, r := range got {
				if r < 1 {
					t.Errorf("panel %d got %d rows, want >= 1", i, r)
				}
				if r >= 30 {
					t.Errorf("panel %d got %d rows, surplus should be balanced", i, r)
				}
				sum += r
			}
			if sum != tc.total {
				t.Errorf("sum(rows) = %d, want %d", sum, tc.total)
			}
		})
	}

	// Empty/small repo at normal height (120x40): focus changes across 1, 2, 3, 4, 0
	// keep all four sidebar panel heights completely stable.
	m := New(Options{Root: t.TempDir(), Interval: time.Hour})
	m = step(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})
	m = step(t, m, loadedMsg{snap: &spec.Snapshot{
		Root:    m.root,
		Exists:  true,
		Changes: []spec.Change{{ID: "only-change", Name: "only-change"}},
	}})
	basePanels := m.geometry().panels
	for _, k := range []string{"1", "2", "3", "4", "0", "1"} {
		m = step(t, m, key(k))
		if got := m.geometry().panels; got != basePanels {
			t.Fatalf("focus key %q changed normal-height panels:\ngot:  %v\nwant: %v", k, got, basePanels)
		}
	}

	// Below minNormal (120x20 -> bodyH = 18 < 22), squashed mode still expands the focused list.
	m = step(t, m, tea.WindowSizeMsg{Width: 120, Height: 20})
	m = step(t, m, key("1"))
	p1 := m.geometry().panels
	m = step(t, m, key("2"))
	p2 := m.geometry().panels
	if p1[panelChanges].h <= p1[panelSpecs].h || p2[panelSpecs].h <= p2[panelChanges].h {
		t.Fatalf("squashed mode should expand focused list: focus1=%v focus2=%v", p1, p2)
	}
}

func TestLayoutCycleAndFooterNotice(t *testing.T) {
	// Wide terminal (120x40, PortraitAuto): portrait -> landscape -> auto.
	m := fixtureModel(t, 120, 40)
	if m.portraitMode != "" && m.portraitMode != PortraitAuto {
		t.Fatalf("initial portraitMode = %q, want auto/empty", m.portraitMode)
	}
	if m.geometry().portrait {
		t.Fatal("expected landscape initially at 120x40")
	}

	wideSteps := []struct {
		mode     PortraitMode
		portrait bool
		notice   string
	}{
		{PortraitAlways, true, "Layout: portrait"},
		{PortraitNever, false, "Layout: landscape"},
		{PortraitAuto, false, "Layout: auto"},
	}
	var seqs []int
	for i, want := range wideSteps {
		next, cmd := m.Update(key("v"))
		m = next.(Model)
		if cmd == nil {
			t.Fatalf("wide press %d: expected non-nil expire cmd", i+1)
		}
		if m.portraitMode != want.mode || m.geometry().portrait != want.portrait {
			t.Fatalf("wide press %d: mode=%q portrait=%v, want mode=%q portrait=%v",
				i+1, m.portraitMode, m.geometry().portrait, want.mode, want.portrait)
		}
		if m.copyNotice != want.notice {
			t.Fatalf("wide press %d: notice = %q, want %q", i+1, m.copyNotice, want.notice)
		}
		if footer := ansi.Strip(m.renderFooter()); !strings.Contains(footer, want.notice) {
			t.Fatalf("wide press %d: footer %q missing %q", i+1, footer, want.notice)
		}
		seqs = append(seqs, m.copySeq)
	}
	// Stale expire msg does not clear current notice; matching expire msg clears it.
	m = step(t, m, copyExpireMsg{seq: seqs[0]})
	if m.copyNotice != "Layout: auto" {
		t.Fatalf("stale copyExpireMsg cleared notice: %q", m.copyNotice)
	}
	m = step(t, m, copyExpireMsg{seq: seqs[len(seqs)-1]})
	if m.copyNotice != "" {
		t.Fatalf("matching copyExpireMsg did not clear notice: %q", m.copyNotice)
	}
	if footer := ansi.Strip(m.renderFooter()); strings.Contains(footer, "Layout:") {
		t.Fatalf("footer still shows expired layout notice: %q", footer)
	}
	// After 3rd press returned to auto, resizing narrow activates portrait automatically.
	m = step(t, m, tea.WindowSizeMsg{Width: 80, Height: 40})
	if !m.geometry().portrait {
		t.Fatal("expected auto mode to switch to portrait after resizing to 80x40")
	}

	// Narrow terminal (70x30, PortraitAuto): landscape -> portrait -> auto.
	mn := fixtureModel(t, 70, 30)
	if !mn.geometry().portrait {
		t.Fatal("expected portrait initially at 70x30")
	}
	narrowSteps := []struct {
		mode     PortraitMode
		portrait bool
		notice   string
	}{
		{PortraitNever, false, "Layout: landscape"},
		{PortraitAlways, true, "Layout: portrait"},
		{PortraitAuto, true, "Layout: auto"},
	}
	for i, want := range narrowSteps {
		next, cmd := mn.Update(key("v"))
		mn = next.(Model)
		if cmd == nil {
			t.Fatalf("narrow press %d: expected non-nil expire cmd", i+1)
		}
		if mn.portraitMode != want.mode || mn.geometry().portrait != want.portrait {
			t.Fatalf("narrow press %d: mode=%q portrait=%v, want mode=%q portrait=%v",
				i+1, mn.portraitMode, mn.geometry().portrait, want.mode, want.portrait)
		}
		if footer := ansi.Strip(mn.renderFooter()); !strings.Contains(footer, want.notice) {
			t.Fatalf("narrow press %d: footer %q missing %q", i+1, footer, want.notice)
		}
	}
	// After 3rd press returned to auto, resizing wide returns to landscape automatically.
	mn = step(t, mn, tea.WindowSizeMsg{Width: 120, Height: 40})
	if mn.geometry().portrait {
		t.Fatal("expected auto mode to return to landscape after resizing to 120x40")
	}

	// Help overlay reflects the updated v layout cycle description.
	m = step(t, fixtureModel(t, 120, 40), key("?"))
	help := ansi.Strip(m.renderHelpOverlay(rect{x: 0, y: 0, w: 120, h: 40}))
	if !strings.Contains(help, "cycle layout (portrait / landscape / auto)") {
		t.Fatalf("help overlay missing updated v layout cycle wording:\n%s", help)
	}
}

func TestPortraitAuto(t *testing.T) {
	tests := []struct {
		w, h int
		want bool
	}{
		{84, 24, true},
		{80, 50, true},
		{60, 120, true},
		{85, 24, false},
		{160, 45, false},
	}
	m := fixtureModel(t, 120, 40)
	for _, tt := range tests {
		m = step(t, m, tea.WindowSizeMsg{Width: tt.w, Height: tt.h})
		if got := m.geometry().portrait; got != tt.want {
			t.Errorf("%dx%d: portrait = %v, want %v", tt.w, tt.h, got, tt.want)
		}
	}
	m.portraitMode = PortraitAlways
	if !m.geometry().portrait {
		t.Error("always: not portrait at 160x45")
	}
	m = fixtureModel(t, 60, 120)
	m.portraitMode = PortraitNever
	if m.geometry().portrait {
		t.Error("never: portrait at 60x120")
	}
	m = step(t, m, key("v"))
	m = step(t, m, tea.WindowSizeMsg{Width: 85, Height: 24})
	if !m.geometry().portrait {
		t.Fatal("manual portrait should stay pinned after widening")
	}
	m = step(t, m, key("z"))
	if g := m.geometry(); g.main != g.body {
		t.Fatal("zoom should fill the body")
	}
}

func TestPortraitStacksPanelsAboveMain(t *testing.T) {
	m := fixtureModel(t, 80, 62) // body 60: side 20, main 40
	g := m.geometry()
	if g.main.x != 0 || g.main.w != 80 || g.main.y != headerRows+20 || g.main.h != 40 {
		t.Errorf("main = %+v, want full width below a 20-row side section", g.main)
	}
	y := headerRows
	for p, r := range g.panels {
		if r.x != 0 || r.w != 80 || r.y != y {
			t.Errorf("panel %d = %+v, want full width at y=%d", p, r, y)
		}
		y += r.h
	}
	if y != g.main.y {
		t.Errorf("panels end at y=%d, main starts at %d", y, g.main.y)
	}
}

func TestCompactPortraitNavigation(t *testing.T) {
	m := fixtureModel(t, 80, 24)
	if g := m.geometry(); g.compactLists || g.listContent(panelChanges).h < 1 || m.vp.Height() < 1 {
		t.Fatalf("ordinary stack should show both panes: %+v", g)
	}
	m = step(t, m, tea.WindowSizeMsg{Width: 60, Height: 16})
	g := m.geometry()
	if !g.compactLists || g.listContent(panelChanges).h != 3 || m.vp.Height() < 1 {
		t.Fatalf("short stack should show three list rows and a preview: %+v", g)
	}
	specs := g.sections[panelSpecs]
	m = step(t, m, tea.MouseClickMsg{X: specs.x, Y: specs.y, Button: tea.MouseLeft})
	if m.focus != panelSpecs || m.target().panel != panelSpecs {
		t.Fatal("clicking Specs should focus its list and preview a spec")
	}
	r := m.geometry().listContent(panelSpecs)
	m = step(t, m, tea.MouseWheelMsg{X: r.x + 1, Y: r.y, Button: tea.MouseWheelDown})
	if m.cursors[panelSpecs] != 1 || m.target().spec.ID != m.idAt(panelSpecs, 1) {
		t.Fatal("wheel should move the active list and update the preview")
	}
	m = step(t, m, tea.MouseClickMsg{X: r.x + 1, Y: r.y, Button: tea.MouseLeft})
	if m.cursors[panelSpecs] != 0 {
		t.Fatal("first borderless list row should select the first item")
	}
	m = step(t, m, key("G"))
	if c, off := m.cursors[panelSpecs], m.offsets[panelSpecs]; c < off || c >= off+r.h {
		t.Fatal("keyboard navigation should keep the selected row visible")
	}
	m = step(t, m, key("z"))
	if g := m.geometry(); g.main != g.body || g.sections[panelSpecs].h != 0 {
		t.Fatal("zoom should hide compact navigation")
	}
	m = step(t, m, tea.WindowSizeMsg{Width: 45, Height: 8})
	m = step(t, m, key("z"))
	if g := m.geometry(); !g.compactLists || !g.body.contains(g.main.x, g.main.y) ||
		g.panels[panelSpecs].y+g.panels[panelSpecs].h != g.main.y {
		t.Fatalf("shorter stack should keep its panes within the body: %+v", g)
	}
}

func TestSquashedSidePanels(t *testing.T) {
	// A 20-row side section is below the normal-layout threshold (22) but
	// tall enough (>= 16) for 3-row squashed panels, like lazygit.
	m := fixtureModel(t, 80, 62)
	if got := m.sideHeights(20); got != [numLists]int{11, 3, 3, 3} {
		t.Errorf("focused Changes: heights %v", got)
	}
	m = step(t, m, key("2"))
	if got := m.sideHeights(20); got != [numLists]int{3, 11, 3, 3} {
		t.Errorf("focused Specs: heights %v", got)
	}
	m = step(t, m, key("0")) // main focused: Specs still drives it and stays open
	if got := m.sideHeights(20); got != [numLists]int{3, 11, 3, 3} {
		t.Errorf("main focused: heights %v", got)
	}
	if got := m.sideHeights(12); got != [numLists]int{1, 9, 1, 1} {
		t.Errorf("short section: heights %v, want title-only squashed panels", got)
	}
	if got := m.sideHeights(40); got[0] < 4 || got[1] < 4 {
		t.Errorf("tall section should not squash: %v", got)
	}
}

func TestTabWindowKeepsActiveTabVisible(t *testing.T) {
	m := fixtureModel(t, 120, 40)
	parts := []string{"proposal.md", "design.md", "tasks.md", "Δ one", "Δ two", "Δ three", "Δ four", "Δ five"}
	for active := range parts {
		got := ansi.Strip(m.tabWindow(parts, active, 30))
		if w := ansi.StringWidth(got); w > 30 {
			t.Errorf("active %d: %q is %d wide", active, got, w)
		}
		if !strings.Contains(got, parts[active]) {
			t.Errorf("active %d: %q hides the active tab", active, got)
		}
	}
	if got := ansi.Strip(m.tabWindow(parts, 7, 30)); !strings.HasPrefix(got, " ‹ ") {
		t.Errorf("tabs hidden on the left should be marked: %q", got)
	}
	if got := ansi.Strip(m.tabWindow(parts, 0, 30)); !strings.HasSuffix(got, " ›") {
		t.Errorf("tabs hidden on the right should be marked: %q", got)
	}
}

func TestEditDisabledWhenEditorMissing(t *testing.T) {
	// No $VISUAL/$EDITOR and empty PATH -> fallback "vi" is absent.
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "")
	t.Setenv("PATH", t.TempDir())

	m := fixtureModel(t, 120, 40)
	if m.canEdit {
		t.Fatal("expected canEdit=false when vi is not in PATH")
	}
	if footer := ansi.Strip(m.renderFooter()); strings.Contains(footer, "e edit") {
		t.Errorf("footer should hide e edit when no editor is available: %q", footer)
	}
	next, cmd := m.Update(key("e"))
	m = next.(Model)
	if cmd != nil {
		t.Fatal("pressing e without an installed editor must not return an exec cmd")
	}
	if m.err != nil {
		t.Fatalf("unexpected error after pressing e: %v", m.err)
	}

	// Misconfigured $EDITOR pointing to a nonexistent binary -> still disallowed.
	t.Setenv("EDITOR", "definitely-not-a-real-editor-xyz")
	if _, ok := resolveEditor(); ok {
		t.Fatal("expected resolveEditor=false for missing $EDITOR binary")
	}

	// Valid executable in $EDITOR -> allowed and advertised in footer.
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("EDITOR", exe)
	m2 := fixtureModel(t, 120, 40)
	if !m2.canEdit {
		t.Fatal("expected canEdit=true when $EDITOR exists")
	}
	if footer := ansi.Strip(m2.renderFooter()); !strings.Contains(footer, "e edit") {
		t.Errorf("footer should show e edit when editor is available: %q", footer)
	}
	_, cmd = m2.Update(key("e"))
	if cmd == nil {
		t.Fatal("pressing e with a valid editor should return an exec cmd")
	}
}

func TestEscClearsEditorError(t *testing.T) {
	m := fixtureModel(t, 120, 40)
	m = step(t, m, editorDoneMsg{err: errors.New("editor failed")})
	if m.err == nil {
		t.Fatal("expected editorDoneMsg error to be recorded")
	}
	m = step(t, m, key("esc"))
	if m.err != nil {
		t.Fatalf("expected esc to clear error, still have: %v", m.err)
	}
}

func TestHelpModalCenteredScrollableAndDismissible(t *testing.T) {
	// Use a short terminal (80x16) so help lines overflow and must scroll.
	m := fixtureModel(t, 80, 16)
	m = step(t, m, key("?"))
	if !m.showHelp {
		t.Fatal("expected showHelp=true after pressing ?")
	}
	if m.helpOffset != 0 {
		t.Fatalf("initial helpOffset = %d, want 0", m.helpOffset)
	}
	topView := ansi.Strip(m.View().Content)
	if !strings.Contains(topView, "Keys") || !strings.Contains(topView, "tab / shift+tab") {
		t.Fatalf("help modal missing top content:\n%s", topView)
	}
	if !strings.Contains(topView, "[1] Changes") {
		t.Fatalf("expected underlying UI panels visible around centered help modal:\n%s", topView)
	}

	// Scroll down via keyboard (j and G) to reach the bottom legend.
	m = step(t, m, key("j"))
	if m.helpOffset != 1 {
		t.Fatalf("after j helpOffset = %d, want 1", m.helpOffset)
	}
	m = step(t, m, key("G"))
	if m.helpOffset == 0 {
		t.Fatal("expected G to scroll help to bottom in short terminal")
	}
	bottomView := ansi.Strip(m.View().Content)
	if !strings.Contains(bottomView, "Legend:") || !strings.Contains(bottomView, "Activity:") || !strings.Contains(bottomView, "archived") || !strings.Contains(bottomView, "spec deltas, tasks") {
		t.Fatalf("expected full Legend including Activity symbols visible after scrolling to bottom:\n%s", bottomView)
	}

	// Mouse wheel up scrolls back toward top.
	prevOff := m.helpOffset
	m = step(t, m, tea.MouseWheelMsg{X: 40, Y: 8, Button: tea.MouseWheelUp})
	if m.helpOffset >= prevOff {
		t.Fatalf("wheel up did not decrease helpOffset (%d -> %d)", prevOff, m.helpOffset)
	}

	// Clicking inside modal keeps it open; clicking outside closes it.
	r := m.helpModalRect()
	m = step(t, m, tea.MouseClickMsg{X: r.x + 2, Y: r.y + 2, Button: tea.MouseLeft})
	if !m.showHelp {
		t.Fatal("clicking inside help modal should keep it open")
	}
	m = step(t, m, tea.MouseClickMsg{X: 0, Y: 2, Button: tea.MouseLeft})
	if m.showHelp {
		t.Fatal("clicking outside help modal should close it")
	}

	// Reopen and verify q and ? close help without quitting.
	m = step(t, m, key("?"))
	next, cmd := m.Update(key("q"))
	m = next.(Model)
	if cmd != nil || m.showHelp {
		t.Fatalf("q inside help should close modal without quitting: showHelp=%v cmd=%v", m.showHelp, cmd)
	}
}

func TestConfigNavigationAndActivity(t *testing.T) {
	m := fixtureModel(t, 120, 40)
	m = step(t, m, key("2"))
	if m.idAt(panelSpecs, 0) != spec.ConfigID || m.target().spec.ID != spec.ConfigID {
		t.Fatal("config is not first")
	}
	tabs := m.tabsFor(m.target())
	if len(tabs) != 1 || tabs[0].key != "config.yaml" {
		t.Fatalf("tabs = %+v", tabs)
	}
	m = step(t, m, key("j"))
	if m.idAt(panelSpecs, m.cursors[panelSpecs]) == spec.ConfigID {
		t.Fatal("j did not select a spec")
	}
	m = step(t, m, key("g"))
	if m.idAt(panelSpecs, m.cursors[panelSpecs]) != spec.ConfigID {
		t.Fatal("g did not select config")
	}
	old := m.snap
	next := *old
	config := *old.Config
	config.Content += "\ncontext: edited\n"
	config.ModTime = config.ModTime.Add(time.Second)
	next.Config = &config
	m = step(t, m, loadedMsg{snap: &next})
	if len(m.activity) == 0 || m.activity[0].event.ID != spec.ConfigID || len(m.activity[0].versions) != 2 {
		t.Fatalf("activity = %+v", m.activity)
	}
	m.jumpTo(m.activity[0].event)
	if m.focus != panelSpecs || m.selected[panelSpecs] != spec.ConfigID {
		t.Fatal("activity jump failed")
	}
	next.Config = nil
	m = step(t, m, loadedMsg{snap: &next})
	if m.idAt(panelSpecs, 0) == spec.ConfigID {
		t.Fatal("removed config still listed")
	}
	if _, _, _, ok := m.resolveEvent(spec.Event{Item: spec.ItemSpec, ID: spec.ConfigID}); ok {
		t.Fatal("removed config resolves")
	}
}

func TestConfigListPositionsAndClick(t *testing.T) {
	m := fixtureModel(t, 120, 40)
	m = step(t, m, key("2"))
	if !strings.Contains(ansi.Strip(m.renderPanel(panelSpecs, m.geometry().panels[panelSpecs])), "1 of 5") {
		t.Fatal("incorrect list footer")
	}
	m = step(t, m, key("G"))
	if m.cursors[panelSpecs] != m.count(panelSpecs)-1 {
		t.Fatal("G did not move to last row")
	}
	m = step(t, m, key("k"))
	m = step(t, m, key("g"))
	m = step(t, m, key("j"))
	r := m.geometry().listContent(panelSpecs)
	m = step(t, m, tea.MouseClickMsg{X: r.x, Y: r.y, Button: tea.MouseLeft})
	if m.idAt(panelSpecs, m.cursors[panelSpecs]) != spec.ConfigID {
		t.Fatal("click did not select config")
	}
	only := cloneSnapshot(m.snap)
	only.Specs = nil
	m = step(t, m, loadedMsg{snap: only})
	if m.count(panelSpecs) != 1 || strings.Contains(ansi.Strip(m.renderPanel(panelSpecs, m.geometry().panels[panelSpecs])), "no specs yet") {
		t.Fatal("config-only list incorrect")
	}
	none := cloneSnapshot(only)
	none.Config = nil
	m = step(t, m, loadedMsg{snap: none})
	if m.count(panelSpecs) != 0 {
		t.Fatal("config row remained")
	}
}
