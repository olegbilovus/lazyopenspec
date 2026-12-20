package ui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

func keyboardModel(t *testing.T, lines []string) Model {
	t.Helper()
	m := noOpCopyModel(t, 80, 20)
	m.setFocus(panelMain)
	m.docSelectable = true
	m.docLines = lines
	m.docRows = nil
	m.vp.SetContent(strings.Join(lines, "\n"))
	return m
}

func TestKeyboardSelectionDiffAndLiveEdit(t *testing.T) {
	var copied []string
	m := gitDiffModel(t, &copied)
	m = step(t, m, key("0"))
	m = step(t, m, key("V"))
	if !m.keySel.active {
		t.Fatal("diff selection did not start")
	}
	m = step(t, m, key(" "))
	m.keyboardSelectionKey("down")
	m.handleKey(key("y"))
	if len(copied) != 1 || copied[0] != "alpha\nb" {
		t.Fatalf("diff selection = %q", copied)
	}
	next := *m.snap
	changes := append([]spec.Change(nil), m.snap.Changes...)
	arts := append([]spec.Artifact(nil), changes[0].Artifacts...)
	arts[0].Content += "\nchanged\n"
	arts[0].ModTime = arts[0].ModTime.Add(time.Second)
	changes[0].Artifacts = arts
	next.Changes = changes
	m = step(t, m, loadedMsg{snap: &next})
	if m.keySel.active || m.sel.hasRange() {
		t.Fatal("live edit left selection")
	}
	m.handleKey(key("y"))
	if len(copied) != 1 {
		t.Fatal("stale selection was copied")
	}
}

func TestKeyboardSelectionMovementAndCopy(t *testing.T) {
	lines := []string{"first", "a界e\u0301z", "third", "fourth", "fifth", "sixth", "seventh", "eighth", "ninth", "tenth", "eleventh", "twelfth"}
	m := keyboardModel(t, lines)
	var copied []string
	m.copyClipboard = func(s string) tea.Cmd { copied = append(copied, s); return nil }
	m.vp.SetYOffset(1)
	m.startKeyboardSelection()
	if m.keySel.cursor != (docPos{1, 0}) {
		t.Fatalf("start = %+v", m.keySel.cursor)
	}
	m.handleKey(key("y"))
	if len(copied) != 0 {
		t.Fatal("unanchored cursor copied")
	}
	m.keyboardSelectionKey("right")
	m.keyboardSelectionKey("space")
	m.handleKey(key("y"))
	if len(copied) != 1 || copied[0] != "界" {
		t.Fatalf("one character = %q", copied)
	}
	m.keyboardSelectionKey("right")
	m.handleKey(key("y"))
	if copied[1] != "界e\u0301" {
		t.Fatalf("combined characters = %q", copied[1])
	}
	m.keyboardSelectionKey("left")
	m.keyboardSelectionKey("left")
	m.handleKey(key("y"))
	if copied[2] != "a界" {
		t.Fatalf("reverse = %q", copied[2])
	}
	for range len(lines) {
		m.keyboardSelectionKey("down")
	}
	if m.vp.YOffset() == 1 {
		t.Fatal("cursor did not scroll into view")
	}
	m.handleKey(key("esc"))
	if m.keySel.active || m.focus != panelMain {
		t.Fatal("first escape did not clear selection")
	}
	m.handleKey(key("esc"))
	if m.focus == panelMain {
		t.Fatal("second escape did not leave main")
	}
}

func TestKeyboardSelectionInvalidatedOnResize(t *testing.T) {
	m := noOpCopyModel(t, 120, 30)
	m = step(t, m, key("0"))
	m = step(t, m, key("V"))
	if !m.keySel.active {
		t.Fatal("selection did not start")
	}
	m = step(t, m, key(" "))
	m = step(t, m, tea.WindowSizeMsg{Width: 100, Height: 25})
	if m.keySel.active || m.sel.hasRange() {
		t.Fatal("resize left a stale selection")
	}
}

