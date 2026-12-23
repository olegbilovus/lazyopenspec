# tui-navigation-and-layout Specification

## Purpose
Covers the interactive terminal user interface: panels, keyboard and mouse navigation, markdown and tab viewing, follow mode, activity peeking/jumping, responsive portrait layout, sorting, external editing, and help.

## Requirements

### Requirement: Four-panel layout and focus switching
The viewer SHALL display four list panels (`[1] Changes`, `[2] Specs`, `[3] Archive`, `[4] Activity`), a main detail pane (`[0]`), a status header, and a context-sensitive footer. Users SHALL switch focus via `tab`/`shift+tab`, `1`-`4`/`0`, `enter`/`l`/`right` (list to main pane), and `esc`/`h`/`left` (main pane back to the driving list), and quit via `q` or `ctrl+c`. When a document selection is active, pressing `esc` SHALL clear the selection first rather than leaving the main pane.

#### Scenario: Returning from main pane to driving list
- **WHEN** the user focuses Specs (`2`), opens the main pane (`enter`), and presses `esc` or `h` with no active selection
- **THEN** focus returns to the Specs panel

#### Scenario: Pressing esc with an active document selection
- **WHEN** the user has text selected in the main pane and presses `esc`
- **THEN** the selection is cleared and focus remains in the main pane
- **AND** pressing `esc` a second time returns focus to the driving list panel

#### Scenario: Browsing in a short stacked layout
- **WHEN** the terminal is 60×16 in portrait mode and the user clicks Specs in the section switcher or presses `2`
- **THEN** the switcher displays all four section choices and Specs is the only expanded list
- **AND** Specs has focus and at least one row is visible if the list has items
- **AND** moving the list selection updates the visible full-width detail preview while focus stays on Specs
- **AND** an edit to the previewed artifact appears after the next successful reload

### Requirement: List movement and viewport scrolling
Users SHALL move list selections or scroll the focused main pane using `j`/`k`/arrows and `g`/`G`/`home`/`end`, and SHALL be able to scroll the main pane by half a page from any panel using `J`/`K`/`ctrl+d`/`ctrl+u`/`pgdown`/`pgup`.

#### Scenario: Scrolling the main pane while a list panel is focused
- **WHEN** focus is on the Changes panel and the user presses `J` or `ctrl+d`
- **THEN** the main pane scrolls down by half a page while focus remains on the Changes panel

### Requirement: Main pane metadata and markdown rendering
The full detail header SHALL display item metadata above the viewport (for changes: name, schema, edited/archived time, proposal summary, completion chips, task progress, and delta counts; for specs: title, edited time, purpose, requirement/scenario counts, and pending deltas). The main pane SHALL render the active file as markdown adapted to the terminal's light or dark background in both full and compact layouts.

#### Scenario: Viewing a selected change
- **WHEN** a change with `proposal.md` and `tasks.md` is selected
- **THEN** the main pane displays its metadata header and renders the active artifact as terminal markdown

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

### Requirement: Per-view scroll memory
The viewer SHALL preserve the vertical scroll offset independently per target item, file tab, and diff mode so live file edits and tab switches do not reset the user's reading position.

#### Scenario: Live edit preserves scroll position
- **WHEN** the user is scrolled halfway down `design.md` and an agent saves an edit to `design.md`
- **THEN** the main pane re-renders the updated markdown while maintaining the user's vertical scroll offset

### Requirement: Change list indicators and sorting
Each row in the Changes and Archive lists SHALL display `PDST` presence indicators (for proposal, design, spec deltas, and tasks), task progress counts (and a compact progress bar when width permits), and archive dates (`MM-DD`) on archived rows. Pressing `s` SHALL toggle Changes sorting between lexicographical name order and most-recently-edited order while keeping the currently selected change selected and indicating `(recent)` in the Changes panel title.

#### Scenario: Toggling sort order preserves selection
- **WHEN** a change is selected in the Changes panel and the user presses `s`
- **THEN** the Changes list re-sorts by most recent modification time, the title shows `[1] Changes (recent)`, and the same change remains selected

