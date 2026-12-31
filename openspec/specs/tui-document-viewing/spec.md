# tui-document-viewing Specification

## Purpose
Defines how the main pane displays artifacts, project config, and diffs, and how viewers navigate tabs and open files or links.

## Requirements

### Requirement: Main pane metadata and Markdown
The full detail header SHALL show the change name (and distinct proposal title when present), breaking badge, effective schema, edited or archived time, proposal summary (falling back to `.openspec.yaml` `goal`), optional `areas` and `initiative` metadata, schema-driven artifact chips (`✓` done, `○` ready, `◌` blocked), task progress, and delta counts. For specs it SHALL show title, edited time, purpose, counts, and pending deltas. Markdown SHALL render for light or dark polarity.

#### Scenario: Viewing a selected change
- **WHEN** a change with `proposal.md` and `tasks.md` is selected
- **THEN** the main pane displays its metadata header and renders the active artifact as terminal markdown

#### Scenario: Distinguishing done, ready, and blocked artifact chips
- **WHEN** an active `spec-driven` change has `proposal.md` only
- **THEN** the detail header displays `✓ proposal` (clickable), `○ design` and `○ specs` as ready next steps, and `◌ tasks` as blocked
- **AND** clicking a ready (`○`) or blocked (`◌`) chip leaves the active tab unchanged

#### Scenario: Custom schema chips and clickable artifacts
- **WHEN** a change uses a custom project schema defining `rfc`, `architecture`, and `rollout` and `rfc.md` exists
- **THEN** the detail header displays `✓ rfc`, `○ architecture`, and `◌ rollout` in topological order
- **AND** clicking `✓ rfc` switches to the `rfc.md` tab

#### Scenario: Displaying proposal title, BREAKING badge, and .openspec.yaml metadata
- **WHEN** a change has proposal title `Full-text task search`, a `**BREAKING**` change marker, `affected_areas: [web, api]`, and `initiative: { store: core, id: search }`
- **THEN** the change header displays the distinct title, a bold red `BREAKING` badge, and compact `areas` / `initiative` metadata
- **AND** when a scaffolded change has no `proposal.md` summary but defines `goal` in `.openspec.yaml`, the header shows `goal` in place of `(no proposal yet)`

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
When an editor is available in `PATH`, pressing `e` SHALL suspend the TUI and open the active file in `$VISUAL`, `$EDITOR`, or `vi`. Markdown previews SHALL distinguish links and activate them via Ctrl+left-click or the Link Picker (`L`). Tracked OpenSpec links and `#fragment` anchors SHALL navigate in-viewer; external local files SHALL open in the editor; HTTP/HTTPS links SHALL open in the host browser. Ordinary clicks and drags SHALL keep selection behavior.

#### Scenario: Opening the active artifact in an external editor
- **WHEN** the user presses `e` while a file tab is active and an editor is available in `PATH`
- **THEN** the viewer suspends the TUI and launches `$VISUAL` (or `$EDITOR`, or `vi` if neither is set) with the active tab's file path

#### Scenario: Open a relative file outside OpenSpec
- **WHEN** a user activates a Markdown link to an existing local file outside tracked OpenSpec artifacts (with or without a `#fragment`)
- **THEN** the viewer resolves the target path relative to the source Markdown file and opens it in the configured editor
- **AND** the current TUI document remains available after the editor exits

#### Scenario: Resolve a link in a linked worktree
- **WHEN** the displayed Markdown file belongs to a linked worktree and its relative file link is activated
- **THEN** the target is resolved from that file's directory in that worktree

#### Scenario: Open a website
- **WHEN** a user activates an HTTP or HTTPS Markdown link
- **THEN** the viewer requests that the default browser on the machine running the viewer open that URL

#### Scenario: Select text containing a link
- **WHEN** the user drags across a link without Ctrl
- **THEN** the viewer selects text using the existing selection behavior and does not open the link

#### Scenario: Unavailable or unsupported target
- **WHEN** the target file is missing, uses an unsupported scheme or query, or its editor or browser cannot be launched
- **THEN** the viewer reports the problem and remains usable

#### Scenario: Help describes the gesture
- **WHEN** the user opens Help
- **THEN** Help describes Ctrl+click for Markdown links (noting terminal support varies), `L` for the Link Picker, and back/forward navigation shortcuts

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

