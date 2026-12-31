package ui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

func (m Model) renderPanel(p panelID, r rect) string {
	th := m.theme
	focused := m.focus == p
	n := m.count(p)
	titleStyle := th.muted
	if focused {
		titleStyle = th.title
	}
	var title string
	if layout, ok := m.panelTitleLayoutFor(p, r.x+2, max(r.w-4, 0), false); ok {
		if layout.fallback || layout.clearText == "" {
			title = titleStyle.Render(layout.prefix)
		} else {
			title = titleStyle.Render(layout.prefix) + th.muted.Render(layout.clearText)
		}
	} else {
		raw := m.panelBaseTitle(p)
		if m.filterEditing && m.focus == p {
			raw += fmt.Sprintf(" /%s (%d)", m.filterInput.View(), m.filterMatchCount(p))
		}
		title = titleStyle.Render(raw)
	}
	footer := ""
	if n > 0 {
		footer = th.muted.Render(fmt.Sprintf("%d of %d", m.cursors[p]+1, n))
	}

	rows := m.listRows(p, r.w-2, r.h-2)
	return m.box(title, footer, strings.Join(rows, "\n"), r.w, r.h, focused)
}

func (m Model) renderCompactLists(g geometry) string {
	if g.sections[0].h == 0 {
		return ""
	}
	var out strings.Builder
	active := g.activeList
	for p, r := range g.sections {
		label := fmt.Sprintf("[%d] %s", p+1, panelTitles[p])

		if r.w < lipgloss.Width(label) {
			label = fmt.Sprintf("%d %s", p+1, panelTitles[p])
		}
		style := m.theme.muted
		if panelID(p) == active {
			style = m.theme.title
		}
		out.WriteString(fitWidth(style.Render(label), r.w, m.widthMethod))
	}
	out.WriteByte('\n')
	r := g.panels[active]
	if g.filterHeader && r.h > 0 {
		var line string
		if layout, ok := m.panelTitleLayoutFor(active, r.x, r.w, true); ok {
			style := m.theme.muted
			if m.focus == active {
				style = m.theme.title
			}
			if layout.fallback || layout.clearText == "" {
				line = style.Render(layout.prefix)
			} else {
				line = style.Render(layout.prefix) + m.theme.muted.Render(layout.clearText)
			}
		} else {
			query := m.filters[active]
			if m.filterEditing && m.focus == active {
				query = m.filterInput.View()
			}
			line = fmt.Sprintf("/%s (%d)", query, m.filterMatchCount(active))
		}
		out.WriteString(fitWidth(line, r.w, m.widthMethod))
		out.WriteByte('\n')
		r.h--
	}
	rows := m.listRows(active, r.w, r.h)
	for i := range r.h {
		if i < len(rows) {
			out.WriteString(fitWidth(rows[i], r.w, m.widthMethod))
		}
		out.WriteByte('\n')
	}
	return out.String()
}

func (m Model) listRows(p panelID, w, h int) []string {
	n := m.count(p)
	var rows []string
	if n == 0 {
		empty := emptyText(p, m.viewSnapshot())
		if m.filters[p] != "" {
			empty = "no matches"
		}
		rows = append(rows, " "+m.theme.mutedItalic.Render(empty))
	}
	for i := m.offsets[p]; i < min(n, m.offsets[p]+h); i++ {
		sel := i == m.cursors[p]
		active := sel && (m.focus == p || (m.focus == panelMain &&
			((m.fromActivity && p == panelActivity) || (!m.fromActivity && p == m.lastList))))
		rows = append(rows, m.renderRow(p, i, w, sel, active))
	}
	return rows
}

func emptyText(p panelID, snap *spec.Snapshot) string {
	if snap == nil {
		return "loading…"
	}
	switch p {
	case panelChanges:
		return "no active changes"
	case panelSpecs:
		return "no specs yet"
	case panelArchive:
		return "nothing archived"
	default:
		return "watching for edits…"
	}
}

// painter renders styled cells, adding the selection background when the row
// is selected so inner style resets don't punch holes in the highlight.
type painter struct {
	bg  bool
	th  theme
	w   int
	wm  ansi.Method
	out strings.Builder
}

func (p *painter) put(st lipgloss.Style, s string) {
	if p.bg {
		st = st.Background(p.th.selBg)
	}
	p.out.WriteString(st.Render(s))
}

func (p *painter) String() string {
	s := truncateWidth(p.out.String(), p.w, "…", p.wm)
	if pad := p.w - cellWidth(s, p.wm); pad > 0 {
		st := lipgloss.NewStyle()
		if p.bg {
			st = st.Background(p.th.selBg)
		}
		s += st.Render(strings.Repeat(" ", pad))
	}
	return s
}

