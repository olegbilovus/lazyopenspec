# tui-document-viewing Specification

## Purpose
Defines how the main pane displays artifacts, project config, and diffs, and how viewers navigate tabs and open files or links.

## Requirements

### Requirement: Main pane metadata and Markdown
The full detail header SHALL show the change name, schema, edited or archived time, proposal summary, completion chips, task progress, and delta counts for changes. For specs it SHALL show the title, edited time, purpose, requirement and scenario counts, and pending deltas. The viewer SHALL render Markdown for the terminal's light or dark background in all layouts.

#### Scenario: Viewing a selected change
- **WHEN** a change with `proposal.md` and `tasks.md` is selected
- **THEN** the main pane displays its metadata header and renders the active artifact as terminal markdown

### Requirement: Compact detail header and scroll memory
In a short stacked layout, the detail header SHALL shrink to give the document more space while retaining the item identity, artifact tabs, and applicable Problems and conflict actions. The viewer SHALL preserve scroll position independently for each item, file tab, and diff mode across view switches and live edits.

#### Scenario: Live edit preserves scroll position
- **WHEN** the user is scrolled halfway down `design.md` and an agent saves an edit to `design.md`
- **THEN** the main pane re-renders the updated markdown while maintaining the user's vertical scroll offset

#### Scenario: Opening Problems from a compact preview
- **WHEN** a selected change has validation problems or conflicts in a 60×16 stacked layout
- **THEN** the detail pane shows the change identity once, the artifact tab bar, and the applicable diagnostic controls alongside a visible document viewport
- **AND** clicking a visible diagnostic control opens the Problems tab

### Requirement: Artifact and pending-delta file tabs
The main pane SHALL show one tab per artifact. Users SHALL switch tabs with `[`/`]`, tab clicks, the wheel over the tab bar, `‹`/`›` overflow controls, and header chips or `Δ pending` links. Tab and header clicks that switch tabs SHALL focus the main pane and keep diff mode. The wheel and overflow controls SHALL act on tabs without scrolling the document. An overflow click SHALL reveal and activate the first hidden tab off that edge.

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

#### Scenario: Scrolling over the tab bar
- **WHEN** the user scrolls the mouse wheel over the tab bar
- **THEN** the main pane cycles to the previous or next tab without scrolling the document viewport

#### Scenario: Clicking overflow arrows jumps to the first hidden tab
- **WHEN** a change has more tabs than fit in the tab bar, the first tab is active, and tabs past the right edge are hidden behind `›`
- **THEN** left-clicking `›` activates the first hidden tab off the right edge and shifts the visible tab window to display it
- **AND** left-clicking `‹` when tabs are hidden off the left edge activates the first hidden tab off the left edge and shifts the visible tab window left

### Requirement: Project config in Specs
The Specs list SHALL put a selectable `config.yaml` or `config.yml` row first when the file exists, with no requirement counts, pending-delta markers, or problem or conflict markers. Its read-only text SHALL appear in one tab with the file name and edited time in the header. Config SHALL support the same scroll memory, `d` Git diff, `e` editor, `r` reload, mouse and keyboard selection, and `z` zoom as specs. The viewer SHALL never write to it.

#### Scenario: Config row is first in Specs
- **WHEN** `openspec/config.yaml` exists and the repository has several main specs
- **THEN** the first row of the Specs list is the `config.yaml` row, followed by the specs in capability order
- **AND** the row shows the freshness and `M`/`+` uncommitted markers that spec rows show

#### Scenario: Config row stays pinned while scrolling
- **WHEN** the Specs list is longer than its panel and the user scrolls to the last spec and back with `j`/`k` or `g`/`G`
- **THEN** pressing `g` or `home` selects the config row, and no other row ever sorts above it

#### Scenario: No config file
- **WHEN** neither `openspec/config.yaml` nor `openspec/config.yml` exists
- **THEN** the Specs list shows only specs, and the legacy `openspec/project.md` does not produce a row

#### Scenario: Only a config file exists
- **WHEN** a config file exists and there are no main specs
- **THEN** the Specs list shows the config row alone instead of the empty-list text

#### Scenario: List position counts the config row
- **WHEN** the config row and three specs exist and the config row is selected
- **THEN** the Specs panel footer reads `1 of 4`

