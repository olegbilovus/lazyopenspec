## MODIFIED Requirements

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

## ADDED Requirements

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
