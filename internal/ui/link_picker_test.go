package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

func TestLinkPickerOpenNavigateActivateAndDismiss(t *testing.T) {
	_, m := makeLinkedRepo(t)
	m = selectSpecByID(t, m, "spec-a")

	if len(m.docLinkItems) < 10 {
		t.Fatalf("expected spec-a to contain rich links, got %d", len(m.docLinkItems))
	}

	// Open Link Picker with L.
	m = step(t, m, key("L"))
	if !m.showLinks {
		t.Fatal("expected L to open Link Picker")
	}

	// Render and verify title, counter, labels, destinations, and kind badges.
	overlay := ansi.Strip(m.renderLinkPicker(m.linkModalRect()))
	for _, want := range []string{
		"Links (",
		"1 of ",
		"Go to Spec B",
		"[spec]",
		"[change]",
		"[archive]",
		"[config]",
		"[anchor]",
		"[editor]",
		"[web]",
		"[missing]",
	} {
		if !strings.Contains(overlay, want) {
			t.Errorf("Link Picker missing %q:\n%s", want, overlay)
		}
	}

	// Navigation with j, k, G, g, wheel.
	m = step(t, m, key("j"))
	if m.linkCursor != 1 {
		t.Fatalf("after j cursor = %d, want 1", m.linkCursor)
	}
	m = step(t, m, key("k"))
	if m.linkCursor != 0 {
		t.Fatalf("after k cursor = %d, want 0", m.linkCursor)
	}
	m = step(t, m, key("G"))
	if m.linkCursor != len(m.docLinkItems)-1 {
		t.Fatalf("after G cursor = %d, want %d", m.linkCursor, len(m.docLinkItems)-1)
	}
	m = step(t, m, key("g"))
	if m.linkCursor != 0 {
		t.Fatalf("after g cursor = %d, want 0", m.linkCursor)
	}
	m = step(t, m, tea.MouseWheelMsg{Button: tea.MouseWheelDown})
	if m.linkCursor != 1 {
		t.Fatalf("after wheel down cursor = %d, want 1", m.linkCursor)
	}

	// Dismiss with esc leaves document and scroll unchanged.
	m = step(t, m, key("esc"))
	if m.showLinks || m.selected[panelSpecs] != "spec-a" {
		t.Fatalf("esc dismiss failed: showLinks=%v sel=%q", m.showLinks, m.selected[panelSpecs])
	}

	// Dismiss with L toggle.
	m = step(t, m, key("L"))
	m = step(t, m, key("L"))
	if m.showLinks {
		t.Fatal("second L should close Link Picker")
	}

	// Dismiss with click outside modal.
	m = step(t, m, key("L"))
	m = step(t, m, tea.MouseClickMsg{X: 0, Y: 1, Button: tea.MouseLeft})
	if m.showLinks {
		t.Fatal("click outside should close Link Picker")
	}

	// Activate first link (Go to Spec B) with enter.
	m = step(t, m, key("L"))
	m = step(t, m, key("enter"))
	if m.showLinks || m.selected[panelSpecs] != "spec-b" {
		t.Fatalf("enter activation failed: showLinks=%v sel=%q", m.showLinks, m.selected[panelSpecs])
	}

	// Back to spec-a, activate 4th link (Go to Design) with number key 4.
	m = step(t, m, tea.KeyPressMsg{Code: tea.KeyBackspace})
	m = step(t, m, key("L"))
	m = step(t, m, key("4"))
	if m.showLinks || m.lastList != panelChanges || m.selected[panelChanges] != "chg-a" || m.tabs[targetKey(panelChanges, "chg-a")] != "design.md" {
		t.Fatalf("quick-open 4 failed: showLinks=%v panel=%v sel=%q tab=%q", m.showLinks, m.lastList, m.selected[panelChanges], m.tabs[targetKey(panelChanges, "chg-a")])
	}

	// Back to spec-a, left-click a web link row inside Link Picker and confirm tea.Cmd fires.
	m = step(t, m, tea.KeyPressMsg{Code: tea.KeyBackspace})
	var browserCalled bool
	m.linkBrowser = func(name string, args []string) tea.Cmd {
		browserCalled = true
		return nil
	}
	m = step(t, m, key("L"))
	webIdx := -1
	for i, item := range m.docLinkItems {
		if strings.HasPrefix(item.target, "https://") {
			webIdx = i
			break
		}
	}
	if webIdx < 0 {
		t.Fatal("web link not found in docLinkItems")
	}
	// Scroll picker so webIdx is visible, then click its row.
	m.linkCursor = webIdx
	m.clampLinkCursor()
	r := m.linkModalRect()
	clickY := r.y + 2 + (webIdx - m.linkOffset)
	m = step(t, m, tea.MouseClickMsg{X: r.x + 5, Y: clickY, Button: tea.MouseLeft})
	if m.showLinks || !browserCalled {
		t.Fatalf("click web row failed: showLinks=%v browserCalled=%v", m.showLinks, browserCalled)
	}
}

