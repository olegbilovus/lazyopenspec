## ADDED Requirements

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

### Requirement: Selection cancellation on content or view changes
Any active document selection SHALL be cleared automatically when the viewed file is updated on disk and re-rendered in the TUI, or when the user switches target item, file tab, diff mode, or resizes the terminal.

#### Scenario: Agent edits the viewed file while text is selected
- **WHEN** the user has text highlighted in `tasks.md` and an agent saves an edit that reloads `tasks.md` in the TUI
- **THEN** the updated document renders with the active selection cleared

#### Scenario: Switching file tabs clears selection
- **WHEN** the user has text highlighted in `proposal.md` and presses `]` to switch to `design.md`
- **THEN** the selection is cleared

## MODIFIED Requirements

### Requirement: Four-panel layout and focus switching
The viewer SHALL display four list panels (`[1] Changes`, `[2] Specs`, `[3] Archive`, `[4] Activity`), a main detail pane (`[0]`), a status header, and a context-sensitive footer. Users SHALL switch focus via `tab`/`shift+tab`, `1`-`4`/`0`, `enter`/`l`/`right` (list to main pane), and `esc`/`h`/`left` (main pane back to the driving list), and quit via `q` or `ctrl+c`. When a document selection is active, pressing `esc` SHALL clear the selection first rather than leaving the main pane.

#### Scenario: Returning from main pane to driving list
- **WHEN** the user focuses Specs (`2`), opens the main pane (`enter`), and presses `esc` or `h` with no active selection
- **THEN** focus returns to the Specs panel

#### Scenario: Pressing esc with an active document selection
- **WHEN** the user has text selected in the main pane and presses `esc`
- **THEN** the selection is cleared and focus remains in the main pane
- **AND** pressing `esc` a second time returns focus to the driving list panel

### Requirement: Manual reload, external editor, help overlay, and mouse controls
The viewer SHALL support forcing a snapshot and git reload via `r`, opening the currently viewed file tab in `$VISUAL`, `$EDITOR`, or fallback `vi` via `e`, toggling a full-body keybinding and legend help overlay via `?` (dismissed by any key, including selection/copy shortcuts), selecting panels and rows via left-click, drag-selecting document text in the main viewport, and scrolling the pane under the pointer via mouse wheel.

#### Scenario: Opening the active artifact in an external editor
- **WHEN** the user presses `e` while a file tab is active
- **THEN** the viewer suspends the TUI and launches `$VISUAL` (or `$EDITOR`, or `vi` if neither is set) with the active tab's file path

#### Scenario: Dismissing help overlay
- **WHEN** the user opens help with `?` and then presses any key
- **THEN** the help overlay closes without executing that key as a navigation command
