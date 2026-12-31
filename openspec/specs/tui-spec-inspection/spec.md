# tui-spec-inspection Specification

## Purpose
Defines document and spec table-of-contents navigation and the Spec History tab for tracing archived changes that modified a main specification.

## Requirements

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
The table header SHALL expose a clickable toggle, and `O` SHALL collapse or expand it in place without losing reading position (leaving focus on collapse). `o` SHALL toggle table focus, pre-selecting the visible section and restoring scroll on exit. Arrows/`j`/`k` SHALL move (`j`/`down` past the end enters the document), `Enter`/clicks SHALL jump, and `Esc` SHALL restore scroll. Help/footer SHALL document `o`, `O`, and `✗`/`!`/`⇄`; both keys SHALL be no-ops without a table.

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

#### Scenario: Discover controls
- **WHEN** the user opens Help
- **THEN** Help explains `o`, `O`, navigating, collapsing, leaving the table of contents, and the `✗`, `!`, and `⇄` markers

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

### Requirement: Spec history tab and header chip
Main specs with archived deltas SHALL show a `History N` tab (before conflicts/`Problems`) and clickable header chip built from loaded files without Git or the `openspec` CLI. Clicking the chip SHALL open `History` in `Main`; `H` from `Specs`/`Main` (outside Activity) SHALL toggle `History` and `spec.md`, and otherwise be a no-op. `History` SHALL NOT show a TOC, diff, or selection, launch `e`, or add duplicate search matches.

#### Scenario: Main spec with archived deltas shows History tab and chip
- **WHEN** a main spec `user-auth` has two archived changes containing `specs/user-auth/spec.md` and no validation problems
- **THEN** the spec's tab bar includes `History 2` after `spec.md` and any pending `Δ` tabs
- **AND** the full spec detail header displays a clickable `History 2` chip
- **AND** clicking the chip or pressing `H` focuses the main pane and opens the `History 2` tab

#### Scenario: Pressing H again closes History back to spec.md
- **WHEN** the `History` tab is active for a main spec and the user presses `H` from `Main` or `Specs`
- **THEN** the active tab returns to `spec.md` and current panel focus is preserved

#### Scenario: History tab sits before Problems tab
- **WHEN** a main spec has both archived deltas and validation problems
- **THEN** its tab bar places `History N` before the trailing `Problems` tab

#### Scenario: Main spec with no archived deltas and project config
- **WHEN** a main spec has no archived changes targeting it, or when `config.yaml` is selected in `Specs`
- **THEN** no `History` tab or `History` header chip is shown
- **AND** pressing `H` leaves focus and the active tab unchanged

#### Scenario: Live update when a change is archived
- **WHEN** a user views a main spec and an active change targeting that spec is archived on disk
- **THEN** after the next reload the `History` tab and header chip appear (or increment `N`) with the newly archived change listed first

#### Scenario: View boundaries on the History tab
- **WHEN** the `History` tab is active and the user presses `V`, `o`, or `e`, or runs `ctrl+f` search
- **THEN** `V`, `o`, and `e` leave the `History` view unchanged without error
- **AND** `ctrl+f` searches actual archived artifacts rather than generated `History` tab rows

#### Scenario: Works without Git
- **WHEN** the repository is not a Git checkout and contains archived changes under `openspec/changes/archive/`
- **THEN** main specs still display their `History` tab and jump to `[3] Archive` normally

### Requirement: Spec history content and Archive navigation
The `History` tab SHALL list matching archived changes newest-first with archive date, name, per-capability delta counts (`+`, `~`, `-`, `→`), and proposal summary, wrapping in narrow panes. `j`/`k`/arrows and `g`/`G`/`home`/`end` SHALL move selection. `Enter` or clicking an entry SHALL select that change in `[3] Archive` (revealing it if filtered), open its `Δ <capability>` tab in Markdown view, and keep focus in `Main`. Help and footer hints SHALL document `H` and `Enter`.

#### Scenario: Browsing archived entries for a spec
- **WHEN** the user opens `History` on a spec touched by two archived changes on different dates
- **THEN** the entries appear newest-first with each change's archive date, name, per-capability delta counts, and proposal summary

#### Scenario: Jumping from History to an archived delta
- **WHEN** the user selects an archived change in `History` and presses `Enter` or left-clicks the entry
- **THEN** the Archive panel selects that archived change, the main pane stays focused on its `Δ <capability>` tab in Markdown view, and pressing `Esc` returns focus to the Archive panel

#### Scenario: Jumping while Archive is filtered
- **WHEN** the Archive panel has an active `/` filter that hides an archived change listed in a spec's `History` tab and the user activates that entry
- **THEN** the Archive panel reveals and selects that archived change and opens its `Δ <capability>` tab in the main pane

#### Scenario: Navigating History in a compact terminal
- **WHEN** a user selects a main spec with archived deltas in a 60-by-16 stacked layout and presses `H`
- **THEN** the `History` tab opens in the main pane and the user can move between entries with `j`/`k` and open one with `Enter`

#### Scenario: Narrow terminal wrapping keeps click targets accurate
- **WHEN** an archived change's name or proposal summary is wider than the main pane in the `History` tab
- **THEN** the entry wraps or truncates without breaking the layout, and clicking any wrapped line of that entry opens its archived delta

#### Scenario: Discovering History controls
- **WHEN** a user selects a main spec with archived deltas in `Specs` or `Main`
- **THEN** the contextual footer includes `H history` when space permits
- **AND** when the `History` tab is active, the footer prioritizes `enter open archive`, `j/k select`, `[ ] tab`, and `H spec`
- **AND** `?` Help describes `H` and `enter (History)`
