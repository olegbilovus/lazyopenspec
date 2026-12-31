# tui-navigation-and-layout Specification

## Purpose
Defines the terminal panels, navigation controls, responsive layouts, resizable sidebar split, status header/footer, and Help overlay.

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
At constrained widths, the header SHALL shorten the repository path to its name and drop lower-priority status fields to preserve repository identity, nonzero conflict/error counts, and the clickable session switcher. In an OpenSpec Workspace, the header SHALL indicate workspace mode (with the workspace name when space permits). The footer SHALL fit whole hints for the focused view and keep copy confirmation and error feedback visible when active.

#### Scenario: Narrow header with conflicts, errors, and multiple sessions
- **WHEN** a 60-column terminal shows a repository with a long path, conflicts, validation errors, and multiple sessions
- **THEN** the header shows the repository name or its shortened form, conflict and error counts, and a session indicator that opens the Session Switcher when clicked

#### Scenario: Shortening contextual hints
- **WHEN** the footer cannot fit the full hint set while the Problems tab has focus
- **THEN** it retains `? help` and `enter` to open the selected problem's file when both fit, and omits whole lower-priority hints

#### Scenario: Viewing an OpenSpec Workspace displays workspace status
- **WHEN** the active session is an OpenSpec Workspace named `platform`
- **THEN** the status header indicates workspace `platform` when space permits

### Requirement: Help overlay and keyboard hints
`?` SHALL open centered Help with bindings and a legend covering selection, copy, cancel, Problems, `BRK`, and `✓`/`○`/`◌` artifact readiness states. Help SHALL scroll with `j`/`k`/arrows/`g`/`G`/`ctrl+d`/`ctrl+u` or the wheel and close with `esc`, `?`, `q`, or an outside click. The footer SHALL show selection and Problems shortcuts where applicable and when they fit, prioritizing anchor, copy, and cancel hints during keyboard selection.

#### Scenario: Dismissing help overlay
- **WHEN** the user opens help with `?` and presses `esc`, `?`, `q`, or left-clicks outside the centered modal
- **THEN** the help modal closes without executing another navigation command

#### Scenario: Scrolling the help modal in a short terminal
- **WHEN** the user opens `?` Help in a short terminal where not all keybindings fit and presses `j` or scrolls the mouse wheel down
- **THEN** the help modal scrolls downward to reveal the remaining keybindings and legend while keeping the underlying UI visible around it

#### Scenario: Find the keyboard controls in a compact terminal
- **WHEN** the user opens Help at 60×16 and scrolls through the bindings
- **THEN** the shortcuts for document selection and opening Problems are readable

#### Scenario: Help legend documents breaking and artifact readiness indicators
- **WHEN** the user opens `?` Help
- **THEN** the legend describes `BRK` and the `✓` done, `○` ready, and `◌` blocked artifact chips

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