### Requirement: Follow mode
When follow mode is enabled (via `--follow` or toggled with `f`/`F`), the header SHALL show `FOLLOW` and each incoming snapshot containing events SHALL move the selection and active tab to the most recent event's item and artifact. Follow mode SHALL preserve main pane focus if the user is already focused on the main pane.

#### Scenario: Agent edits an artifact while follow mode is active
- **WHEN** follow mode is enabled and an agent edits `tasks.md` in a different change
- **THEN** the viewer selects that change in the Changes panel and opens its `tasks.md` tab in the main pane

### Requirement: Activity peeking and jumping
When the user focuses or moves through Activity, the main pane SHALL preview the selected entry (or expanded child version) without moving focus away from Activity. When a change is archived, its earlier Activity entries and captured versions SHALL re-link to the archived change (opening the exact artifact tab, or falling back to Specs for a missing delta spec). Pressing `enter`, `l`, or `right` SHALL jump focus to the resolved panel, or keep focus in Activity if the target no longer exists.

#### Scenario: Peeking and jumping from Activity
- **WHEN** the user selects an activity event for `specs/auth/spec.md` in Activity
- **THEN** the main pane previews that artifact while focus stays on Activity
- **AND** pressing `enter` moves focus to the Changes panel with that change selected

#### Scenario: Peeking and jumping to a prior event after the change is archived
- **WHEN** an active change has earlier Activity entries (such as `tasks.md` or `specs/auth/spec.md`) and is subsequently archived
- **THEN** selecting one of those earlier entries previews the archived change in the main pane with that artifact tab open
- **AND** pressing `enter` moves focus to the Archive panel with the archived change selected

#### Scenario: Fallback to main spec when delta artifact is absent from Changes and Archive
- **WHEN** an Activity entry references a delta spec `specs/auth/spec.md` whose change or archived delta artifact is no longer present, while `openspec/specs/auth/spec.md` exists
- **THEN** selecting that entry previews `auth` in Specs and pressing `enter` jumps focus to the Specs panel

#### Scenario: Jumping on an entry whose target was removed
- **WHEN** an Activity entry references a removed change or spec that exists in neither Changes, Archive, nor Specs and the user presses `enter`
- **THEN** focus remains in the Activity panel instead of jumping to an unrelated list

### Requirement: Expandable Activity versions and historical viewing
Selecting or clicking a grouped file entry in Activity SHALL display its latest captured version in the main pane and expand its available versions (`vN` down to `v1`, with timestamps) directly underneath it in the Activity menu. Moving to or clicking a child version row SHALL render that specific historical version in the main pane with a version indicator (such as `[v2 of 3]`).

#### Scenario: Selecting an Activity file expands its versions
- **WHEN** `tasks.md` has 3 captured versions in Activity and the user selects or clicks its Activity row
- **THEN** the main pane shows `v3` (latest)
- **AND** child rows for `v3`, `v2`, and `v1` expand underneath it in the Activity list

#### Scenario: Viewing an older version from the expanded Activity list
- **WHEN** the user moves to or clicks `v2` under an expanded Activity file entry
- **THEN** the main pane renders the captured `v2` content and indicates `[v2 of 3]`

### Requirement: Activity version diff mode
In Activity, `d` SHALL toggle in-memory version diff mode (Step default: `v(K-1) → vK`), and `D` (or clicking the tab-bar `[diff: ...]` badge) SHALL toggle Step vs Total mode (enabling diff in Total mode if diff was off). In Total mode, regular files SHALL diff `v1` (oldest retained) to `vK`, while delta specs targeting an existing main spec SHALL project `vK` onto that main spec without deleting untouched requirements; `v1` of other files SHALL diff against empty content.

#### Scenario: Diffing the latest version against the previous version
- **WHEN** `proposal.md` has captured versions `v1`, `v2`, and `v3` and the user presses `d` on the Activity entry or `v3`
- **THEN** the main pane renders the Step diff from `v2` to `v3` without requiring git

#### Scenario: Toggling Total session diff on a multi-version file
- **WHEN** `proposal.md` has captured versions `v1`, `v2`, and `v3` and the user presses `D` on `v3` (or clicks the `[diff: ...]` badge while diffing)
- **THEN** the main pane renders the cumulative diff from `v1` to `v3`
- **AND** pressing `D` again switches back to the Step diff `v2` to `v3`

