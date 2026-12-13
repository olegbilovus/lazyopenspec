## ADDED Requirements

### Requirement: Built-in color themes and live-preview Theme Picker
The viewer SHALL provide seven built-in color themes (`default`, `matte-industrial`, `catppuccin-mocha`, `tokyo-night`, `gruvbox`, `nord`, `dracula`) inheriting the terminal background across panels, selections, GitLab MR diffs, and markdown. Pressing `t` SHALL open a centered floating Theme Picker over the live UI with color swatches and `*` active marker, live-previewing on `j`/`k`/arrows/wheel, confirming via `enter`/`1`–`7`/click, and reverting on `esc`/`t` or outside click.

#### Scenario: Live preview and confirmation in the Theme Picker
- **WHEN** the user presses `t`, moves to `matte-industrial` with `j`, and presses `enter` (or clicks it)
- **THEN** the viewer previews `matte-industrial` as the cursor moves onto it
- **AND** confirming closes the overlay and keeps `matte-industrial` active, re-rendering markdown and diffs with the new palette

#### Scenario: Canceling the Theme Picker reverts to the prior theme
- **WHEN** the viewer is using `default`, the user presses `t`, moves down to preview `matte-industrial`, and presses `esc` or `t`
- **THEN** the overlay closes and the active theme reverts to `default`

#### Scenario: Quick-jumping to a theme by number
- **WHEN** the Theme Picker is open and the user presses `2`
- **THEN** the viewer applies the second theme (`matte-industrial`) and closes the overlay

## MODIFIED Requirements

### Requirement: Manual reload, external editor, help overlay, and mouse controls
The viewer SHALL support forcing a snapshot and git reload via `r`, opening the active file tab in `$VISUAL`/`$EDITOR`/`vi` via `e` when present in `PATH`, toggling the Session Switcher via `x` (or clicking the header pill), toggling the Theme Picker via `t`, toggling the `?` help overlay (dismissed by any key), left-clicking panels/rows/tabs/chips, drag-selecting text, and wheel scrolling or tab cycling.

#### Scenario: Opening the active artifact in an external editor
- **WHEN** the user presses `e` while a file tab is active and an editor is available in `PATH`
- **THEN** the viewer suspends the TUI and launches `$VISUAL` (or `$EDITOR`, or `vi` if neither is set) with the active tab's file path

#### Scenario: Dismissing help overlay
- **WHEN** the user opens help with `?` and then presses any key
- **THEN** the help overlay closes without executing that key as a navigation command
