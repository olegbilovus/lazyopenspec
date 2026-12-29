## MODIFIED Requirements

### Requirement: Spec table of contents
The viewer SHALL display a generated table of contents separated by a horizontal divider rule above eligible Markdown documents. Main and delta specs SHALL default to expanded, listing requirements and scenarios (grouped by operation on deltas) with `✗` (error), `!` (warning), and `⇄` (worktree conflict) markers on affected entries. Other Markdown artifacts with `##` or `###` headings SHALL default to collapsed, showing `done/total` counts on `tasks.md` `##` headings.

#### Scenario: Main spec outline
- **WHEN** a main spec contains two requirements and each has scenarios
- **THEN** its expanded table lists both requirements and their scenarios in document order above a divider rule and the Markdown body

#### Scenario: Delta operations
- **WHEN** a delta contains added, modified, removed, and renamed requirements
- **THEN** the table groups the entries by operation and identifies the source and destination of each rename

#### Scenario: No headings
- **WHEN** an eligible spec file has no recognized requirements
- **THEN** the viewer shows a table header with a no-requirements message, a divider rule, and retains the document body

#### Scenario: Visual separator beneath the table
- **WHEN** a document displays a table of contents in either expanded or collapsed state
- **THEN** a subtle horizontal divider rule separates the table rows from the rendered Markdown body

#### Scenario: Markdown outline for proposal, design, and tasks
- **WHEN** a user views `proposal.md`, `design.md`, `tasks.md`, or another non-spec Markdown artifact containing `##` or `###` headings
- **THEN** the viewer shows a collapsed table of contents header above a divider rule
- **AND** expanding it lists `##` sections with `###` subsections indented beneath them in document order, ignoring headings inside fenced code blocks

#### Scenario: Task group progress counts in tasks outline
- **WHEN** a user expands the table of contents for a `tasks.md` file whose `##` sections contain top-level task checkboxes
- **THEN** each `##` section with top-level tasks displays its `done/total` count matching CLI checkbox counting rules

#### Scenario: Diagnostic and conflict badges in spec outline
- **WHEN** an active main spec or delta spec has a requirement or scenario with a validation error, validation warning, or linked worktree conflict
- **THEN** the affected entry in the table of contents displays `✗` for a validation error, `!` for a validation warning, and `⇄` for a worktree conflict

#### Scenario: Other views
- **WHEN** a user views `config.yaml`, the `Problems` tab, the `History` tab, a diff, or a non-spec Markdown artifact with no `##` or `###` headings
- **THEN** the viewer does not add a table of contents to that view

### Requirement: Collapse and navigate the table
The table header SHALL have a clickable collapse/expand control, and `O` SHALL toggle it in place without losing reading position (leaving table focus when collapsing). Pressing `o` SHALL toggle table focus, pre-selecting the visible section in an expanded document and restoring scroll when toggled off. Arrows or `j`/`k` SHALL move, `j`/`down` past the end SHALL leave focus into the document, `Enter`/clicks SHALL activate, and `Esc` SHALL restore scroll.

#### Scenario: Collapse and expand
- **WHEN** a user activates the table's expanded control
- **THEN** only the collapsed table header and divider rule remain above the document
- **AND** activating it again restores all entries

#### Scenario: Single-key collapse toggle with O
- **WHEN** a user is scrolled midway through a document with a table of contents and presses `O`
- **THEN** the table collapses or expands in place while keeping focus unchanged and anchoring the user's current reading position

#### Scenario: Exiting table focus smoothly via O, o, or downward navigation
- **WHEN** the table of contents has focus
- **THEN** collapsing it with `O` leaves table focus and returns to reading the document
- **AND** pressing `o` again leaves table focus and restores the prior scroll offset
- **AND** pressing `j` or `down` from the collapsed header or last visible entry leaves table focus and scrolls into the document body

#### Scenario: Pre-selecting the active section and restoring scroll on Escape
- **WHEN** a user scrolls down to a later requirement or heading in an expanded document and presses `o`
- **THEN** the table gains focus with that active section's entry pre-selected and scrolled into view
- **AND** pressing `Esc` leaves table focus without changing collapse state and restores the prior document scroll offset

#### Scenario: Jump to a scenario
- **WHEN** a user selects a scenario entry and activates it
- **THEN** the document scrolls to the corresponding scenario heading and the main pane has focus

#### Scenario: Accessible in a compact terminal
- **WHEN** a user opens an eligible spec in a 60-by-16 terminal
- **THEN** the table can be focused, scrolled, collapsed, and navigated with the keyboard while the document remains reachable

### Requirement: Preserve table state and document interactions
The viewer SHALL retain collapsed state separately per file and session while open, defaulting to expanded for main and delta specs and collapsed for non-spec Markdown artifacts. Live edits SHALL refresh entries, counts, and badges while preserving the focused entry when it still exists. Generated table rows, divider rules, counts, and badges SHALL NOT change source files, copied document text, link activation, or content-search results.

#### Scenario: File changes while reading
- **WHEN** an agent adds a scenario to the active spec
- **THEN** the table updates after the next successful reload and preserves the user's reading position where possible

#### Scenario: Switch between spec tabs
- **WHEN** a user collapses the table on a main spec, opens a delta tab, and returns
- **THEN** the main spec's table is still collapsed and the delta has its own state

#### Scenario: Non-spec Markdown remembers expansion independently
- **WHEN** a user expands the table of contents on `design.md`, switches to `proposal.md`, and returns
- **THEN** `proposal.md` remains collapsed by default while `design.md` remains expanded

#### Scenario: Copy and search
- **WHEN** a user selects document text or searches repository content
- **THEN** generated table entries, divider rules, task counts, and diagnostic markers do not appear in copied document text or create duplicate content-search matches

### Requirement: Table controls are discoverable
Help and applicable footer hints SHALL describe `o` to focus the table, `O` to collapse or expand it, its navigation controls, and the `✗`, `!`, and `⇄` outline markers. When the active view has no table, `o` and `O` SHALL leave the current document and focus unchanged.

#### Scenario: Discover controls
- **WHEN** the user opens Help
- **THEN** Help explains `o`, `O`, navigating, collapsing, leaving the table of contents, and the `✗`, `!`, and `⇄` markers
