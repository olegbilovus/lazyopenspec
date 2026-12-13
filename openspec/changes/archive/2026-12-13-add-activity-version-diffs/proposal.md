# Proposal

## Why

Currently, pressing `d` always runs `git diff HEAD`, which cannot show step-by-step edits made by agents during a live session (especially for newly drafted or repeatedly edited files), and the diff renderer only colors foreground text without line numbers, row background tints, or inline word highlights. Tracking in-memory file versions in Activity with expandable version entries and rendering both git diffs and Activity version diffs in a GitLab MR Changes style lets users inspect every incremental edit and compare delta specs against existing main specs directly in the TUI.

## What Changes

- Capture in-memory version snapshots of every touched file observed by Activity during a session (recording the pre-edit content as `v1` when an already-existing file is first edited, and appending `v2`, `v3`, … on each subsequent change).
- Group file-level Activity entries by file (newest-edited first) with a version count badge, and expand child version rows (`vN` down to `v1`) directly under the selected/clicked Activity item in the Activity menu while displaying the latest version (or the specifically selected version) in the main pane.
- Differentiate `d` diff behavior by context:
  - When viewing from **Specs**, **Changes**, or **Archive**: continue showing `git diff HEAD` for the active file tab.
  - When viewing from **Activity**: compute an in-memory diff of the selected version `vK` against its previous captured version `v(K-1)` (and for `v1` of a change's delta spec `specs/<cap>/spec.md` targeting an existing main spec, diff against `openspec/specs/<cap>/spec.md`; for `v1` of a brand-new non-spec file, diff against empty content).
- Upgrade diff rendering for both git diffs and Activity version diffs to a GitLab MR Changes presentation: file header bar with `+N -M` counts and diff-source badge, dual old/new line-number gutter, full-width tinted red/green row backgrounds (light/dark theme aware), hunk header bands, and inline word-level highlight on paired modified lines.

### Out of Scope

- Persisting captured Activity version history to disk or temp files across restarts (history is strictly in-memory, bounded per file/session, and read-only on disk).
- Replacing `git diff HEAD` when viewing items directly from `[1] Changes`, `[2] Specs`, or `[3] Archive`.
- Side-by-side (split) diff mode (inline unified GitLab MR view only for now).
- Mutating files in `openspec/` (e.g., reverting to an older version).

## Capabilities

### New Capabilities

### Modified Capabilities
- `live-polling-and-activity`: Capture in-memory file version snapshots on live edits, group file entries in Activity with bounded per-file history, and clear history on `c`.
- `git-integration`: Render `git diff HEAD` (used for Specs, Changes, and Archive) using the GitLab MR-style diff view while deferring Activity-context `d` diffs to captured version history.
- `tui-navigation-and-layout`: Expand/collapse captured file versions (`vN..v1`) under grouped Activity entries, view any historical version in the main pane, compute Activity version diffs on `d` (including delta-spec comparison against existing main specs), and render unified diffs in GitLab MR style.

## Impact

- **Code:** `internal/ui` (`model.go`, `mainpane.go`, `render.go`, `theme.go`, plus new version-history/activity-tree and pure-Go diff/GitLab-renderer helpers and unit tests); optional pure-Go diff helper package under `internal/diffx`.
- **Keyboard shortcuts:** No new keys required (`d` toggles diff in both modes; `j`/`k`/click navigate grouped Activity rows and expanded `vN..v1` child versions; `enter`/`l`/`right` jumps from Activity; `c` clears Activity and its in-memory version history).
- **CLI flags:** None.
- **Cross-platform (macOS, Linux, Windows):** Pure-Go in-memory diffing and Lip Gloss styling work identically on all platforms without external `diff` binaries or temp-file locking issues.
- **Dependencies:** None (pure Go standard library + existing `lipgloss/v2` and `x/ansi`).
