package ui

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

type rect struct{ x, y, w, h int }

func (r rect) contains(x, y int) bool {
	return x >= r.x && x < r.x+r.w && y >= r.y && y < r.y+r.h
}

// geometry is the screen layout for one frame. Panel rects include borders.
type geometry struct {
	body         rect // everything between the header and footer
	panels       [numLists]rect
	sections     [numLists]rect // section buttons in compact portrait
	main         rect
	portrait     bool // side panels stacked above the main pane
	compactLists bool
	filterHeader bool
	activeList   panelID
}

func (g geometry) listContent(p panelID) rect {
	r := g.panels[p]
	if g.compactLists {
		if g.filterHeader && p == g.activeList && r.h > 0 {
			r.y++
			r.h--
		}
		return r
	}
	return rect{r.x + 1, r.y + 1, max(r.w-2, 0), max(r.h-2, 0)}
}

const (
	headerRows     = 1
	footerRows     = 1
	minSidebarPct  = 25
	maxSidebarPct  = 55
	sidebarStepPct = 3
)

// PortraitMode mirrors lazygit's gui.portraitMode: whether to stack the side
// panels on top of the main pane instead of beside it.
type PortraitMode string

const (
	PortraitAuto   PortraitMode = "auto"
	PortraitAlways PortraitMode = "always"
	PortraitNever  PortraitMode = "never"
)

const portraitAutoMaxWidth = 84

// ParsePortraitMode validates a --portrait flag value.
func ParsePortraitMode(s string) (PortraitMode, bool) {
	switch p := PortraitMode(s); p {
	case PortraitAuto, PortraitAlways, PortraitNever:
		return p, true
	}
	return "", false
}

func (m Model) portrait() bool {
	switch m.portraitMode {
	case PortraitAlways:
		return true
	case PortraitNever:
		return false
	default:
		return m.width <= portraitAutoMaxWidth
	}
}

func (m Model) geometry() geometry {
	g := geometry{portrait: m.portrait()}
	bodyH := max(m.height-headerRows-footerRows, 0)
	g.body = rect{0, headerRows, m.width, bodyH}

	// Side section beside the main pane, or (portrait) above it taking a
	// third of the height, like lazygit's default sidePanelWidth of 0.3333.
	sideW := clamp(m.width*38/100, 34, 60)
	if m.width < 80 {
		sideW = m.width / 2
	}
	if !g.portrait && m.sidebarPct > 0 {
		if m.width <= 0 {
			sideW = 0
		} else {
			minSideW := min(20, max(m.width/4, 1))
			maxSideW := min(max(m.width-24, minSideW), m.width)
			sideW = clamp(m.width*m.sidebarPct/100, minSideW, maxSideW)
		}
	}
	side := rect{0, headerRows, sideW, bodyH}
	g.main = rect{side.w, headerRows, m.width - side.w, bodyH}
	if g.portrait {
		side = rect{0, headerRows, m.width, bodyH / 3}
		g.main = rect{0, headerRows + side.h, m.width, bodyH - side.h}
	}

	if m.zoom {
		g.main = g.body
		return g
	}
	if g.portrait && side.h < numLists-1+3 {
		g.compactLists = true
		if side.h > 0 {
			for i := range g.sections {
				x0, x1 := i*side.w/numLists, (i+1)*side.w/numLists
				g.sections[i] = rect{x0, side.y, x1 - x0, 1}
			}
			active := m.sideFocus()
			if m.focus == panelMain && m.fromActivity {
				active = panelActivity
			}
			g.activeList = active
			g.filterHeader = m.filters[active] != "" || m.filterEditing && m.focus == active
			g.panels[active] = rect{side.x, side.y + 1, side.w, side.h - 1}
		}
		return g
	}
	y := side.y
	for i, h := range m.sideHeights(side.h) {
		g.panels[i] = rect{side.x, y, side.w, h}
		y += h
	}
	return g
}

// sideFocus is the side panel lazygit would treat as current: the focused
// list, or the one driving the main pane while the main pane has focus.
func (m Model) sideFocus() panelID {
	if m.focus < numLists {
		return m.focus
	}
	return m.lastList
}

// sideHeights splits the side section between the list panels (heights
// include borders). With enough room each panel gets a share of the height;
// otherwise, as in lazygit, the focused panel takes the space and the others
// squash to a single row, or just their title when space is very tight.
func (m Model) sideHeights(total int) [numLists]int {
	// lazygit's thresholds (28 and 21 rows for five panels), scaled to four.
	const (
		minNormal     = 28 * numLists / 5
		minTallSquash = 21 * numLists / 5
		squashedTall  = 3 // border, selected row, border
		squashedShort = 1 // title only
	)
	var heights [numLists]int
	if total >= minNormal {
		want := [numLists]int{
			max(m.count(panelChanges), 1),
			max(m.count(panelSpecs), 1),
			max(m.count(panelArchive), 1),
			max(m.count(panelActivity), 1),
		}
		share := [numLists]int{35, 25, 15, 25}
		for i, rows := range allocate(want, share, total-2*numLists) {
			heights[i] = rows + 2
		}
		return heights
	}
	squashed := squashedShort
	if total >= minTallSquash {
		squashed = squashedTall
	}
	focused := m.sideFocus()
	if total < numLists {
		for i := range total {
			heights[(focused+panelID(i))%numLists] = squashedShort
		}
		return heights
	}
	for i := range heights {
		heights[i] = squashed
	}
	heights[focused] = max(total-squashed*(numLists-1), 0)
	return heights
}

