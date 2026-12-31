package ui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func (m *Model) openHelpOverlay() {
	m.resizingSplit = false
	if m.showThemes {
		m.closeThemesOverlay(true)
	}
	m.closeSessionsOverlay()
	m.showLinks = false
	m.showHelp = true
	m.helpOffset = 0
	m.clampHelpOffset()
}

func (m *Model) closeHelpOverlay() {
	m.showHelp = false
}

func (m Model) helpModalWidth() int {
	g := m.geometry()
	mw := min(94, g.body.w)
	if g.body.w > 8 {
		mw = min(94, g.body.w-4)
	}
	return mw
}

func (m Model) helpLines() []string {
	th := m.theme
	innerW := max(m.helpModalWidth()-2, 1)
	rows := [][2]string{
		{"tab / shift+tab", "cycle panels"},
		{"/", "filter the focused list; enter keeps, esc cancels edit or clears active filter (click ×)"},
		{"ctrl+f", "search rendered repository content; arrows/pgup/pgdn/wheel move, enter/click opens"},
		{"1 2 3 4 / 0", "jump to Changes, Specs, Archive, Activity / main"},
		{"j k / up down", "move selection, or scroll when main is focused"},
		{"g G", "top / bottom"},
		{"enter / l", "focus main pane or jump from Activity"},
		{"enter (Problems)", "open the selected source file or deletion diff"},
		{"o", "toggle table of contents focus; j/k move, enter opens or toggles, esc/o restores scroll"},
		{"O", "collapse or expand the table of contents in place"},
		{"p", "open Problems for the selected change or spec"},
		{"esc / h", "back to list (esc also clears active list filter, selection, or errors)"},
		{"J K / ctrl+d ctrl+u", "scroll main pane by half a page"},
		{"[ ]", "previous / next file tab"},
		{"d", "toggle diff (vs HEAD outside Activity; version diff in Activity)"},
		{"D", "cycle diff base (HEAD/main spec/base); step/total in Activity"},
		{"e", "open the current file in $VISUAL / $EDITOR"},
		{"y", "copy selected text in main pane"},
		{"V / arrows", "start keyboard selection and move cursor"},
		{"space / y / esc", "anchor, copy, or cancel keyboard selection"},
		{"drag (main)", "select and auto-copy document text"},
		{"L", "open Link Picker for rendered Markdown links"},
		{"backspace / ctrl+o", "back in link history (alt+left back, alt+right forward)"},
		{"ctrl+click (main)", "open Markdown link (in-app or editor/browser; terminal varies)"},
		{"H", "toggle History for the selected spec"},
		{"enter (History)", "open the archived change's delta in Archive"},
		{"f", "follow mode: jump to whatever the agents touch next"},
		{"s", "sort changes by name / most recently edited"},
		{"z", "zoom main pane"},
		{"< > / =", "resize landscape sidebar (25%-55%) or reset to default; drag split border"},
		{"v", "cycle layout (portrait / landscape / auto)"},
		{"t", "open color theme picker (live preview, b OLED black)"},
		{"x", "open session switcher with full directory paths (a add dir with tab completion)"},
		{"c", "clear activity log"},
		{"r", "force reload"},
		{"q", "quit"},
	}
	lines := make([]string, 0, len(rows)+5)
	lines = append(lines, "")
	for _, r := range rows {
		if innerW < 70 {
			lines = append(lines, "  "+th.key.Render(r[0]))
			for _, part := range strings.Split(ansi.Wordwrap(r[1], max(innerW-4, 1), ""), "\n") {
				lines = append(lines, "    "+th.keyDesc.Render(part))
			}
		} else {
			lines = append(lines, "  "+th.key.Render(fmt.Sprintf("%-22s", r[0]))+th.keyDesc.Render(r[1]))
		}
	}
	lines = append(lines, "")
	legend1 := "  " + th.muted.Render("Legend:   ") +
		th.freshSt.Render("●") + th.muted.Render(" edited <15s   ") +
		th.warmSt.Render("●") + th.muted.Render(" edited <2m   ") +
		th.modSt.Render("M") + th.muted.Render(" uncommitted   ") +
		th.addSt.Render("+") + th.muted.Render(" untracked")
	legend2 := "  " + th.muted.Render("Activity: ") +
		th.addSt.Render("+") + th.muted.Render(" created   ") +
		th.modSt.Render("~") + th.muted.Render(" edited   ") +
		th.title.Render("▸") + th.muted.Render(" progress   ") +
		th.renSt.Render("✓") + th.muted.Render(" archived   ") +
		th.remSt.Render("-") + th.muted.Render(" removed")
	legend3 := "  " + th.muted.Render("Changes:  ") +
		th.muted.Render("P D S T = proposal, design, spec deltas, tasks  ") +
		th.errBold.Render("BRK") + th.muted.Render(" breaking")
	legendChips := "  " + th.muted.Render("Chips:    ") +
		th.addSt.Render("✓") + th.muted.Render(" done  ") +
		th.modSt.Render("○") + th.muted.Render(" ready  ") +
		th.subtle.Render("◌") + th.muted.Render(" blocked   ") +
		th.modSt.Render("ΔN") + th.muted.Render(" pending deltas")
	legend4 := "  " + th.muted.Render("Problems: ") +
		th.remSt.Render("✗N") + th.muted.Render("/") + th.modSt.Render("!N") +
		th.muted.Render(" on rows, ") +
		th.remSt.Render("✗ N") + th.muted.Render("/") + th.modSt.Render("! N") +
		th.muted.Render(" in headers (click)  ") +
		th.remSt.Render("✗") + th.muted.Render(" error  ") +
		th.modSt.Render("!") + th.muted.Render(" warning")
	legendConfig := "  " + th.muted.Render("Specs: project config appears first when present (or view.yaml)")
	legend5 := "  " + th.muted.Render("Conflicts: ") +
		th.remSt.Render("⇄N") + th.muted.Render(" on rows, ") +
		th.remSt.Render("N conflicts") + th.muted.Render(" in headers (click for both sources)")
	legendOutline := "  " + th.muted.Render("Outline:  ") +
		th.remSt.Render("✗") + th.muted.Render(" error   ") +
		th.modSt.Render("!") + th.muted.Render(" warning   ") +
		th.remSt.Render("⇄") + th.muted.Render(" worktree conflict")
	for _, leg := range []string{legend1, legend2, legend3, legendChips, legend4, legend5, legendOutline, legendConfig} {
		if innerW > 4 && ansi.StringWidth(leg) > innerW {
			wrapped := strings.Split(ansi.Wordwrap(leg, innerW-2, ""), "\n")
			for i, wl := range wrapped {
				if i > 0 {
					wl = "  " + strings.TrimLeft(wl, " ")
				}
				lines = append(lines, wl)
			}
		} else {
			lines = append(lines, leg)
		}
	}
	return lines
}

