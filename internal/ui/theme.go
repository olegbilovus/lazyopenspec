package ui

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

// theme holds every style the UI uses, resolved for a light or dark terminal.
type theme struct {
	isDark bool

	accent, dim, faint, text          color.Color
	added, modified, removed, renamed color.Color
	fresh, warm, selBg                color.Color
	diffAddBg, diffAddWord            color.Color
	diffDelBg, diffDelWord            color.Color
	diffHunkBg, diffHeaderBg          color.Color

	title, muted, subtle, bold lipgloss.Style
	sel, selDim, docSel        lipgloss.Style
	tabActive, tabInactive     lipgloss.Style
	key, keyDesc               lipgloss.Style
	addSt, modSt, remSt, renSt lipgloss.Style
	freshSt, warmSt            lipgloss.Style
	diffAdd, diffDel, diffHunk lipgloss.Style
	diffAddLine, diffAddInline lipgloss.Style
	diffAddGutter              lipgloss.Style
	diffDelLine, diffDelInline lipgloss.Style
	diffDelGutter              lipgloss.Style
	diffHunkBar, diffHeaderBar lipgloss.Style
}

func newTheme(isDark bool) theme {
	ld := lipgloss.LightDark(isDark)
	t := theme{
		isDark:       isDark,
		accent:       ld(lipgloss.Color("#007F5F"), lipgloss.Color("#5FD7AF")),
		dim:          ld(lipgloss.Color("#8A8A8A"), lipgloss.Color("#6C6C6C")),
		faint:        ld(lipgloss.Color("#BCBCBC"), lipgloss.Color("#3A3A3A")),
		text:         ld(lipgloss.Color("#1C1C1C"), lipgloss.Color("#E4E4E4")),
		added:        ld(lipgloss.Color("#2E7D32"), lipgloss.Color("#87D75F")),
		modified:     ld(lipgloss.Color("#B26A00"), lipgloss.Color("#FFD75F")),
		removed:      ld(lipgloss.Color("#C62828"), lipgloss.Color("#FF5F87")),
		renamed:      ld(lipgloss.Color("#1565C0"), lipgloss.Color("#5FAFFF")),
		fresh:        ld(lipgloss.Color("#00A86B"), lipgloss.Color("#5FFF87")),
		warm:         ld(lipgloss.Color("#7FBF9F"), lipgloss.Color("#3F8F5F")),
		selBg:        ld(lipgloss.Color("#E0E8E4"), lipgloss.Color("#26323A")),
		diffAddBg:    ld(lipgloss.Color("#E6F6EC"), lipgloss.Color("#163222")),
		diffAddWord:  ld(lipgloss.Color("#B6E7C8"), lipgloss.Color("#245A3B")),
		diffDelBg:    ld(lipgloss.Color("#FCE8EC"), lipgloss.Color("#3B1820")),
		diffDelWord:  ld(lipgloss.Color("#F5B8C4"), lipgloss.Color("#6B2736")),
		diffHunkBg:   ld(lipgloss.Color("#EAF1FA"), lipgloss.Color("#1B2838")),
		diffHeaderBg: ld(lipgloss.Color("#EFEFEF"), lipgloss.Color("#22272E")),
	}
	t.title = lipgloss.NewStyle().Foreground(t.accent).Bold(true)
	t.muted = lipgloss.NewStyle().Foreground(t.dim)
	t.subtle = lipgloss.NewStyle().Foreground(t.faint)
	t.bold = lipgloss.NewStyle().Foreground(t.text).Bold(true)
	t.sel = lipgloss.NewStyle().Background(t.selBg).Foreground(t.text).Bold(true)
	t.selDim = lipgloss.NewStyle().Background(t.selBg)
	t.docSel = lipgloss.NewStyle().
		Background(ld(lipgloss.Color("#B8E6D8"), lipgloss.Color("#2A5B50"))).
		Foreground(ld(lipgloss.Color("#000000"), lipgloss.Color("#FFFFFF")))
	t.tabActive = lipgloss.NewStyle().Foreground(t.accent).Bold(true).Underline(true)
	t.tabInactive = lipgloss.NewStyle().Foreground(t.dim)
	t.key = lipgloss.NewStyle().Foreground(t.accent).Bold(true)
	t.keyDesc = lipgloss.NewStyle().Foreground(t.dim)
	t.addSt = lipgloss.NewStyle().Foreground(t.added)
	t.modSt = lipgloss.NewStyle().Foreground(t.modified)
	t.remSt = lipgloss.NewStyle().Foreground(t.removed)
	t.renSt = lipgloss.NewStyle().Foreground(t.renamed)
	t.freshSt = lipgloss.NewStyle().Foreground(t.fresh).Bold(true)
	t.warmSt = lipgloss.NewStyle().Foreground(t.warm)
	t.diffAdd = lipgloss.NewStyle().Foreground(t.added)
	t.diffDel = lipgloss.NewStyle().Foreground(t.removed)
	t.diffHunk = lipgloss.NewStyle().Foreground(t.renamed)
	t.diffAddLine = lipgloss.NewStyle().Background(t.diffAddBg).Foreground(t.text)
	t.diffAddInline = lipgloss.NewStyle().Background(t.diffAddWord).Foreground(t.text).Bold(true)
	t.diffAddGutter = lipgloss.NewStyle().Background(t.diffAddBg).Foreground(t.added)
	t.diffDelLine = lipgloss.NewStyle().Background(t.diffDelBg).Foreground(t.text)
	t.diffDelInline = lipgloss.NewStyle().Background(t.diffDelWord).Foreground(t.text).Bold(true)
	t.diffDelGutter = lipgloss.NewStyle().Background(t.diffDelBg).Foreground(t.removed)
	t.diffHunkBar = lipgloss.NewStyle().Background(t.diffHunkBg).Foreground(t.renamed)
	t.diffHeaderBar = lipgloss.NewStyle().Background(t.diffHeaderBg).Foreground(t.text)
	return t
}

func (t theme) glamourStyle() string {
	if t.isDark {
		return "dark"
	}
	return "light"
}