func (m Model) renderRow(p panelID, i, w int, sel, active bool) string {
	th := m.theme
	pt := &painter{bg: sel, th: th, w: w, wm: m.widthMethod}
	nameSt := lipgloss.NewStyle().Foreground(th.text)
	if active {
		nameSt = nameSt.Bold(true).Foreground(th.accent)
	}
	cursor := " "
	if active {
		cursor = "▌"
	}
	pt.put(lipgloss.NewStyle().Foreground(th.accent), cursor)

	switch p {
	case panelChanges, panelArchive:
		var c spec.Change
		if p == panelChanges {
			c = m.changes()[i]
		} else {
			c = m.archiveAt(i)
		}
		label, used := m.nativeID(c.ID), 3
		if p == panelArchive {
			label = c.Name
			if c.ArchivedOn != "" {
				pt.put(th.muted, c.ArchivedOn[5:]+" ")
				used += 6
			}
		}
		pt.put(m.freshStyle(c.ModTime), m.freshDot(c.ModTime))
		if origin := m.fileSession(c.Dir).branchLabel(); p == panelChanges && m.repositoryView != nil && origin != "" {
			label += " [" + origin + "]"
		}
		var (
			right     segments
			mark      string
			markStyle lipgloss.Style
		)
		if p == panelChanges {
			right, mark, markStyle, _ = m.listRowRight(p, i, w)
		} else {
			right = m.changeListRight(p, c, w)
			mark = m.fileSession(c.Dir).dirtyDirs[c.Dir]
			markStyle = m.theme.modSt
			if mark == "+" {
				markStyle = m.theme.addSt
			}
		}
		putLabeled(pt, w, used, label, nameSt, mark, markStyle, right)

	case panelSpecs:
		s, _ := m.specAt(i)
		if s.ID == spec.ConfigID {
			pt.put(m.freshStyle(s.ModTime), m.freshDot(s.ModTime))
			mark := m.fileMark(s.Path)
			markStyle := th.modSt
			if mark == "+" {
				markStyle = th.addSt
			}
			putLabeled(pt, w, 3, s.Title, nameSt, mark, markStyle, nil)
			break
		}
		pt.put(m.freshStyle(s.ModTime), m.freshDot(s.ModTime))
		right, mark, markStyle, _ := m.listRowRight(p, i, w)
		label := m.nativeID(s.ID)
		if origin := m.fileSession(s.Path).branchLabel(); m.repositoryView != nil && origin != "" {
			label += " [" + origin + "]"
		}
		putLabeled(pt, w, 3, label, nameSt, mark, markStyle, right)

	case panelActivity:
		row, ok := m.activityRowAt(i)
		if !ok {
			return pt.String()
		}
		entry := m.activity[row.entryIdx]
		if row.versionIdx >= 0 {
			ver := entry.versions[row.versionIdx]
			ts := th.muted
			if m.renderBefore(ver.time.Add(freshWindow)) {
				ts = th.freshSt
			}
			pt.put(th.subtle, "  ↳ ")
			verLabel := fmt.Sprintf("v%-2d", ver.num)
			verSt := th.title
			if !active {
				verSt = th.renSt
			}
			pt.put(verSt, verLabel+" ")
			pt.put(ts, ver.time.Format("15:04:05")+" ")
			detail := ver.detail
			if row.versionIdx == len(entry.versions)-1 {
				if detail != "" {
					detail += " · latest"
				} else {
					detail = "latest"
				}
			}
			pt.put(th.muted, detail)
			break
		}
		e := entry.event
		ts := th.muted
		if m.renderBefore(e.Time.Add(freshWindow)) {
			ts = th.freshSt
		}
		pt.put(ts, e.Time.Format("15:04:05")+" ")
		icon, st := eventIcon(th, e.Kind)
		pt.put(st, icon+" ")
		idW := clamp(w/3, 8, 24)
		id := e.ID
		if e.Item == spec.ItemSpec && id == spec.ConfigID {
			id = e.Rel
		}
		if e.Item == spec.ItemArchive {
			id = spec.ArchiveName(id)
		}
		pt.put(nameSt, fmt.Sprintf("%-*s", idW, ansi.Truncate(id, idW, "…"))+" ")
		detail := e.Detail
		if n := len(entry.versions); n > 0 {
			arrow := "▸"
			if entry.key == m.expandedActivity {
				arrow = "▾"
			}
			badge := fmt.Sprintf(" (%d) %s", n, arrow)
			detailW := max(w-1-9-2-idW-1-lipgloss.Width(badge), 0)
			pt.put(th.muted, ansi.Truncate(detail, detailW, "…"))
			pt.put(th.renSt, badge)
		} else {
			pt.put(th.muted, detail)
		}
	}
	return pt.String()
}

// putLabeled writes a left-aligned label and right-aligned segments, with an
// optional git mark just before the segments. used is the width already
// written on the row.
func putLabeled(pt *painter, w, used int, label string, nameSt lipgloss.Style, mark string, markSt lipgloss.Style, right segments) {
	if mark != "" {
		mark += " "
	}
	rightW := right.Width() + lipgloss.Width(mark)
	label = ansi.Truncate(label, max(w-used-rightW-1, 1), "…")
	pt.put(nameSt, label)
	pt.put(lipgloss.NewStyle(), strings.Repeat(" ", max(w-used-lipgloss.Width(label)-rightW, 1)))
	if mark != "" {
		pt.put(markSt, mark)
	}
	for _, seg := range right {
		pt.put(seg.st, seg.s)
	}
}

type segment struct {
	st lipgloss.Style
	s  string
}
