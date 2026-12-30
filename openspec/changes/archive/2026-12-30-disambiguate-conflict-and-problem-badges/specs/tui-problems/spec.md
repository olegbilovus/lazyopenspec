## MODIFIED Requirements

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
