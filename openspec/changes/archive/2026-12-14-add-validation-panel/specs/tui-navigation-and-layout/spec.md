## MODIFIED Requirements

### Requirement: Artifact and pending-delta file tabs
The main pane SHALL present one tab per artifact, switchable via `[` and `]`, by left-clicking any visible file/delta tab or `‹`/`›` overflow arrow on the tab bar, by scrolling the mouse wheel over the tab bar, or by left-clicking present header chips (`✓ proposal`, `✓ design`, `✓ specs`, `✓ tasks`, or `✗ N` when problems exist) or `Δ pending` change IDs on main specs. When the selected change or spec has validation problems, the tab bar SHALL end with a `Problems` tab listing them; it SHALL be absent when there are none. Clicking any header tab target SHALL focus the main pane, switch to the live tab, and preserve `d` diff mode.

#### Scenario: Viewing pending deltas from a main spec
- **WHEN** a user selects a main spec targeted by two active changes' delta specs and presses `]`
- **THEN** the main pane switches from `spec.md` to the first active change's `Δ <change-id>` delta tab

#### Scenario: Clicking a file or delta tab in the main pane tab bar
- **WHEN** a change with `proposal.md`, `tasks.md`, and `Δ auth` is shown and the user left-clicks `proposal.md` or `Δ auth` on the tab bar
- **THEN** the main pane switches immediately to that tab, focuses the main pane, and renders the clicked file

#### Scenario: Clicking status chips or pending delta names in the header
- **WHEN** the user left-clicks `✓ proposal` or `✓ specs` on a change header (or a change name under `Δ pending:` on a main spec header)
- **THEN** the main pane switches to `proposal.md`, the first/next delta tab, or that pending change's `Δ <change-id>` tab respectively
- **AND** clicking a missing `○` chip leaves the current tab unchanged

#### Scenario: Scrolling or clicking overflow arrows on the tab bar
- **WHEN** the user scrolls the mouse wheel over the tab bar or clicks a `‹`/`›` overflow arrow
- **THEN** the main pane cycles to the previous or next tab without scrolling the document viewport

#### Scenario: Problems tab appears only when needed
- **WHEN** a change has no validation problems and then an agent writes a delta requirement without a scenario
- **THEN** after the next reload a `Problems` tab appears at the end of that change's tab bar
- **AND** it disappears again once the problem is fixed

## ADDED Requirements

### Requirement: Validation problem indicators
The viewer SHALL show a chip on the third header row of a change or main spec that has validation problems, `✗ N` when any is an error and `! N` when all are warnings, where N is the number of problems. Clicking it SHALL open the `Problems` tab. The top header SHALL show the total error count across active changes and main specs when it is above zero, and "ready to archive" SHALL count only changes whose tasks are all complete and that have no errors. The Help legend SHALL describe the chip.

#### Scenario: Chip on a change with problems
- **WHEN** a change has two problems
- **THEN** its header shows `✗ 2`
- **AND** left-clicking it focuses the main pane and opens the `Problems` tab

#### Scenario: No chip when clean
- **WHEN** a change or spec has no problems
- **THEN** no `✗`/`!` chip is shown in its header

#### Scenario: Ready to archive excludes changes with errors
- **WHEN** a change has all tasks checked but one validation error
- **THEN** the top header does not count it under "ready to archive"
- **AND** the error is included in the header's total error count

### Requirement: Problem markers on list rows
Rows in the Changes and Specs lists SHALL show a marker and count when the item has validation problems: `✗N` in the error style when any is an error, otherwise `!N` in the warning style. Items without problems SHALL show nothing, and the Archive list SHALL show no markers.

#### Scenario: Finding a change with problems from the list
- **WHEN** a change has one error and two warnings
- **THEN** its row in the Changes list shows `✗3`

#### Scenario: Spec with only warnings
- **WHEN** a main spec has one warning and no errors
- **THEN** its row in the Specs list shows `!1`

#### Scenario: Clean items
- **WHEN** a change or spec has no problems
- **THEN** its row shows no marker

### Requirement: Problems tab content and navigation
The `Problems` tab SHALL list each problem on its own row with its level, `file:line` (or just the file when no line applies), and message, in the order the problems are reported. Selecting a row with the mouse or `enter` SHALL switch to the tab for that file without scrolling to the line. A row whose file has no tab (for example a missing main-spec file) SHALL leave the current tab unchanged.

#### Scenario: Jumping from a problem to its file
- **WHEN** the Problems tab lists an error at `specs/auth/spec.md:12` and the user clicks that row
- **THEN** the main pane switches to the `Δ auth` tab

#### Scenario: Reading problems on a narrow terminal
- **WHEN** a message is wider than the main pane
- **THEN** the row wraps or truncates with an ellipsis without breaking the layout or the click target