#### Scenario: Open the config
- **WHEN** the user selects the config row and presses `enter`
- **THEN** the main pane shows the config content with a header naming the file and its edited time
- **AND** the tab bar shows one tab and no `Problems` tab

#### Scenario: Live edit keeps reading position
- **WHEN** the config is open, scrolled down, and an agent edits it on disk
- **THEN** the main pane shows the new content at the same scroll offset

#### Scenario: Diff and editor on the config
- **WHEN** the config row is focused in a Git repository with an uncommitted config edit and the user presses `d`
- **THEN** the main pane shows the GitLab MR-style diff of the config against `HEAD`
- **AND** pressing `e` opens the config file in the configured editor

#### Scenario: No validation indicators for config
- **WHEN** the config file has arbitrary or malformed content
- **THEN** no problem chip, list marker, or `Problems` tab appears for it, and it does not change the header error count

#### Scenario: Config disappears while selected
- **WHEN** the config row is selected and the file is deleted
- **THEN** the row disappears and the selection moves to the nearest remaining Specs row without an error

### Requirement: Open artifacts and Markdown links
When an editor is available in `PATH`, pressing `e` SHALL suspend the TUI and open the active file in the editor selected by `$VISUAL`, then `$EDITOR`, then `vi`. The Markdown preview SHALL visually distinguish links and activate them on Ctrl+left-click when the terminal supplies the gesture. Ordinary clicks and drags SHALL retain their selection behavior. Help SHALL describe the gesture and its dependence on terminal support.

#### Scenario: Opening the active artifact in an external editor
- **WHEN** the user presses `e` while a file tab is active and an editor is available in `PATH`
- **THEN** the viewer suspends the TUI and launches `$VISUAL` (or `$EDITOR`, or `vi` if neither is set) with the active tab's file path

#### Scenario: Open a relative file outside OpenSpec
- **WHEN** a user Ctrl+clicks a Markdown link to an existing local file outside `openspec`
- **THEN** the viewer resolves the target relative to the source Markdown file and opens it in the configured editor
- **AND** the current TUI document remains available after the editor exits

#### Scenario: Resolve a link in a linked worktree
- **WHEN** the displayed Markdown file belongs to a linked worktree and its relative file link is activated
- **THEN** the target is resolved from that file's directory in that worktree

#### Scenario: Open a website
- **WHEN** a user Ctrl+clicks an HTTP or HTTPS Markdown link
- **THEN** the viewer requests that the default browser on the machine running the viewer open that URL

#### Scenario: Select text containing a link
- **WHEN** the user drags across a link without Ctrl
- **THEN** the viewer selects text using the existing selection behavior and does not open the link

#### Scenario: Unavailable or unsupported target
- **WHEN** the target is missing, unsupported, or its editor or browser cannot be launched
- **THEN** the viewer reports the problem and remains usable

#### Scenario: Help describes the gesture
- **WHEN** the user opens Help
- **THEN** Help describes Ctrl+click for Markdown links and notes that terminal support varies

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

### Requirement: Spec table of contents
The viewer SHALL display an expanded, generated table of contents above the Markdown body of a main spec or delta spec. It SHALL list requirements in document order with their scenarios indented beneath them. Delta entries SHALL be grouped under their added, modified, removed, or renamed operation. The table SHALL show only entries present in the active file.

#### Scenario: Main spec outline
- **WHEN** a main spec contains two requirements and each has scenarios
- **THEN** its table lists both requirements and their scenarios in document order above the Markdown body

#### Scenario: Delta operations
- **WHEN** a delta contains added, modified, removed, and renamed requirements
- **THEN** the table groups the entries by operation and identifies the source and destination of each rename

#### Scenario: No headings
- **WHEN** an eligible spec file has no recognized requirements
- **THEN** the viewer shows a table header with a no-requirements message and retains the document body

#### Scenario: Other views
- **WHEN** a user views a proposal, tasks file, config, Problems tab, or diff
- **THEN** the viewer does not add a spec table of contents to that view

### Requirement: Collapse and navigate the table
The table header SHALL have a clickable control that collapses or expands the entire table. Pressing `o` from an eligible preview SHALL focus the table header. In table focus, arrows or `j`/`k` SHALL move among visible controls, and Enter SHALL activate the selected header or entry. Clicking an entry or activating it by keyboard SHALL scroll to its corresponding rendered heading and focus the document. Escape SHALL leave table focus without changing the table state.

