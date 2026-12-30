package ui

import (
	"image/color"
	"math"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/olegbilovus/lazyopenspec/internal/diffx"
	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

func TestAllThemesValidInLightAndDark(t *testing.T) {
	names := ThemeNames()
	if len(names) != 8 {
		t.Fatalf("ThemeNames() = %v (len %d), want 8 themes", names, len(names))
	}
	want := []string{"default", "matte-industrial", "catppuccin-mocha", "tokyo-night", "gruvbox", "nord", "dracula", "cyber-oled"}
	for i, w := range want {
		if names[i] != w {
			t.Errorf("ThemeNames()[%d] = %q, want %q", i, names[i], w)
		}
		if !IsValidTheme(w) {
			t.Errorf("IsValidTheme(%q) = false, want true", w)
		}
		for _, isDark := range []bool{true, false} {
			th := newThemeByName(w, isDark)
			if th.name != w || th.isDark != isDark {
				t.Errorf("newThemeByName(%q, %v) -> name=%q isDark=%v", w, isDark, th.name, th.isDark)
			}
			if th.accent == nil || th.text == nil || th.diffAddBg == nil || th.diffDelBg == nil {
				t.Errorf("theme %q (dark=%v) has nil color", w, isDark)
			}
			if th.glamourStyle() == "" {
				t.Errorf("theme %q (dark=%v) has empty glamourStyle", w, isDark)
			}
		}
	}
	if IsValidTheme("") || IsValidTheme("unknown-theme") {
		t.Errorf("invalid theme names reported valid")
	}
}

func TestThemePickerLivePreviewConfirmAndCancel(t *testing.T) {
	m := fixtureModel(t, 120, 40)
	if m.themeName != DefaultTheme {
		t.Fatalf("initial theme = %q, want %q", m.themeName, DefaultTheme)
	}

	// Open Theme Picker (t), move down to matte-industrial -> live preview updates immediately.
	m = step(t, m, key("t"))
	if !m.showThemes {
		t.Fatal("expected showThemes=true after pressing t")
	}
	m = step(t, m, key("j"))
	if m.themeName != "matte-industrial" || m.theme.name != "matte-industrial" {
		t.Fatalf("live preview failed: themeName=%q theme.name=%q", m.themeName, m.theme.name)
	}
	overlay := ansi.Strip(m.View().Content)
	if !strings.Contains(overlay, "Themes (8)") || !strings.Contains(overlay, "matte-industrial") || !strings.Contains(overlay, "cyber-oled") || !strings.Contains(overlay, "■") {
		t.Fatalf("theme picker overlay missing expected content:\n%s", overlay)
	}
	// Centered modal keeps the underlying panels visible for live preview.
	if !strings.Contains(overlay, "[1] Changes") {
		t.Fatalf("expected underlying panels to remain visible around centered theme modal:\n%s", overlay)
	}

	// Cancel with esc -> reverts to prior theme.
	m = step(t, m, key("esc"))
	if m.showThemes {
		t.Fatal("expected esc to close theme picker")
	}
	if m.themeName != DefaultTheme || m.theme.name != DefaultTheme {
		t.Fatalf("esc did not revert theme: themeName=%q theme.name=%q", m.themeName, m.theme.name)
	}

	// Reopen, move down to matte-industrial, confirm with enter -> stays active.
	m = step(t, m, key("t"))
	m = step(t, m, key("j"))
	m = step(t, m, key("enter"))
	if m.showThemes || m.themeName != "matte-industrial" {
		t.Fatalf("after confirm: showThemes=%v themeName=%q", m.showThemes, m.themeName)
	}

	// Quick-jump via number key 6 -> nord, and 8 -> cyber-oled.
	m = step(t, m, key("t"))
	m = step(t, m, key("6"))
	if m.showThemes || m.themeName != "nord" {
		t.Fatalf("after quick-jump 6: showThemes=%v themeName=%q", m.showThemes, m.themeName)
	}
	m = step(t, m, key("t"))
	m = step(t, m, key("8"))
	if m.showThemes || m.themeName != "cyber-oled" {
		t.Fatalf("after quick-jump 8: showThemes=%v themeName=%q", m.showThemes, m.themeName)
	}

	// Click row 1 inside centered modal (matte-industrial -> Y = r.y + 2 + 1).
	m = step(t, m, key("t"))
	r := m.themeModalRect()
	m = step(t, m, tea.MouseClickMsg{X: r.x + 5, Y: r.y + 3, Button: tea.MouseLeft})
	if m.showThemes || m.themeName != "matte-industrial" {
		t.Fatalf("after click row 1: showThemes=%v themeName=%q", m.showThemes, m.themeName)
	}

	// Clicking outside the centered modal cancels preview and closes it.
	m = step(t, m, key("t"))
	m = step(t, m, key("j")) // preview catppuccin-mocha
	m = step(t, m, tea.MouseClickMsg{X: 1, Y: 2, Button: tea.MouseLeft})
	if m.showThemes || m.themeName != "matte-industrial" {
		t.Fatalf("click outside modal should cancel & revert: showThemes=%v themeName=%q", m.showThemes, m.themeName)
	}
}

func TestBackgroundColorPreservesChosenTheme(t *testing.T) {
	m := fixtureModel(t, 120, 40)
	m.applyTheme("matte-industrial")

	m = step(t, m, tea.BackgroundColorMsg{Color: color.White})
	if m.themeName != "matte-industrial" || m.theme.name != "matte-industrial" {
		t.Fatalf("BackgroundColorMsg overwrote theme: %q / %q", m.themeName, m.theme.name)
	}
	if m.isDark || m.theme.isDark {
		t.Fatalf("expected light polarity after white BackgroundColorMsg, got isDark=%v", m.isDark)
	}
}

func TestThemePickerFitsTerminal(t *testing.T) {
	for _, size := range [][2]int{{160, 45}, {80, 24}, {84, 46}, {40, 10}, {20, 5}, {3, 2}, {1, 1}} {
		m := fixtureModel(t, size[0], size[1])
		for _, k := range []string{"t", "j", "enter", "d"} {
			m = step(t, m, key(k))
			lines := strings.Split(m.View().Content, "\n")
			if len(lines) != size[1] {
				t.Fatalf("%dx%d after %q: %d lines, want %d", size[0], size[1], k, len(lines), size[1])
			}
			for i, l := range lines {
				if w := ansi.StringWidth(l); w > size[0] {
					t.Fatalf("%dx%d after %q: line %d is %d wide", size[0], size[1], k, i, w)
				}
			}
		}
	}
}

func TestThemePickerFullDescriptionsOnWideTerminals(t *testing.T) {
	for _, size := range [][2]int{{120, 40}, {175, 45}} {
		for _, activeTheme := range []string{DefaultTheme, "matte-industrial", "dracula"} {
			m := fixtureModel(t, size[0], size[1])
			m.applyTheme(activeTheme)
			m = step(t, m, key("t"))
			modal := ansi.Strip(m.renderThemesOverlay(m.themeModalRect()))
			if strings.Contains(modal, "…") {
				t.Fatalf("%dx%d (active=%s) truncated theme picker text:\n%s", size[0], size[1], activeTheme, modal)
			}
			for _, spec := range builtinThemes {
				if !strings.Contains(modal, spec.desc) {
					t.Errorf("%dx%d (active=%s) missing full description %q:\n%s", size[0], size[1], activeTheme, spec.desc, modal)
				}
			}
		}
	}

	// Narrow terminal shrinks gracefully without overflowing terminal width.
	m := fixtureModel(t, 60, 20)
	m = step(t, m, key("t"))
	r := m.themeModalRect()
	if r.w > 56 {
		t.Fatalf("60-col theme modal width = %d > 56", r.w)
	}
	for i, line := range strings.Split(m.View().Content, "\n") {
		if w := cellWidth(line, m.widthMethod); w > 60 {
			t.Errorf("60-col line %d width = %d > 60", i, w)
		}
	}
}

func relativeLuminance(c color.Color) float64 {
	r, g, b, _ := c.RGBA()
	lin := func(v uint32) float64 {
		s := float64(v) / 65535.0
		if s <= 0.03928 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(r) + 0.7152*lin(g) + 0.0722*lin(b)
}

func contrastRatio(fg, bg color.Color) float64 {
	l1 := relativeLuminance(fg)
	l2 := relativeLuminance(bg)
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05)
}

func hasSGRParam(s, param string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] != '\x1b' || i+1 >= len(s) || s[i+1] != '[' {
			continue
		}
		j := i + 2
		for j < len(s) && s[j] != 'm' && ((s[j] >= '0' && s[j] <= '9') || s[j] == ';') {
			j++
		}
		if j < len(s) && s[j] == 'm' {
			for _, tok := range strings.Split(s[i+2:j], ";") {
				if tok == param {
					return true
				}
			}
			i = j
		}
	}
	return false
}