#### Scenario: Diffing v1 of a delta spec against an existing main spec
- **WHEN** a change creates `specs/user-auth/spec.md` (`v1`) containing an `ADDED` or `MODIFIED` requirement while `openspec/specs/user-auth/spec.md` has other untouched requirements, and the user presses `d` on that Activity entry
- **THEN** the main pane diffs the existing main spec against the projected spec with the delta applied
- **AND** untouched requirements in the main spec are not shown as deleted

#### Scenario: Toggling Total diff on a multi-version delta spec projects latest version onto main spec
- **WHEN** a delta spec `specs/user-auth/spec.md` has captured versions `v1`, `v2`, and `v3` targeting existing `openspec/specs/user-auth/spec.md`, and the user presses `D` on `v3`
- **THEN** the main pane projects `v3` onto `openspec/specs/user-auth/spec.md` and diffs against it without marking untouched requirements as deleted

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

### Requirement: Portrait vertical stack layout
In portrait mode, navigation SHALL stack above the full-width main pane, taking about one third of body height. Under `--portrait auto`, portrait mode SHALL activate at 84 columns or fewer and return side-by-side above 84 columns. The viewer SHALL honor `--portrait always` and `--portrait never`. Pressing `v` SHALL cycle pinned portrait, pinned landscape, and `auto` (flipping on the first press from `auto`) with a brief footer notice (`Layout: portrait`, `Layout: landscape`, or `Layout: auto`).

#### Scenario: Auto portrait mode in a narrow tall terminal
- **WHEN** portrait mode is `auto` and the terminal resizes to 80 columns by 50 rows
- **THEN** the list panels stack above the main pane taking one third of the body height

#### Scenario: Crossing the Auto breakpoint while reading a diff
- **WHEN** the user is reading an artifact diff in Auto mode and resizes from 85×24 to 84×24 and back
- **THEN** the panes stack at 84 columns and return to side by side at 85 columns
- **AND** the same list item, focused pane, artifact tab, and diff mode remain active
- **AND** the document restores its scroll offset within the bounds of the reflowed content

#### Scenario: Honoring explicit layout overrides
- **WHEN** the terminal resizes across the Auto breakpoint with an explicit or manually pinned layout
- **THEN** the layout follows the override until the user toggles it

#### Scenario: Cycling layout modes with v and returning to auto
- **WHEN** the viewer starts in `auto` on a 120×40 terminal and the user presses `v` three times
- **THEN** the first press switches to pinned portrait and shows `Layout: portrait` in the footer
- **AND** the second press switches to pinned landscape and shows `Layout: landscape` in the footer
- **AND** the third press returns to `auto` and shows `Layout: auto` in the footer so subsequent resizes across 84 columns switch automatically again
- **WHEN** the viewer starts in `auto` on a 70×30 terminal and the user presses `v` three times
- **THEN** the presses cycle pinned landscape (`Layout: landscape`), pinned portrait (`Layout: portrait`), and `auto` (`Layout: auto`)

### Requirement: Panel squashing and main pane zoom
At normal height when all four list panels fit their items, surplus sidebar rows SHALL be distributed proportionally by panel share rather than assigned to the focused panel, keeping panel heights stable across focus changes. When vertical space is constrained, unfocused lists SHALL squash to one row or title (or use the compact section switcher in short stacked layouts). Pressing `z` SHALL toggle zooming the main pane to fill the body.

#### Scenario: Zooming the main pane
- **WHEN** the user presses `z`
- **THEN** the list panels hide and the main pane expands to the full body width and height
- **AND** pressing `z` again restores the layout appropriate to the current terminal size and portrait setting

#### Scenario: Proportional focus-stable sidebar heights in empty or small repositories
- **WHEN** a repository has 0 or 1 active changes at a normal terminal height (such as 120×40)
- **THEN** surplus vertical rows are distributed proportionally across Changes, Specs, Archive, and Activity instead of expanding the empty or single-item focused list to fill the sidebar
- **AND** switching focus between Changes, Specs, Archive, Activity, and the main pane keeps sidebar panel heights unchanged