func TestKeyboardSelectionInvalidatedByTabAndFocus(t *testing.T) {
	for _, action := range []string{"]", "1"} {
		m := noOpCopyModel(t, 120, 30)
		m = step(t, m, key("0"))
		m = step(t, m, key("V"))
		m = step(t, m, key(" "))
		m = step(t, m, key(action))
		if m.keySel.active || m.sel.hasRange() {
			t.Errorf("%q left a selection", action)
		}
	}
}

func TestKeyboardSelectionWrappedDiff(t *testing.T) {
	long := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	lines, rows := diffDoc("", long+"\n", 30)
	m := keyboardModel(t, lines)
	m.docRows = rows
	var copied string
	m.copyClipboard = func(s string) tea.Cmd { copied = s; return nil }
	m.startKeyboardSelection()
	m.keyboardSelectionKey("space")
	for range len(long) - 1 {
		m.keyboardSelectionKey("right")
	}
	m.handleKey(key("y"))
	if copied != long {
		t.Fatalf("wrapped diff copied %q, want %q", copied, long)
	}
}

func TestKeyboardSelectionWordWrappedDiff(t *testing.T) {
	prose := "hello wonderful world today"
	lines, rows := diffDoc("", prose+"\n", 28) // gutter 12 + sign 2 -> contentW 14
	m := keyboardModel(t, lines)
	m.docRows = rows
	var copied []string
	m.copyClipboard = func(s string) tea.Cmd { copied = append(copied, s); return nil }

	// Full line via V -> Space -> arrows -> y copies exact unwrapped line with no padding.
	m.startKeyboardSelection()
	m.keyboardSelectionKey("space")
	// Move across all visible characters of the 3 wrapped rows (5 + 9 + 11 = 25 chars, minus 1 starting char = 24 moves).
	for range 24 {
		m.keyboardSelectionKey("right")
	}
	m.handleKey(key("y"))
	if len(copied) != 1 || copied[0] != prose {
		t.Fatalf("word-wrapped full copy = %q, want %q", copied, prose)
	}

	// Partial selection starting mid-Row 0 and moving down to Row 1 keeps exact break space.
	m.clearSelection()
	m.startKeyboardSelection()
	m.keyboardSelectionKey("right") // 'e'
	m.keyboardSelectionKey("right") // 'l'
	m.keyboardSelectionKey("space")
	m.keyboardSelectionKey("down") // Row 1 col aligned at 'n'
	m.handleKey(key("y"))
	if len(copied) != 2 || copied[1] != "llo won" {
		t.Fatalf("word-wrapped partial copy = %q, want %q", copied[1], "llo won")
	}
}

func TestKeyboardSelectionArrowMessagesAndHelp(t *testing.T) {
	m := noOpCopyModel(t, 60, 16)
	m = step(t, m, key("0"))
	m = step(t, m, key("V"))
	start := m.keySel.cursor
	m = step(t, m, tea.KeyPressMsg{Code: tea.KeyRight})
	if m.keySel.cursor == start {
		t.Fatal("right arrow did not move cursor")
	}
	footer := ansi.Strip(m.renderFooter())
	for _, hint := range []string{"space anchor", "y copy", "esc clear"} {
		if !strings.Contains(footer, hint) {
			t.Errorf("selection footer missing %q: %s", hint, footer)
		}
	}
	lines := m.helpLines()
	text := ansi.Strip(strings.Join(lines, "\n"))
	for _, hint := range []string{"V / arrows", "space / y / esc", "open Problems"} {
		if !strings.Contains(text, hint) {
			t.Errorf("help missing %q", hint)
		}
	}
	for _, line := range lines {
		if ansi.StringWidth(line) > m.helpModalWidth()-2 {
			t.Errorf("help line too wide: %s", ansi.Strip(line))
		}
	}
}