// allocate splits total rows between panels: each gets its percentage share
// capped by what it needs, unused share flows to panels that want more, and
// any remaining surplus is distributed proportionally by share using
// deterministic largest-remainder integer apportionment.
func allocate(want, share [numLists]int, total int) [numLists]int {
	var rows [numLists]int
	left := total
	for i := range rows {
		rows[i] = min(max(total*share[i]/100, 1), want[i])
		left -= rows[i]
	}
	for left > 0 {
		best, gap := -1, 0
		for i := range rows {
			if g := want[i] - rows[i]; g > gap {
				best, gap = i, g
			}
		}
		if best < 0 {
			break
		}
		rows[best]++
		left--
	}
	if left > 0 {
		sumShare := 0
		for _, s := range share {
			sumShare += s
		}
		if sumShare > 0 {
			surplus := left
			var rem [numLists]int
			for i := range rows {
				num := surplus * share[i]
				add := num / sumShare
				rows[i] += add
				left -= add
				rem[i] = num % sumShare
			}
			for left > 0 {
				best := 0
				for i := 1; i < numLists; i++ {
					if rem[i] > rem[best] {
						best = i
					}
				}
				rows[best]++
				rem[best] = -1
				left--
			}
		}
	}
	return rows
}

// box draws a rounded border around body with a title embedded in the top
// edge and an optional footer in the bottom edge, lazygit-style.
func (m Model) box(title, footer, body string, w, h int, focused bool) string {
	return boxWithMethod(m.theme, title, footer, body, w, h, focused, m.widthMethod)
}

func boxWithMethod(t theme, title, footer, body string, w, h int, focused bool, wm ansi.Method) string {
	if w < 2 || h < 1 {
		return ""
	}
	border := t.subtle
	if focused {
		border = lipgloss.NewStyle().Foreground(t.accent)
	}
	b := lipgloss.RoundedBorder()
	innerW := w - 2

	edge := func(left, right, label string) string {
		label = truncateWidth(label, max(innerW-2, 0), "…", wm)
		fill := innerW - cellWidth(label, wm)
		if label != "" {
			fill -= 2
			label = border.Render(b.Top) + label + border.Render(b.Top)
		}
		return border.Render(left) + label + border.Render(strings.Repeat(b.Top, max(fill, 0))) + border.Render(right)
	}

	var sb strings.Builder
	sb.WriteString(edge(b.TopLeft, b.TopRight, title))
	if h == 1 {
		return sb.String() // squashed panel: title only
	}
	lines := strings.Split(body, "\n")
	for i := range h - 2 {
		line := ""
		if i < len(lines) {
			line = lines[i]
		}
		sb.WriteString("\n")
		sb.WriteString(border.Render(b.Left))
		sb.WriteString(fitWidth(line, innerW, wm))
		sb.WriteString(border.Render(b.Right))
	}
	sb.WriteString("\n")
	bottom := edge(b.BottomLeft, b.BottomRight, footer)
	sb.WriteString(bottom)
	return sb.String()
}

func (m Model) isConfigTarget() bool {
	t := m.target()
	return t.ok && t.panel == panelSpecs && t.spec.ID == spec.ConfigID
}

func (m Model) detailLayoutFor(g geometry) detailLayout {
	return g.detailFor(m.isConfigTarget())
}

func (m Model) detailLayout() detailLayout {
	return m.detailLayoutFor(m.geometry())
}

func (m Model) mainViewportRect() rect {
	return m.detailLayout().viewport
}

type detailLayout struct {
	viewport    rect
	metadataRow int
	tabRow      int
	compact     bool
}

func (g geometry) detail() detailLayout {
	return g.detailFor(false)
}

func (g geometry) detailFor(isConfig bool) detailLayout {
	const minDocumentRows = 8
	r := g.main
	innerH := max(r.h-2, 0)
	d := detailLayout{metadataRow: -1, tabRow: -1}
	chromeRows := mainChromeRows
	if isConfig {
		chromeRows = configChromeRows
	}
	header := min(chromeRows, innerH)
	top := r.y + 1
	d.compact = g.portrait && innerH < chromeRows+minDocumentRows
	if d.compact {
		if isConfig {
			header = clamp(innerH-1, 0, 1)
			if header > 0 {
				d.tabRow = top
			}
		} else {
			header = clamp(innerH-1, 0, 2)
			if header == 2 {
				d.metadataRow = top
			}
			if header > 0 {
				d.tabRow = top + header - 1
			}
		}
	} else if isConfig {
		if header >= 2 {
			d.tabRow = top + 1
		}
	} else {
		if header >= 3 {
			d.metadataRow = top + 2
		}
		if header >= 4 {
			d.tabRow = top + 3
		}
	}
	d.viewport = rect{r.x + 1, top + header, max(r.w-2, 0), innerH - header}
	return d
}

func clamp(v, lo, hi int) int {
	return max(lo, min(v, hi))
}
