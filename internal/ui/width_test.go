package ui

import (
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

func TestWidthAlignmentWithVariationSelectorEmojiAndCJK(t *testing.T) {
	samples := []string{
		"  • ⚠️ Warning item with variation selector",
		"  • 🚀 Rocket item",
		"  • ✅ Check item",
		"  • 日本語テスト item",
		"  • 👨‍👩‍👧‍👦 Family ZWJ item",
	}

	th := newTheme(true)
	for _, wm := range []ansi.Method{ansi.WcWidth, ansi.GraphemeWidth} {
		rendered := boxWithMethod(th, "Title", "100%", strings.Join(samples, "\n"), 60, len(samples)+2, true, wm)
		lines := strings.Split(rendered, "\n")
		if len(lines) != len(samples)+2 {
			t.Fatalf("method %v: got %d lines, want %d", wm, len(lines), len(samples)+2)
		}

		for y := 1; y < len(lines)-1; y++ {
			if got := cellWidth(lines[y], wm); got != 60 {
				t.Errorf("method %v row %d (%q): cellWidth = %d, want 60", wm, y, samples[y-1], got)
			}
			plain := ansi.Strip(lines[y])
			if left := cutWidth(plain, 0, 1, wm); left != "│" {
				t.Errorf("method %v row %d: col 0 = %q, want │", wm, y, left)
			}
			if prevRight := cutWidth(plain, 58, 59, wm); prevRight == "│" {
				t.Errorf("method %v row %d: stray double right border │ at col 58", wm, y)
			}
			if right := cutWidth(plain, 59, 60, wm); right != "│" {
				t.Errorf("method %v row %d: col 59 = %q, want │", wm, y, right)
			}
		}
	}
}

func TestViewMainPaneRightBorderWithVariationSelectorEmoji(t *testing.T) {
	root := t.TempDir()
	propPath := filepath.Join(root, "openspec", "changes", "emoji-test", "proposal.md")
	md := "# Proposal\n\n- ⚠️ Warning line with VS16\n- 🚀 Rocket line\n- ✅ Check line\n- 日本語テスト line\n"
	snap := &spec.Snapshot{
		Root:   root,
		Exists: true,
		Changes: []spec.Change{{
			ID: "emoji-test", Name: "emoji-test", Dir: filepath.Dir(propPath),
			Artifacts: []spec.Artifact{{Path: propPath, Rel: "proposal.md", Kind: spec.KindProposal, Content: md}},
		}},
	}

	const w, h = 120, 30
	m := New(Options{Root: root})
	m = step(t, m, tea.WindowSizeMsg{Width: w, Height: h})
	m = step(t, m, loadedMsg{sessionID: m.id, snap: snap})

	checkBorders := func(t *testing.T, model Model, wm ansi.Method) {
		t.Helper()
		view := model.View().Content
		if !strings.Contains(view, "⚠️") || !strings.Contains(view, "🚀") || !strings.Contains(view, "✅") || !strings.Contains(view, "日本語テスト") {
			t.Fatalf("rendered view missing expected markdown content")
		}
		lines := strings.Split(view, "\n")
		if len(lines) != h {
			t.Fatalf("method %v: got %d rows, want %d", wm, len(lines), h)
		}
		g := model.geometry()
		for y := g.main.y + 1; y < g.main.y+g.main.h-1; y++ {
			if got := cellWidth(lines[y], wm); got != w {
				t.Errorf("method %v row %d: cellWidth = %d, want %d (line=%q)", wm, y, got, w, ansi.Strip(lines[y]))
			}
			plain := ansi.Strip(lines[y])
			if right := cutWidth(plain, w-1, w, wm); right != "│" {
				t.Errorf("method %v row %d: col %d = %q, want │", wm, y, w-1, right)
			}
			if before := cutWidth(plain, w-2, w-1, wm); before == "│" {
				t.Errorf("method %v row %d: double right border ││ at cols %d..%d", wm, y, w-2, w-1)
			}
		}
	}

	// Default mode (xterm.js / ttyd / non-2027 terminals): WcWidth.
	if m.widthMethod != ansi.WcWidth {
		t.Fatalf("default widthMethod = %v, want WcWidth", m.widthMethod)
	}
	checkBorders(t, m, ansi.WcWidth)

	// After terminal confirms DEC mode 2027 (Unicode core): GraphemeWidth.
	m = step(t, m, tea.ModeReportMsg{Mode: ansi.ModeUnicodeCore, Value: ansi.ModeReset})
	if m.widthMethod != ansi.GraphemeWidth {
		t.Fatalf("mode-2027 widthMethod = %v, want GraphemeWidth", m.widthMethod)
	}
	checkBorders(t, m, ansi.GraphemeWidth)
}

func TestSelectionWithVariationSelectorEmoji(t *testing.T) {
	line := "⚠️ ok 🚀 ✅ 日本語"
	for _, wm := range []ansi.Method{ansi.WcWidth, ansi.GraphemeWidth} {
		m := keyboardModel(t, []string{line})
		m.widthMethod = wm
		var copied []string
		m.copyClipboard = func(s string) tea.Cmd { copied = append(copied, s); return nil }

		m.startKeyboardSelection()
		m.keyboardSelectionKey("space")
		m.handleKey(key("y"))
		if len(copied) != 1 || copied[0] != "⚠️" {
			t.Fatalf("method %v: selecting first grapheme copied %q, want %q", wm, copied, "⚠️")
		}

		// Extend across " ok" (space, 'o', 'k').
		for range 3 {
			m.keyboardSelectionKey("right")
		}
		m.handleKey(key("y"))
		if len(copied) != 2 || copied[1] != "⚠️ ok" {
			t.Fatalf("method %v: extended selection copied %q, want %q", wm, copied[1], "⚠️ ok")
		}
	}
}
