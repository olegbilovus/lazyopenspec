package ui

import (
	"fmt"
	"path/filepath"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

type sessionRow struct {
	content string
	session int
}

func (m Model) sessionRows(w int) []sessionRow {
	var rows []sessionRow
	for i := range m.sessions {
		for _, line := range m.renderSessionRow(i, w) {
			rows = append(rows, sessionRow{line, i})
		}
	}
	return rows
}

func (m Model) inWorktreeGroup(s *sessionState) bool {
	if s == nil || s.group == "" {
		return false
	}
	count := 0
	for _, other := range m.sessions {
		if other.group == s.group {
			count++
			if count > 1 {
				return true
			}
		}
	}
	return false
}

func (m Model) renderSessionRow(i, w int) []string {
	th := m.theme
	s := m.sessions[i]
	sel := i == m.sessionCursor
	pt := &painter{bg: sel, th: th, w: w, wm: m.widthMethod}

	cursor := " "
	if sel {
		cursor = "▌"
	}
	pt.put(lipgloss.NewStyle().Foreground(th.accent), cursor)

	switch {
	case i == m.active:
		pt.put(th.title, "* ")
	case s.unreadCount > 0:
		pt.put(th.freshSt, "● ")
	default:
		pt.put(th.subtle, "  ")
	}

	numLabel := "   "
	if i < 9 {
		numLabel = fmt.Sprintf("%d. ", i+1)
	}
	pt.put(th.muted, numLabel)

	name := filepath.Base(s.display)
	if name == "" || name == "." || name == string(filepath.Separator) {
		name = s.display
	}
	if branch := s.branchLabel(); branch != "" {
		name += " [" + branch + "]"
	}
	nameSt := th.bold
	if sel {
		nameSt = lipgloss.NewStyle().Foreground(th.accent).Bold(true)
	}

	var right segments
	if s.snap == nil {
		right = append(right, segment{th.subtle, "loading…"})
	} else {
		countLabel := "active"
		if m.inWorktreeGroup(s) {
			countLabel = "local"
		}
		right = append(right, segment{th.muted, fmt.Sprintf("%d %s", len(s.snap.Changes), countLabel)})
	}
	if i == m.active {
		right = append(right, segment{th.title, "  viewing"})
	} else if s.unreadCount > 0 {
		right = append(right, segment{th.freshSt, fmt.Sprintf("  +%d new", s.unreadCount)})
	}

	lastAt := s.lastActivityAt
	lastDetail := s.lastActivityDetail
	if lastAt.IsZero() && s.snap != nil {
		for _, c := range s.snap.Changes {
			if c.ModTime.After(lastAt) {
				lastAt = c.ModTime
			}
		}
	}
	if !lastAt.IsZero() {
		tsSt := th.muted
		if m.renderBefore(lastAt.Add(freshWindow)) {
			tsSt = th.freshSt
		}
		if lastDetail != "" && w >= 72 {
			detail := ansi.Truncate(lastDetail, 24, "…")
			right = append(right, segment{th.muted, "  " + detail})
		}
		right = append(right, segment{tsSt, "  " + m.ageLabel(lastAt)})
	} else if s.snap != nil {
		right = append(right, segment{th.subtle, "  no edits yet"})
	}
	right = append(right, segment{lipgloss.NewStyle(), " "})

	used := 6 // cursor(1) + icon(2) + num(3)
	rightW := right.Width()
	avail := max(w-used-rightW-1, 1)
	pathStr := s.display
	if !filepath.IsAbs(pathStr) {
		pathStr = s.root
	}
	inline := lipgloss.Width(name)+2+lipgloss.Width(pathStr) <= avail
	name = ansi.Truncate(name, avail, "…")
	pt.put(nameSt, name)
	used += lipgloss.Width(name)
	if inline {
		pt.put(th.muted, "  "+pathStr)
		used += 2 + lipgloss.Width(pathStr)
	}
	pt.put(lipgloss.NewStyle(), strings.Repeat(" ", max(w-used-rightW, 1)))
	for _, seg := range right {
		pt.put(seg.st, seg.s)
	}
	lines := []string{pt.String()}
	if !inline {
		indent := strings.Repeat(" ", min(2, max(w-2, 0)))
		for _, line := range strings.Split(ansi.Hardwrap(pathStr, max(w-len(indent), 1), true), "\n") {
			p := &painter{bg: sel, th: th, w: w, wm: m.widthMethod}
			p.put(th.muted, indent+line)
			lines = append(lines, p.String())
		}
	}
	return lines
}
