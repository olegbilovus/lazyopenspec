## MODIFIED Requirements

### Requirement: Portrait vertical stack layout
In portrait mode, navigation SHALL stack above the full-width main pane, taking about one third of body height. Under `--portrait auto`, portrait mode SHALL activate at 84 columns or fewer and return side-by-side above 84 columns. The viewer SHALL honor `--portrait always` and `--portrait never`. Pressing `v` SHALL cycle pinned portrait, pinned landscape, and `auto` (flipping on the first press from `auto`) with a brief footer notice (`Layout: portrait`, `Layout: landscape`, or `Layout: auto`).

#### Scenario: Auto portrait mode in a narrow tall terminal
- **WHEN** portrait mode is `auto` and the terminal resizes to 80 columns by 50 rows
- **THEN** the list panels stack above the main pane taking one third of the body height

#### Scenario: Crossing the Auto breakpoint while reading a diff
- **WHEN** the user is reading an artifact diff in Auto mode and resizes from 85×24 to 84×24 and back
- **THEN** the panes stack at 84 columns and return to side by side at 85 columns
- **AND** the same list item, focused pane, artifact tab, and diff mode remain active
- **AND** the document restores its scroll offset within the bounds of the reflowed content

#### Scenario: Honoring explicit layout overrides
- **WHEN** the terminal resizes across the Auto breakpoint with an explicit or manually pinned layout
- **THEN** the layout follows the override until the user toggles it

#### Scenario: Cycling layout modes with v and returning to auto
- **WHEN** the viewer starts in `auto` on a 120×40 terminal and the user presses `v` three times
- **THEN** the first press switches to pinned portrait and shows `Layout: portrait` in the footer
- **AND** the second press switches to pinned landscape and shows `Layout: landscape` in the footer
- **AND** the third press returns to `auto` and shows `Layout: auto` in the footer so subsequent resizes across 84 columns switch automatically again
- **WHEN** the viewer starts in `auto` on a 70×30 terminal and the user presses `v` three times
- **THEN** the presses cycle pinned landscape (`Layout: landscape`), pinned portrait (`Layout: portrait`), and `auto` (`Layout: auto`)

### Requirement: Panel squashing and main pane zoom
At normal height when all four list panels fit their items, surplus sidebar rows SHALL be distributed proportionally by panel share rather than assigned to the focused panel, keeping panel heights stable across focus changes. When vertical space is constrained, unfocused lists SHALL squash to one row or title (or use the compact section switcher in short stacked layouts). Pressing `z` SHALL toggle zooming the main pane to fill the body.

#### Scenario: Zooming the main pane
- **WHEN** the user presses `z`
- **THEN** the list panels hide and the main pane expands to the full body width and height
- **AND** pressing `z` again restores the layout appropriate to the current terminal size and portrait setting

#### Scenario: Proportional focus-stable sidebar heights in empty or small repositories
- **WHEN** a repository has 0 or 1 active changes at a normal terminal height (such as 120×40)
- **THEN** surplus vertical rows are distributed proportionally across Changes, Specs, Archive, and Activity instead of expanding the empty or single-item focused list to fill the sidebar
- **AND** switching focus between Changes, Specs, Archive, Activity, and the main pane keeps sidebar panel heights unchanged

### Requirement: Session switcher overlay and session management
Pressing `x` (or clicking the header session badge with 2+ sessions) SHALL open a centered Session Switcher showing active (`*`), unread (`●`), repo name, path, change count (`N local` in multi-worktree groups, `N active` otherwise), unread count, and last activity. Users SHALL switch via `j`/`k`/arrows + `enter`, `1`–`9`, or click, add via `a`, close via `d` (keeping >=1 open), and close via `esc`/`x`/outside click. Narrow widths SHALL fit whole footer hints in priority order.

#### Scenario: Switching sessions via overlay keyboard or click
- **WHEN** the user opens the Session Switcher with `x` and clicks or presses `enter` on another session
- **THEN** the modal closes, the viewer switches to that session, and the window title updates to that repository

#### Scenario: Adding a directory session from the overlay
- **WHEN** the user presses `a` inside the Session Switcher, enters a valid directory path (with optional `~`), and presses `enter`
- **THEN** the viewer resolves its OpenSpec root, adds it (or switches to it if already open), begins polling it, and switches to it

#### Scenario: Closing a session keeps at least one open
- **WHEN** two sessions are open and the user presses `d` on a session inside the Session Switcher
- **THEN** that session is removed and the remaining session stays active
- **AND** pressing `d` when only one session remains leaves that session open

#### Scenario: Clicking outside the Session Switcher closes it
- **WHEN** the Session Switcher modal is open over the live UI and the user left-clicks outside its bounds
- **THEN** the Session Switcher closes without changing the active session

#### Scenario: Local change counts on linked worktree sessions
- **WHEN** a repository has linked worktrees alongside a separate single-checkout repository and the user opens the Session Switcher with `x`
- **THEN** each linked worktree row displays its per-worktree count as `N local`
- **AND** the single-checkout repository row displays its count as `N active`

#### Scenario: Whole footer hints in narrow Session Switcher
- **WHEN** the user opens the Session Switcher with `x` in a 60×16 terminal
- **THEN** the modal footer shows whole hints without mid-token ellipsis truncation, retaining `enter switch`, `a add dir`, `d close` (when 2+ sessions are open), and `esc/x close`

### Requirement: Built-in color themes and live-preview Theme Picker
The viewer SHALL provide seven built-in themes (`default`, `matte-industrial`, `catppuccin-mocha`, `tokyo-night`, `gruvbox`, `nord`, `dracula`) inheriting the terminal background with clear contrast between `<15s` and `<2m` freshness dots. Pressing `t` SHALL open a centered Theme Picker with swatches and `*` marker, live-previewing on `j`/`k`/arrows/wheel, confirming via `enter`/`1`–`7`/click, reverting on `esc`/`t`/outside click, and fitting whole footer hints at narrow widths.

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

#### Scenario: Distinguishable freshness dot contrast in dark themes
- **WHEN** the viewer renders in dark mode using any built-in theme (including `default`, `gruvbox`, and `dracula`)
- **THEN** the `<15s` freshness dot color is noticeably brighter than the `<2m` dot color so recently edited items stand out clearly in lists and the Help legend

#### Scenario: Whole footer hints in narrow Theme Picker
- **WHEN** the user opens the Theme Picker with `t` in a 60×16 terminal
- **THEN** the modal footer fits whole hints without truncating `esc/t cancel` mid-token
