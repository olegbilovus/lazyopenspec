# tui-text-selection Specification

## Purpose
Defines mouse and keyboard text selection, clipboard behavior, and copying from rendered diffs.

## Requirements

### Requirement: Mouse document selection
Dragging with the left button in the document viewport SHALL highlight only Markdown or diff text. Dragging above or below the viewport or using the wheel during a drag SHALL scroll and extend the range. A plain click or drag over no copyable text SHALL clear the selection, leave the clipboard unchanged, and show no copy confirmation or selection hints (`y copy`, `esc clear`).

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

### Requirement: Keyboard document selection
In the focused main pane, `V` SHALL enter keyboard selection mode for selectable Markdown or diff content and show a cursor. Arrow keys SHALL move the cursor and scroll it into view. `Space` SHALL set the selection anchor at the cursor. Subsequent cursor movement SHALL extend or shrink the highlighted range. Pressing `y` before setting an anchor SHALL leave the clipboard unchanged and show no copy confirmation.

#### Scenario: Select a passage in Markdown
- **WHEN** the user focuses a Markdown artifact, presses `V`, moves to the start of a passage, presses `Space`, and moves past the bottom of the viewport
- **THEN** the viewport scrolls to follow the cursor and highlights the range between the anchor and cursor

#### Scenario: Start near the current reading position
- **WHEN** the user presses `V` while viewing a scrolled document
- **THEN** the cursor starts at the first selectable character in the visible viewport when one is present

#### Scenario: View without selectable content
- **WHEN** the user presses `V` on Problems or an empty preview
- **THEN** the current view and its navigation remain active

#### Scenario: Copy one character
- **WHEN** the user presses `Space` on a character and then presses `y` without moving the cursor
- **THEN** that character is copied and the selection remains visible

#### Scenario: Copy before anchoring
- **WHEN** the user enters keyboard selection mode and presses `y` before setting an anchor
- **THEN** the clipboard stays as it was and the viewer shows no copy confirmation

### Requirement: Copying and clearing a document selection
Releasing a nonempty drag or pressing `y` on a selection SHALL copy plain text without ANSI styling or trailing padding, retain the highlight, and briefly confirm the copy in the footer. With a selection or keyboard selection cursor active, `esc` SHALL clear both and keep main pane focus. A subsequent `esc` SHALL return to the driving list. A pane, item, tab, diff mode, or content change, or a terminal resize, SHALL discard the cursor and range.

#### Scenario: Releasing a drag selection copies plain text
- **WHEN** the user drags across styled markdown or diff text and releases the left mouse button
- **THEN** the plain text of the selected range is written to the clipboard without ANSI escape sequences or trailing padding spaces
- **AND** the selection remains highlighted and the footer shows brief copy confirmation

#### Scenario: Re-copying an active selection with y
- **WHEN** a selection is highlighted in the main pane and the user presses `y`
- **THEN** the selected plain text is copied to the clipboard again and the footer shows brief copy confirmation

#### Scenario: Pressing esc with an active document selection
- **WHEN** the user has text selected in the main pane and presses `esc`
- **THEN** the selection is cleared and focus remains in the main pane
- **AND** pressing `esc` a second time returns focus to the driving list panel

#### Scenario: Cancel and return to the list
- **WHEN** the user presses `Esc` in keyboard selection mode, whether or not an anchor is set
- **THEN** the cursor and highlight clear while the main pane keeps focus
- **AND** a subsequent `Esc` returns to the driving list

#### Scenario: Agent edits the viewed file while text is selected
- **WHEN** the user has text highlighted in `tasks.md` and an agent saves an edit that reloads `tasks.md` in the TUI
- **THEN** the updated document renders with the active selection cleared

#### Scenario: Switching file tabs clears selection
- **WHEN** the user has text highlighted in `proposal.md` and presses `]` to switch to `design.md`
- **THEN** the selection is cleared

#### Scenario: Live edit invalidates the range
- **WHEN** an agent edits the Markdown or diff content currently under keyboard selection
- **THEN** the updated view clears the cursor and range, and pressing `y` cannot copy the earlier selection

### Requirement: Selection in diffs
Git and Activity diff selections SHALL highlight and copy only code, excluding gutters, separators, and signs. Drag endpoints in those columns SHALL snap to the first code character. File headers, dividers, and hunk bars SHALL add no highlight, text, or blank line. Copies SHALL join wrapped code rows without inserting newlines or padding, preserving source whitespace at wrap points and selected blank source lines.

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

#### Scenario: Copy a wrapped diff range
- **WHEN** the user presses `y` after selecting diff code across a hunk header and a soft-wrapped source line
- **THEN** the clipboard contains only plain diff code, with the wrapped segments joined and no line numbers, diff signs, or hunk header
