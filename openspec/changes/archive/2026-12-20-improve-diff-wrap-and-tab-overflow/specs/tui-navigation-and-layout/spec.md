## MODIFIED Requirements

### Requirement: Artifact and pending-delta file tabs
The main pane SHALL present one tab per artifact, switchable via `[` and `]`, tab clicks, tab-bar wheel scrolling, `‹`/`›` overflow clicks (jumping directly to the first hidden tab off that edge), or header chip and `Δ pending` clicks. When validation problems or conflicts exist, the tab bar SHALL end with `✗ Problems N` (error/conflict) or `! Problems N` (warnings only); otherwise it SHALL be absent. Header tab clicks SHALL focus main, switch tabs, and keep diff mode.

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
- **WHEN** the user scrolls the mouse wheel over the tab bar
- **THEN** the main pane cycles to the previous or next tab without scrolling the document viewport
- **WHEN** tabs overflow and the user left-clicks `›` or `‹`
- **THEN** the main pane activates the first hidden tab off that edge and shifts the visible tab window without scrolling the document viewport

#### Scenario: Clicking overflow arrows jumps to the first hidden tab
- **WHEN** a change has more tabs than fit in the tab bar, the first tab is active, and tabs past the right edge are hidden behind `›`
- **THEN** left-clicking `›` activates the first hidden tab off the right edge and shifts the visible tab window to display it
- **AND** left-clicking `‹` when tabs are hidden off the left edge activates the first hidden tab off the left edge and shifts the visible tab window left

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

### Requirement: GitLab MR-style diff rendering
Both git diffs and Activity version diffs SHALL render in GitLab MR style inside the main pane: a file header bar with path, `+added -removed` counts, and diff source badge; a dual old/new line-number gutter; full-width tinted green/red backgrounds; tinted hunk headers; and inline word-level highlights on paired lines. Long diff lines SHALL soft-wrap flush-left at whitespace boundaries, moving oversized tokens onto a fresh row before falling back to grapheme wrapping.

#### Scenario: Rendering modified lines with GitLab MR styling
- **WHEN** diff mode displays a hunk containing an adjacent deletion and addition line
- **THEN** the main pane renders old/new line numbers, tinted red/green line backgrounds, and stronger inline highlighting on the changed words
- **AND** every rendered line fits within the terminal width

#### Scenario: Wrapping long prose diff lines at word boundaries
- **WHEN** a diff line contains multiple words that exceed the available content width
- **THEN** the diff wraps at whitespace boundaries so whole words move intact onto flush-left continuation rows
- **AND** inline word-diff highlights on changed tokens remain intact without splitting mid-word or highlighting background padding

#### Scenario: Falling back to grapheme wrap for oversized tokens
- **WHEN** a diff line contains a single whitespace-free token wider than the available content width
- **THEN** if the current row already holds earlier text, the oversized token starts on a new continuation row before wrapping at grapheme boundaries
- **AND** every wrapped row fits within the terminal width

### Requirement: Soft-wrapped diff rows copy as one line
When a long source line is soft-wrapped across several screen rows in a diff view, a selection covering those rows SHALL copy the line's code text as a single line without inserting a newline or right-hand background padding spaces at the wrap points, while preserving the original break whitespace.

#### Scenario: Copying a wrapped added line
- **WHEN** an added line is wrapped across three screen rows because of the pane width and the user selects all three rows and releases the mouse
- **THEN** the clipboard contains that source line as one line, with no newline between the wrapped segments

#### Scenario: Selection ends within a wrapped line
- **WHEN** a drag ends on the second screen row of a wrapped line
- **THEN** the copied text for that line includes only the code up to the selection end, still without a newline at the wrap point

#### Scenario: Copying a word-wrapped diff line preserves break whitespace without padding
- **WHEN** a multi-word diff line soft-wraps at word boundaries leaving right-hand background padding on the earlier screen row, and the user selects across the wrapped rows (by mouse drag or keyboard `V` selection)
- **THEN** the copied text reconstructs the original source line with its single break whitespace and no extra padding spaces
- **AND** blank source lines spanned by a multi-line diff selection remain preserved as blank lines