#### Scenario: Collapse and expand
- **WHEN** a user activates the table's expanded control
- **THEN** only the collapsed table header remains above the document
- **AND** activating it again restores all entries

#### Scenario: Jump to a scenario
- **WHEN** a user selects a scenario entry and activates it
- **THEN** the document scrolls to the corresponding scenario heading and the main pane has focus

#### Scenario: Accessible in a compact terminal
- **WHEN** a user opens an eligible spec in a 60-by-16 terminal
- **THEN** the table can be focused, scrolled, collapsed, and navigated with the keyboard while the document remains reachable

### Requirement: Preserve table state and document interactions
The viewer SHALL retain collapsed state separately per file and session while open, defaulting to expanded. Live edits SHALL refresh entries and preserve the focused entry when it still exists. Switching tabs SHALL show that file's table state. The table SHALL NOT change source files, copied document text, link activation, or content-search results.

#### Scenario: File changes while reading
- **WHEN** an agent adds a scenario to the active spec
- **THEN** the table updates after the next successful reload and preserves the user's reading position where possible

#### Scenario: Switch between spec tabs
- **WHEN** a user collapses the table on a main spec, opens a delta tab, and returns
- **THEN** the main spec's table is still collapsed and the delta has its own state

#### Scenario: Copy and search
- **WHEN** a user selects document text or searches repository content
- **THEN** generated table entries do not appear in copied document text or create duplicate content-search matches

### Requirement: Table controls are discoverable
Help and applicable footer hints SHALL describe the table shortcut and its navigation controls. When the active view has no table, the shortcut SHALL leave the current document and focus unchanged.

#### Scenario: Discover controls
- **WHEN** the user opens Help
- **THEN** Help explains how to focus, navigate, collapse, and leave the table of contents

### Requirement: Spec history tab and header chip
Main specs with archived deltas SHALL show a `History N` tab after `spec.md` and pending `Δ` tabs, before any conflict source or `Problems` tab, and a clickable `History N` chip in the full spec header. Clicking the chip SHALL open `History` in `Main`, and `H` from `Specs` or `Main` (outside Activity) SHALL toggle `History` (opening it in `Main`, or returning to `spec.md` when active); otherwise neither SHALL appear and `H` SHALL be a no-op.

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

### Requirement: Spec history content and Archive navigation
The `History` tab SHALL list matching archived changes newest-first with archive date, change name, per-capability delta counts (`+`, `~`, `-`, `→`), and proposal summary, wrapping cleanly in narrow panes. `j`/`k`/arrows and `g`/`G`/`home`/`end` SHALL move the selection. `Enter` or left-clicking an entry SHALL select that change in `[3] Archive` (revealing it if filtered), open its `Δ <capability>` tab in Markdown view, and keep focus in `Main`.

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

### Requirement: Spec history discoverability and view boundaries
Help and contextual footer hints SHALL document `H` to toggle History and `Enter` to open the selected archived change from `History`. The `History` tab SHALL derive its entries strictly from loaded files without running Git or the `openspec` CLI, SHALL NOT display a spec table of contents, diff view, or copyable text selection, SHALL NOT launch an external editor on `e`, and SHALL NOT create duplicate entries in repository content search.

#### Scenario: Discovering History controls
- **WHEN** a user selects a main spec with archived deltas in `Specs` or `Main`
- **THEN** the contextual footer includes `H history` when space permits
- **AND** when the `History` tab is active, the footer prioritizes `enter open archive`, `j/k select`, `[ ] tab`, and `H spec`
- **AND** `?` Help describes `H` and `enter (History)`

#### Scenario: View boundaries on the History tab
- **WHEN** the `History` tab is active and the user presses `V`, `o`, or `e`, or runs `ctrl+f` search
- **THEN** `V`, `o`, and `e` leave the `History` view unchanged without error
- **AND** `ctrl+f` searches actual archived artifacts rather than generated `History` tab rows

#### Scenario: Works without Git
- **WHEN** the repository is not a Git checkout and contains archived changes under `openspec/changes/archive/`
- **THEN** main specs still display their `History` tab and jump to `[3] Archive` normally
