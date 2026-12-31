# tui-navigation-and-layout Specification

## Purpose
Defines the terminal panels, navigation controls, responsive layouts, Help, and theme selection.

## Requirements

### Requirement: Panel focus and viewer commands
The viewer SHALL show `[1] Changes`, `[2] Specs`, `[3] Archive`, `[4] Activity`, main pane `[0]`, a status header, and a contextual footer. `tab`/`shift+tab`, `1`–`4`/`0`, and panel or row clicks SHALL switch focus. From Changes, Specs, or Archive, `enter`/`l`/`right` SHALL focus main. From main, `esc`/`h`/`left` SHALL go back to the driving list, subject to [selection controls](../tui-text-selection/spec.md). `q` or `ctrl+c` SHALL quit and `r` SHALL force a reload.

#### Scenario: Returning from main pane to driving list
- **WHEN** the user focuses Specs (`2`), opens the main pane (`enter`), and presses `esc` or `h` with no active selection
- **THEN** focus returns to the Specs panel

### Requirement: List movement and viewport scrolling
`j`/`k` and the up/down arrows SHALL move the list selection or scroll the focused document. `g`/`G`/`home`/`end` SHALL move to its start or end. The wheel SHALL move through list rows or scroll the document according to its position. `J`/`K`/`ctrl+d`/`ctrl+u`/`pgdown`/`pgup` SHALL scroll the main pane by half a page from any panel.

#### Scenario: Scrolling the main pane while a list panel is focused
- **WHEN** focus is on the Changes panel and the user presses `J` or `ctrl+d`
- **THEN** the main pane scrolls down by half a page while focus remains on the Changes panel

### Requirement: Change list indicators and sorting
Each row in Changes and Archive SHALL display schema-derived artifact presence initials (such as `PDST` for `spec-driven`, distinguishing `done`, `ready`, and `blocked` states), a compact bold red `BRK` badge left of the initials when marked `**BREAKING**`, task progress counts (and a compact bar when width permits), and archive dates (`MM-DD`) on archived rows. Pressing `s` SHALL toggle Changes sorting between name and recent order while keeping selection and showing `(recent)`.

#### Scenario: Toggling sort order preserves selection
- **WHEN** a change is selected in the Changes panel and the user presses `s`
- **THEN** the Changes list re-sorts by most recent modification time, the title shows `[1] Changes (recent)`, and the same change remains selected

#### Scenario: Breaking badge preserves right-column indicator alignment
- **WHEN** one change in the Changes panel contains `**BREAKING**` under `## What Changes` and another does not
- **THEN** the breaking change row displays a bold red `BRK` badge to the left of `PDST`
- **AND** the `PDST` columns stay aligned across both rows

#### Scenario: Custom schema artifact initials on list rows
- **WHEN** a change uses a custom project schema defining artifacts `rfc`, `design`, and `tasks`
- **THEN** its row displays `RDT` with distinct styling for `done`, `ready`, and `blocked` artifacts

### Requirement: Responsive panel layout and zoom
Portrait mode SHALL stack navigation above the full-width main pane, using about one third of the body height for navigation. `--portrait auto` SHALL stack at 84 columns or fewer and place panes side by side above 84. The viewer SHALL honor `--portrait always` and `--portrait never`. `v` SHALL cycle pinned portrait, pinned landscape, and Auto, flipping on the first press from Auto and showing a brief footer notice. `z` SHALL toggle main pane zoom.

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

#### Scenario: Zooming the main pane
- **WHEN** the user presses `z`
- **THEN** the list panels hide and the main pane expands to the full body width and height
- **AND** pressing `z` again restores the layout appropriate to the current terminal size and portrait setting

### Requirement: List panel sizing
When all four lists fit at normal height, the sidebar SHALL distribute surplus rows proportionally by panel, keeping heights stable across focus changes. In constrained height, unfocused lists SHALL shrink to one row or title. In a short stacked layout, a compact section switcher SHALL show all four sections and expand only the active list.

#### Scenario: Proportional focus-stable sidebar heights in empty or small repositories
- **WHEN** a repository has 0 or 1 active changes at a normal terminal height (such as 120×40)
- **THEN** surplus vertical rows are distributed proportionally across Changes, Specs, Archive, and Activity instead of expanding the empty or single-item focused list to fill the sidebar
- **AND** switching focus between Changes, Specs, Archive, Activity, and the main pane keeps sidebar panel heights unchanged