func TestThemePaletteContrast(t *testing.T) {
	darkBg := lipgloss.Color("#16181D")
	lightBg := lipgloss.Color("#FFFFFF")
	seenStyles := make(map[string]bool)

	for _, spec := range builtinThemes {
		for _, isDark := range []bool{true, false} {
			bg := lightBg
			mode := "light"
			if isDark {
				bg = darkBg
				mode = "dark"
			}
			p := spec.palette(isDark)
			th := newThemeByName(spec.name, isDark)
			key := th.glamourStyle()
			if seenStyles[key] {
				t.Errorf("duplicate glamourStyle %q for %s/%s", key, spec.name, mode)
			}
			seenStyles[key] = true

			textCR := contrastRatio(p.text, bg)
			if textCR < 4.5 {
				t.Errorf("%s (%s): text %s contrast = %.2f < 4.50", spec.name, mode, colorHex(p.text), textCR)
			}
			dimCR := contrastRatio(p.dim, bg)
			if textCR <= dimCR {
				t.Errorf("%s (%s): text contrast (%.2f) should exceed dim contrast (%.2f)", spec.name, mode, textCR, dimCR)
			}
			tokens := []struct {
				name string
				c    color.Color
			}{
				{"dim", p.dim},
				{"accent", p.accent},
				{"added", p.added},
				{"modified", p.modified},
				{"removed", p.removed},
				{"renamed", p.renamed},
			}
			for _, tok := range tokens {
				if cr := contrastRatio(tok.c, bg); cr < 4.0 {
					t.Errorf("%s (%s): %s %s contrast = %.2f < 4.00", spec.name, mode, tok.name, colorHex(tok.c), cr)
				}
			}
		}
	}
}

