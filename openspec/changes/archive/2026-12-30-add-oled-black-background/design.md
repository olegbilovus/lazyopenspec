# Design

## Context

See [proposal.md](proposal.md) for motivation and scope. Every frame of `lazyopenspec` is assembled into `m.height` lines of width `m.width` in `Model.render()` (`internal/ui/render.go`), while `internal/ui/theme_picker.go` handles the live-preview Theme Picker (`t`) and `main.go` parses CLI flags and environment variables into `ui.Options`.

## Goals / Non-Goals

**Goals:**
- Paint a uniform pure-black (`#000000`) background behind all default-background cells across every panel, header, footer, modal, Markdown document, and diff when OLED black mode is active, without modifying individual widget renderers or sending terminal-mutating OSC 11 escape sequences.
- Preserve every explicit surface background (`selBg`, `docSelBg`, diff add/del/word/hunk/header tints, H1 banners, and inline-code chips) intact on top of `#000000`.
- Force dark-palette polarity while OLED black mode is active and cleanly restore actual terminal light/dark polarity when turned off.
- Support `--oled-black` / `LAZYOPENSPEC_OLED` at launch and live `b` toggling (with preview, confirm, and cancel/revert) inside the `t` Theme Picker.

**Non-Goals:**
- Persisting preferences to a config file on disk.
- Allowing arbitrary custom hex background colors.
- Changing default terminal-background inheritance when OLED black mode is disabled.

## Decisions

### 1. Frame-level SGR-aware `#000000` background fill in `internal/ui/render.go`
Add `applyBlackBackground(line string, width int, wm ansi.Method) string` invoked per line at the end of `Model.render()` only when `m.oledBlack` is true:
- Emits `\x1b[48;2;0;0;0m` at the start of every line (`hasExplicitBg = false`).
- Decodes ANSI sequences with `wm.DecodeSequenceInString` and inspects every SGR (`\x1b[...m`) parameter list carefully:
  - Properly advances past multi-parameter color sequences (`38;5;N`, `38;2;R;G;B`, `48;5;N`, `48;2;R;G;B`, `58;5;N`, `58;2;R;G;B`, and colon-separated subparams) so RGB channel bytes like `0` or `49` inside `38;2;0;49;100` are never misread as SGR reset `0` or default-background `49`.
  - Tracks whether the SGR sequence resets attributes (`""` or `0`) or resets background (`49`) without subsequently setting an explicit background (`40`–`47`, `100`–`107`, `48;...`).
  - Whenever an SGR sequence leaves `hasExplicitBg == false` after a reset, immediately appends `\x1b[48;2;0;0;0m` so the pure-black backdrop resumes cleanly for all subsequent default-background text and spaces.
  - Whenever an SGR sequence sets an explicit background, sets `hasExplicitBg = true` and leaves the surface background untouched.
- After the line's visible cells, pads any remaining columns up to `width` with spaces on `\x1b[48;2;0;0;0m`, and terminates the line with `\x1b[0m` so trailing cells never bleed default terminal grey.

*Alternative considered:* Setting `tea.View.BackgroundColor` (OSC 11) or adding `.Background(color.Black)` to every Lip Gloss style and Glamour `Document` style. Rejected because OSC 11 support varies across terminals/multiplexers and can flash on exit, while per-style background injection leaves unstyled padding gaps between boxes, around modals, and after SGR resets.

