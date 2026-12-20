# Design

## Context

See `proposal.md` for motivation and scope. All six improvements live within `internal/ui` and keep the viewer strictly read-only, stateless on disk, and cross-platform (macOS, Linux, Windows).

## Goals / Non-Goals

**Goals:**
- Keep `PDST`, task progress bars, task counts, and requirement counts vertically aligned across Changes and Specs rows regardless of conflict state, while preserving clickable conflict markers on rows.
- Unify diagnostic naming (`✗ Problems N` / `! Problems N`), capability-qualified ad-hoc conflict tabs, compact Problems layout, multi-worktree Session Switcher counts, and dark-theme freshness contrast with minimal, localized changes.

**Non-Goals:**
- Changing conflict detection semantics, validation rules, polling intervals, keyboard bindings, or CLI flags.
- Changing tab-bar overflow arrow behavior (`‹`/`›`), diff word-wrapping, or `v` portrait layout cycling.

## Decisions

### 1. Compact `!N` conflict marker placed left of `PDST` / `req` + exact hit-box calculation
- **Decision:** Replace right-appended `"  N conflicts"` on list rows with a compact `th.remSt`-styled `"!N "` segment prepended ahead of `PDST` (Changes) and ahead of `ΔN` / `req` (Specs), directly next to validation problem segments (`✗N ` / `!N `).
- **Rationale:** Validation markers already sit left of `PDST`/`req` so all right-side progress/requirement columns remain flush-right and vertically aligned without reserving empty right padding on clean rows. Using `!N` matches the existing narrow-width marker (`<44` cols) and uses pure ASCII (1-cell width everywhere, avoiding emoji width ambiguity).
- **Click hit-box (`clickListConflict`):** Previously assumed the conflict marker was at `[r.x+r.w-markerW, r.x+r.w)`. With the marker positioned inside `right`, compute the exact horizontal span `[x0, x1)` of the conflict segment relative to `r.x + r.w` by subtracting the width of the trailing segments that follow it in `right` (using the exact same `right` builder used by `renderRow`, clamped when `right` is truncated on very narrow panes).
- **Help legend (`render_help.go`):** Update the conflict legend line to explicitly clarify `Conflicts: !N overlapping changes on rows, N conflicts in headers (click to see both sources)` so red `!N` (conflicts) is clearly distinguished from yellow `!` (validation warnings).
- **Alternative considered:** Reserving a right-hand `"  N conflicts"` column whenever a list has conflicts. Rejected because it sacrifices ~13 columns of change/branch name width on clean rows in a 60-col sidebar.

### 2. Unified `Problems` tab label
- **Decision:** In `problemsTab(ps, cs)` (`internal/ui/problems.go`), compute `total := len(ps) + len(cs)`. Use `"✗"` whenever `len(cs) > 0` or any validation problem has `LevelError`, otherwise `"!"`, formatting the label uniformly as `fmt.Sprintf("%s Problems %d", marker, total)`.
- **Rationale:** Matches the detail-header `✗ N` / `! N` chips and preserves the severity cue even when an item has both validation errors and conflicts.

### 3. Capability-qualified ad-hoc conflict jump tabs
- **Decision:** In `openConflictTab` (`internal/ui/conflicts.go`), format `tb.label` using `source.Capability` and `m.sourceLabel(source, 0)`:
  - Deleted spec (`source.Deleted`): `Deleted <capability> [<source>]` (fallback `Deleted spec [...]` if capability is empty).
  - Change delta (`source.Change != ""`): `Δ <capability> [<source>]`.
  - Main spec (`source.Change == ""`): `<capability>/spec.md [<source>]` (fallback `spec.md [...]` if capability is empty).
- **Rationale:** Mirrors the existing `Δ <cap>` delta tab convention while distinguishing which capability and worktree the ad-hoc tab displays.

### 4. Suppressing duplicate conflict summary in compact `60×16` Problems view
- **Decision:** Pass `compact bool` (from `m.detailLayout().compact`) into `renderProblems` (and include `compact` in `contentKey` inside `syncMain` so resizing across the compact threshold re-renders the Problems body). When `compact && len(ps) == 0 && len(cs) > 0`, skip emitting the top `" " + plural(len(cs), "conflict")` header and blank line because `compactDetailMetadata` already displays `N conflicts` immediately above the tab bar.
- **Rationale:** Reclaims 2 valuable vertical rows in a `60×16` terminal without altering non-compact layouts or breaking `m.problemFirst` / `m.problemRows` cursor mapping.

### 5. Multi-worktree Session Switcher `N local` label
- **Decision:** In `renderSessionRow` (`internal/ui/session_rows.go`), check whether `s.group != ""` has more than one session in `m.sessions`. When true, format the count as `fmt.Sprintf("%d local", len(s.snap.Changes))`; otherwise keep `fmt.Sprintf("%d active", len(s.snap.Changes))`.
- **Rationale:** Concise, fits narrow Session Switcher modals, and immediately clarifies why each linked worktree row reports its own checkout count while the top header shows the combined deduplicated total.

### 6. Dark-theme freshness dot contrast (`<15s` vs `<2m`)
- **Decision:** Lower the luminance of dark-mode `warm` (`<2m`) colors in `internal/ui/theme.go` for low-contrast themes (`default`: `#3F8F5F` → `#2F6647`, `gruvbox`: `#689D6A` → `#4D6B4F`, `dracula`: `#3D9E5C` → `#2F6E47`, `matte-industrial`: `#9E7638` → `#7D5D2E`) while keeping `fresh` (`<15s`, bold) bright and saturated. Verify luminance separation across all 7 built-in themes in `theme_test.go`.
- **Rationale:** Preserves each theme's hue identity while making the two `●` dots immediately distinguishable at a glance in both list rows and the Help legend.

## Risks / Trade-offs

- **[Risk] Relocated `!N` click hit-box drifts from rendered position on narrow rows** → **Mitigation:** Share one helper that builds the ordered right-side segments and returns both the segments and the conflict badge's exact right-edge offset, then test clicking `!N` at standard (`120×40`) and narrow (`60×20`) widths in `conflicts_test.go`.
- **[Risk] Existing unit tests assert old `Problems (N)`, `spec.md [...]`, `Deleted spec [...]`, or `N conflicts` row strings** → **Mitigation:** Search `internal/ui/*_test.go` for those expectations and update them alongside new tests covering each contract.
- **[Risk] Resizing into/out of compact `60×16` while on Problems tab leaves stale cached body** → **Mitigation:** Include `compact` in `syncMain`'s `contentKey`.
