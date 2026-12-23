# Proposal

## Why

Finding an item or passage becomes difficult as a repository accumulates OpenSpec artifacts and Activity. Users need to narrow the current list and locate visible document text while agents continue editing.

## What Changes

- Filter each navigation list independently, retaining its query per session and indicating active filters.
- Search rendered artifact text across the current repository and its linked worktrees, with results that open and highlight the matching passage.
- Update matches during live refreshes and keep navigation predictable when items change.

## Capabilities

### New Capabilities

- `tui-search-and-filter`: List filtering and repository-wide search of visible artifact text.

### Modified Capabilities

## Impact

The TUI gains `/` for list filtering and `ctrl+f` for repository content search. Help and contextual hints describe the controls. No CLI flags change. The behavior applies on macOS, Linux, and Windows and remains available without Git, with linked-worktree results when Git is available.

Search uses viewer data without modifying the watched OpenSpec directory. Cross-session search, regular expressions, editing, and persistent search history are out of scope.
