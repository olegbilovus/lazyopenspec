# Design

## Context

The main pane already maintains rendered document lines and diff row metadata. Mouse selection uses those rows to highlight and extract a range, and the clipboard command handles feedback. The Problems tab also has keyboard row navigation once it is open.

## Goals / Non-Goals

**Goals**

- Reuse the same text boundaries, extraction, and clipboard path for both input methods.
- Reuse the current Problems tab and source navigation, including sources from linked worktrees.

**Non-Goals**

- Editor-style motions, configurable shortcuts, and a new focus order for individual header controls.

## Decisions

1. **Use a selection mode within the main pane.** Pressing `V` starts with a cursor near the viewport's current scroll position. `Space` sets the anchor after the user positions the cursor. Route selection keys before ordinary navigation while the mode is active so left and right can move the cursor without leaving the pane. This keeps the current arrow behavior outside selection mode and avoids relying on modified arrow sequences.
2. **Use rendered document coordinates and the existing extraction path.** Move between complete displayed characters and use diff row metadata to skip chrome and gutter cells. Preserve a column target for vertical movement across rows of different lengths. Represent an unanchored cursor separately from an anchored single-character selection so the latter can copy without changing the existing plain-click behavior.
3. **Clear keyboard selection with the document lifecycle.** Share the existing invalidation points for edits, tab or item changes, diff changes, and resize. Also clear the mode when leaving the pane or when a mouse action takes over. Start with a new cursor when the user enters again so a range from one rendered view cannot apply to another.
4. **Route `p` to the existing Problems tab.** Use the current item's tabs to determine availability, focus the main pane, and preserve the current diff setting. A direct shortcut works even when the diagnostic chip or tab is outside the visible header. Existing tab cycling still reaches every artifact and pending delta.

## Risks / Trade-offs

- Wide and combined characters can span several display cells. Test cursor movement and copy across them so highlighting and clipboard text agree.
- The cursor can leave the viewport as a range grows. Scroll to expose its current position and keep the range anchored in document coordinates.
- Compact Help currently truncates long lines. Wrap descriptions as needed and include wrapped rows in the scroll bounds so the instructions remain readable at 60×16.