### Requirement: Manual reload, external editor, help overlay, and mouse controls
The viewer SHALL support forcing reload via `r`, opening the active file in `$VISUAL`/`$EDITOR`/`vi` via `e` when in `PATH`, toggling the centered Session Switcher (`x` or header pill), Theme Picker (`t`), and scrollable Help modal (`?`), left-clicking panels/rows/tabs/chips, drag-selecting text, and wheel scrolling or tab cycling. The `?` Help modal SHALL scroll via `j`/`k`/arrows/`g`/`G`/`ctrl+d`/`ctrl+u`/wheel and close via `esc`, `?`, `q`, or outside click.

#### Scenario: Opening the active artifact in an external editor
- **WHEN** the user presses `e` while a file tab is active and an editor is available in `PATH`
- **THEN** the viewer suspends the TUI and launches `$VISUAL` (or `$EDITOR`, or `vi` if neither is set) with the active tab's file path

#### Scenario: Dismissing help overlay
- **WHEN** the user opens help with `?` and presses `esc`, `?`, `q`, or left-clicks outside the centered modal
- **THEN** the help modal closes without executing another navigation command

#### Scenario: Scrolling the help modal in a short terminal
- **WHEN** the user opens `?` Help in a short terminal where not all keybindings fit and presses `j` or scrolls the mouse wheel down
- **THEN** the help modal scrolls downward to reveal the remaining keybindings and legend while keeping the underlying UI visible around it

### Requirement: Document viewport drag selection
Left-clicking and dragging inside the main pane document viewport SHALL highlight text strictly within the document content area in both markdown and diff views, ignoring box borders and adjacent list panels. Dragging past the top or bottom viewport edge or scrolling the mouse wheel while dragging SHALL scroll the document and extend the selection. A plain click without dragging SHALL clear any prior selection without modifying the clipboard.

#### Scenario: Dragging across multiple lines in landscape layout
- **WHEN** the user left-clicks and drags across three lines inside the main pane document viewport while side panels are visible
- **THEN** only the dragged character range inside the document viewport is highlighted
- **AND** no text from borders or side panels is included in the selection

#### Scenario: Dragging past the bottom edge of the viewport
- **WHEN** the user holds the left mouse button and drags below the bottom edge of the document viewport
- **THEN** the viewport scrolls downward and extends the highlighted selection

#### Scenario: Clicking without dragging
- **WHEN** a selection is active and the user left-clicks once inside the document viewport without moving the pointer
- **THEN** the existing selection is cleared
- **AND** the clipboard is not modified

### Requirement: Auto-copy on release and copy feedback
Releasing the left mouse button after a non-empty drag selection SHALL copy the selected plain text (with ANSI styling stripped and trailing line padding trimmed) to the clipboard, keep the selection highlighted until cleared, and display brief copy confirmation in the footer. Pressing `y` while a selection is active SHALL copy the selected text again and refresh the confirmation.

#### Scenario: Releasing a drag selection copies plain text
- **WHEN** the user drags across styled markdown or diff text and releases the left mouse button
- **THEN** the plain text of the selected range is written to the clipboard without ANSI escape sequences or trailing padding spaces
- **AND** the selection remains highlighted and the footer shows brief copy confirmation

#### Scenario: Re-copying an active selection with y
- **WHEN** a selection is highlighted in the main pane and the user presses `y`
- **THEN** the selected plain text is copied to the clipboard again and the footer shows brief copy confirmation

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

### Requirement: Selection cancellation on content or view changes
Any active document selection SHALL be cleared automatically when the viewed file is updated on disk and re-rendered in the TUI, or when the user switches target item, file tab, diff mode, or resizes the terminal.

#### Scenario: Agent edits the viewed file while text is selected
- **WHEN** the user has text highlighted in `tasks.md` and an agent saves an edit that reloads `tasks.md` in the TUI
- **THEN** the updated document renders with the active selection cleared

#### Scenario: Switching file tabs clears selection
- **WHEN** the user has text highlighted in `proposal.md` and presses `]` to switch to `design.md`
- **THEN** the selection is cleared

