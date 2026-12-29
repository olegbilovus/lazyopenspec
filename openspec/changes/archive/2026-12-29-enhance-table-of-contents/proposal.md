# Proposal

## Why

The generated Table of Contents currently blends directly into the Markdown body with no visual divider, forces users to scroll back to the top when pressing `o` (losing their reading position on `Esc`), offers no single-key collapse toggle, does not surface which requirements have validation problems or worktree conflicts, and is unavailable on long `design.md`, `proposal.md`, and `tasks.md` files. Enhancing the table of contents makes navigating every OpenSpec Markdown artifact faster and clearer while keeping the reading view uncluttered.

## What Changes

- Render a subtle horizontal divider rule beneath the Table of Contents block (both expanded and collapsed) so generated entries stay visually distinct from the Markdown document body.
- Add `O` (uppercase) to collapse or expand the active document's Table of Contents in place without yanking the reading scroll position or stealing focus.
- Improve `o` focus navigation so pressing `o` while scrolled partway down an expanded document pre-selects the active section's TOC entry, and pressing `Esc` leaves TOC focus while restoring the prior viewport scroll offset.
- Annotate affected entries in main spec and delta spec outlines with distinct inline markers: `✗` (validation error), `!` (validation warning), and `⇄` (cross-worktree conflict).
- Extend Table of Contents support to non-spec Markdown artifacts (`proposal.md`, `design.md`, `tasks.md`, and other Markdown files containing `##` or `###` headings), defaulting to collapsed (a compact header + divider) until expanded, and displaying per-section top-level task counts (`done/total`) next to `##` headings in `tasks.md`.
- Update `?` Help, contextual footer hints, `README.md`, and `docs/fork-changes.md` to document `O` and the TOC markers.

## Capabilities

### New Capabilities

### Modified Capabilities

- `tui-document-viewing`: Enhances the generated Table of Contents with a visual separator, `O` collapse/expand toggle, active-section pre-selection with `Esc` scroll restoration, inline diagnostic/conflict markers (`✗`, `!`, `⇄`) on spec/delta outlines, and collapsed-by-default Markdown heading outlines (with per-section task counts in `tasks.md`) for non-spec Markdown artifacts.

## Impact

- **Keyboard shortcuts:** Adds `O` (uppercase) to collapse or expand the active document's Table of Contents without changing focus or losing reading position. Enhances `o` to pre-select the currently visible section when scrolled into an expanded document and `Esc` to restore the prior scroll position when leaving TOC focus.
- **CLI flags:** No CLI flags are added or changed.
- **Cross-platform behavior (macOS, Linux, Windows):** Purely in-process Markdown/outline rendering and viewport bookkeeping; behaves identically across macOS, Linux, Windows, and `--read-only --network none` containers.
- **Out of scope:** Mutating files in `openspec/`, shelling out to the `openspec` CLI, changing `openspec` task/requirement/validation counting rules, adding TOCs to `config.yaml`/`Problems`/`History`/diff views, or changing list-row conflict badges outside the TOC.
