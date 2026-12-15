# Proposal

## Why

Agents can draft overlapping OpenSpec changes in different directories or Git worktrees. LazyOpenSpec shows activity in those checkouts separately, so a change can overwrite another agent's scenario edit or target a spec that another agent is deleting without a visible warning.

## What Changes

- Discover linked worktrees of the same Git repository and show their active changes and specs together, with branch and worktree context on each item.
- Highlight overlapping OpenSpec operations within a checkout and across linked worktrees. Cover scenario edits and removals, requirement edits, removals and renames, and deletion of a main spec that another change targets.
- Show a conflict count in the repository header and indicators on the affected Changes and Specs rows. Use the Problems tab to explain each conflict and open both sources, including the diff for a deleted spec.
- Show the last directory name when the full path does not fit in the repository view. The Session Switcher opened with `x` shows the full directory path on every row, using wrapping when needed.

## Capabilities

### New Capabilities

- `worktree-conflicts` covers the combined repository view and detection, presentation, and navigation of conflicts across active OpenSpec changes and linked worktrees.

### Modified Capabilities

## Impact

- Git discovery, OpenSpec comparison, and terminal navigation are affected. Worktree discovery uses local Git metadata and the viewer continues to read the OpenSpec files directly.
- Existing shortcuts cover the new flow. `x` opens the Session Switcher, `[` and `]` cycle tabs, and `enter` opens a selected conflict source. The feature requires no new CLI flags.
- macOS, Linux, and Windows use the same path display rules and support directory names with spaces. A checkout without usable Git metadata still supports conflict checks among its local active changes.

### Out of scope

- Agent orchestration, editing or archiving on an agent's behalf, automatic conflict resolution, and changes to Git branches or worktrees.
- Discovering remote branches or grouping separate clones. Linked worktrees are identified by their shared local Git repository.