### Requirement: Diff base cycling outside Activity
Outside Activity, pressing `d` SHALL continue to default to `vs HEAD`, while pressing `D` (or clicking the tab-bar `[diff: ...]` badge when multiple bases apply) SHALL cycle eligible diff bases: `vs HEAD`, semantic `vs main spec` on active delta tabs when a main spec exists, and `vs base branch` in Git repositories. Pressing `D` when diff mode is off SHALL enable diff mode on the first alternate base.

#### Scenario: Pressing d keeps vs HEAD default on delta and regular tabs
- **WHEN** diff mode has not been switched to another base and the user presses `d` on a file or delta tab in Changes, Specs, or Archive
- **THEN** the main pane enters diff mode against `HEAD` and displays `[diff vs HEAD]` in the tab bar

#### Scenario: Pressing D when diff mode is off enables the first alternate base
- **WHEN** diff mode is off and the user presses `D` on an active delta tab whose target main spec exists
- **THEN** diff mode turns on in semantic diff mode (`vs specs/<cap>/spec.md`)
- **AND** on a non-delta file tab in a Git repository, pressing `D` turns diff mode on in branch-baseline diff mode (`vs <base>`)

#### Scenario: Cycling diff bases with D and clicking the tab-bar badge
- **WHEN** diff mode is active on an active delta tab in a Git repository with an existing main spec
- **THEN** pressing `D` or left-clicking the tab-bar `[diff: ...]` badge cycles `vs HEAD` → `vs specs/<cap>/spec.md` → `vs <base>` → `vs HEAD`

#### Scenario: Switching from a delta tab to a non-delta tab falls back gracefully
- **WHEN** semantic diff mode (`vs main spec`) is active on a delta tab and the user switches to `proposal.md` or an archived artifact
- **THEN** the viewer falls back to `vs HEAD` for that ineligible tab without error
- **AND** switching back to an eligible active delta tab restores semantic diff mode

#### Scenario: Pressing D on virtual tabs or when no alternate base applies
- **WHEN** the active tab is `Problems`, `History`, a conflict deletion tab, or a non-delta file outside a Git repository
- **THEN** pressing `D` leaves the current view and diff mode unchanged
- **AND** the tab bar does not expose a clickable diff-base badge for that tab

### Requirement: Semantic delta projection diff outside Activity
When viewing an active delta spec tab (in Changes or as a pending `Δ` tab on Specs) whose target main spec exists, semantic diff mode SHALL project the delta's `RENAMED`, `REMOVED`, `MODIFIED`, and `ADDED` operations onto the main spec in memory and render the GitLab MR-style diff without marking untouched requirements as deleted. This mode SHALL work even outside Git and refresh live when either file changes.

#### Scenario: Semantic diff of an active change delta tab against its main spec
- **WHEN** an active change's `Δ auth` tab modifies one requirement of `openspec/specs/auth/spec.md` (which has other untouched requirements) and the user views it in semantic diff mode
- **THEN** the main pane renders the GitLab MR-style diff between `openspec/specs/auth/spec.md` and the projected spec
- **AND** untouched requirements in `openspec/specs/auth/spec.md` are not shown as deleted

#### Scenario: Semantic diff of a pending delta tab opened from Specs
- **WHEN** a user selects `auth` in Specs, switches to a pending `Δ <change-id>` tab, and activates semantic diff mode with `D`
- **THEN** the main pane projects that pending delta onto `openspec/specs/auth/spec.md` and renders the GitLab MR-style diff

#### Scenario: Semantic diff works outside a Git repository
- **WHEN** the watched directory is not inside a Git repository and an active delta tab has an existing main spec
- **THEN** pressing `D` displays the semantic projection diff against `openspec/specs/<cap>/spec.md` without requiring Git

#### Scenario: Delta with no recognizable operations displays an informative message
- **WHEN** an active delta file contains no recognizable `ADDED`, `MODIFIED`, `REMOVED`, or `RENAMED` sections and semantic diff mode is active
- **THEN** the main pane displays a muted message stating there are no recognizable delta operations to project

#### Scenario: Live edits to the delta or main spec refresh the semantic diff
- **WHEN** semantic diff mode is active and an agent saves an edit to either the delta spec or its target main spec
- **THEN** the main pane refreshes the projected diff on the next reload while preserving scroll position

### Requirement: Diff base scroll memory and discoverability
The viewer SHALL preserve scroll position independently per file tab and effective diff base, and SHALL shorten long semantic diff badges on narrow terminals so file tabs remain readable. Help (`?`) and applicable footer hints SHALL describe `D` for cycling diff bases outside Activity alongside Activity's step/total toggle.