### 2. Polarity decoupling (`isDark` vs `effectiveDark()`) & OLED surface adaptation
Store `oledBlack bool` and `prevOLEDBlack bool` on `Model` (and `OLEDBlack bool` on `ui.Options`):
- `m.isDark` continues to record the terminal's actual reported background polarity (updated by `tea.BackgroundColorMsg`).
- `m.effectiveDark()` returns `m.isDark || m.oledBlack`.
- `newThemeWithOLED(name string, isDark, oledBlack bool)` records `oledBlack` on `theme` (with `newThemeByName` delegating with `false` so non-OLED palettes remain untouched). When `oledBlack` is true and `name != "cyber"` (whose dark palette is already tuned for `#000000`), surface background tokens are scaled toward pure black while preserving each theme's hue (`selBg` and `diffHeaderBg` by `0.50`, `diffAddBg`/`diffDelBg`/`diffHunkBg` by `0.70`) so selections, Markdown H1/code surfaces, and diff blocks sit comfortably in the low-elevation band above `#000000`.
- `theme.glamourStyle()` appends `":oled"` when `oledBlack` is active so cached Glamour renderers re-render H1 banners and code surfaces with the deepened OLED tones automatically.
- `m.applyAppearance(themeName string, oledBlack bool)` updates `m.themeName`, `m.oledBlack`, and rebuilds `m.theme = newThemeWithOLED(norm, m.effectiveDark(), oledBlack)`, clearing `s.mainKey = ""` across all sessions whenever the theme, effective polarity, or OLED state changed.
- When OLED black mode is turned on in a light terminal, the dark palette activates automatically for high contrast against `#000000`; turning OLED black off restores `m.isDark` (light palette).

### 3. Theme Picker live `b` toggle & CLI flag / env resolution
- **CLI (`main.go`)**:
  - Add `--oled-black` boolean flag (`false` default).
  - Add `resolveOLEDBlack(flagSet bool, flagVal bool, envVal string) (bool, error)`: if `--oled-black` was explicitly visited on the CLI (`flag.Visit`), return `flagVal, nil`; otherwise if `strings.TrimSpace(envVal) != ""`, parse with `strconv.ParseBool` and return an error (exit status 2) on invalid values; otherwise `false, nil`.
- **Theme Picker (`internal/ui/theme_picker.go`)**:
  - `openThemesOverlay()` snapshots both `m.prevTheme` and `m.prevOLEDBlack`.
  - Pressing `b` toggles `m.applyAppearance(m.themeName, !m.oledBlack)` immediately for live preview (including while navigating themes with `j`/`k`/arrows/wheel).
  - Confirming (`enter`, `l`, `right`, `1`–`8`, click) keeps both the chosen theme and `m.oledBlack`; canceling (`esc`, `t`, outside click) restores both `m.prevTheme` and `m.prevOLEDBlack`.
  - Title shows `Themes (8) · OLED black` when `m.oledBlack` is active (shrinking to `Themes (8)` if needed), and footer hints include `b oled: on` / `b oled: off` in `full` and `priority` (while keeping `esc/t cancel` anchored and fitting whole hints at 60×16).
  - Update `?` Help (`render_help.go`) `t` description concisely to mention the OLED black toggle (`open color theme picker (live preview, b OLED black)`).

## Risks / Trade-offs

- **[Risk] SGR parser misinterprets RGB byte `0` or `49` inside `38;2;0;49;255`** → Mitigation: Parse semicolon-delimited SGR tokens sequentially, skipping the 2 or 4 parameter tokens following `38`/`48`/`58` (`5;N` or `2;R;G;B`) and handling colon-separated subparams, verified directly by unit tests with `38;2;0;49;255` foreground colors.
- **[Risk] Padding lines in `Model.render()` could exceed `m.width`** → Mitigation: Always measure display width with `cellWidth(line, wm)` after `truncateWidth` and pad strictly `max(width-w, 0)` spaces, verified across all terminal sizes in `TestThemePickerFitsTerminal`.
- **[Risk] Narrow 60×16 Theme Picker modal footer overflow** → Mitigation: Keep `b oled` hint concise (`b oled: off` / `b oled: on`) and pass through `fitModalHints` so hints never truncate mid-token.
- **[Risk] Subtle dark borders (`faint`) or dark surface tints (`selBg`, `diffHeaderBg`, `diffAddBg`, `diffDelBg`, `diffHunkBg`) blending into or clashing with pure `#000000`** → Mitigation: Visually inspect all 8 themes on true `#000000` in `ttyd` during verification and refine any dark palette surface/border/foreground tokens as needed while keeping `TestThemePaletteContrast` and `TestDarkThemeFreshnessContrast` green on both `#16181D` and `#000000`.
