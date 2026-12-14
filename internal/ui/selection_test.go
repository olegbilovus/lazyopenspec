package ui

import (
	"encoding/binary"
	"errors"
	"strings"
	"testing"
	"time"
	"unicode/utf16"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

func TestSelectionNormalization(t *testing.T) {
	// Forward single-line
	s := selection{active: true, anchor: docPos{2, 3}, head: docPos{2, 8}}
	start, end := s.normalized()
	if start != (docPos{2, 3}) || end != (docPos{2, 8}) {
		t.Errorf("forward single-line: got %v..%v", start, end)
	}
	// Backward single-line
	s = selection{active: true, anchor: docPos{2, 8}, head: docPos{2, 3}}
	start, end = s.normalized()
	if start != (docPos{2, 3}) || end != (docPos{2, 8}) {
		t.Errorf("backward single-line: got %v..%v", start, end)
	}
	// Backward multi-line
	s = selection{active: true, anchor: docPos{5, 1}, head: docPos{1, 10}}
	start, end = s.normalized()
	if start != (docPos{1, 10}) || end != (docPos{5, 1}) {
		t.Errorf("backward multi-line: got %v..%v", start, end)
	}
	// Equal anchor and head -> no range
	s = selection{active: true, anchor: docPos{2, 3}, head: docPos{2, 3}}
	if s.hasRange() {
		t.Error("expected hasRange() == false when anchor == head")
	}
}

func TestMainViewportRectLayouts(t *testing.T) {
	// Landscape
	m := fixtureModel(t, 120, 40)
	g := m.geometry()
	vp := m.mainViewportRect()
	if vp.x != g.main.x+1 || vp.y != g.main.y+1+mainChromeRows || vp.w != g.main.w-2 || vp.h != g.main.h-2-mainChromeRows {
		t.Errorf("landscape vp = %+v, main = %+v", vp, g.main)
	}

	// Portrait
	m = fixtureModel(t, 80, 62)
	g = m.geometry()
	if !g.portrait {
		t.Fatal("expected portrait layout at 80x62")
	}
	vp = m.mainViewportRect()
	if vp.x != 1 || vp.y != g.main.y+1+mainChromeRows || vp.w != 78 || vp.h != g.main.h-2-mainChromeRows {
		t.Errorf("portrait vp = %+v, main = %+v", vp, g.main)
	}

	// Zoomed
	m = step(t, fixtureModel(t, 120, 40), key("z"))
	g = m.geometry()
	vp = m.mainViewportRect()
	if vp.x != 1 || vp.w != 118 || vp.y != headerRows+1+mainChromeRows {
		t.Errorf("zoomed vp = %+v, main = %+v", vp, g.main)
	}
}

func TestExtractAndApplySelection(t *testing.T) {
	th := newTheme(true)
	lines := []string{
		"  " + th.bold.Render("Hello") + " world   ",
		"  " + th.diffAdd.Render("+added → line") + "   ",
		"  日本語 test",
	}

	t.Run("single line styled markdown", func(t *testing.T) {
		sel := selection{active: true, anchor: docPos{0, 2}, head: docPos{0, 6}}
		if got := extractSelection(lines, nil, sel); got != "Hello" {
			t.Errorf("extract = %q, want %q", got, "Hello")
		}
		rendered := applySelection(lines, nil, sel, th.docSel)
		gotLines := strings.Split(rendered, "\n")
		if ansi.Strip(gotLines[0]) != ansi.Strip(lines[0]) {
			t.Errorf("highlighted text changed: %q vs %q", ansi.Strip(gotLines[0]), ansi.Strip(lines[0]))
		}
		if ansi.StringWidth(gotLines[0]) != ansi.StringWidth(lines[0]) {
			t.Errorf("width changed: %d vs %d", ansi.StringWidth(gotLines[0]), ansi.StringWidth(lines[0]))
		}
	})

	t.Run("multi-line with diff and trailing padding trimmed", func(t *testing.T) {
		sel := selection{active: true, anchor: docPos{0, 8}, head: docPos{1, 14}}
		want := "world\n  +added → line"
		if got := extractSelection(lines, nil, sel); got != want {
			t.Errorf("extract = %q, want %q", got, want)
		}
	})

	t.Run("backward drag matches forward drag", func(t *testing.T) {
		fwd := selection{active: true, anchor: docPos{0, 2}, head: docPos{1, 7}}
		bwd := selection{active: true, anchor: docPos{1, 7}, head: docPos{0, 2}}
		if a, b := extractSelection(lines, nil, fwd), extractSelection(lines, nil, bwd); a != b {
			t.Errorf("forward %q != backward %q", a, b)
		}
	})

	t.Run("wide unicode characters", func(t *testing.T) {
		// "  日本語 test": cols 0..1 spaces, 2..3 日, 4..5 本, 6..7 語, 8 space, 9..12 test
		sel := selection{active: true, anchor: docPos{2, 2}, head: docPos{2, 7}}
		if got := extractSelection(lines, nil, sel); got != "日本語" {
			t.Errorf("wide extract = %q, want %q", got, "日本語")
		}
		rendered := applySelection(lines, nil, sel, th.docSel)
		gotLines := strings.Split(rendered, "\n")
		if ansi.StringWidth(gotLines[2]) != ansi.StringWidth(lines[2]) {
			t.Errorf("wide width changed: %d vs %d", ansi.StringWidth(gotLines[2]), ansi.StringWidth(lines[2]))
		}
	})
}

func dragInViewport(t *testing.T, m Model, startCol, startRow, endCol, endRow int) (Model, tea.Cmd) {
	t.Helper()
	vp := m.mainViewportRect()
	m = step(t, m, tea.MouseClickMsg{X: vp.x + startCol, Y: vp.y + startRow, Button: tea.MouseLeft})
	m = step(t, m, tea.MouseMotionMsg{X: vp.x + endCol, Y: vp.y + endRow, Button: tea.MouseLeft})
	next, cmd := m.Update(tea.MouseReleaseMsg{X: vp.x + endCol, Y: vp.y + endRow, Button: tea.MouseLeft})
	return next.(Model), cmd
}

func noOpCopyModel(t *testing.T, w, h int) Model {
	t.Helper()
	m := fixtureModel(t, w, h)
	m.copyClipboard = func(string) tea.Cmd { return nil }
	return m
}

func TestMouseDragSelectionAndScroll(t *testing.T) {
	m := noOpCopyModel(t, 120, 30)
	vp := m.mainViewportRect()

	// Drag across two lines inside the main pane viewport.
	m, _ = dragInViewport(t, m, 2, 1, 12, 2)
	if m.focus != panelMain {
		t.Fatalf("focus = %v, want panelMain", m.focus)
	}
	if !m.sel.hasRange() {
		t.Fatal("expected active selection after drag")
	}
	if m.sel.dragging {
		t.Fatal("expected dragging == false after release")
	}
	// Rendered frame still fits terminal dimensions.
	lines := strings.Split(m.View().Content, "\n")
	if len(lines) != 30 {
		t.Fatalf("view lines = %d, want 30", len(lines))
	}
	for i, l := range lines {
		if w := ansi.StringWidth(l); w > 120 {
			t.Fatalf("line %d width = %d > 120", i, w)
		}
	}

	// Plain click without dragging clears prior selection.
	m = step(t, m, tea.MouseClickMsg{X: vp.x + 2, Y: vp.y + 1, Button: tea.MouseLeft})
	m = step(t, m, tea.MouseReleaseMsg{X: vp.x + 2, Y: vp.y + 1, Button: tea.MouseLeft})
	if m.sel.hasRange() {
		t.Error("plain click should clear prior selection")
	}

	// Dragging past bottom edge scrolls viewport and extends selection.
	m = noOpCopyModel(t, 120, 18) // short height so document is scrollable
	vp = m.mainViewportRect()
	if m.vp.TotalLineCount() <= vp.h {
		t.Fatalf("expected scrollable document, total=%d vp.h=%d", m.vp.TotalLineCount(), vp.h)
	}
	m = step(t, m, tea.MouseClickMsg{X: vp.x + 2, Y: vp.y + 1, Button: tea.MouseLeft})
	yBefore := m.vp.YOffset()
	m = step(t, m, tea.MouseMotionMsg{X: vp.x + 10, Y: vp.y + vp.h + 2, Button: tea.MouseLeft})
	if m.vp.YOffset() <= yBefore {
		t.Errorf("expected viewport to scroll down when dragging past bottom edge (yoff %d -> %d)", yBefore, m.vp.YOffset())
	}

	// Wheel scrolling while dragging extends selection further down.
	headBefore := m.sel.head.line
	m = step(t, m, tea.MouseWheelMsg{X: vp.x + 10, Y: vp.y + vp.h - 1, Button: tea.MouseWheelDown})
	if m.sel.head.line <= headBefore {
		t.Errorf("expected wheel while dragging to extend head line (%d -> %d)", headBefore, m.sel.head.line)
	}
}

func TestSelectionCancelledOnLiveEditAndViewChanges(t *testing.T) {
	t.Run("live edit cancels selection", func(t *testing.T) {
		m := noOpCopyModel(t, 120, 30)
		m, _ = dragInViewport(t, m, 2, 1, 10, 1)
		if !m.sel.hasRange() {
			t.Fatal("expected selection before live edit")
		}
		// Simulate an agent editing the currently displayed artifact.
		nextSnap := *m.snap
		nextChanges := append([]spec.Change(nil), m.snap.Changes...)
		arts := append([]spec.Artifact(nil), nextChanges[0].Artifacts...)
		arts[0].Content += "\nUpdated by agent\n"
		arts[0].ModTime = arts[0].ModTime.Add(time.Second)
		nextChanges[0].Artifacts = arts
		nextSnap.Changes = nextChanges

		m = step(t, m, loadedMsg{snap: &nextSnap})
		if m.sel.hasRange() || m.sel.dragging {
			t.Error("expected selection to be cancelled after live file edit")
		}
	})

	t.Run("tab switch cancels selection", func(t *testing.T) {
		m := noOpCopyModel(t, 120, 30)
		m, _ = dragInViewport(t, m, 2, 1, 10, 1)
		m = step(t, m, key("]"))
		if m.sel.hasRange() {
			t.Error("expected selection to clear on tab switch")
		}
	})

	t.Run("clicking side panel or main chrome cancels selection", func(t *testing.T) {
		m := noOpCopyModel(t, 120, 30)
		m, _ = dragInViewport(t, m, 2, 1, 10, 1)
		g := m.geometry()
		// Click main pane header chrome (above viewport).
		m = step(t, m, tea.MouseClickMsg{X: g.main.x + 2, Y: g.main.y + 1, Button: tea.MouseLeft})
		if m.sel.hasRange() || m.sel.dragging {
			t.Error("expected chrome click to clear selection without starting drag")
		}
		// Drag again, then click Changes side panel.
		m, _ = dragInViewport(t, m, 2, 1, 10, 1)
		p0 := g.panels[panelChanges]
		m = step(t, m, tea.MouseClickMsg{X: p0.x + 2, Y: p0.y + 1, Button: tea.MouseLeft})
		if m.sel.hasRange() {
			t.Error("expected side panel click to clear selection")
		}
	})

	t.Run("resize cancels selection", func(t *testing.T) {
		m := noOpCopyModel(t, 120, 30)
		m, _ = dragInViewport(t, m, 2, 1, 10, 1)
		m = step(t, m, tea.WindowSizeMsg{Width: 100, Height: 30})
		if m.sel.hasRange() {
			t.Error("expected resize to clear selection")
		}
	})
}

func TestEscClearsSelectionBeforeLeavingMain(t *testing.T) {
	m := noOpCopyModel(t, 120, 30)
	m, _ = dragInViewport(t, m, 2, 1, 10, 1)
	if m.focus != panelMain || !m.sel.hasRange() {
		t.Fatalf("setup: focus=%v hasRange=%v", m.focus, m.sel.hasRange())
	}
	// First esc clears selection, keeps focus in main pane.
	m = step(t, m, tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.sel.hasRange() {
		t.Error("first esc should clear selection")
	}
	if m.focus != panelMain {
		t.Errorf("first esc should keep focus in panelMain, got %v", m.focus)
	}
	// Second esc returns focus to driving list.
	m = step(t, m, tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.focus != panelChanges {
		t.Errorf("second esc should return focus to panelChanges, got %v", m.focus)
	}
}

func TestEncodeUTF16LEWithBOM(t *testing.T) {
	input := "Hello → Δ 日本語 🎉"
	got := encodeUTF16LEWithBOM(input)
	if len(got) < 2 || got[0] != 0xFF || got[1] != 0xFE {
		t.Fatalf("missing UTF-16LE BOM: %x", got[:min(len(got), 2)])
	}
	payload := got[2:]
	if len(payload)%2 != 0 {
		t.Fatalf("odd UTF-16 byte length: %d", len(payload))
	}
	units := make([]uint16, len(payload)/2)
	for i := range units {
		units[i] = binary.LittleEndian.Uint16(payload[i*2:])
	}
	decoded := string(utf16.Decode(units))
	if decoded != input {
		t.Errorf("decoded = %q, want %q", decoded, input)
	}
}

func TestCopyFeedback(t *testing.T) {
	if got := copyFeedback("a"); got != "Copied 1 char" {
		t.Errorf("got %q", got)
	}
	if got := copyFeedback("hello"); got != "Copied 5 chars" {
		t.Errorf("got %q", got)
	}
	if got := copyFeedback("line1\nline2\nline3"); got != "Copied 3 lines" {
		t.Errorf("got %q", got)
	}
}

func TestCopyOnReleaseYAndFooterFeedback(t *testing.T) {
	var copied []string
	m := fixtureModel(t, 120, 30)
	m.copyClipboard = func(s string) tea.Cmd {
		copied = append(copied, s)
		return nil
	}

	// Plain click without dragging does not copy.
	vp := m.mainViewportRect()
	m = step(t, m, tea.MouseClickMsg{X: vp.x + 2, Y: vp.y + 1, Button: tea.MouseLeft})
	_, cmd := m.Update(tea.MouseReleaseMsg{X: vp.x + 2, Y: vp.y + 1, Button: tea.MouseLeft})
	if len(copied) != 0 || cmd != nil {
		t.Fatalf("plain click should not copy: copied=%v cmd=%v", copied, cmd)
	}

	// Pressing y with no selection does not copy.
	m = step(t, m, key("y"))
	if len(copied) != 0 {
		t.Fatalf("y with no selection should not copy: %v", copied)
	}

	// Non-empty drag release auto-copies and shows footer feedback.
	m, cmd = dragInViewport(t, m, 2, 1, 14, 1)
	if len(copied) != 1 || copied[0] == "" {
		t.Fatalf("expected 1 non-empty copy on drag release, got %v", copied)
	}
	if cmd == nil {
		t.Fatal("expected batch cmd on drag release")
	}
	if !strings.HasPrefix(m.copyNotice, "Copied ") {
		t.Errorf("copyNotice = %q, want Copied ...", m.copyNotice)
	}
	footer := ansi.Strip(m.renderFooter())
	if !strings.Contains(footer, m.copyNotice) {
		t.Errorf("footer %q does not contain copyNotice %q", footer, m.copyNotice)
	}
	if !strings.Contains(footer, "y copy") || !strings.Contains(footer, "esc clear") {
		t.Errorf("footer %q missing active selection hints", footer)
	}

	// Pressing y re-copies the active selection and advances copySeq.
	firstSeq := m.copySeq
	next, cmd := m.Update(key("y"))
	m = next.(Model)
	if len(copied) != 2 || copied[1] != copied[0] {
		t.Fatalf("expected y to re-copy same text, got %v", copied)
	}
	if cmd == nil || m.copySeq <= firstSeq {
		t.Fatalf("expected y to emit cmd and bump copySeq (%d -> %d)", firstSeq, m.copySeq)
	}

	// Stale expire message does not clear the newer copy notice.
	m = step(t, m, copyExpireMsg{seq: firstSeq})
	if m.copyNotice == "" {
		t.Error("stale copyExpireMsg should not clear newer copyNotice")
	}
	// Matching expire message clears the notice.
	m = step(t, m, copyExpireMsg{seq: m.copySeq})
	if m.copyNotice != "" {
		t.Errorf("expected copyNotice cleared on matching expire, got %q", m.copyNotice)
	}

	// Error banner overrides copy notice in footer.
	m.copyNotice = "Copied 5 chars"
	m.copyUntil = m.now.Add(time.Second)
	m.err = errors.New("boom")
	if got := ansi.Strip(m.renderFooter()); !strings.Contains(got, "error: boom") {
		t.Errorf("expected error to override copyNotice, got %q", got)
	}
	m.err = nil

	// Narrow terminal with copyNotice still fits exact dimensions.
	for _, size := range [][2]int{{40, 10}, {20, 5}, {3, 2}, {1, 1}} {
		nm := step(t, m, tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		nm.copyNotice = "Copied 12 chars"
		nm.copyUntil = nm.now.Add(time.Second)
		lines := strings.Split(nm.View().Content, "\n")
		if len(lines) != size[1] {
			t.Fatalf("%dx%d with notice: %d lines, want %d", size[0], size[1], len(lines), size[1])
		}
		for i, l := range lines {
			if w := ansi.StringWidth(l); w > size[0] {
				t.Fatalf("%dx%d with notice: line %d is %d wide", size[0], size[1], i, w)
			}
		}
	}

	// Help overlay includes y and drag selection hints.
	m = step(t, m, key("?"))
	help := ansi.Strip(m.View().Content)
	if !strings.Contains(help, "copy selected text") || !strings.Contains(help, "drag (main)") {
		t.Errorf("help overlay missing selection/copy entries")
	}
}