### Requirement: Multi-session background polling and unread tracking
The viewer SHALL support multiple open directory sessions in memory, each maintaining independent snapshots, git status, Activity version history, tabs, and scroll positions. Background sessions SHALL continue stat-based polling so live edits update their Activity history and increment an unread counter and last-activity summary without moving focus or triggering Follow mode on the active session. Switching to a session SHALL clear its unread counter.

#### Scenario: Background session receives edits while viewing another session
- **WHEN** sessions A and B are open, the user is viewing session A, and an agent edits `tasks.md` in session B
- **THEN** session B records the edit in its Activity version history and increments its unread count
- **AND** the active view stays on session A while the header indicates unread activity in other sessions

#### Scenario: Switching to a session clears its unread count
- **WHEN** session B has 3 unread edits and the user switches to session B
- **THEN** session B's unread count resets to 0 and its preserved tabs, scroll state, and Activity history are shown

### Requirement: Session switcher overlay and session management
Pressing `x` (or clicking the header session badge with 2+ sessions) SHALL open a centered Session Switcher showing active (`*`), unread (`●`), repo name, path, change count (`N local` in multi-worktree groups, `N active` otherwise), unread count, and last activity. Users SHALL switch via `j`/`k`/arrows + `enter`, `1`–`9`, or click, add via `a`, close via `d` (keeping >=1 open), and close via `esc`/`x`/outside click. Narrow widths SHALL fit whole footer hints in priority order.

#### Scenario: Switching sessions via overlay keyboard or click
- **WHEN** the user opens the Session Switcher with `x` and clicks or presses `enter` on another session
- **THEN** the modal closes, the viewer switches to that session, and the window title updates to that repository

#### Scenario: Adding a directory session from the overlay
- **WHEN** the user presses `a` inside the Session Switcher, enters a valid directory path (with optional `~`), and presses `enter`
- **THEN** the viewer resolves its OpenSpec root, adds it (or switches to it if already open), begins polling it, and switches to it

#### Scenario: Closing a session keeps at least one open
- **WHEN** two sessions are open and the user presses `d` on a session inside the Session Switcher
- **THEN** that session is removed and the remaining session stays active
- **AND** pressing `d` when only one session remains leaves that session open

#### Scenario: Clicking outside the Session Switcher closes it
- **WHEN** the Session Switcher modal is open over the live UI and the user left-clicks outside its bounds
- **THEN** the Session Switcher closes without changing the active session

#### Scenario: Local change counts on linked worktree sessions
- **WHEN** a repository has linked worktrees alongside a separate single-checkout repository and the user opens the Session Switcher with `x`
- **THEN** each linked worktree row displays its per-worktree count as `N local`
- **AND** the single-checkout repository row displays its count as `N active`

#### Scenario: Whole footer hints in narrow Session Switcher
- **WHEN** the user opens the Session Switcher with `x` in a 60×16 terminal
- **THEN** the modal footer shows whole hints without mid-token ellipsis truncation, retaining `enter switch`, `a add dir`, `d close` (when 2+ sessions are open), and `esc/x close`

### Requirement: Built-in color themes and live-preview Theme Picker
The viewer SHALL provide seven built-in themes (`default`, `matte-industrial`, `catppuccin-mocha`, `tokyo-night`, `gruvbox`, `nord`, `dracula`) inheriting the terminal background with clear contrast between `<15s` and `<2m` freshness dots. Pressing `t` SHALL open a centered Theme Picker with swatches and `*` marker, live-previewing on `j`/`k`/arrows/wheel, confirming via `enter`/`1`–`7`/click, reverting on `esc`/`t`/outside click, and fitting whole footer hints at narrow widths.

#### Scenario: Live preview and confirmation in the Theme Picker
- **WHEN** the user presses `t`, moves to `matte-industrial` with `j`, and presses `enter` (or clicks it)
- **THEN** the viewer previews `matte-industrial` as the cursor moves onto it
- **AND** confirming closes the overlay and keeps `matte-industrial` active, re-rendering markdown and diffs with the new palette