func (m Model) helpModalRect() rect {
	g := m.geometry()
	mw := m.helpModalWidth()
	desired := len(m.helpLines()) + 4 // 2 borders + blank + hint footer
	maxH := g.body.h
	if g.body.h > 4 {
		maxH = g.body.h - 2
	}
	mh := min(desired, maxH)
	mx := g.body.x + max((g.body.w-mw)/2, 0)
	my := g.body.y + max((g.body.h-mh)/2, 0)
	return rect{x: mx, y: my, w: mw, h: mh}
}

func (m Model) helpVisibleHeight() int {
	r := m.helpModalRect()
	h := max(r.h-2, 0)
	return max(h-2, 1) // reserve blank + hint footer inside box
}

func (m *Model) clampHelpOffset() {
	total := len(m.helpLines())
	vis := m.helpVisibleHeight()
	m.helpOffset = clamp(m.helpOffset, 0, max(total-vis, 0))
}

func (m *Model) handleHelpKey(msg tea.KeyPressMsg) tea.Cmd {
	switch msg.String() {
	case "ctrl+c":
		return tea.Quit
	case "esc", "?", "q":
		m.closeHelpOverlay()
	case "j", "down":
		m.helpOffset++
		m.clampHelpOffset()
	case "k", "up":
		m.helpOffset--
		m.clampHelpOffset()
	case "g", "home":
		m.helpOffset = 0
	case "G", "end":
		m.helpOffset = 1 << 20
		m.clampHelpOffset()
	case "J", "ctrl+d", "pgdown":
		m.helpOffset += max(m.helpVisibleHeight()/2, 1)
		m.clampHelpOffset()
	case "K", "ctrl+u", "pgup":
		m.helpOffset -= max(m.helpVisibleHeight()/2, 1)
		m.clampHelpOffset()
	}
	return nil
}

func (m *Model) handleHelpWheel(delta int) {
	m.helpOffset += delta * scrollStep
	m.clampHelpOffset()
}

func (m *Model) handleHelpClick(mouse tea.Mouse) {
	if !m.helpModalRect().contains(mouse.X, mouse.Y) {
		m.closeHelpOverlay()
	}
}

func (m Model) renderHelpOverlay(r rect) string {
	th := m.theme
	h := max(r.h-2, 0)
	lines := m.helpLines()
	vis := m.helpVisibleHeight()
	off := clamp(m.helpOffset, 0, max(len(lines)-vis, 0))
	end := min(len(lines), off+vis)

	rows := append([]string(nil), lines[off:end]...)
	for len(rows) < vis {
		rows = append(rows, "")
	}
	hint := func(k, d string) string { return th.key.Render(k) + " " + th.keyDesc.Render(d) }
	hints := []string{hint("j/k", "scroll"), hint("esc/?/q", "close")}
	rows = append(rows, "", "  "+strings.Join(hints, "  "))
	if len(rows) > h {
		rows = rows[:h]
	}

	footer := ""
	if len(lines) > vis {
		footer = th.muted.Render(fmt.Sprintf("%d-%d of %d", off+1, end, len(lines)))
	}
	return m.box(th.title.Render("Keys"), footer, strings.Join(rows, "\n"), r.w, r.h, true)
}
