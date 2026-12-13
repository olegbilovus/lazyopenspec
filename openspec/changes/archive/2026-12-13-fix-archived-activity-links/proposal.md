# Proposal

## Why

When an active change is archived while `lazyopenspec` is running, earlier Activity history entries for that change (`new change`, `proposal.md`, `design.md`, `tasks.md`, and `specs/<capability>/spec.md`) still reference the old active change in the Changes panel. Selecting or pressing `enter` on those entries fails silently (or jumps focus to an unrelated list) instead of opening the archived artifact or falling back to the synced spec.

## What Changes

- Re-link prior active-change (`ItemChange`) entries in Activity history to the archived change (`ItemArchive`, using the archived change ID) when an archive event arrives, preserving each event's original artifact path (`Rel`) so peeking and jumping open the exact archived file tab.
- Add fallback resolution when peeking or jumping to an Activity entry whose original active change is gone: look up the newest matching archived change by name in Archive, and for delta-spec events (`specs/<capability>/spec.md`) whose file is not present in Changes or Archive, fall back to the main spec in Specs (`openspec/specs/<capability>/spec.md`).
- Prevent `jumpTo` (`enter`/`l`/`right` in Activity) from shifting focus away from Activity when an event's target no longer exists in Changes, Archive, or Specs.
- Refresh the main pane preview automatically if the currently highlighted Activity event is re-linked while Activity has focus.

### Out of Scope

- Mutating or moving files in `openspec/` (the viewer remains strictly read-only).
- Persisting Activity history across viewer restarts.
- Changing how `spec.Diff` generates new events or how archive directories are parsed.

## Capabilities

### New Capabilities

### Modified Capabilities
- `tui-navigation-and-layout`: Update `Activity peeking and jumping` so historical change events remain previewable and jumpable after archiving (opening the archived file in Archive, falling back to Specs for missing delta specs, and keeping focus in Activity when a target no longer exists).

## Impact

- **Code:** `internal/ui/model.go` and new/updated unit tests in `internal/ui/`.
- **Keyboard shortcuts:** None (preserves existing `enter`/`l`/`right` Activity jump behavior).
- **CLI flags:** None.
- **Cross-platform (macOS, Linux, Windows):** Pure in-memory UI state and path matching (`spec.ArchiveName`, `strings.CutPrefix`/`strings.CutSuffix` on slash-normalized `Rel`); identical across all platforms.
- **Dependencies:** None.
