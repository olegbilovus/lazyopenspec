package ui

import (
	"image/color"
	"math"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestAllThemesValidInLightAndDark(t *testing.T) {
	names := ThemeNames()
	if len(names) != 7 {
		t.Fatalf("ThemeNames() = %v (len %d), want 7 themes", names, len(names))
	}
	want := []string{"default", "matte-industrial", "catppuccin-mocha", "tokyo-night", "gruvbox", "nord", "dracula"}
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
	if !strings.Contains(overlay, "Themes (7)") || !strings.Contains(overlay, "matte-industrial") || !strings.Contains(overlay, "■") {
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

	// Quick-jump via number key 6 -> nord.
	m = step(t, m, key("t"))
	m = step(t, m, key("6"))
	if m.showThemes || m.themeName != "nord" {
		t.Fatalf("after quick-jump 6: showThemes=%v themeName=%q", m.showThemes, m.themeName)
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
	for _, want := range []string{"enter apply", "1-7 pick", "j/k preview", "esc/t cancel"} {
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
	for _, want := range []string{"j/k preview", "enter/click apply", "1-7 pick", "esc/t cancel"} {
		if !strings.Contains(wide, want) {
			t.Errorf("140x40 theme picker footer %q missing %q", wide, want)
		}
	}
}