#### Scenario: Independent scroll memory across diff bases
- **WHEN** a user scrolls midway down a file's `vs HEAD` diff, switches to `vs base branch` with `D` and scrolls elsewhere, and cycles back to `vs HEAD`
- **THEN** each diff base restores its own scroll offset independently of the other diff bases and of rendered Markdown mode

#### Scenario: Help and footer hints advertise D outside Activity
- **WHEN** the user opens `?` Help or views an eligible file tab with diff mode active outside Activity
- **THEN** Help explains `D` for cycling diff bases outside Activity and toggling Step/Total in Activity
- **AND** the footer shows a `D` hint naming the next diff base when space permits

#### Scenario: Narrow tab bar shortens long semantic diff badges
- **WHEN** semantic diff mode is active on a capability with a long name in a narrow main pane where `[diff: vs specs/<cap>/spec.md]` would exceed half the tab-bar width
- **THEN** the tab bar displays the shortened clickable badge `[diff: vs main spec]` so artifact tabs remain visible

### Requirement: Palette-derived Markdown styling
For every built-in color theme in both light and dark terminal modes, the viewer SHALL derive Markdown heading, link, blockquote, horizontal rule, inline code, and syntax-highlighted code block colors and typography (bold `H1`–`H3`, bold italic `H4`, italic blockquotes and code comments, bold code keywords/functions/errors, underlined links) from that theme's active palette rather than stock presets. Switching themes or polarity SHALL re-render Markdown immediately.

#### Scenario: Switching themes updates rendered Markdown colors
- **WHEN** the user switches from `default` to `matte-industrial` or `gruvbox` in dark mode while viewing a Markdown artifact
- **THEN** the rendered headings, links, inline code, and code blocks use colors derived from the active theme's palette rather than identical stock dark-preset ANSI colors

#### Scenario: Light and dark polarity produce distinct palette-derived Markdown styles
- **WHEN** the terminal background polarity changes between dark and light for any of the eight built-in themes
- **THEN** the viewer re-renders Markdown using that theme's light or dark palette colors

#### Scenario: Markdown typography distinguishes hierarchy and code elements
- **WHEN** a Markdown document containing `H1`–`H4` headings, blockquotes, links, emphasis, and a fenced code block with comments and keywords is rendered
- **THEN** `H1`–`H3` render bold, `H4` (`#### Scenario:`) renders bold italic, blockquotes and code comments render italic, keywords render bold, and links render underlined

#### Scenario: Theme Picker live preview updates Markdown styling
- **WHEN** the user opens the Theme Picker (`t`) and moves across themes while a Markdown artifact is open behind the modal
- **THEN** the visible Markdown preview updates live with each theme's palette-derived styling and reverts cleanly if canceled with `Esc`

### Requirement: OpenSpec semantic Markdown highlighting
When rendering `tasks.md`, checked task items SHALL display a bold green `✓` marker with dimmed task prose across wrapped lines while unchecked items stay full contrast. When rendering main or delta specs, `## ADDED / MODIFIED / REMOVED / RENAMED Requirements` headings SHALL use bold semantic palette colors and normative keywords (`SHALL`, `MUST`, `SHALL NOT`, `MUST NOT`, `WHEN`, `THEN`, `AND`) SHALL be emphasized outside code spans and code blocks.

#### Scenario: Completed tasks in tasks.md render with green checkmark and dimmed prose
- **WHEN** a user views a `tasks.md` artifact containing checked (`- [x]`) and unchecked (`- [ ]`) tasks, including a completed task whose text wraps across multiple lines
- **THEN** checked items display a bold green `✓` marker and dimmed prose on every wrapped line of that completed item
- **AND** unchecked items display `[ ]` at full contrast so remaining work stands out

#### Scenario: Delta operation headings use semantic palette colors
- **WHEN** a user views a delta spec containing `## ADDED Requirements`, `## MODIFIED Requirements`, `## REMOVED Requirements`, and `## RENAMED Requirements` headings
- **THEN** each operation heading renders bold in the theme's corresponding `added`, `modified`, `removed`, or `renamed` palette color

#### Scenario: Normative and scenario keywords are highlighted in specs and deltas
- **WHEN** a user views a main spec or delta spec containing `SHALL`, `MUST`, `SHALL NOT`, `MUST NOT`, `WHEN`, `THEN`, or `AND` in requirement or scenario text
- **THEN** those keywords are visibly emphasized in bold theme palette colors without changing the underlying words

