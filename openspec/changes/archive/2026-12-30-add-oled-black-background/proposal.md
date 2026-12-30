# Proposal

## Why

All eight built-in themes currently inherit the terminal emulator's background color. Users on OLED displays or terminals with lighter grey/charcoal default backgrounds cannot get a true pitch-black (`#000000`) backdrop behind `cyber` or any of the other seven themes without changing their entire terminal profile. Because OLED pure-black mode is opt-in and applies across every theme, renaming `cyber-oled` to `cyber` keeps the theme name accurate whether OLED mode is on or off.

## What Changes

- Add an opt-in pure-black (`#000000`) OLED background mode that works across all eight built-in themes (`default`, `matte-industrial`, `catppuccin-mocha`, `tokyo-night`, `gruvbox`, `nord`, `dracula`, `cyber`), keeping terminal background inheritance as the default unless enabled, and rename the 8th theme from `cyber-oled` to `cyber`.
- Add CLI flag `--oled-black` (default `false`, falling back to `LAZYOPENSPEC_OLED` boolean environment variable, with explicit CLI flag taking precedence and invalid env values rejected with exit status 2).
- Add a live `b` toggle inside the `t` Theme Picker overlay to turn OLED pure-black background on/off with immediate live preview, confirming alongside the selected theme on `enter`/`1`–`8`/click and reverting both theme and OLED state on `esc`/`t`/outside click.
- Force dark-palette polarity while OLED pure-black mode is active (restoring actual terminal light/dark polarity when toggled off) so light-terminal users never get dark-on-black text, while preserving every explicit surface background (`selBg`, `docSelBg`, diff tints, H1 banners, inline-code chips, and modals).

## Capabilities

### New Capabilities
- *(none)*

### Modified Capabilities
- `cli-and-root-discovery`: Add optional `--oled-black` flag and `LAZYOPENSPEC_OLED` environment variable parsing and validation.
- `tui-navigation-and-layout`: Add opt-in pure-black (`#000000`) OLED background rendering across all eight built-in themes and a live `b` toggle inside the Theme Picker with preview, confirm, and cancel/revert semantics.

## Impact

- **Affected packages**: `main.go`, `main_test.go`, `internal/ui` (`model.go`, `render.go`, `theme_picker.go`, `theme_style.go`, `render_help.go`, `theme_test.go`), and documentation (`README.md`, `docs/fork-changes.md`).
- **Keyboard shortcuts**: Adds `b` scoped exclusively inside the `t` Theme Picker modal (no global shortcut conflicts).
- **CLI flags & environment variables**: Adds `--oled-black` boolean flag and `LAZYOPENSPEC_OLED` environment variable (`true`/`false`/`1`/`0`).
- **Cross-platform (macOS, Linux, Windows)**: Implemented via ANSI SGR truecolor background fill (`\x1b[48;2;0;0;0m`) on rendered viewport rows in `Model.render()` without sending terminal-mutating OSC 11 background escape sequences, ensuring clean behavior across macOS, Linux, Windows Terminal, tmux, SSH, and `ttyd`.
- **Out of scope**: Persisting theme/OLED settings to disk (preserving the stateless read-only viewer model), custom arbitrary background hex colors, or changing the default terminal-background inheritance when `--oled-black` is off.
