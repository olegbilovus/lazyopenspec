# Spec Delta

## ADDED Requirements

### Requirement: Diff view selection covers code text only
In diff views (the git `d` diff and Activity version diffs), drag selection SHALL highlight and copy only the code text of diff rows. The line-number gutter and the `+`/`-`/space sign column SHALL NOT be highlighted or copied, and a drag that starts or ends inside them SHALL behave as if it started or ended at the first character of the code text. Diff chrome rows (file header bar, divider rule, and `@@` hunk bars) SHALL NOT be highlighted and SHALL contribute nothing to the copied text.

#### Scenario: Dragging across added and removed lines
- **WHEN** the user drags from the start of one diff row to the end of another row that spans added, removed, and context lines
- **THEN** the copied text contains only the code of each row, one per line, with no line numbers, `│` separator, or `+`/`-` markers
- **AND** the highlight does not cover the gutter or sign column

#### Scenario: Starting a drag inside the gutter
- **WHEN** the user presses the mouse button on the line-number gutter of a diff row and drags to a later row
- **THEN** the selection begins at the first character of that row's code text and the gutter is not highlighted

#### Scenario: Drag crosses a hunk bar and the file header
- **WHEN** a drag selection spans rows that include an `@@` hunk bar or the file header bar
- **THEN** those rows are not highlighted and add no text or blank line to the copied text

### Requirement: Soft-wrapped diff rows copy as one line
When a long source line is soft-wrapped across several screen rows in a diff view, a selection covering those rows SHALL copy the line's code text as a single line without inserting a newline at the wrap points.

#### Scenario: Copying a wrapped added line
- **WHEN** an added line is wrapped across three screen rows because of the pane width and the user selects all three rows and releases the mouse
- **THEN** the clipboard contains that source line as one line, with no newline between the wrapped segments

#### Scenario: Selection ends within a wrapped line
- **WHEN** a drag ends on the second screen row of a wrapped line
- **THEN** the copied text for that line includes only the code up to the selection end, still without a newline at the wrap point

### Requirement: Drags that select no text leave no selection
Releasing the left mouse button after a drag whose range contains no copyable text (for example one confined to a diff's line-number gutter, sign column, or chrome rows, or to blank cells) SHALL clear the selection instead of keeping it active. Nothing SHALL be written to the clipboard and no copy confirmation SHALL be shown, and the footer SHALL NOT offer selection hints (`y copy`, `esc clear`).

#### Scenario: Dragging inside a diff gutter
- **WHEN** the user drags from one cell to another inside the line-number gutter of a single diff row and releases the mouse
- **THEN** no selection remains and no highlight is shown
- **AND** the clipboard is not modified and the footer shows no copy confirmation or selection hints

#### Scenario: Dragging across only diff chrome rows
- **WHEN** the user drags from the file header bar down to the `@@` hunk bar without reaching a code row and releases the mouse
- **THEN** no selection remains and the clipboard is not modified

#### Scenario: Dragging over blank cells in a rendered document
- **WHEN** the user drags across only blank cells of a rendered markdown document and releases the mouse
- **THEN** no selection remains and the clipboard is not modified

#### Scenario: Esc after a drag that selected nothing
- **WHEN** the user focuses the main pane, performs a drag that selects no copyable text, and presses `esc` once
- **THEN** focus returns to the driving list panel, because there is no active selection to clear first