#### Scenario: Code blocks and inline code are excluded from semantic highlighting
- **WHEN** a `tasks.md`, main spec, or delta spec contains `- [x]`, `## ADDED Requirements`, or `SHALL` inside a fenced code block or inline code span
- **THEN** those code samples retain standard code styling and are not altered by task or spec semantic highlighting

#### Scenario: Semantic styling preserves links, outlines, search alignment, and copy
- **WHEN** a user Ctrl+clicks a Markdown link, jumps from the table of contents, highlights a `Ctrl+F` search match, or selects and copies text in a semantically styled `tasks.md`, main spec, or delta spec
- **THEN** link activation, outline row jumps, search match highlights, and plain-text clipboard copies remain accurate and contain no hidden markers or escape sequences

### Requirement: In-app OpenSpec link routing and navigation history
Relative Markdown links resolving to a tracked OpenSpec file in the active repository view (main spec, active or archived change artifact, or project config, including linked worktrees) SHALL open that item and tab in Markdown view inside the main pane, revealing filter-hidden rows without requiring an external editor. Successful in-app jumps SHALL push the prior location onto a per-session history stack for back (`backspace`, `ctrl+o`, `alt+left`) and forward (`alt+right`).

#### Scenario: Following a cross-spec relative link navigates in-app
- **WHEN** a user views `tui-navigation-and-layout` in Specs and activates `[selection controls](../tui-text-selection/spec.md)`
- **THEN** the viewer selects `tui-text-selection` in Specs, opens its `spec.md` tab in Markdown view with Main focused, and does not launch an external editor even when no editor is installed

#### Scenario: Following links to change, archive, or config artifacts
- **WHEN** a Markdown document contains relative links to an active change artifact, an archived change artifact, or `openspec/config.yaml`
- **THEN** activating each link selects the corresponding item in Changes, Archive, or Specs, switches to that artifact tab in Markdown view, and keeps Main focused

#### Scenario: Navigating to a filter-hidden OpenSpec target
- **WHEN** the target panel has an active `/` filter that hides the linked spec or change and the user activates the link
- **THEN** the viewer temporarily reveals and selects that target item and opens the linked artifact tab

#### Scenario: Following a cross-spec link inside a linked worktree
- **WHEN** the user is reading an artifact from a linked Git worktree and activates a relative link to another OpenSpec file in that worktree
- **THEN** the viewer resolves the path inside that worktree and navigates to the corresponding item and tab in the combined repository view

#### Scenario: Navigating back and forward restores location and scroll offset
- **WHEN** a user scrolled down `spec-a` follows a link to `spec-b`, then presses `backspace` or `ctrl+o` (or `alt+left`)
- **THEN** the viewer returns to `spec-a` on its prior tab and vertical scroll offset
- **AND** pressing `alt+right` moves forward again to `spec-b`

#### Scenario: Navigating back from a link followed in Activity view
- **WHEN** a user is reading a captured Activity version, follows an in-app link to a main spec, and presses `backspace` or `ctrl+o`
- **THEN** the viewer returns to the previously viewed Activity entry and version at its prior scroll offset

#### Scenario: Navigating back skips deleted targets gracefully
- **WHEN** a previously visited target in navigation history was deleted on disk and the user presses `backspace` or `ctrl+o`
- **THEN** the viewer skips the missing entry to the next valid history location (or leaves the current view intact without crashing if none remain)

### Requirement: Markdown fragment heading anchor navigation
Activating a same-document `#fragment` link or a cross-file OpenSpec link with a `#fragment` (`path.md#heading`) SHALL resolve the fragment case-insensitively against the target document's Markdown heading IDs (including duplicate-heading suffixes) and scroll the main pane directly to that heading's rendered row, accounting for any prepended table of contents. If the target heading does not exist, the viewer SHALL report an error while remaining usable.

#### Scenario: Same-document fragment link scrolls to heading
- **WHEN** a user activates `[Architecture](#architecture)` in a Markdown document containing a `## Architecture` heading
- **THEN** the main pane scrolls directly to the rendered `## Architecture` heading row and records the previous scroll position in navigation history

#### Scenario: Cross-file link with fragment opens target and scrolls to heading
- **WHEN** a user activates `[Keyboard selection](../tui-text-selection/spec.md#requirement-keyboard-selection)`
- **THEN** the viewer switches to `tui-text-selection`'s `spec.md` tab in Markdown view and scrolls directly to that requirement heading's rendered row

