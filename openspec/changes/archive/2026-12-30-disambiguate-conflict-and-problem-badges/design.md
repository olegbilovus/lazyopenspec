# Design

## Context

See `proposal.md` for motivation. Today:
- `internal/ui/conflicts.go` (`listRowRight`) prepends `"!" + strconv.Itoa(n)` in `th.remSt` directly to the left of `problemSegments` (`✗N` in `th.remSt` or `!N` in `th.modSt`), and computes a single `[x0, x1)` click span covering only the conflict badge for `clickListConflict`.
- `internal/ui/render_status.go` (`renderCompactStatus`) also formats ultra-narrow conflict counts as `!%d`.
- `internal/ui/outline.go` and `internal/ui/render_help.go` already use `⇄` (U+21C4) for worktree conflicts in the Spec Table of Contents.

## Goals / Non-Goals

**Goals:**
- Replace compact `!N` conflict markers with `⇄N` on Changes rows, Specs rows, and ultra-narrow compact status headers, unifying conflict iconography with the Spec TOC (`⇄`).
- Return exact hit-test spans from `listRowRight` for both conflict (`⇄N`) and validation (`✗N`/`!N`) badges so clicking either opens the `Problems` tab while clicks outside those spans keep ordinary row-selection behavior.
- Keep `PDST`, task progress bars, `ΔN`, and requirement counts flush-right aligned across all rows.

**Non-Goals:**
- Changing the `N conflicts` phrasing in full top/detail headers.
- Changing validation or conflict detection semantics.
- Making top-bar error/conflict counts clickable (covered separately).

## Decisions

### 1. Standardize compact conflict badge on `⇄N`
- **Choice:** In `internal/ui/conflicts.go` (`listRowRight`), render `badge := "⇄" + strconv.Itoa(n)`. In `internal/ui/render_status.go` (`renderCompactStatus`), render `fmt.Sprintf("⇄%d", m.conflictCount)`. Update `?` Help (`internal/ui/render_help.go`), `README.md`, and `docs/fork-changes.md`.
- **Rationale:** `⇄` is a 1-cell BMP Unicode character already adopted in the Spec TOC (`enhance-table-of-contents`), visually communicates bidirectional branch/worktree divergence, and remains unmistakable alongside `✗N` (error) and `!N` (warning) even under `NO_COLOR`.

### 2. Multi-badge click hit-testing in `listRowRight`
- **Choice:** Introduce a small `badgeSpan{x0, x1 int}` slice returned by `listRowRight` (replacing the single `x0, x1 int` pair), populating a span for `⇄N` (when conflicts > 0) and a span for `✗N`/`!N` (when problems > 0) using exact `cellWidth` / `ansi.StringWidth` offsets starting from `rightStart := max(w-right.Width(), used+2+markW)`. Rename `clickListConflict` to `clickListDiagnostic` (called from `internal/ui/model_mouse.go`) and open `problemsTabKey` in `panelMain` whenever `x` falls inside any returned span.
- **Rationale:** Returning individual spans keeps hit-testing pixel-accurate when either badge is present alone or when both `⇄N` and `✗N`/`!N` appear side by side, without accidentally triggering `Problems` when clicking the space between badges or clicking `PDST`/`req` columns.

## Risks / Trade-offs

- **Truncated rows at very narrow widths:** If `rightStart` clamps left because `w` is smaller than `right.Width()`, `x1` must still be clamped to `w` and spans with `x0 >= w` skipped. → Mitigation: Clamp each span with `min(..., w)` and test both wide (120×40) and narrow (60×20) clicks on `⇄N`, `✗N`, `!N`, and combined `⇄N !N` rows.

## Migration Plan

No persistent state, file format, or CLI flag changes.
