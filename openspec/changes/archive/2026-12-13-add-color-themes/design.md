# Design

## Context

`internal/ui/theme.go` centralizes all Lip Gloss v2 colors/styles and `glamour` markdown style selection for the UI, currently supporting only a single adaptive light/dark palette (`newTheme(isDark bool)`). `mainpane.go` caches rendered markdown and diffs keyed by `m.theme.isDark`. See `proposal.md` for motivation and scope.

## Goals / Non-Goals

**Goals:**
- Define a deterministic, ordered registry of 7 built-in themes (`default`, `matte-industrial`, `catppuccin-mocha`, `tokyo-night`, `gruvbox`, `nord`, `dracula`) with `ThemeNames()` and `IsValidTheme(name)` exported for CLI validation.
- Keep inherited terminal backgrounds (zero opaque full-screen background fill) so themes look clean across terminals with custom backgrounds or transparency.
- Provide an interactive `t` Theme Picker overlay matching the visual grammar of the `x` Session Switcher, with live preview on navigation and clean revert on `esc`/`t`.
- Invalidate main-pane markdown and diff caches whenever the active theme changes, and keep `tea.BackgroundColorMsg` updating `isDark` without clobbering the user's chosen theme name.

**Non-Goals:**
- Disk persistence (`~/.config/...`) — CLI `--theme` + `LAZYOPENSPEC_THEME` + runtime `t` keep the tool strictly read-only and `--read-only` container friendly.
- Custom JSON/YAML theme loading or runtime RGB color editing.

## Decisions

1. **Ordered theme registry in `internal/ui/theme.go`**
   - Define `ThemeSpec` (name, label, description, glamour dark/light style names, and palette builder `func(isDark bool) palette`) in a fixed slice `builtinThemes` (`default` at index 0, `matte-industrial` at index 1, followed by `catppuccin-mocha`, `tokyo-night`, `gruvbox`, `nord`, `dracula`).
   - `newThemeByName(name string, isDark bool) theme` builds all derived Lip Gloss styles from a single `palette` struct so every theme gets consistent borders, tabs, selection, `docSel`, and GitLab MR diff tints (`diffAddBg`/`diffAddWord`, `diffDelBg`/`diffDelWord`, `diffHunkBg`, `diffHeaderBg`).
   - Keep `newTheme(isDark bool)` calling `newThemeByName(DefaultTheme, isDark)` for backward compatibility with existing tests.
   - `matte-industrial` uses flat gunmetal/slate neutrals, warm industrial amber (`#E09F3E`) accent, oxidized sage green (`#7E9F7C`), muted rust red (`#C95D52`), brushed steel blue (`#7C98AB`), warm off-white text (`#D8D6D0`), and matte charcoal diff/selection surfaces (plus a coordinated matte concrete/slate light variant when `isDark == false`).

2. **Glamour markdown & diff cache invalidation**
   - `theme` stores `name string` and `mdStyle string` (`glamourStyle()` returns `t.mdStyle`, mapping `tokyo-night` → `"tokyo-night"`, `dracula` → `"dracula"`, and other themes to `"dark"`/`"light"` based on `isDark`).
   - Include `m.theme.name` in both `syncMain()` and `syncActivityMain()` `contentKey` strings in `internal/ui/mainpane.go`, and reset `m.mainKey = ""` whenever the theme changes so both markdown and GitLab MR diffs re-render immediately.
   - Store `isDark bool` on `Model` so `tea.BackgroundColorMsg` rebuilds `m.theme = newThemeByName(m.themeName, msg.IsDark())` without resetting `m.themeName`.

3. **Centered floating `t` Theme Picker with live preview**
   - Add `showThemes bool`, `themeCursor int`, `themeOffset int`, and `prevTheme string` on `Model` (plus `themeName string`, `isDark bool`).
   - Render the picker as a compact centered floating modal (`themeModalRect()`, up to 68 cols × `len(themes)+5` rows) composited over the live main UI using ANSI-aware `overlayAt` (`ansi.Cut`), so users see all panels, markdown, and diffs re-color live behind the modal as they step through themes.
   - Opening with `t` saves `prevTheme = m.themeName`, positions `themeCursor` on the active theme, and sets `showThemes = true` (closing `showHelp`/`showSessions` if needed).
   - Moving `j`/`k`/arrows/`g`/`G`/mouse wheel immediately calls `m.applyTheme(builtinThemes[m.themeCursor].name)` so the entire live UI updates behind the modal.
   - `enter`/`l`/`right`, `1`–`9`, or left-clicking a row confirms the theme and closes the modal; `esc`, `t`, or clicking outside the modal reverts `m.applyTheme(m.prevTheme)` and closes.

4. **CLI flag and env precedence in `main.go`**
   - Resolve `themeName` via `--theme` flag (explicitly set) → `LAZYOPENSPEC_THEME` env var → `"default"` (case-insensitive, trimmed).
   - Validate via `ui.IsValidTheme(themeName)`; on failure, print valid theme names to stderr and exit with code 2 (matching `--portrait` validation).

5. **Demo tape integration**
   - Update `demo/demo.tape` to open the `t` Theme Picker, step onto `matte-industrial` (showing the swatches and live preview), confirm it, and show the refreshed look in `docs/media/demo.gif`.

## Risks / Trade-offs

- **Glamour style variety:** `glamour` ships a fixed set of built-in styles (`dark`, `light`, `dracula`, `tokyo-night`); `matte-industrial`, `catppuccin-mocha`, `gruvbox`, and `nord` use `"dark"`/`"light"` for markdown prose while all chrome, headers, tabs, selections, and diffs use the exact theme palette. → Keeps zero custom glamour JSON maintenance and fast renderer caching.
- **Small terminal dimensions:** Theme Picker rows include swatches and descriptions. → Truncate descriptions/swatches cleanly via `painter` and `box()` and verify across `{160,45}..{1,1}` in `TestViewFitsTerminal` and `theme_test.go`.
