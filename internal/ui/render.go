package ui

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func (m Model) render() string {
	if m.width <= 0 || m.height <= 0 {
		return ""
	}
	g := m.geometry()
	main := m.renderMain(g.main, g.detail())
	var body string
	if m.zoom {
		body = main
	} else if g.compactLists {
		body = m.renderCompactLists(g) + main
	} else {
		panels := make([]string, 0, numLists)
		for p := range panelID(numLists) {
			if r := g.panels[p]; r.h > 0 {
				panels = append(panels, m.renderPanel(p, r))
			}
		}
		side := lipgloss.JoinVertical(lipgloss.Left, panels...)
		if g.portrait {
			body = lipgloss.JoinVertical(lipgloss.Left, side, main)
		} else {
			body = lipgloss.JoinHorizontal(lipgloss.Top, side, main)
		}
	}
	switch {
	case m.showThemes:
		r := m.themeModalRect()
		body = overlayAt(body, m.renderThemesOverlay(r), g.body.w, g.body.h, r.x-g.body.x, r.y-g.body.y, r.w)
	case m.showSessions:
		r := m.sessionModalRect()
		body = overlayAt(body, m.renderSessionsOverlay(r), g.body.w, g.body.h, r.x-g.body.x, r.y-g.body.y, r.w)
	case m.showHelp:
		r := m.helpModalRect()
		body = overlayAt(body, m.renderHelpOverlay(r), g.body.w, g.body.h, r.x-g.body.x, r.y-g.body.y, r.w)
	}

	lines := strings.Split(m.renderHeader()+"\n"+body, "\n")
	if len(lines) > m.height-footerRows {
		lines = lines[:max(m.height-footerRows, 0)]
	}
	for len(lines) < m.height-footerRows {
		lines = append(lines, "")
	}
	lines = append(lines, m.renderFooter())
	for i, l := range lines {
		lines[i] = ansi.Truncate(l, m.width, "")
	}
	return strings.Join(lines, "\n")
}
