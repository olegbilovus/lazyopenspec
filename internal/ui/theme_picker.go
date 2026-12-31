package ui

import (
	"fmt"
	"image/color"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func (m *Model) openThemesOverlay() {
	m.resizingSplit = false
	m.showThemes = true
	m.showSessions = false
	m.showHelp = false
	m.showLinks = false
	m.prevTheme = m.themeName
	m.prevOLEDBlack = m.oledBlack
	m.themeCursor = themeIndexByName(m.themeName)
	m.clampThemeCursor()
}

func (m *Model) closeThemesOverlay(revert bool) {
	if revert && m.prevTheme != "" {
		m.applyAppearance(m.prevTheme, m.prevOLEDBlack)
	}
	m.showThemes = false
	m.prevTheme = ""
	m.prevOLEDBlack = false
}

func themeModalPreferredWidth() int {
	const (
		prefixW = 6  // cursor(1) + marker(2) + num(3)
		rightW  = 19 // "active  "(8) + 5*"■ "(10) + " "(1)
		gapW    = 2  // breathing room before right column
		borderW = 2
	)
	inner := 66
	for _, spec := range builtinThemes {
		rowW := prefixW + lipgloss.Width(spec.name) + 2 + lipgloss.Width(spec.desc) + gapW + rightW
		inner = max(inner, rowW)
	}
	return inner + borderW
}

func (m Model) themeModalRect() rect {
	g := m.geometry()
	pref := themeModalPreferredWidth()
	mw := min(pref, g.body.w)
	if g.body.w > 8 {
		mw = min(pref, g.body.w-4)
	}
	mh := min(len(builtinThemes)+5, g.body.h)
	mx := g.body.x + max((g.body.w-mw)/2, 0)
	my := g.body.y + max((g.body.h-mh)/2, 0)
	return rect{x: mx, y: my, w: mw, h: mh}
}

func (m Model) themeListHeight() int {
	r := m.themeModalRect()
	h := max(r.h-2, 0)
	return max(h-3, 1) // leading blank + trailing blank + footer hint
}

func (m *Model) clampThemeCursor() {
	n := len(builtinThemes)
	if n == 0 {
		m.themeCursor, m.themeOffset = 0, 0
		return
	}
	m.themeCursor = clamp(m.themeCursor, 0, n-1)
	h := m.themeListHeight()
	if m.themeCursor < m.themeOffset {
		m.themeOffset = m.themeCursor
	}
	if h > 0 && m.themeCursor >= m.themeOffset+h {
		m.themeOffset = m.themeCursor - h + 1
	}
	m.themeOffset = clamp(m.themeOffset, 0, max(n-h, 0))
}

func (m *Model) previewThemeAtCursor() {
	if m.themeCursor >= 0 && m.themeCursor < len(builtinThemes) {
		m.applyTheme(builtinThemes[m.themeCursor].name)
	}
}

func (m *Model) handleThemeKey(msg tea.KeyPressMsg) tea.Cmd {
	key := msg.String()
	switch key {
	case "q", "ctrl+c":
		return tea.Quit
	case "esc", "t":
		m.closeThemesOverlay(true)
	case "j", "down":
		m.themeCursor++
		m.clampThemeCursor()
		m.previewThemeAtCursor()
	case "k", "up":
		m.themeCursor--
		m.clampThemeCursor()
		m.previewThemeAtCursor()
	case "g", "home":
		m.themeCursor = 0
		m.clampThemeCursor()
		m.previewThemeAtCursor()
	case "G", "end":
		m.themeCursor = max(len(builtinThemes)-1, 0)
		m.clampThemeCursor()
		m.previewThemeAtCursor()
	case "b":
		m.applyAppearance(m.themeName, !m.oledBlack)
	case "enter", "l", "right":
		m.previewThemeAtCursor()
		m.closeThemesOverlay(false)
	case "1", "2", "3", "4", "5", "6", "7", "8", "9":
		idx := int(key[0] - '1')
		if idx < len(builtinThemes) {
			m.themeCursor = idx
			m.previewThemeAtCursor()
			m.closeThemesOverlay(false)
		}
	}
	return nil
}

func (m *Model) handleThemeClick(mouse tea.Mouse) {
	r := m.themeModalRect()
	if !r.contains(mouse.X, mouse.Y) {
		m.closeThemesOverlay(true)
		return
	}
	row := mouse.Y - (r.y + 2) // top border + leading blank row
	if row < 0 || row >= m.themeListHeight() {
		return
	}
	if idx := m.themeOffset + row; idx >= 0 && idx < len(builtinThemes) {
		m.themeCursor = idx
		m.previewThemeAtCursor()
		m.closeThemesOverlay(false)
	}
}

func (m *Model) handleThemeWheel(delta int) {
	m.themeCursor += delta
	m.clampThemeCursor()
	m.previewThemeAtCursor()
}

func (m Model) renderThemesOverlay(r rect) string {
	th := m.theme
	w := max(r.w-2, 0)
	h := max(r.h-2, 0)
	titleText := fmt.Sprintf("Themes (%d)", len(builtinThemes))
	if m.oledBlack {
		if withOLED := titleText + " · OLED black"; lipgloss.Width(withOLED)+2 <= w {
			titleText = withOLED
		}
	}
	title := th.title.Render(titleText)
	footer := th.muted.Render(fmt.Sprintf("%d of %d", m.themeCursor+1, len(builtinThemes)))

	listH := m.themeListHeight()
	rows := []string{""}
	end := min(len(builtinThemes), m.themeOffset+listH)
	for i := m.themeOffset; i < end; i++ {
		rows = append(rows, m.renderThemeRow(i, w))
	}
	for len(rows) < listH+1 {
		rows = append(rows, "")
	}

	rows = append(rows, "")
	hint := func(k, d string) string { return th.key.Render(k) + " " + th.keyDesc.Render(d) }
	pickRange := fmt.Sprintf("1-%d", len(builtinThemes))
	oledState := "off"
	if m.oledBlack {
		oledState = "on"
	}
	oledHint := hint("b", "oled: "+oledState)
	anchor := hint("esc/t", "cancel")
	full := []string{
		hint("j/k", "preview"),
		hint("enter/click", "apply"),
		hint(pickRange, "pick"),
		oledHint,
		anchor,
	}
	priority := []string{
		hint("enter", "apply"),
		hint(pickRange, "pick"),
		oledHint,
		hint("j/k", "preview"),
	}
	rows = append(rows, fitModalHints(full, priority, anchor, w))

	if len(rows) > h {
		rows = rows[:h]
	}
	return m.box(title, footer, strings.Join(rows, "\n"), r.w, r.h, true)
}

// overlayAt composites modal on top of bg at (x, y) within a bodyW x bodyH canvas,
// preserving ANSI styling on both sides of the floating window.
func overlayAt(bg, modal string, bodyW, bodyH, x, y, modalW int, wm ansi.Method) string {
	bgLines := strings.Split(bg, "\n")
	for len(bgLines) < bodyH {
		bgLines = append(bgLines, "")
	}
	modalLines := strings.Split(modal, "\n")
	for i, ml := range modalLines {
		row := y + i
		if row < 0 || row >= len(bgLines) {
			continue
		}
		line := bgLines[row]
		if w := cellWidth(line, wm); w < bodyW {
			line += strings.Repeat(" ", bodyW-w)
		}
		left := ""
		if x > 0 {
			left = cutWidth(line, 0, x, wm)
			if lw := cellWidth(left, wm); lw < x {
				left += strings.Repeat(" ", x-lw)
			}
		}
		right := ""
		if end := x + modalW; end < bodyW {
			right = cutWidth(line, end, bodyW, wm)
		}
		bgLines[row] = left + "\x1b[0m" + ml + "\x1b[0m" + right
	}
	return strings.Join(bgLines[:min(len(bgLines), bodyH)], "\n")
}

func (m Model) renderThemeRow(i, w int) string {
	th := m.theme
	spec := builtinThemes[i]
	p := spec.palette(m.effectiveDark())
	sel := i == m.themeCursor
	pt := &painter{bg: sel, th: th, w: w, wm: m.widthMethod}

	cursor := " "
	if sel {
		cursor = "▌"
	}
	pt.put(lipgloss.NewStyle().Foreground(th.accent), cursor)

	if spec.name == m.prevTheme {
		pt.put(th.title, "* ")
	} else {
		pt.put(th.subtle, "  ")
	}

	pt.put(th.muted, fmt.Sprintf("%d. ", i+1))

	nameSt := th.bold
	if sel {
		nameSt = lipgloss.NewStyle().Foreground(th.accent).Bold(true)
	}

	var right segments
	if spec.name == m.prevTheme {
		right = append(right, segment{th.title, "active  "})
	}
	for _, c := range []color.Color{p.accent, p.added, p.modified, p.removed, p.renamed} {
		right = append(right, segment{lipgloss.NewStyle().Foreground(c), "■ "})
	}
	right = append(right, segment{lipgloss.NewStyle(), " "})

	used := 6 // cursor(1) + marker(2) + num(3)
	rightW := right.Width()
	avail := max(w-used-rightW-1, 1)

	label := spec.name
	if avail > lipgloss.Width(label)+6 {
		pt.put(nameSt, label)
		desc := ansi.Truncate(spec.desc, avail-lipgloss.Width(label)-2, "…")
		pt.put(th.muted, "  "+desc)
		used += lipgloss.Width(label) + 2 + lipgloss.Width(desc)
	} else {
		trunc := ansi.Truncate(label, avail, "…")
		pt.put(nameSt, trunc)
		used += lipgloss.Width(trunc)
	}
	pt.put(lipgloss.NewStyle(), strings.Repeat(" ", max(w-used-rightW, 1)))
	for _, seg := range right {
		pt.put(seg.st, seg.s)
	}
	return pt.String()
}