func TestLinkPickerPreselectsFirstVisibleLink(t *testing.T) {
	_, m := makeLinkedRepo(t)
	m = selectSpecByID(t, m, "spec-a")

	// Find a later link at a strictly greater line than link 0.
	targetIdx := -1
	for i := 1; i < len(m.docLinkItems); i++ {
		if m.docLinkItems[i].line > m.docLinkItems[0].line {
			targetIdx = i
			break
		}
	}
	if targetIdx < 0 {
		t.Fatalf("expected links on multiple lines, got %#v", m.docLinkItems)
	}
	m.vp.SetYOffset(m.docLinkItems[targetIdx].line)
	m = step(t, m, key("L"))
	if !m.showLinks || m.linkCursor != targetIdx {
		t.Fatalf("pre-selected cursor = %d (want %d at line %d, y=%d)", m.linkCursor, targetIdx, m.docLinkItems[targetIdx].line, m.vp.YOffset())
	}

	// Scroll past all links -> falls back to 0.
	m = step(t, m, key("esc"))
	m.vp.GotoBottom()
	if m.vp.YOffset() <= m.docLinkItems[len(m.docLinkItems)-1].line {
		m = step(t, m, key("L"))
		if m.linkCursor != 0 {
			t.Fatalf("expected fallback cursor 0 when scrolled past all links, got %d", m.linkCursor)
		}
	}
}

func TestLinkPickerNoOpOnEmptyDiffConfigProblemsHistory(t *testing.T) {
	_, m := makeLinkedRepo(t)

	// Spec C has no links.
	m = selectSpecByID(t, m, "spec-c")
	m = step(t, m, key("L"))
	if m.showLinks {
		t.Fatal("L should be a no-op on Markdown without links")
	}

	// Diff mode on spec-a has no links.
	m = selectSpecByID(t, m, "spec-a")
	m = step(t, m, key("d"))
	m = step(t, m, key("L"))
	if m.showLinks {
		t.Fatal("L should be a no-op in diff mode")
	}
	m = step(t, m, key("d"))

	// config.yaml has no links.
	m = selectSpecByID(t, m, spec.ConfigID)
	m = step(t, m, key("L"))
	if m.showLinks {
		t.Fatal("L should be a no-op on config.yaml")
	}

	// Problems tab has no links.
	pm := repoModel(t, problemRepo(t), 120, 30)
	pm = step(t, pm, key("p"))
	if !pm.onProblemsTab() {
		t.Fatal("expected Problems tab active")
	}
	pm = step(t, pm, key("L"))
	if pm.showLinks {
		t.Fatal("L should be a no-op on Problems tab")
	}
}

