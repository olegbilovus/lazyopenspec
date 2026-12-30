# Proposal

## Why

Worktree conflicts currently render as `!N` on Changes and Specs rows (and `!N` in ultra-narrow status headers), which collides with the `!N` badge used for warning-only validation problems—producing ambiguous rows like `!1 !1 PDST` that are indistinguishable under `NO_COLOR` or red/amber color-vision deficiency. In addition, clicking a row's conflict badge opens the `Problems` tab, while clicking the adjacent `✗N` or `!N` validation badge only selects the row.

## What Changes

- Replace the compact `!N` conflict badge on Changes and Specs list rows (and ultra-narrow compact status headers) with `⇄N`, aligning list rows and headers with the `⇄` conflict marker already used in Spec outlines while keeping `✗N` for validation errors and `!N` for validation warnings.
- Make list-row validation markers (`✗N` and `!N`) on Changes and Specs rows clickable to focus the main pane and open the `Problems` tab, matching the behavior of the `⇄N` conflict badge.
- Update the `?` Help legend, `README.md`, and `docs/fork-changes.md` to document `⇄N` for conflicts and clickable row diagnostic markers.

## Capabilities

### New Capabilities

### Modified Capabilities

- `worktree-conflicts`: Changes the compact conflict badge on Changes/Specs rows (and `?` Help legend) from `!N` to `⇄N` while preserving right-column alignment and click-to-open `Problems` behavior.
- `tui-problems`: Makes `✗N` and `!N` validation markers on Changes and Specs list rows clickable to focus the main pane and open the `Problems` tab.

## Impact

- **Keyboard shortcuts:** No keyboard shortcuts are added or changed.
- **CLI flags:** No CLI flags are added or changed.
- **Cross-platform behavior (macOS, Linux, Windows):** Uses the standard BMP Unicode arrow `⇄` (U+21C4, single-cell display width, already rendered in the Spec Table of Contents across platforms) and shared display-column hit-testing across macOS, Linux, and Windows.
- **Out of scope:** Mutating any watched files, changing validation or conflict detection rules, adding global Problems modals or top-header conflict/error click handlers, or changing the `N conflicts` wording in full headers.
