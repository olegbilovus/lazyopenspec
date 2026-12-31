# tui-theming Specification

## Purpose
Defines built-in color themes, the live-preview Theme Picker, contrast and typographic hierarchy, opt-in pure-black OLED mode, and palette-derived Markdown styling.

## Requirements

### Requirement: Built-in color themes and live-preview Theme Picker
The viewer SHALL provide eight built-in themes (`default`, `matte-industrial`, `catppuccin-mocha`, `tokyo-night`, `gruvbox`, `nord`, `dracula`, `cyber`) inheriting the terminal background with clear contrast between `<15s` and `<2m` freshness dots. Pressing `t` SHALL open a centered Theme Picker with swatches and `*` marker, live-previewing on `j`/`k`/arrows/wheel, confirming via `enter`/`1`–`8`/click, reverting on `esc`/`t`/outside click, and fitting whole footer hints at narrow widths.

#### Scenario: Live preview and confirmation in the Theme Picker
- **WHEN** the user presses `t`, moves to `matte-industrial` with `j`, and presses `enter` (or clicks it)
- **THEN** the viewer previews `matte-industrial` as the cursor moves onto it
- **AND** confirming closes the overlay and keeps `matte-industrial` active, re-rendering markdown and diffs with the new palette

#### Scenario: Canceling the Theme Picker reverts to the prior theme
- **WHEN** the viewer is using `default`, the user presses `t`, moves down to preview `matte-industrial`, and presses `esc` or `t`
- **THEN** the overlay closes and the active theme reverts to `default`

#### Scenario: Quick-jumping to a theme by number
- **WHEN** the Theme Picker is open and the user presses `2` (or `8`)
- **THEN** the viewer applies the corresponding theme (`matte-industrial` or `cyber`) and closes the overlay

#### Scenario: Distinguishable freshness dot contrast in dark themes
- **WHEN** the viewer renders in dark mode using any built-in theme (including `default`, `gruvbox`, `dracula`, and `cyber`)
- **THEN** the `<15s` freshness dot color is noticeably brighter than the `<2m` dot color so recently edited items stand out clearly in lists and the Help legend

#### Scenario: Whole footer hints in narrow Theme Picker
- **WHEN** the user opens the Theme Picker with `t` in a 60×16 terminal
- **THEN** the modal footer fits whole hints without truncating `esc/t cancel` mid-token

### Requirement: Theme contrast and typographic hierarchy
All eight built-in themes in both dark and light modes SHALL maintain readable foreground contrast for primary text, muted metadata, accents, and semantic statuses (`added`, `modified`, `removed`, `renamed`) while keeping `<15s` and `<2m` freshness dots clearly distinguishable. TUI chrome SHALL use bold for active headers, panel titles, selected rows, and high-severity indicators, italic for summaries, purposes, empty-state notices, and diff hunk headers, and bold underline for active tabs.

#### Scenario: Readable contrast across all eight themes in light and dark modes
- **WHEN** any built-in theme is instantiated in dark or light mode
- **THEN** primary text achieves at least 4.5:1 contrast and muted, accent, and semantic status foregrounds achieve at least 4.0:1 contrast against reference dark and light terminal backgrounds
- **AND** dark-mode `<15s` freshness dots remain noticeably brighter than `<2m` dots

#### Scenario: Typographic hierarchy distinguishes chrome structure from secondary prose
- **WHEN** a user views a change or spec in the main pane or inspects a diff
- **THEN** panel titles, active headers, and active tabs render with bold emphasis (with underline on active tabs)
- **AND** proposal summaries, spec purposes, empty-state/clean-diff placeholders, and `@@` diff hunk headers render in italic

### Requirement: Opt-in pure-black OLED background mode
When OLED pure-black background mode is enabled via `--oled-black`, `LAZYOPENSPEC_OLED`, or pressing `b` inside the Theme Picker, the viewer SHALL paint a pure black (`#000000`) canvas behind every cell that otherwise uses the default terminal background across all eight themes while preserving explicit surface backgrounds (selection, diffs, banners, inline code). OLED mode SHALL force dark-palette polarity and restore terminal polarity when disabled.

#### Scenario: Toggling OLED black inside the Theme Picker live-previews and confirms
- **WHEN** the user opens the Theme Picker (`t`), presses `b` to toggle OLED pure-black mode on, optionally moves to another theme (`j`/`k`), and presses `enter` (or `1`–`8` or clicks a row)
- **THEN** the rendered frame immediately previews with a pure `#000000` background across header, panels, main pane, and footer while keeping explicit selection, diff, and code-chip backgrounds intact
- **AND** confirming keeps both the chosen theme and OLED pure-black mode active

#### Scenario: Canceling the Theme Picker reverts OLED black preview
- **WHEN** OLED pure-black mode was off, the user opens the Theme Picker (`t`), presses `b` to preview it, and cancels with `esc`, `t`, or an outside click
- **THEN** the Theme Picker closes and OLED pure-black mode reverts to off (inheriting the terminal background)

#### Scenario: Enabling OLED black on a light terminal forces dark-palette colors
- **WHEN** the terminal reports a light background and the user enables OLED pure-black mode
- **THEN** the viewer renders using the active theme's dark palette on the `#000000` backdrop so text remains high-contrast
- **AND** disabling OLED pure-black mode restores the active theme's light palette

#### Scenario: Theme Picker displays OLED status and fits narrow terminals
- **WHEN** the user opens the Theme Picker in either a wide terminal or a 60×16 terminal
- **THEN** the Theme Picker advertises the `b` OLED pure-black toggle and indicates when OLED black is active without overflowing or truncating footer hints mid-token

### Requirement: Palette-derived Markdown styling
For every built-in color theme in both light and dark terminal modes, the viewer SHALL derive Markdown heading, link, blockquote, horizontal rule, inline code, and syntax-highlighted code block colors and typography (bold `H1`–`H3`, bold italic `H4`, italic blockquotes and code comments, bold code keywords/functions/errors, underlined links) from that theme's active palette rather than stock presets. Switching themes or polarity SHALL re-render Markdown immediately.

#### Scenario: Switching themes updates rendered Markdown colors
- **WHEN** the user switches from `default` to `matte-industrial` or `gruvbox` in dark mode while viewing a Markdown artifact
- **THEN** the rendered headings, links, inline code, and code blocks use colors derived from the active theme's palette rather than identical stock dark-preset ANSI colors

#### Scenario: Light and dark polarity produce distinct palette-derived Markdown styles
- **WHEN** the terminal background polarity changes between dark and light for any of the eight built-in themes
- **THEN** the viewer re-renders Markdown using that theme's light or dark palette colors

#### Scenario: Markdown typography distinguishes hierarchy and code elements
- **WHEN** a Markdown document containing `H1`–`H4` headings, blockquotes, links, emphasis, and a fenced code block with comments and keywords is rendered
- **THEN** `H1`–`H3` render bold, `H4` (`#### Scenario:`) renders bold italic, blockquotes and code comments render italic, keywords render bold, and links render underlined

#### Scenario: Theme Picker live preview updates Markdown styling
- **WHEN** the user opens the Theme Picker (`t`) and moves across themes while a Markdown artifact is open behind the modal
- **THEN** the visible Markdown preview updates live with each theme's palette-derived styling and reverts cleanly if canceled with `Esc`
