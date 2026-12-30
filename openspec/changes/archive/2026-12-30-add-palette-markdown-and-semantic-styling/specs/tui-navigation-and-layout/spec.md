# Spec Delta

## MODIFIED Requirements

### Requirement: Built-in color themes and live-preview Theme Picker
The viewer SHALL provide eight built-in themes (`default`, `matte-industrial`, `catppuccin-mocha`, `tokyo-night`, `gruvbox`, `nord`, `dracula`, `cyber-oled`) inheriting the terminal background with clear contrast between `<15s` and `<2m` freshness dots. Pressing `t` SHALL open a centered Theme Picker with swatches and `*` marker, live-previewing on `j`/`k`/arrows/wheel, confirming via `enter`/`1`–`8`/click, reverting on `esc`/`t`/outside click, and fitting whole footer hints at narrow widths.

#### Scenario: Live preview and confirmation in the Theme Picker
- **WHEN** the user presses `t`, moves to `matte-industrial` with `j`, and presses `enter` (or clicks it)
- **THEN** the viewer previews `matte-industrial` as the cursor moves onto it
- **AND** confirming closes the overlay and keeps `matte-industrial` active, re-rendering markdown and diffs with the new palette

#### Scenario: Canceling the Theme Picker reverts to the prior theme
- **WHEN** the viewer is using `default`, the user presses `t`, moves down to preview `matte-industrial`, and presses `esc` or `t`
- **THEN** the overlay closes and the active theme reverts to `default`

#### Scenario: Quick-jumping to a theme by number
- **WHEN** the Theme Picker is open and the user presses `2` (or `8`)
- **THEN** the viewer applies the corresponding theme (`matte-industrial` or `cyber-oled`) and closes the overlay

#### Scenario: Distinguishable freshness dot contrast in dark themes
- **WHEN** the viewer renders in dark mode using any built-in theme (including `default`, `gruvbox`, `dracula`, and `cyber-oled`)
- **THEN** the `<15s` freshness dot color is noticeably brighter than the `<2m` dot color so recently edited items stand out clearly in lists and the Help legend

#### Scenario: Whole footer hints in narrow Theme Picker
- **WHEN** the user opens the Theme Picker with `t` in a 60×16 terminal
- **THEN** the modal footer fits whole hints without truncating `esc/t cancel` mid-token

## ADDED Requirements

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
