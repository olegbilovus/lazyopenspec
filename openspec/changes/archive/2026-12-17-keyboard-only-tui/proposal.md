# Proposal

## Why

Keyboard users can browse artifacts and inspect conflicts, but selecting text to copy requires a mouse drag. Opening Problems from a list also takes several steps through file tabs, while the conflict marker opens it in one click.

## What Changes

- Add a keyboard selection mode for rendered Markdown and diffs. Use `V` to enter, arrow keys to select, `y` to copy, and `Esc` to cancel. Keep mouse selection and its automatic copy behavior.
- Add `p` to open Problems directly for the selected change or spec when it has validation diagnostics or conflicts.
- Document both shortcuts in Help, contextual footer hints, and the README. Verify the review workflow using only keys in a compact terminal.

## Capabilities

### New Capabilities

### Modified Capabilities

- `tui-navigation-and-layout` — keyboard text selection and direct keyboard access to Problems.

## Impact

- Updates TUI input handling, document selection, Problems navigation, Help, and UI tests. The shortcuts apply on macOS, Linux, and Windows and use the existing clipboard integration.
- The viewer remains read-only. Repository-wide review, jump-to-line, changes to the CLI, and clipboard backend changes are outside this proposal.
