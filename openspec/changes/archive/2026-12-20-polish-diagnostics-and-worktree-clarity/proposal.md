# Proposal

## Why

Deep integration testing of multi-worktree and diagnostic views surfaced several visual and labeling inconsistencies that slow down scanning: conflict markers on Changes and Specs rows shift `PDST` and progress columns out of alignment, the `Problems` tab switches naming styles when conflicts are present, ad-hoc conflict jump tabs omit the capability name, compact `60×16` Problems views repeat the conflict summary line, Session Switcher rows show local change counts as `active` alongside a higher combined header total, and `<15s` vs `<2m` freshness dots have low visual contrast in dark themes.

## What Changes

- **Aligned compact conflict markers on list rows & updated Help legend:** Move the compact conflict marker (`!N`, in error/conflict color) to the left of `PDST` / `req` alongside validation problem markers (`✗N`), keeping `PDST`, task progress bars, and requirement counts flush-right and vertically aligned across all rows while preserving room for change/branch names. Update row click handling to target the relocated badge and update the `?` Help legend to explicitly document row `!N` vs header `N conflicts` markers.
- **Unified `Problems` tab naming:** Render the synthetic Problems tab consistently with a severity prefix (`✗ Problems N` whenever any validation error or conflict is present; `! Problems N` when only validation warnings are present) instead of switching to `Problems (N)` when conflicts exist.
- **Capability-qualified ad-hoc conflict jump tabs:** Include `source.Capability` on dynamically opened conflict source tabs (`Δ <capability> [<source>]` for change deltas, `<capability>/spec.md [<source>]` for main specs, and `Deleted <capability> [<source>]` for deleted specs) instead of generic `spec.md [...]` / `Deleted spec [...]`.
- **Compact `60×16` Problems deduplication:** Omit the redundant `N conflicts` summary line inside the Problems body when compact detail metadata already displays the conflict count and there are no validation problems to break down.
- **Session Switcher local count clarity for linked worktrees:** Label per-worktree change counts in multi-worktree groups as `N local` (keeping `N active` for single-checkout sessions) so they do not appear to contradict the combined deduplicated total in the top status bar.
- **Improved `<15s` vs `<2m` freshness dot contrast:** Increase luminance separation between `fresh` (`<15s`) and `warm` (`<2m`) dot colors in `default` and other low-contrast built-in dark palettes so recency is immediately legible in both list rows and the Help legend.

## Capabilities

### New Capabilities

_(none)_

### Modified Capabilities

- `tui-navigation-and-layout`: Unify `Problems` tab naming across validation and conflict diagnostics, omit duplicate conflict summary rows in compact Problems views, update the Help legend for row conflict markers, and clarify multi-worktree Session Switcher local active counts.
- `worktree-conflicts`: Place clickable compact `!N` conflict markers beside validation markers on Changes and Specs rows to preserve column alignment, and include capability names on ad-hoc conflict source and deletion tabs.

## Impact

- **Affected code:** `internal/ui/problems.go`, `internal/ui/conflicts.go`, `internal/ui/render_list.go`, `internal/ui/render_help.go`, `internal/ui/session_rows.go`, `internal/ui/theme.go`, `internal/ui/mainpane_content.go`, and corresponding UI unit tests (`problems_test.go`, `conflicts_test.go`, `responsive_test.go`, `session_test.go`, `theme_test.go`).
- **Keyboard shortcuts & CLI flags:** No new or changed keyboard shortcuts or CLI flags. Mouse click targeting on list-row conflict markers moves with the badge to stay aligned with the rendered `!N` cells.
- **Cross-platform behavior (macOS, Linux, Windows):** Uses pure ASCII/BMP single-cell glyphs (`!`, `✗`, `Δ`, `●`) with no emoji variation-selector width ambiguity across macOS, Linux, and Windows terminals.
- **Out of scope:** No mutations to watched `openspec/` or Git files (strictly read-only viewer model preserved). Word-boundary diff wrapping, tab-bar `‹`/`›` overflow jump semantics, `v` layout mode cycling, and sidebar slack redistribution are intentionally excluded for separate changes.
