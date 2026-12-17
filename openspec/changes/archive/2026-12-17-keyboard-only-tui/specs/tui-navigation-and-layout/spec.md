# Spec Delta

## ADDED Requirements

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