func TestLinkPickerFitsCompactAndExtremeTerminals(t *testing.T) {
	for _, size := range [][2]int{{160, 45}, {80, 24}, {60, 16}, {40, 10}, {20, 5}, {3, 2}, {1, 1}} {
		_, m := makeLinkedRepo(t)
		m = step(t, m, tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		m = selectSpecByID(t, m, "spec-a")
		m = step(t, m, key("L"))
		if !m.showLinks {
			t.Fatalf("%dx%d: expected Link Picker to open", size[0], size[1])
		}
		lines := strings.Split(m.View().Content, "\n")
		if len(lines) != size[1] {
			t.Fatalf("%dx%d: %d lines, want %d", size[0], size[1], len(lines), size[1])
		}
		for i, l := range lines {
			if w := ansi.StringWidth(l); w > size[0] {
				t.Fatalf("%dx%d: line %d is %d wide", size[0], size[1], i, w)
			}
		}
		if size[0] == 60 && size[1] == 16 {
			modal := ansi.Strip(m.renderLinkPicker(m.linkModalRect()))
			if !strings.Contains(modal, "esc/L close") || (!strings.Contains(modal, "enter/click open") && !strings.Contains(modal, "enter open")) {
				t.Errorf("60x16 modal missing whole priority hints:\n%s", modal)
			}
			if !strings.Contains(modal, "…") {
				t.Errorf("60x16 modal expected long destination truncation with ellipsis:\n%s", modal)
			}
		}
	}
}

func TestLinkPickerBlocksUnderlyingMouseAndOverlayExclusivity(t *testing.T) {
	_, m := makeLinkedRepo(t)
	m = selectSpecByID(t, m, "spec-a")
	m = step(t, m, key("L"))
	if !m.showLinks {
		t.Fatal("expected Link Picker open")
	}

	// Ctrl+click on an underlying viewport link does NOT activate it while modal is open.
	vp := m.mainViewportRect()
	m.docLinks = []linkSpan{{0, 0, 10, "../missing/spec.md"}}
	m = step(t, m, tea.MouseClickMsg{X: vp.x + 1, Y: vp.y, Button: tea.MouseLeft, Mod: tea.ModCtrl})
	if m.err != nil {
		t.Fatalf("Ctrl+click leaked through open Link Picker: %v", m.err)
	}

	// Opening Help closes Link Picker.
	m = step(t, m, key("L"))
	m.openHelpOverlay()
	if m.showLinks || !m.showHelp {
		t.Fatalf("openHelpOverlay should close Link Picker: showLinks=%v showHelp=%v", m.showLinks, m.showHelp)
	}
}

func TestFooterAndHelpAdvertiseLinkShortcuts(t *testing.T) {
	_, m := makeLinkedRepo(t)
	m = selectSpecByID(t, m, "spec-a")

	// Footer shows "L links" in panelMain on Markdown with links, and no "backspace back" yet.
	footer := ansi.Strip(m.renderFooter())
	if !strings.Contains(footer, "L links") {
		t.Errorf("expected footer to show 'L links', got: %q", footer)
	}
	if strings.Contains(footer, "backspace back") {
		t.Errorf("expected footer to omit 'backspace back' when history empty, got: %q", footer)
	}

	// In diff mode, "L links" disappears.
	m = step(t, m, key("d"))
	if got := ansi.Strip(m.renderFooter()); strings.Contains(got, "L links") {
		t.Errorf("expected 'L links' hidden in diff mode, got: %q", got)
	}
	m = step(t, m, key("d"))

	// Follow link -> history non-empty -> "backspace back" appears.
	m.openMarkdownLink("../spec-b/spec.md")
	footer = ansi.Strip(m.renderFooter())
	if !strings.Contains(footer, "backspace back") {
		t.Errorf("expected footer to show 'backspace back' with history, got: %q", footer)
	}

	// TOC focus hides both "L links" and "backspace back".
	m = step(t, m, key("o"))
	tocFooter := ansi.Strip(m.renderFooter())
	if strings.Contains(tocFooter, "L links") || strings.Contains(tocFooter, "backspace back") {
		t.Errorf("TOC focus footer should not show link hints: %q", tocFooter)
	}
	m = step(t, m, key("esc"))

	// Spec C has no links -> "L links" hidden.
	m = selectSpecByID(t, m, "spec-c")
	if got := ansi.Strip(m.renderFooter()); strings.Contains(got, "L links") {
		t.Errorf("expected 'L links' hidden on doc without links, got: %q", got)
	}

	// Help mentions ctrl+click (with terminal variability), L Link Picker, and back/forward shortcuts.
	help := ansi.Strip(strings.Join(m.helpLines(), "\n"))
	for _, want := range []string{"ctrl+click", "terminal varies", "Link Picker", "backspace / ctrl+o", "alt+left", "alt+right"} {
		if !strings.Contains(help, want) {
			t.Errorf("help missing %q:\n%s", want, help)
		}
	}
}

func TestLinkPickerLiveReloadClampsOrClosesAndSingleLinkHint(t *testing.T) {
	_, m := makeLinkedRepo(t)
	m = selectSpecByID(t, m, "spec-a")

	// Open Link Picker and move cursor to the last link (scrolled offset > 0 on compact height).
	m = step(t, m, tea.WindowSizeMsg{Width: 100, Height: 14})
	m = step(t, m, key("L"))
	m = step(t, m, key("G"))
	if !m.showLinks || m.linkCursor == 0 {
		t.Fatalf("expected Link Picker at last link, showLinks=%v cursor=%d", m.showLinks, m.linkCursor)
	}

	// Live reload shrinks spec-a to a single link: cursor & offset clamp cleanly, hint shows "1 jump", enter opens it.
	cloneWithSpecA := func(content string) *spec.Snapshot {
		next := *m.snap
		next.Specs = append([]spec.Spec(nil), m.snap.Specs...)
		for i := range next.Specs {
			if next.Specs[i].ID == "spec-a" {
				next.Specs[i].Content = content
				next.Specs[i].ModTime = next.Specs[i].ModTime.Add(1)
			}
		}
		return &next
	}

	m = step(t, m, loadedMsg{snap: cloneWithSpecA("# Spec A\n\n## Purpose\n\nOnly [Spec B](../spec-b/spec.md).\n")})
	if !m.showLinks || len(m.docLinkItems) != 1 || m.linkCursor != 0 || m.linkOffset != 0 {
		t.Fatalf("after shrinking reload: showLinks=%v len=%d cursor=%d offset=%d", m.showLinks, len(m.docLinkItems), m.linkCursor, m.linkOffset)
	}
	modal := ansi.Strip(m.renderLinkPicker(m.linkModalRect()))
	if !strings.Contains(modal, "1 jump") || strings.Contains(modal, "1-1 jump") {
		t.Errorf("single-link modal hint wrong:\n%s", modal)
	}
	m = step(t, m, key("enter"))
	if m.showLinks || m.selected[panelSpecs] != "spec-b" {
		t.Fatalf("enter after shrinking reload failed: showLinks=%v sel=%q", m.showLinks, m.selected[panelSpecs])
	}

	// Navigate back, reopen Link Picker, then live reload removes all links -> closes automatically.
	m = step(t, m, tea.KeyPressMsg{Code: tea.KeyBackspace})
	m = step(t, m, key("L"))
	if !m.showLinks {
		t.Fatal("expected Link Picker reopened on spec-a")
	}
	m = step(t, m, loadedMsg{snap: cloneWithSpecA("# Spec A\n\n## Purpose\n\nNo links remain.\n")})
	if m.showLinks || len(m.docLinkItems) != 0 {
		t.Fatalf("expected Link Picker closed when links cleared: showLinks=%v len=%d", m.showLinks, len(m.docLinkItems))
	}
}