#### Scenario: Browsing in a short stacked layout
- **WHEN** the terminal is 60×16 in portrait mode and the user clicks Specs in the section switcher or presses `2`
- **THEN** the switcher displays all four section choices and Specs is the only expanded list
- **AND** Specs has focus and at least one row is visible if the list has items
- **AND** moving the list selection updates the visible full-width detail preview while focus stays on Specs
- **AND** an edit to the previewed artifact appears after the next successful reload

### Requirement: Compact status header and footer
At constrained widths, the header SHALL shorten the repository path to a repository name and omit lower-priority status fields to make room for repository identity, nonzero conflict and error counts, and the clickable session switcher when present. The footer SHALL fit whole hints, retaining Help and the actions most relevant to the focused view as space permits. Copy confirmation and error feedback SHALL remain visible when active.

#### Scenario: Narrow header with conflicts, errors, and multiple sessions
- **WHEN** a 60-column terminal shows a repository with a long path, conflicts, validation errors, and multiple sessions
- **THEN** the header shows the repository name or its shortened form, conflict and error counts, and a session indicator that opens the Session Switcher when clicked

#### Scenario: Shortening contextual hints
- **WHEN** the footer cannot fit the full hint set while the Problems tab has focus
- **THEN** it retains `? help` and `enter` to open the selected problem's file when both fit, and omits whole lower-priority hints

### Requirement: Help overlay and keyboard hints
`?` SHALL open centered Help with bindings and a legend, including selection, copy, cancel, and Problems shortcuts. Help SHALL scroll with `j`/`k`/arrows/`g`/`G`/`ctrl+d`/`ctrl+u` or the wheel and close with `esc`, `?`, `q`, or an outside click. The footer SHALL show selection and Problems shortcuts where applicable and when they fit. In keyboard selection it SHALL prioritize anchor, copy, and cancel hints.

#### Scenario: Dismissing help overlay
- **WHEN** the user opens help with `?` and presses `esc`, `?`, `q`, or left-clicks outside the centered modal
- **THEN** the help modal closes without executing another navigation command

#### Scenario: Scrolling the help modal in a short terminal
- **WHEN** the user opens `?` Help in a short terminal where not all keybindings fit and presses `j` or scrolls the mouse wheel down
- **THEN** the help modal scrolls downward to reveal the remaining keybindings and legend while keeping the underlying UI visible around it

#### Scenario: Find the keyboard controls in a compact terminal
- **WHEN** the user opens Help at 60×16 and scrolls through the bindings
- **THEN** the shortcuts for document selection and opening Problems are readable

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

### Requirement: Workspace status header indicator and Help legend
When the active session is an OpenSpec Workspace, the top status header SHALL indicate workspace mode (using the workspace name when present and space permits), and the `?` Help legend SHALL document the `BRK` breaking marker and `✓` / `○` / `◌` artifact readiness states.

#### Scenario: Viewing an OpenSpec Workspace displays workspace status
- **WHEN** the active session is an OpenSpec Workspace named `platform`
- **THEN** the status header indicates workspace `platform` when space permits
- **AND** opening `?` Help describes `BRK` and the `✓` done, `○` ready, and `◌` blocked artifact chips

### Requirement: Resizable landscape sidebar split
In non-zoomed landscape mode, pressing `<` or `>` SHALL shrink or grow the sidebar width ratio between `25%` and `55%` (showing a brief footer notice) and pressing `=` SHALL reset it to the default automatic split. Left-clicking and dragging the vertical split border between the sidebar and main pane SHALL resize the sidebar smoothly within the same bounds. In portrait or zoomed mode, `<`, `>`, and `=` SHALL be no-ops. Help (`?`) SHALL document the resize controls.

#### Scenario: Resizing and resetting the sidebar split with keyboard shortcuts
- **WHEN** the viewer is in landscape mode (not zoomed) at 120×40 and the user presses `>` and `<`
- **THEN** the sidebar width grows and shrinks in bounded steps between 25% and 55% while showing a brief `Sidebar: N%` footer notice
- **AND** pressing `=` restores the default automatic sidebar width and shows `Sidebar: default`

#### Scenario: Dragging the landscape split border with the mouse
- **WHEN** the user left-clicks the vertical split border between the sidebar and main pane in landscape mode, drags horizontally, and releases
- **THEN** the sidebar width updates smoothly within 25%–55% without starting document text selection or selecting list rows
- **AND** releasing shows a brief `Sidebar: N%` footer notice

#### Scenario: Resize shortcuts are no-ops in portrait and zoom modes
- **WHEN** the viewer is in portrait mode or zoomed (`z`) and the user presses `<`, `>`, or `=`
- **THEN** the layout remains unchanged without error
