package ui

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

// theme holds every style the UI uses, resolved for a chosen theme and terminal polarity.
type theme struct {
	name   string
	isDark bool

	accent, dim, faint, text          color.Color
	added, modified, removed, renamed color.Color
	fresh, warm, selBg                color.Color
	diffAddBg, diffAddWord            color.Color
	diffDelBg, diffDelWord            color.Color
	diffHunkBg, diffHeaderBg          color.Color

	title, muted, mutedItalic, subtle, bold lipgloss.Style
	sel, selDim, docSel                     lipgloss.Style
	tabActive, tabInactive                  lipgloss.Style
	key, keyDesc                            lipgloss.Style
	addSt, modSt, remSt, renSt, errBold     lipgloss.Style
	freshSt, warmSt                         lipgloss.Style
	diffAdd, diffDel, diffHunk              lipgloss.Style
	diffAddLine, diffAddInline              lipgloss.Style
	diffAddGutter                           lipgloss.Style
	diffDelLine, diffDelInline              lipgloss.Style
	diffDelGutter                           lipgloss.Style
	diffHunkBar, diffHeaderBar              lipgloss.Style
}

func newTheme(isDark bool) theme {
	return newThemeByName(DefaultTheme, isDark)
}

func newThemeByName(name string, isDark bool) theme {
	spec := builtinThemes[themeIndexByName(name)]
	p := spec.palette(isDark)
	t := theme{
		name:         spec.name,
		isDark:       isDark,
		accent:       p.accent,
		dim:          p.dim,
		faint:        p.faint,
		text:         p.text,
		added:        p.added,
		modified:     p.modified,
		removed:      p.removed,
		renamed:      p.renamed,
		fresh:        p.fresh,
		warm:         p.warm,
		selBg:        p.selBg,
		diffAddBg:    p.diffAddBg,
		diffAddWord:  p.diffAddWord,
		diffDelBg:    p.diffDelBg,
		diffDelWord:  p.diffDelWord,
		diffHunkBg:   p.diffHunkBg,
		diffHeaderBg: p.diffHeaderBg,
	}
	t.title = lipgloss.NewStyle().Foreground(t.accent).Bold(true)
	t.muted = lipgloss.NewStyle().Foreground(t.dim)
	t.mutedItalic = lipgloss.NewStyle().Foreground(t.dim).Italic(true)
	t.subtle = lipgloss.NewStyle().Foreground(t.faint)
	t.bold = lipgloss.NewStyle().Foreground(t.text).Bold(true)
	t.sel = lipgloss.NewStyle().Background(t.selBg).Foreground(t.text).Bold(true)
	t.selDim = lipgloss.NewStyle().Background(t.selBg)
	t.docSel = lipgloss.NewStyle().Background(p.docSelBg).Foreground(p.docSelFg)
	t.tabActive = lipgloss.NewStyle().Foreground(t.accent).Bold(true).Underline(true)
	t.tabInactive = lipgloss.NewStyle().Foreground(t.dim)
	t.key = lipgloss.NewStyle().Foreground(t.accent).Bold(true)
	t.keyDesc = lipgloss.NewStyle().Foreground(t.dim)
	t.addSt = lipgloss.NewStyle().Foreground(t.added)
	t.modSt = lipgloss.NewStyle().Foreground(t.modified)
	t.remSt = lipgloss.NewStyle().Foreground(t.removed)
	t.renSt = lipgloss.NewStyle().Foreground(t.renamed)
	t.errBold = lipgloss.NewStyle().Foreground(t.removed).Bold(true)
	t.freshSt = lipgloss.NewStyle().Foreground(t.fresh).Bold(true)
	t.warmSt = lipgloss.NewStyle().Foreground(t.warm)
	t.diffAdd = lipgloss.NewStyle().Foreground(t.added)
	t.diffDel = lipgloss.NewStyle().Foreground(t.removed)
	t.diffHunk = lipgloss.NewStyle().Foreground(t.renamed).Italic(true)
	t.diffAddLine = lipgloss.NewStyle().Background(t.diffAddBg).Foreground(t.text)
	t.diffAddInline = lipgloss.NewStyle().Background(t.diffAddWord).Foreground(t.text).Bold(true)
	t.diffAddGutter = lipgloss.NewStyle().Background(t.diffAddBg).Foreground(t.added)
	t.diffDelLine = lipgloss.NewStyle().Background(t.diffDelBg).Foreground(t.text)
	t.diffDelInline = lipgloss.NewStyle().Background(t.diffDelWord).Foreground(t.text).Bold(true)
	t.diffDelGutter = lipgloss.NewStyle().Background(t.diffDelBg).Foreground(t.removed)
	t.diffHunkBar = lipgloss.NewStyle().Background(t.diffHunkBg).Foreground(t.renamed).Italic(true)
	t.diffHeaderBar = lipgloss.NewStyle().Background(t.diffHeaderBg).Foreground(t.text)
	return t
}

func (t theme) glamourStyle() string {
	name := t.name
	if name == "" {
		name = DefaultTheme
	}
	if t.isDark {
		return name + ":dark"
	}
	return name + ":light"
}

func (m *Model) applyTheme(name string) {
	norm, ok := NormalizeTheme(name)
	if !ok {
		norm = DefaultTheme
	}
	if m.themeName == norm && m.theme.name == norm && m.theme.isDark == m.isDark {
		return
	}
	m.themeName = norm
	m.theme = newThemeByName(norm, m.isDark)
	for _, s := range m.sessions {
		s.mainKey = ""
	}
}