#### Scenario: Canceling the Theme Picker reverts to the prior theme
- **WHEN** the viewer is using `default`, the user presses `t`, moves down to preview `matte-industrial`, and presses `esc` or `t`
- **THEN** the overlay closes and the active theme reverts to `default`

#### Scenario: Quick-jumping to a theme by number
- **WHEN** the Theme Picker is open and the user presses `2`
- **THEN** the viewer applies the second theme (`matte-industrial`) and closes the overlay

#### Scenario: Distinguishable freshness dot contrast in dark themes
- **WHEN** the viewer renders in dark mode using any built-in theme (including `default`, `gruvbox`, and `dracula`)
- **THEN** the `<15s` freshness dot color is noticeably brighter than the `<2m` dot color so recently edited items stand out clearly in lists and the Help legend

#### Scenario: Whole footer hints in narrow Theme Picker
- **WHEN** the user opens the Theme Picker with `t` in a 60×16 terminal
- **THEN** the modal footer fits whole hints without truncating `esc/t cancel` mid-token

### Requirement: Validation problem indicators
The viewer SHALL show a chip in the detail header of a change or main spec that has validation problems, `✗ N` when any is an error and `! N` when all are warnings, where N is the number of problems. Clicking it SHALL open the `Problems` tab. The top header SHALL show the total error count across active changes and main specs when it is above zero, and "ready to archive" SHALL count only changes whose tasks are all complete and that have no errors. The Help legend SHALL describe the chip.

#### Scenario: Chip on a change with problems
- **WHEN** a change has two problems
- **THEN** its header shows `✗ 2`
- **AND** left-clicking it focuses the main pane and opens the Problems tab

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

### Requirement: Compact status header and footer
At constrained widths, the header SHALL shorten the repository path to a repository name and omit lower-priority status fields to make room for repository identity, nonzero conflict and error counts, and the clickable session switcher when present. The footer SHALL fit whole hints, retaining Help and the actions most relevant to the focused view as space permits. Copy confirmation and error feedback SHALL remain visible when active.

#### Scenario: Narrow header with conflicts, errors, and multiple sessions
- **WHEN** a 60-column terminal shows a repository with a long path, conflicts, validation errors, and multiple sessions
- **THEN** the header shows the repository name or its shortened form, conflict and error counts, and a session indicator that opens the Session Switcher when clicked

#### Scenario: Shortening contextual hints
- **WHEN** the footer cannot fit the full hint set while the Problems tab has focus
- **THEN** it retains `? help` and `enter` to open the selected problem's file when both fit, and omits whole lower-priority hints

### Requirement: Compact detail header
When a stacked layout has limited height, the detail pane SHALL use fewer header rows to give more space to the document. It SHALL retain the item identity, artifact tabs, and applicable Problems and conflict actions. When the Problems tab is open in compact layout for an item that has only conflicts (and no validation problems), the Problems body SHALL omit the redundant top `N conflicts` summary line because the compact detail header already displays it.

#### Scenario: Opening Problems from a compact preview
- **WHEN** a selected change has validation problems or conflicts in a 60×16 stacked layout
- **THEN** the detail pane shows the change identity once, the artifact tab bar, and the applicable diagnostic controls alongside a visible document viewport
- **AND** clicking a visible diagnostic control opens the Problems tab

#### Scenario: Avoiding duplicate conflict summary in compact Problems view
- **WHEN** a change has 1 conflict and no validation problems in a 60×16 stacked layout and the user opens its Problems tab
- **THEN** the compact detail header shows `1 conflict`
- **AND** the Problems body begins directly with the conflict entry rather than repeating a `1 conflict` summary row

### Requirement: Keyboard document selection

In the focused main pane, `V` SHALL enter keyboard selection mode for selectable Markdown or diff content and show a cursor. Arrow keys SHALL move the cursor and scroll it into view. `Space` SHALL set the selection anchor at the cursor. Subsequent cursor movement SHALL extend or shrink the highlighted range.

#### Scenario: Select a passage in Markdown
- **WHEN** the user focuses a Markdown artifact, presses `V`, moves to the start of a passage, presses `Space`, and moves past the bottom of the viewport
- **THEN** the viewport scrolls to follow the cursor and highlights the range between the anchor and cursor