func TestThemeChromeTypography(t *testing.T) {
	th := newThemeByName(DefaultTheme, true)
	if s := th.mutedItalic.Render("summary"); !hasSGRParam(s, "3") {
		t.Errorf("mutedItalic missing italic SGR (3): %q", s)
	}
	if s := th.diffHunkBar.Render("@@ -1,2 +1,2 @@"); !hasSGRParam(s, "3") {
		t.Errorf("diffHunkBar missing italic SGR (3): %q", s)
	}
	if s := th.errBold.Render("✗ 2"); !hasSGRParam(s, "1") {
		t.Errorf("errBold missing bold SGR (1): %q", s)
	}
	if s := th.tabActive.Render("proposal.md"); !hasSGRParam(s, "1") || !hasSGRParam(s, "4") {
		t.Errorf("tabActive missing bold (1) or underline (4) SGR: %q", s)
	}
	if s := th.title.Render("[1] Changes"); !hasSGRParam(s, "1") {
		t.Errorf("title missing bold SGR (1): %q", s)
	}

	m := fixtureModel(t, 120, 30)
	chHeader := m.changeHeader(spec.Change{Name: "demo", Summary: "Short summary"}, 80)
	if !hasSGRParam(chHeader[1], "3") {
		t.Errorf("changeHeader summary missing italic SGR: %q", chHeader[1])
	}
	spHeader := m.specHeader(spec.Spec{ID: "auth", Title: "Auth", Purpose: "Handles tokens"}, 80)
	if !hasSGRParam(spHeader[1], "3") {
		t.Errorf("specHeader purpose missing italic SGR: %q", spHeader[1])
	}
	diffOut, _ := renderGitLabDiff(diffx.Parse("--- a.md\n+++ a.md\n@@ -1,1 +1,1 @@\n-old\n+new\n"), "a.md", "HEAD", 60, th)
	var hunkLine string
	for _, l := range strings.Split(diffOut, "\n") {
		if strings.Contains(ansi.Strip(l), "@@") {
			hunkLine = l
			break
		}
	}
	if !hasSGRParam(hunkLine, "3") {
		t.Errorf("rendered diff hunk bar missing italic SGR: %q", hunkLine)
	}
	if badge := m.problemChip([]spec.Problem{{Level: spec.LevelError}}); !hasSGRParam(badge, "1") {
		t.Errorf("error problemChip missing bold SGR: %q", badge)
	}
	if cLabel := m.conflictLabel(2); !hasSGRParam(cLabel, "1") {
		t.Errorf("conflictLabel missing bold SGR: %q", cLabel)
	}
}

func TestDarkThemeFreshnessContrast(t *testing.T) {
	for _, spec := range builtinThemes {
		p := spec.palette(true)
		freshL := relativeLuminance(p.fresh)
		warmL := relativeLuminance(p.warm)
		if freshL <= warmL*2.0 || freshL-warmL < 0.20 {
			t.Errorf("dark theme %q has insufficient fresh vs warm dot luminance separation: fresh=%.3f warm=%.3f (ratio=%.2f)",
				spec.name, freshL, warmL, freshL/warmL)
		}
	}
}

func TestThemePickerFooterHintsResponsive(t *testing.T) {
	hintLine := func(modal string) string {
		lines := strings.Split(ansi.Strip(modal), "\n")
		if len(lines) < 2 {
			t.Fatalf("unexpected short modal:\n%s", ansi.Strip(modal))
		}
		return lines[len(lines)-2]
	}

	// 60x16: priority hints fit whole with no ellipsis.
	mNarrow := fixtureModel(t, 60, 16)
	mNarrow = step(t, mNarrow, key("t"))
	narrow := hintLine(mNarrow.renderThemesOverlay(mNarrow.themeModalRect()))
	if strings.Contains(narrow, "…") {
		t.Fatalf("60x16 theme picker footer truncated mid-token: %q", narrow)
	}
	for _, want := range []string{"enter apply", "1-8 pick", "j/k preview", "esc/t cancel"} {
		if !strings.Contains(narrow, want) {
			t.Errorf("60x16 theme picker footer %q missing %q", narrow, want)
		}
	}

	// 140x40: full wide hints render intact.
	mWide := fixtureModel(t, 140, 40)
	mWide = step(t, mWide, key("t"))
	wide := hintLine(mWide.renderThemesOverlay(mWide.themeModalRect()))
	if strings.Contains(wide, "…") {
		t.Fatalf("140x40 theme picker footer truncated: %q", wide)
	}
	for _, want := range []string{"j/k preview", "enter/click apply", "1-8 pick", "esc/t cancel"} {
		if !strings.Contains(wide, want) {
			t.Errorf("140x40 theme picker footer %q missing %q", wide, want)
		}
	}
}
