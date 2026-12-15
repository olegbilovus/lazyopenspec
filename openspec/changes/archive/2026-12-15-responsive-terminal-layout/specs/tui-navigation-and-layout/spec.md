## ADDED Requirements

### Requirement: Compact status header and footer
At constrained widths, the header SHALL shorten the repository path to a repository name and omit lower-priority status fields to make room for repository identity, nonzero conflict and error counts, and the clickable session switcher when present. The footer SHALL fit whole hints, retaining Help and the actions most relevant to the focused view as space permits. Copy confirmation and error feedback SHALL remain visible when active.

#### Scenario: Narrow header with conflicts, errors, and multiple sessions
- **WHEN** a 60-column terminal shows a repository with a long path, conflicts, validation errors, and multiple sessions
- **THEN** the header shows the repository name or its shortened form, conflict and error counts, and a session indicator that opens the Session Switcher when clicked

#### Scenario: Shortening contextual hints
- **WHEN** the footer cannot fit the full hint set while the Problems tab has focus
- **THEN** it retains `? help` and `enter` to open the selected problem's file when both fit, and omits whole lower-priority hints

### Requirement: Compact detail header
When a stacked layout has limited height, the detail pane SHALL use fewer header rows to give more space to the document. It SHALL retain the item identity, artifact tabs, and applicable Problems and conflict actions.

#### Scenario: Opening Problems from a compact preview
- **WHEN** a selected change has validation problems or conflicts in a 60×16 stacked layout
- **THEN** the detail pane shows the change identity once, the artifact tab bar, and the applicable diagnostic controls alongside a visible document viewport
- **AND** clicking a visible diagnostic control opens the Problems tab

## MODIFIED Requirements

### Requirement: Four-panel layout and focus switching
The viewer SHALL display four list panels (`[1] Changes`, `[2] Specs`, `[3] Archive`, `[4] Activity`), a main detail pane (`[0]`), a status header, and a context-sensitive footer. Users SHALL switch focus via `tab`/`shift+tab`, `1`-`4`/`0`, `enter`/`l`/`right` (list to main pane), and `esc`/`h`/`left` (main pane back to the driving list), and quit via `q` or `ctrl+c`. When a document selection is active, pressing `esc` SHALL clear the selection first rather than leaving the main pane.

#### Scenario: Returning from main pane to driving list
- **WHEN** the user focuses Specs (`2`), opens the main pane (`enter`), and presses `esc` or `h` with no active selection
- **THEN** focus returns to the Specs panel

#### Scenario: Pressing esc with an active document selection
- **WHEN** the user has text selected in the main pane and presses `esc`
- **THEN** the selection is cleared and focus remains in the main pane
- **AND** pressing `esc` a second time returns focus to the driving list panel

#### Scenario: Browsing in a short stacked layout
- **WHEN** the terminal is 60×16 in portrait mode and the user clicks Specs in the section switcher or presses `2`
- **THEN** the switcher displays all four section choices and Specs is the only expanded list
- **AND** Specs has focus and at least one row is visible if the list has items
- **AND** moving the list selection updates the visible full-width detail preview while focus stays on Specs
- **AND** an edit to the previewed artifact appears after the next successful reload

### Requirement: Main pane metadata and markdown rendering
The full detail header SHALL display item metadata above the viewport (for changes: name, schema, edited/archived time, proposal summary, completion chips, task progress, and delta counts; for specs: title, edited time, purpose, requirement/scenario counts, and pending deltas). The main pane SHALL render the active file as markdown adapted to the terminal's light or dark background in both full and compact layouts.

#### Scenario: Viewing a selected change
- **WHEN** a change with `proposal.md` and `tasks.md` is selected
- **THEN** the main pane displays its metadata header and renders the active artifact as terminal markdown

### Requirement: Portrait vertical stack layout
In portrait mode, navigation SHALL stack above the full-width main pane, using about one third of the body height. Under `--portrait auto`, portrait mode SHALL activate at 84 columns or fewer regardless of terminal height and the side-by-side layout SHALL return above 84 columns. The viewer SHALL honor `--portrait always` and `--portrait never` and retain the `v` manual toggle.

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

### Requirement: Panel squashing and main pane zoom
When vertical space for the list panels is constrained, unfocused list panels SHALL squash to a single selected row or title while the active list expands. When stacked navigation cannot fit an active list row alongside the other panel titles, it SHALL use the compact section switcher and active list. Pressing `z` SHALL toggle zooming the main pane to occupy the full body area.

#### Scenario: Zooming the main pane
- **WHEN** the user presses `z`
- **THEN** the list panels hide and the main pane expands to the full body width and height
- **AND** pressing `z` again restores the layout appropriate to the current terminal size and portrait setting

### Requirement: Validation problem indicators
The viewer SHALL show a chip in the detail header of a change or main spec that has validation problems, `✗ N` when any is an error and `! N` when all are warnings, where N is the number of problems. Clicking it SHALL open the `Problems` tab. The top header SHALL show the total error count across active changes and main specs when it is above zero, and "ready to archive" SHALL count only changes whose tasks are all complete and that have no errors. The Help legend SHALL describe the chip.

#### Scenario: Chip on a change with problems
- **WHEN** a change has two problems
- **THEN** its header shows `✗ 2`
- **AND** left-clicking it focuses the main pane and opens the Problems tab

#### Scenario: No chip when clean
- **WHEN** a change or spec has no problems
- **THEN** no `✗`/`!` chip is shown in its header

#### Scenario: Ready to archive excludes changes with errors
- **WHEN** a change has all tasks checked but one validation error
- **THEN** the top header does not count it under "ready to archive"
- **AND** the error is included in the header's total error count