#### Scenario: Start near the current reading position
- **WHEN** the user presses `V` while viewing a scrolled document
- **THEN** the cursor starts at the first selectable character in the visible viewport when one is present

#### Scenario: View without selectable content
- **WHEN** the user presses `V` on Problems or an empty preview
- **THEN** the current view and its navigation remain active

### Requirement: Keyboard copy and cancellation

In keyboard selection mode, `y` SHALL copy the highlighted plain text using the same clipboard, highlighting, and copy feedback rules as mouse selection. `Esc` SHALL exit selection mode and clear the highlight while keeping focus in the main pane. A change of pane or document view, a resize, or an update to the viewed content SHALL also exit selection mode and discard its cursor and range.

#### Scenario: Copy one character
- **WHEN** the user presses `Space` on a character and then presses `y` without moving the cursor
- **THEN** that character is copied and the selection remains visible

#### Scenario: Copy a wrapped diff range
- **WHEN** the user presses `y` after selecting diff code across a hunk header and a soft-wrapped source line
- **THEN** the clipboard contains only plain diff code, with the wrapped segments joined and no line numbers, diff signs, or hunk header

#### Scenario: Copy before anchoring
- **WHEN** the user enters keyboard selection mode and presses `y` before setting an anchor
- **THEN** the clipboard stays as it was and the viewer shows no copy confirmation

#### Scenario: Cancel and return to the list
- **WHEN** the user presses `Esc` in keyboard selection mode, whether or not an anchor is set
- **THEN** the cursor and highlight clear while the main pane keeps focus
- **AND** a subsequent `Esc` returns to the driving list

#### Scenario: Live edit invalidates the range
- **WHEN** an agent edits the Markdown or diff content currently under keyboard selection
- **THEN** the updated view clears the cursor and range, and pressing `y` cannot copy the earlier selection

### Requirement: Direct keyboard access to Problems

Pressing `p` from Changes, Specs, or their main-pane preview SHALL focus the main pane and open the selected item's Problems tab when it has validation diagnostics or conflicts. If the item has no Problems tab, focus and the selected tab SHALL stay as they were.

#### Scenario: Open a linked worktree conflict in a compact terminal
- **WHEN** a keyboard user selects an affected change in a 60×16 layout and presses `p`
- **THEN** the Problems tab opens for that change and takes focus
- **AND** the user can choose a conflict source with the arrow keys and press `Enter` to open it in its own worktree

#### Scenario: Open a spec's validation diagnostics
- **WHEN** a keyboard user selects a spec with validation diagnostics and presses `p`
- **THEN** the Problems tab opens for that spec and takes focus

### Requirement: Discoverable keyboard review actions

Help SHALL list the shortcuts for keyboard selection, copying, cancellation, and opening Problems. The contextual footer SHALL advertise keyboard selection and Problems when applicable and when the hints fit. During keyboard selection it SHALL prioritize the keys for setting the anchor, copying, and cancelling.

#### Scenario: Find the keyboard controls in a compact terminal
- **WHEN** the user opens Help at 60×16 and scrolls through the bindings
- **THEN** both new actions and the keys needed to use them are readable

### Requirement: Sticky project config row in the Specs list
When the repository has a project config file, the Specs list SHALL show one config row above every spec, labeled with the config file name (`config.yaml` or `config.yml`). The row SHALL stay first regardless of scrolling, and SHALL be selectable like any other row. It SHALL NOT show requirement counts, `Δ` pending-delta markers, problem markers, or conflict markers. When no config file exists, the row SHALL be absent.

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

### Requirement: Project config in the main pane
Selecting the config row SHALL show the config file in the main pane as a single tab named after the file, with a detail header showing the file name and edited time. The main pane SHALL support the same scroll memory, `d` git diff, `e` external editor, `r` reload, drag and keyboard text selection, and `z` zoom as for a spec. The file SHALL be shown as read-only text and nothing in the viewer SHALL write to it.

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

### Requirement: Activate Markdown links
The Markdown preview SHALL visually distinguish links and activate a link on Ctrl+left-click when the terminal supplies the gesture. Ordinary clicks and drags SHALL retain their selection behavior.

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
