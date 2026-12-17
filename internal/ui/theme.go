package ui

import (
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
)

// DefaultTheme is the name of the built-in adaptive emerald/mint theme.
const DefaultTheme = "default"

type themePalette struct {
	accent, dim, faint, text          color.Color
	added, modified, removed, renamed color.Color
	fresh, warm, selBg                color.Color
	docSelBg, docSelFg                color.Color
	diffAddBg, diffAddWord            color.Color
	diffDelBg, diffDelWord            color.Color
	diffHunkBg, diffHeaderBg          color.Color
}

type themeSpec struct {
	name         string
	label        string
	desc         string
	glamourDark  string
	glamourLight string
	palette      func(isDark bool) themePalette
}

var builtinThemes = []themeSpec{
	{
		name:         DefaultTheme,
		label:        "Default",
		desc:         "Adaptive emerald & mint",
		glamourDark:  "dark",
		glamourLight: "light",
		palette: func(isDark bool) themePalette {
			ld := lipgloss.LightDark(isDark)
			return themePalette{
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
				docSelBg:     ld(lipgloss.Color("#B8E6D8"), lipgloss.Color("#2A5B50")),
				docSelFg:     ld(lipgloss.Color("#000000"), lipgloss.Color("#FFFFFF")),
				diffAddBg:    ld(lipgloss.Color("#E6F6EC"), lipgloss.Color("#163222")),
				diffAddWord:  ld(lipgloss.Color("#B6E7C8"), lipgloss.Color("#245A3B")),
				diffDelBg:    ld(lipgloss.Color("#FCE8EC"), lipgloss.Color("#3B1820")),
				diffDelWord:  ld(lipgloss.Color("#F5B8C4"), lipgloss.Color("#6B2736")),
				diffHunkBg:   ld(lipgloss.Color("#EAF1FA"), lipgloss.Color("#1B2838")),
				diffHeaderBg: ld(lipgloss.Color("#EFEFEF"), lipgloss.Color("#22272E")),
			}
		},
	},
	{
		name:         "matte-industrial",
		label:        "Matte Industrial",
		desc:         "Flat gunmetal, warm amber & oxidized sage",
		glamourDark:  "dark",
		glamourLight: "light",
		palette: func(isDark bool) themePalette {
			ld := lipgloss.LightDark(isDark)
			return themePalette{
				accent:       ld(lipgloss.Color("#A85D0A"), lipgloss.Color("#E09F3E")),
				dim:          ld(lipgloss.Color("#686E76"), lipgloss.Color("#7A8088")),
				faint:        ld(lipgloss.Color("#B5B9BF"), lipgloss.Color("#3E434A")),
				text:         ld(lipgloss.Color("#22252A"), lipgloss.Color("#D8D6D0")),
				added:        ld(lipgloss.Color("#3D6B43"), lipgloss.Color("#7FA67C")),
				modified:     ld(lipgloss.Color("#9A6300"), lipgloss.Color("#D9A441")),
				removed:      ld(lipgloss.Color("#A6382E"), lipgloss.Color("#C95D52")),
				renamed:      ld(lipgloss.Color("#3B627A"), lipgloss.Color("#7C9CB0")),
				fresh:        ld(lipgloss.Color("#C46E0B"), lipgloss.Color("#E8AA42")),
				warm:         ld(lipgloss.Color("#8F6A3B"), lipgloss.Color("#9E7638")),
				selBg:        ld(lipgloss.Color("#E3E1DB"), lipgloss.Color("#2A2E33")),
				docSelBg:     ld(lipgloss.Color("#E8D4B0"), lipgloss.Color("#4A3B22")),
				docSelFg:     ld(lipgloss.Color("#1A1A1A"), lipgloss.Color("#F2EFE9")),
				diffAddBg:    ld(lipgloss.Color("#E6EFE7"), lipgloss.Color("#1D2920")),
				diffAddWord:  ld(lipgloss.Color("#C2DBC5"), lipgloss.Color("#2E4A35")),
				diffDelBg:    ld(lipgloss.Color("#F5E6E4"), lipgloss.Color("#301E1D")),
				diffDelWord:  ld(lipgloss.Color("#E6BEB9"), lipgloss.Color("#542B29")),
				diffHunkBg:   ld(lipgloss.Color("#E4EBF0"), lipgloss.Color("#222A32")),
				diffHeaderBg: ld(lipgloss.Color("#E8E7E3"), lipgloss.Color("#25282D")),
			}
		},
	},
	{
		name:         "catppuccin-mocha",
		label:        "Catppuccin Mocha",
		desc:         "Soft mauve, sapphire & mint pastels",
		glamourDark:  "dark",
		glamourLight: "light",
		palette: func(isDark bool) themePalette {
			ld := lipgloss.LightDark(isDark)
			return themePalette{
				accent:       ld(lipgloss.Color("#8839EF"), lipgloss.Color("#CBA6F7")),
				dim:          ld(lipgloss.Color("#6C6F85"), lipgloss.Color("#7F849C")),
				faint:        ld(lipgloss.Color("#BCC0CC"), lipgloss.Color("#45475A")),
				text:         ld(lipgloss.Color("#4C4F69"), lipgloss.Color("#CDD6F4")),
				added:        ld(lipgloss.Color("#40A02B"), lipgloss.Color("#A6E3A1")),
				modified:     ld(lipgloss.Color("#DF8E1D"), lipgloss.Color("#F9E2AF")),
				removed:      ld(lipgloss.Color("#D20F39"), lipgloss.Color("#F38BA8")),
				renamed:      ld(lipgloss.Color("#1E66F5"), lipgloss.Color("#89B4FA")),
				fresh:        ld(lipgloss.Color("#179299"), lipgloss.Color("#94E2D5")),
				warm:         ld(lipgloss.Color("#5C9E9A"), lipgloss.Color("#588B8B")),
				selBg:        ld(lipgloss.Color("#E6E9EF"), lipgloss.Color("#313244")),
				docSelBg:     ld(lipgloss.Color("#DEC9F8"), lipgloss.Color("#4A3A6A")),
				docSelFg:     ld(lipgloss.Color("#1E1E2E"), lipgloss.Color("#CDD6F4")),
				diffAddBg:    ld(lipgloss.Color("#E6F4E5"), lipgloss.Color("#1E3329")),
				diffAddWord:  ld(lipgloss.Color("#BFE5BC"), lipgloss.Color("#2E5742")),
				diffDelBg:    ld(lipgloss.Color("#FBE4EA"), lipgloss.Color("#3B202C")),
				diffDelWord:  ld(lipgloss.Color("#F3B8C8"), lipgloss.Color("#683047")),
				diffHunkBg:   ld(lipgloss.Color("#E5EEFC"), lipgloss.Color("#222B45")),
				diffHeaderBg: ld(lipgloss.Color("#EFF1F5"), lipgloss.Color("#262738")),
			}
		},
	},
	{
		name:         "tokyo-night",
		label:        "Tokyo Night",
		desc:         "Deep indigo blue, cyan & rose",
		glamourDark:  "tokyo-night",
		glamourLight: "light",
		palette: func(isDark bool) themePalette {
			ld := lipgloss.LightDark(isDark)
			return themePalette{
				accent:       ld(lipgloss.Color("#34548A"), lipgloss.Color("#7AA2F7")),
				dim:          ld(lipgloss.Color("#6C6E75"), lipgloss.Color("#787C99")),
				faint:        ld(lipgloss.Color("#B4B5B9"), lipgloss.Color("#3B4261")),
				text:         ld(lipgloss.Color("#343B58"), lipgloss.Color("#C0CAF5")),
				added:        ld(lipgloss.Color("#485E30"), lipgloss.Color("#9ECE6A")),
				modified:     ld(lipgloss.Color("#8F5E15"), lipgloss.Color("#E0AF68")),
				removed:      ld(lipgloss.Color("#8C4351"), lipgloss.Color("#F7768E")),
				renamed:      ld(lipgloss.Color("#0F4B6E"), lipgloss.Color("#7DCFFF")),
				fresh:        ld(lipgloss.Color("#166775"), lipgloss.Color("#73DACA")),
				warm:         ld(lipgloss.Color("#568B8E"), lipgloss.Color("#41727A")),
				selBg:        ld(lipgloss.Color("#DCE0EC"), lipgloss.Color("#283457")),
				docSelBg:     ld(lipgloss.Color("#C4D4F7"), lipgloss.Color("#364A82")),
				docSelFg:     ld(lipgloss.Color("#1A1B26"), lipgloss.Color("#E0E8FF")),
				diffAddBg:    ld(lipgloss.Color("#E7F0DF"), lipgloss.Color("#1F2F23")),
				diffAddWord:  ld(lipgloss.Color("#C5DCAC"), lipgloss.Color("#33543A")),
				diffDelBg:    ld(lipgloss.Color("#F6E4E8"), lipgloss.Color("#3A202B")),
				diffDelWord:  ld(lipgloss.Color("#E8B8C3"), lipgloss.Color("#693145")),
				diffHunkBg:   ld(lipgloss.Color("#E2ECF7"), lipgloss.Color("#1E2A45")),
				diffHeaderBg: ld(lipgloss.Color("#E8EAEF"), lipgloss.Color("#21263B")),
			}
		},
	},
	{
		name:         "gruvbox",
		label:        "Gruvbox",
		desc:         "Retro warm orange, olive & aqua",
		glamourDark:  "dark",
		glamourLight: "light",
		palette: func(isDark bool) themePalette {
			ld := lipgloss.LightDark(isDark)
			return themePalette{
				accent:       ld(lipgloss.Color("#AF3A03"), lipgloss.Color("#FE8019")),
				dim:          ld(lipgloss.Color("#7C6F64"), lipgloss.Color("#928374")),
				faint:        ld(lipgloss.Color("#BDAE93"), lipgloss.Color("#504945")),
				text:         ld(lipgloss.Color("#3C3836"), lipgloss.Color("#EBDBB2")),
				added:        ld(lipgloss.Color("#79740E"), lipgloss.Color("#B8BB26")),
				modified:     ld(lipgloss.Color("#B57614"), lipgloss.Color("#FABD2F")),
				removed:      ld(lipgloss.Color("#9D0006"), lipgloss.Color("#FB4934")),
				renamed:      ld(lipgloss.Color("#076678"), lipgloss.Color("#83A598")),
				fresh:        ld(lipgloss.Color("#427B58"), lipgloss.Color("#8EC07C")),
				warm:         ld(lipgloss.Color("#799974"), lipgloss.Color("#689D6A")),
				selBg:        ld(lipgloss.Color("#EBDBB2"), lipgloss.Color("#3C3836")),
				docSelBg:     ld(lipgloss.Color("#EBD0A4"), lipgloss.Color("#5C4326")),
				docSelFg:     ld(lipgloss.Color("#282828"), lipgloss.Color("#FBF1C7")),
				diffAddBg:    ld(lipgloss.Color("#ECEFD8"), lipgloss.Color("#282F1B")),
				diffAddWord:  ld(lipgloss.Color("#D4DB9E"), lipgloss.Color("#445227")),
				diffDelBg:    ld(lipgloss.Color("#F7E2DE"), lipgloss.Color("#3D211E")),
				diffDelWord:  ld(lipgloss.Color("#EAB7AE"), lipgloss.Color("#6C2F29")),
				diffHunkBg:   ld(lipgloss.Color("#E4ECEA"), lipgloss.Color("#232F30")),
				diffHeaderBg: ld(lipgloss.Color("#F2E5BC"), lipgloss.Color("#32302F")),
			}
		},
	},
	{
		name:         "nord",
		label:        "Nord",
		desc:         "Arctic frost cyan, polar slate & aurora",
		glamourDark:  "dark",
		glamourLight: "light",
		palette: func(isDark bool) themePalette {
			ld := lipgloss.LightDark(isDark)
			return themePalette{
				accent:       ld(lipgloss.Color("#2E6F88"), lipgloss.Color("#88C0D0")),
				dim:          ld(lipgloss.Color("#677286"), lipgloss.Color("#7B88A1")),
				faint:        ld(lipgloss.Color("#B8C1D1"), lipgloss.Color("#4C566A")),
				text:         ld(lipgloss.Color("#2E3440"), lipgloss.Color("#ECEFF4")),
				added:        ld(lipgloss.Color("#4F7A4A"), lipgloss.Color("#A3BE8C")),
				modified:     ld(lipgloss.Color("#A37B2C"), lipgloss.Color("#EBCB8B")),
				removed:      ld(lipgloss.Color("#A43F49"), lipgloss.Color("#BF616A")),
				renamed:      ld(lipgloss.Color("#3E6288"), lipgloss.Color("#81A1C1")),
				fresh:        ld(lipgloss.Color("#3C8D82"), lipgloss.Color("#8FBCBB")),
				warm:         ld(lipgloss.Color("#6D9B99"), lipgloss.Color("#5E81AC")),
				selBg:        ld(lipgloss.Color("#E0E5EE"), lipgloss.Color("#3B4252")),
				docSelBg:     ld(lipgloss.Color("#C5DCE5"), lipgloss.Color("#365363")),
				docSelFg:     ld(lipgloss.Color("#2E3440"), lipgloss.Color("#ECEFF4")),
				diffAddBg:    ld(lipgloss.Color("#E6EFE4"), lipgloss.Color("#24332C")),
				diffAddWord:  ld(lipgloss.Color("#C3DABF"), lipgloss.Color("#3A5545")),
				diffDelBg:    ld(lipgloss.Color("#F4E4E6"), lipgloss.Color("#39242A")),
				diffDelWord:  ld(lipgloss.Color("#E2BBC0"), lipgloss.Color("#61353E")),
				diffHunkBg:   ld(lipgloss.Color("#E4ECF4"), lipgloss.Color("#273244")),
				diffHeaderBg: ld(lipgloss.Color("#E8ECF2"), lipgloss.Color("#2E3440")),
			}
		},
	},
	{
		name:         "dracula",
		label:        "Dracula",
		desc:         "High-contrast purple, cyan & vibrant green",
		glamourDark:  "dracula",
		glamourLight: "light",
		palette: func(isDark bool) themePalette {
			ld := lipgloss.LightDark(isDark)
			return themePalette{
				accent:       ld(lipgloss.Color("#7C4DFF"), lipgloss.Color("#BD93F9")),
				dim:          ld(lipgloss.Color("#6B7290"), lipgloss.Color("#6272A4")),
				faint:        ld(lipgloss.Color("#B9BECD"), lipgloss.Color("#44475A")),
				text:         ld(lipgloss.Color("#282A36"), lipgloss.Color("#F8F8F2")),
				added:        ld(lipgloss.Color("#1E8E4A"), lipgloss.Color("#50FA7B")),
				modified:     ld(lipgloss.Color("#A67C00"), lipgloss.Color("#F1FA8C")),
				removed:      ld(lipgloss.Color("#C92A2A"), lipgloss.Color("#FF5555")),
				renamed:      ld(lipgloss.Color("#0B7285"), lipgloss.Color("#8BE9FD")),
				fresh:        ld(lipgloss.Color("#129947"), lipgloss.Color("#50FA7B")),
				warm:         ld(lipgloss.Color("#5AA87A"), lipgloss.Color("#3D9E5C")),
				selBg:        ld(lipgloss.Color("#E6E4F0"), lipgloss.Color("#44475A")),
				docSelBg:     ld(lipgloss.Color("#D6C6FB"), lipgloss.Color("#523F7A")),
				docSelFg:     ld(lipgloss.Color("#1F2029"), lipgloss.Color("#FFFFFF")),
				diffAddBg:    ld(lipgloss.Color("#E3F7EA"), lipgloss.Color("#193426")),
				diffAddWord:  ld(lipgloss.Color("#B4ECC6"), lipgloss.Color("#285C3F")),
				diffDelBg:    ld(lipgloss.Color("#FDE6E6"), lipgloss.Color("#3E1C24")),
				diffDelWord:  ld(lipgloss.Color("#F7B9B9"), lipgloss.Color("#6E2B38")),
				diffHunkBg:   ld(lipgloss.Color("#E3F3F7"), lipgloss.Color("#213244")),
				diffHeaderBg: ld(lipgloss.Color("#EFEFF5"), lipgloss.Color("#313444")),
			}
		},
	},
}

// ThemeNames returns the ordered list of supported built-in theme names.
func ThemeNames() []string {
	names := make([]string, len(builtinThemes))
	for i, spec := range builtinThemes {
		names[i] = spec.name
	}
	return names
}

// NormalizeTheme normalizes a user-supplied theme name and reports whether it
// matches a built-in theme. Empty input normalizes to DefaultTheme.
func NormalizeTheme(raw string) (string, bool) {
	name := strings.ToLower(strings.TrimSpace(raw))
	if name == "" {
		return DefaultTheme, true
	}
	for _, spec := range builtinThemes {
		if spec.name == name {
			return spec.name, true
		}
	}
	return "", false
}

// IsValidTheme reports whether name is a supported built-in theme.
func IsValidTheme(name string) bool {
	if strings.TrimSpace(name) == "" {
		return false
	}
	_, ok := NormalizeTheme(name)
	return ok
}

func themeIndexByName(name string) int {
	norm, ok := NormalizeTheme(name)
	if !ok {
		return 0
	}
	for i, spec := range builtinThemes {
		if spec.name == norm {
			return i
		}
	}
	return 0
}
