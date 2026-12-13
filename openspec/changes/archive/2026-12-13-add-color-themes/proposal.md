# Proposal

## Why

`lazyopenspec` currently ships a single hardcoded emerald/mint palette with no way for users to choose a visual style that matches their terminal aesthetic or low-glare preferences (such as a matte industrial theme). Supporting curated built-in color themes selectable via CLI flag, environment variable, and an interactive in-app theme picker improves comfort and visual cohesion across macOS, Linux, and Windows terminals without sacrificing the read-only design.

## What Changes

- Add 7 curated built-in themes with inherited terminal background and coordinated accents, borders, selection highlights, GitLab MR diff tints, and `glamour` markdown styles:
  - `default` (existing adaptive emerald/mint theme, remains the default)
  - `matte-industrial` (matte gunmetal/slate neutrals, warm industrial amber accent, oxidized sage green, muted rust red, brushed steel blue)
  - `catppuccin-mocha`
  - `tokyo-night`
  - `gruvbox`
  - `nord`
  - `dracula`
- Add CLI flag `--theme <name>` (default `default`) and `LAZYOPENSPEC_THEME` environment variable fallback (`--theme` takes precedence), validating theme names and exiting with status code 2 on unknown names.
- Add keybinding `t` to open an interactive **Theme Picker** overlay showing each theme with inline color swatches (`■ ■ ■ ■`) and an active `*` marker, supporting live preview on `j`/`k`/arrows/mouse wheel, confirmation via `enter`, `1`–`9`, or left-click, and cancel/revert via `esc` or `t`.
- Update `?` help overlay, `README.md`, `docs/fork-changes.md`, and `demo/demo.tape` (re-recording `docs/media/demo.gif` to showcase the `t` Theme Picker and `matte-industrial`).
- **Out of scope:** Persisting theme preferences to disk (keeps the app strictly read-only and `--read-only` container friendly), painting opaque full-screen background colors, or loading custom user theme files.

## Capabilities

### New Capabilities
<!-- None — extends existing CLI and TUI capabilities -->

### Modified Capabilities
- `cli-and-root-discovery`: Extend CLI flag parsing with `--theme` and `LAZYOPENSPEC_THEME` fallback plus theme name validation.
- `tui-navigation-and-layout`: Add built-in color theme palettes, live-preview `t` Theme Picker overlay, and theme-aware markdown/diff cache invalidation.

## Impact

- **CLI (`main.go`, `main_test.go`):** New `--theme` flag, `LAZYOPENSPEC_THEME` resolution, and validation error handling (exit code 2).
- **UI (`internal/ui/theme.go`, `internal/ui/model.go`, `internal/ui/mainpane.go`, `internal/ui/render.go`, `internal/ui/theme_test.go`):** Theme registry, `Options.Theme`, `t` Theme Picker overlay, cache key update with theme name, and `?` help entry.
- **Cross-platform:** Pure Go + Lip Gloss v2 + Glamour v2; identical behavior on macOS, Linux, Windows, and `--read-only` Docker/Podman containers; zero new dependencies.
- **Docs & Demo (`README.md`, `docs/fork-changes.md`, `demo/demo.tape`, `docs/media/demo.gif`, `docs/media/demo.png`):** Updated docs and refreshed demo GIF showcasing theme switching into `matte-industrial`.
