## ADDED Requirements

### Requirement: Resizable landscape sidebar split
In non-zoomed landscape mode, pressing `<` or `>` SHALL shrink or grow the sidebar width ratio between `25%` and `55%` (showing a brief footer notice) and pressing `=` SHALL reset it to the default automatic split. Left-clicking and dragging the vertical split border between the sidebar and main pane SHALL resize the sidebar smoothly within the same bounds. In portrait or zoomed mode, `<`, `>`, and `=` SHALL be no-ops. Help (`?`) SHALL document the resize controls.

#### Scenario: Resizing and resetting the sidebar split with keyboard shortcuts
- **WHEN** the viewer is in landscape mode (not zoomed) at 120×40 and the user presses `>` and `<`
- **THEN** the sidebar width grows and shrinks in bounded steps between 25% and 55% while showing a brief `Sidebar: N%` footer notice
- **AND** pressing `=` restores the default automatic sidebar width and shows `Sidebar: default`

#### Scenario: Dragging the landscape split border with the mouse
- **WHEN** the user left-clicks the vertical split border between the sidebar and main pane in landscape mode, drags horizontally, and releases
- **THEN** the sidebar width updates smoothly within 25%–55% without starting document text selection or selecting list rows
- **AND** releasing shows a brief `Sidebar: N%` footer notice

#### Scenario: Resize shortcuts are no-ops in portrait and zoom modes
- **WHEN** the viewer is in portrait mode or zoomed (`z`) and the user presses `<`, `>`, or `=`
- **THEN** the layout remains unchanged without error