#### Scenario: Duplicate headings resolve distinct anchor IDs
- **WHEN** a Markdown document contains two `## Overview` headings and the user activates links to `#overview` and `#overview-1`
- **THEN** `#overview` scrolls to the first heading and `#overview-1` scrolls to the second heading

#### Scenario: Missing fragment heading reports an error cleanly
- **WHEN** a user activates `[Missing](#does-not-exist)` in the current document
- **THEN** the viewer keeps the current scroll position and displays an error stating that the heading was not found
- **WHEN** a user activates `../other/spec.md#does-not-exist` where `../other/spec.md` exists
- **THEN** the viewer opens `../other/spec.md` and displays an error stating that the heading was not found

### Requirement: Keyboard Markdown link picker
When the active document contains rendered Markdown links, pressing `L` SHALL open a centered Link Picker showing each link's label, destination, and kind badge, pre-selecting the first link at or below viewport top. Users SHALL move with `j`/`k`/arrows/`g`/`G`/wheel, open with `enter`/`l`/`right`/`1`–`9`/click, and close with `esc`/`L`/outside click. Without links, `L` SHALL be a no-op. Contextual footer hints SHALL advertise `L links` and `backspace back` when applicable.

#### Scenario: Opening and activating a link from the keyboard Link Picker
- **WHEN** the active Markdown document contains links and the user presses `L`
- **THEN** a centered Link Picker modal opens listing the document's links in order with their labels, destinations, and kind badges
- **AND** pressing `enter` (or `1`–`9`, or left-clicking a row) closes the modal and activates the chosen link using the same in-app, `#fragment`, editor, or browser routing as Ctrl+click

#### Scenario: Pre-selecting the first visible link when scrolled
- **WHEN** the user is scrolled past earlier links in a long Markdown document and presses `L`
- **THEN** the Link Picker pre-selects the first link appearing at or below the current viewport top

#### Scenario: Dismissing the Link Picker leaves view unchanged
- **WHEN** the Link Picker is open and the user presses `esc`, `L`, or left-clicks outside the modal
- **THEN** the Link Picker closes without navigating or modifying scroll position

#### Scenario: Pressing L on a document without links or non-Markdown view
- **WHEN** the active view is a diff, `Problems`, `History`, `config.yaml`, or a Markdown document containing no links and the user presses `L`
- **THEN** no modal opens and the current view remains unchanged

#### Scenario: Link Picker fits narrow terminals and footer advertises link shortcuts
- **WHEN** the user opens the Link Picker in a 60×16 terminal
- **THEN** rows truncate cleanly with ellipsis and modal footer hints fit whole tokens without clipping
- **AND** when reading a Markdown document with links or non-empty navigation history, contextual footer hints include `L links` and `backspace back` as space permits

### Requirement: Change metadata YAML tab
When a change has a readable `.openspec.yaml`, the main pane SHALL include a `.openspec.yaml` tab after its Markdown artifacts (and before any `Problems` tab) rendered as read-only syntax-highlighted YAML with no table of contents. The tab SHALL support scroll memory, `d`/`D` diffing, `e` external editor launch, mouse/keyboard selection, and in-app link targeting without mutating the file.

#### Scenario: Viewing and diffing .openspec.yaml
- **WHEN** a change has `.openspec.yaml` and the user cycles to or clicks the `.openspec.yaml` tab
- **THEN** the main pane renders `.openspec.yaml` with YAML syntax highlighting and no table of contents
- **AND** pressing `d` in a Git repository with uncommitted edits to `.openspec.yaml` displays its GitLab MR-style diff

#### Scenario: Scaffold-only change with only .openspec.yaml
- **WHEN** a newly scaffolded change contains only `.openspec.yaml` and no Markdown artifacts yet
- **THEN** the main pane shows the `.openspec.yaml` tab immediately instead of an empty-artifacts placeholder

### Requirement: Workspace view configuration in Specs
In an OpenSpec Workspace where `.openspec-workspace/view.yaml` exists and no `config.yaml` or `config.yml` exists, the Specs list SHALL expose `view.yaml` first as the workspace configuration row with read-only YAML rendering, scroll memory, diffing, and editor support matching project `config.yaml`.

#### Scenario: Opening workspace view.yaml from Specs
- **WHEN** a workspace contains `.openspec-workspace/view.yaml` and no `config.yaml`
- **THEN** `view.yaml` appears first in Specs and opens as read-only syntax-highlighted YAML in the main pane
