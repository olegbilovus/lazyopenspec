# tui-document-viewing Specification

## Purpose
Defines how the main pane displays artifacts, project and workspace config, and change metadata, and how viewers navigate tabs and open files or Markdown links.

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

### Requirement: Project and workspace config in Specs
The Specs list SHALL put a selectable `config.yaml` or `config.yml` row first when present (or `.openspec-workspace/view.yaml` as `view.yaml` in an OpenSpec Workspace when neither project config exists), with no requirement counts, pending-delta markers, or problem/conflict markers. Its read-only YAML SHALL appear in one tab with file name and edited time, supporting scroll memory, `d` diff, `e` editor, `r` reload, selection, and `z` zoom without ever mutating the file.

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

#### Scenario: Opening workspace view.yaml from Specs
- **WHEN** a workspace contains `.openspec-workspace/view.yaml` and no `config.yaml`
- **THEN** `view.yaml` appears first in Specs and opens as read-only syntax-highlighted YAML in the main pane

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
