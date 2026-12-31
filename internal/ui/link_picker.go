package ui

import (
	"fmt"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (m *Model) openLinkPicker() {
	if len(m.docLinkItems) == 0 {
		return
	}
	m.resizingSplit = false
	if m.showThemes {
		m.closeThemesOverlay(true)
	}
	m.closeSessionsOverlay()
	m.showHelp = false
	m.showLinks = true
	sel := 0
	top := m.vp.YOffset()
	for i, item := range m.docLinkItems {
		if item.line >= top {
			sel = i
			break
		}
	}
	m.linkCursor = sel
	m.linkOffset = 0
	m.clampLinkCursor()
}

func (m *Model) closeLinkPicker() {
	m.showLinks = false
}

func (m Model) linkModalRect() rect {
	g := m.geometry()
	pref := 92
	mw := min(pref, g.body.w)
	if g.body.w > 8 {
		mw = min(pref, g.body.w-4)
	}
	desired := max(len(m.docLinkItems)+5, 7) // borders + leading blank + rows + trailing blank + hint
	maxH := g.body.h
	if g.body.h > 4 {
		maxH = g.body.h - 2
	}
	mh := min(desired, maxH)
	mx := g.body.x + max((g.body.w-mw)/2, 0)
	my := g.body.y + max((g.body.h-mh)/2, 0)
	return rect{x: mx, y: my, w: mw, h: mh}
}

func (m Model) linkListHeight() int {
	r := m.linkModalRect()
	h := max(r.h-2, 0)
	return max(h-3, 1) // leading blank + trailing blank + footer hint
}

func (m *Model) clampLinkCursor() {
	n := len(m.docLinkItems)
	if n == 0 {
		m.linkCursor, m.linkOffset = 0, 0
		return
	}
	m.linkCursor = clamp(m.linkCursor, 0, n-1)
	h := m.linkListHeight()
	if m.linkCursor < m.linkOffset {
		m.linkOffset = m.linkCursor
	}
	if h > 0 && m.linkCursor >= m.linkOffset+h {
		m.linkOffset = m.linkCursor - h + 1
	}
	m.linkOffset = clamp(m.linkOffset, 0, max(n-h, 0))
}

func (m *Model) activateLinkPickerItem(idx int) tea.Cmd {
	if idx < 0 || idx >= len(m.docLinkItems) {
		m.closeLinkPicker()
		return nil
	}
	target := m.docLinkItems[idx].target
	m.closeLinkPicker()
	return m.openMarkdownLink(target)
}

func (m *Model) handleLinkPickerKey(msg tea.KeyPressMsg) tea.Cmd {
	key := msg.String()
	switch key {
	case "q", "ctrl+c":
		return tea.Quit
	case "esc", "L":
		m.closeLinkPicker()
	case "j", "down":
		m.linkCursor++
		m.clampLinkCursor()
	case "k", "up":
		m.linkCursor--
		m.clampLinkCursor()
	case "g", "home":
		m.linkCursor = 0
		m.clampLinkCursor()
	case "G", "end":
		m.linkCursor = max(len(m.docLinkItems)-1, 0)
		m.clampLinkCursor()
	case "J", "ctrl+d", "pgdown":
		m.linkCursor += max(m.linkListHeight()/2, 1)
		m.clampLinkCursor()
	case "K", "ctrl+u", "pgup":
		m.linkCursor -= max(m.linkListHeight()/2, 1)
		m.clampLinkCursor()
	case "enter", "l", "right":
		return m.activateLinkPickerItem(m.linkCursor)
	case "1", "2", "3", "4", "5", "6", "7", "8", "9":
		idx := int(key[0] - '1')
		if idx < len(m.docLinkItems) {
			return m.activateLinkPickerItem(idx)
		}
	}
	return nil
}

func (m *Model) handleLinkPickerClick(mouse tea.Mouse) tea.Cmd {
	r := m.linkModalRect()
	if !r.contains(mouse.X, mouse.Y) {
		m.closeLinkPicker()
		return nil
	}
	row := mouse.Y - (r.y + 2) // top border + leading blank row
	if row < 0 || row >= m.linkListHeight() {
		return nil
	}
	if idx := m.linkOffset + row; idx >= 0 && idx < len(m.docLinkItems) {
		return m.activateLinkPickerItem(idx)
	}
	return nil
}

func (m *Model) handleLinkPickerWheel(delta int) {
	m.linkCursor += delta
	m.clampLinkCursor()
}

func (m Model) classifyDocLink(item docLink) (badge string, badgeSt lipgloss.Style, displayTarget string) {
	th := m.theme
	cleanTarget := strings.TrimPrefix(item.target, "./")
	res, err := resolveLinkTarget(m.docSource, item.target)
	if err != nil {
		return "missing", th.remSt, cleanTarget
	}
	switch res.kind {
	case linkWeb:
		return "web", th.renSt, res.target
	case linkAnchor:
		if m.docMeta.markdown {
			if _, ok := findMarkdownHeadingLine(m.rawContent, res.fragment); !ok {
				return "missing", th.remSt, "#" + res.fragment
			}
		}
		return "anchor", th.title, "#" + res.fragment
	case linkLocal:
		if dst, ok := m.resolveOpenSpecTarget(res.target); ok {
			st := th.addSt
			switch dst.kindTag {
			case "change":
				st = th.modSt
			case "archive":
				st = th.muted
			case "config":
				st = th.renSt
			}
			shown := cleanTarget
			if shown == "" {
				shown = filepath.Base(res.target)
			}
			return dst.kindTag, st, shown
		}
		shown := cleanTarget
		if shown == "" {
			shown = filepath.Base(res.target)
		}
		return "editor", th.muted, shown
	}
	return "missing", th.remSt, cleanTarget
}

func (m Model) renderLinkPicker(r rect) string {
	th := m.theme
	w := max(r.w-2, 0)
	h := max(r.h-2, 0)
	n := len(m.docLinkItems)
	title := th.title.Render(fmt.Sprintf("Links (%d)", n))
	footer := ""
	if n > 0 {
		footer = th.muted.Render(fmt.Sprintf("%d of %d", clamp(m.linkCursor, 0, n-1)+1, n))
	}

	listH := m.linkListHeight()
	rows := []string{""}
	numW := len(fmt.Sprintf("%d", max(n, 1)))
	end := min(n, m.linkOffset+listH)
	for i := m.linkOffset; i < end; i++ {
		rows = append(rows, m.renderLinkRow(i, numW, w))
	}
	for len(rows) < listH+1 {
		rows = append(rows, "")
	}

	rows = append(rows, "")
	hint := func(k, d string) string { return th.key.Render(k) + " " + th.keyDesc.Render(d) }
	anchor := hint("esc/L", "close")
	pickRange := "1"
	if n > 1 {
		pickRange = fmt.Sprintf("1-%d", min(n, 9))
	}
	full := []string{
		hint("j/k", "move"),
		hint("enter/click", "open"),
		hint(pickRange, "jump"),
		anchor,
	}
	priority := []string{
		hint("enter", "open"),
		hint(pickRange, "jump"),
		hint("j/k", "move"),
	}
	rows = append(rows, fitModalHints(full, priority, anchor, w))

	if len(rows) > h {
		rows = rows[:h]
	}
	return m.box(title, footer, strings.Join(rows, "\n"), r.w, r.h, true)
}

func (m Model) renderLinkRow(i, numW, w int) string {
	th := m.theme
	item := m.docLinkItems[i]
	sel := i == m.linkCursor
	pt := &painter{bg: sel, th: th, w: w, wm: m.widthMethod}

	cursor := " "
	if sel {
		cursor = "▌"
	}
	pt.put(lipgloss.NewStyle().Foreground(th.accent), cursor)
	pt.put(lipgloss.NewStyle(), " ")

	numStr := fmt.Sprintf("%*d. ", numW, i+1)
	pt.put(th.muted, numStr)

	badge, badgeSt, dest := m.classifyDocLink(item)
	badgeText := "[" + badge + "] "
	rightW := cellWidth(badgeText, m.widthMethod)

	used := 2 + cellWidth(numStr, m.widthMethod)
	avail := max(w-used-rightW-1, 1)

	nameSt := th.bold
	if sel {
		nameSt = lipgloss.NewStyle().Foreground(th.accent).Bold(true)
	}

	label := item.label
	if label == "" {
		label = dest
	}
	showDest := dest != "" && dest != label

	if !showDest {
		trunc := truncateWidth(label, avail, "…", m.widthMethod)
		pt.put(nameSt, trunc)
		used += cellWidth(trunc, m.widthMethod)
	} else {
		labelW := cellWidth(label, m.widthMethod)
		destW := cellWidth(dest, m.widthMethod)
		if labelW+2+destW <= avail {
			pt.put(nameSt, label)
			pt.put(th.muted, "  "+dest)
			used += labelW + 2 + destW
		} else if avail >= 16 {
			maxLabel := max(avail*45/100, 6)
			if destW+2 < avail-maxLabel {
				maxLabel = avail - 2 - destW
			}
			shownLabel := truncateWidth(label, min(labelW, maxLabel), "…", m.widthMethod)
			shownLabelW := cellWidth(shownLabel, m.widthMethod)
			destAvail := max(avail-shownLabelW-2, 1)
			shownDest := truncateWidth(dest, destAvail, "…", m.widthMethod)
			pt.put(nameSt, shownLabel)
			pt.put(th.muted, "  "+shownDest)
			used += shownLabelW + 2 + cellWidth(shownDest, m.widthMethod)
		} else {
			trunc := truncateWidth(label, avail, "…", m.widthMethod)
			pt.put(nameSt, trunc)
			used += cellWidth(trunc, m.widthMethod)
		}
	}

	pt.put(lipgloss.NewStyle(), strings.Repeat(" ", max(w-used-rightW, 1)))
	pt.put(badgeSt, badgeText)
	return pt.String()
}
