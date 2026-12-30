# tui-problems Specification

## Purpose
Defines how the viewer surfaces validation diagnostics and linked worktree conflicts and how users open their sources.

## Requirements

### Requirement: Validation indicators
Changes and Specs SHALL show clickable validation counts as `✗N` on rows and `✗ N` in headers when any problem is an error, or `!N` and `! N` for warnings only. Clicking a row or header marker SHALL focus `Main` and open `Problems`. Clean items and Archive rows SHALL have no marker. Help SHALL explain the markers, and the status header SHALL show nonzero error totals and exclude errored changes from ready to archive.

#### Scenario: Chip on a change with problems
- **WHEN** a change has one validation error and one warning
- **THEN** its header shows `✗ 2`
- **AND** left-clicking it focuses the main pane and opens the Problems tab

#### Scenario: No chip when clean
- **WHEN** a change or spec has no problems
- **THEN** no `✗`/`!` chip is shown in its header

#### Scenario: Ready to archive excludes changes with errors
- **WHEN** a change has all tasks checked but one validation error
- **THEN** the top header does not count it under "ready to archive"
- **AND** the error is included in the header's total error count

#### Scenario: Finding a change with problems from the list
- **WHEN** a change has one error and two warnings
- **THEN** its row in the Changes list shows `✗3`

#### Scenario: Spec with only warnings
- **WHEN** a main spec has one warning and no errors
- **THEN** its row in the Specs list shows `!1`

#### Scenario: Clicking a list-row validation marker opens Problems
- **WHEN** the user left-clicks a `✗N` or `!N` validation marker on a Changes or Specs list row
- **THEN** the viewer selects that row, focuses the main pane, and opens its Problems tab
- **AND** clicking non-badge cells on the same row selects the row without switching to Problems

#### Scenario: Clean items
- **WHEN** a change or spec has no problems
- **THEN** its row shows no marker

### Requirement: Problems tab visibility and access
Items with validation problems or conflicts SHALL end their tab bar with `✗ Problems N` for errors or conflicts, or `! Problems N` for warnings only. N SHALL count both validation problems and conflicts. The tab SHALL disappear when both clear. A click on a validation chip or `p` from Changes, Specs, or their main-pane preview SHALL focus the main pane and open Problems. If the tab is absent, `p` SHALL preserve focus and the selected tab.

#### Scenario: Problems tab appears only when needed
- **WHEN** a change has no validation problems and then an agent writes a delta requirement without a scenario
- **THEN** after the next reload a `Problems` tab appears at the end of that change's tab bar
- **AND** it disappears again once the problem is fixed

#### Scenario: Unified Problems tab label for conflicts and validation problems
- **WHEN** a change has 2 conflicts and no validation problems
- **THEN** the tab bar ends with `✗ Problems 2`
- **WHEN** a change has 1 validation warning and no errors or conflicts
- **THEN** the tab bar ends with `! Problems 1`
- **WHEN** a change has 3 validation problems and 2 conflicts
- **THEN** the tab bar ends with `✗ Problems 5`

#### Scenario: Open a linked worktree conflict in a compact terminal
- **WHEN** a keyboard user selects an affected change in a 60×16 layout and presses `p`
- **THEN** the Problems tab opens for that change and takes focus
- **AND** the user can choose a conflict source with the arrow keys and press `Enter` to open it in its own worktree

#### Scenario: Open a spec's validation diagnostics
- **WHEN** a keyboard user selects a spec with validation diagnostics and presses `p`
- **THEN** the Problems tab opens for that spec and takes focus

### Requirement: Problems tab content and navigation
The Problems tab SHALL list diagnostics in reported order, one row each with level, file, line if known, and message. Clicking a row or pressing `enter` on it SHALL open the file's tab without scrolling to the line, or leave the tab unchanged if the file has no tab. The tab SHALL show [conflict sources](../worktree-conflicts/spec.md) when applicable. When an item has conflicts only, the compact view SHALL omit the conflict summary already shown in the detail header.

#### Scenario: Jumping from a problem to its file
- **WHEN** the Problems tab lists an error at `specs/auth/spec.md:12` and the user clicks that row
- **THEN** the main pane switches to the `Δ auth` tab

#### Scenario: Reading problems on a narrow terminal
- **WHEN** a message is wider than the main pane
- **THEN** the row wraps or truncates with an ellipsis without breaking the layout or the click target

#### Scenario: Avoiding duplicate conflict summary in compact Problems view
- **WHEN** a change has 1 conflict and no validation problems in a 60×16 stacked layout and the user opens its Problems tab
- **THEN** the compact detail header shows `1 conflict`
- **AND** the Problems body begins directly with the conflict entry rather than repeating a `1 conflict` summary row
