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
