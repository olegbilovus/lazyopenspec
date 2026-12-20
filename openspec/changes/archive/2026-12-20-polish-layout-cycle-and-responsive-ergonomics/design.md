# Design

## Context

See `proposal.md` for motivation. All changes sit in `internal/ui/`:
- `model_key.go` currently toggles `m.portraitMode` solely between `PortraitAlways` and `PortraitNever` on `v`, with no path back to `PortraitAuto` and no footer notification.
- `render_status.go` already supports a right-aligned transient footer feedback slot (`copyNotice`, `copyUntil`, `copySeq`, `copyExpireMsg` in `model.go` / `model_mouse.go`).
- `layout.go` splits normal-height sidebar rows in `allocate(want, share, total, focus)` by giving each panel up to its share, distributing unused share to panels that need more (`want[i] > rows[i]`), and finally dumping any leftover surplus (`left > 0`, when all panels already show 100% of their items) onto `rows[focus]` (or `panelActivity` when `focus == panelMain`).
- `session.go` and `theme_picker.go` render modal footer hint lines with raw `strings.Join(hints, "  ")`, letting `boxWithMethod` truncate mid-token at narrow widths (`60×16` -> inner width 54).

## Goals / Non-Goals

**Goals:**
- Make `v` cycle predictably through pinned portrait, pinned landscape, and `auto` (always flipping on the first press from `auto`), with clear transient footer feedback and updated `?` Help text.
- Make normal-height sidebar allocation balanced and 100% focus-stable when all four lists fit their items, without altering squashed/compact portrait height behavior.
- Ensure modal footer hints in Session Switcher and Theme Picker never clip mid-token at narrow widths while preserving the full hint set on wide terminals.

**Non-Goals:**
- Changing `--portrait` CLI flags or `portraitAutoMaxWidth = 84`.
- Changing squashed panel behavior below `minNormal` (`sideHeights` squashing still expands the focused list when space is tight).
- Adding a permanent layout-mode badge to the top status header.

## Decisions

### 1. Context-aware 3-state `v` cycle & transient footer notice
- **Choice**: On `v`, determine the orientation `auto` would choose at the current width (`autoPortrait := m.width <= portraitAutoMaxWidth`):
  - `opposite` flips away from `auto` (`PortraitAlways` when wide, `PortraitNever` when narrow); `same` pins the `auto` orientation (`PortraitNever` when wide, `PortraitAlways` when narrow).
  - Transition: `PortraitAuto` (or `""`) -> `opposite` -> `same` -> `PortraitAuto`.
  - Return a sequenced `tea.Tick` command that sets a transient footer notice (`Layout: portrait`, `Layout: landscape`, or `Layout: auto`) for `copyNoticeTTL` (reusing the same right-aligned transient footer feedback slot and expiry pattern as `copyNotice`, with errors still taking precedence).
- **Why**: Starting from `auto` (the default), the first press of `v` always produces an immediate visual flip at any terminal width, the second press flips back (pinned), and the third press restores `auto`. Existing tests that press `v` from `PortraitNever` on a narrow terminal (`60×120`) still transition to pinned `PortraitAlways`.
- **Alternative considered**: Fixed ring `auto -> portrait -> landscape -> auto`. Rejected because pressing `v` once on a narrow terminal (`<= 84` cols) would appear to do nothing visually.

### 2. Proportional surplus distribution in `allocate()`
- **Choice**: When `left > 0` after all panels satisfy `want[i]`, distribute `left` across all four panels proportionally by `share` (`35 / 25 / 15 / 25`) using largest-remainder integer apportionment (tie-breaking deterministically by panel index `0..3`), ensuring `sum(rows) == total` and removing focus-dependent dumping in normal mode.
- **Why**: Eliminates both the 30+ blank-row empty focused list and the jarring 25-row vertical jump of `[2] Specs`, `[3] Archive`, and `[4] Activity` whenever focus moves between lists and `[0] Main`. Still keeps `allocate()` pure and deterministic (`sum(rows) == total`, every panel `>= 1`).
- **Alternative considered**: Putting all surplus into `[4] Activity`. Rejected per user preference because proportional distribution gives balanced breathing room to all four panels in empty/small repos while remaining equally focus-stable.

### 3. Shared whole-hint priority fitter for modal footers
- **Choice**: Add a small shared helper (e.g., `fitModalHints(full []string, priority []string, anchor string, width int) string` in `render_status.go` or `layout.go`):
  - If `"  " + strings.Join(full, "  ")` fits within `width`, render the full wide hint bar in its natural reading order.
  - Otherwise, reserve `anchor` (e.g., `esc/x close` for Session Switcher, `esc/t cancel` for Theme Picker) at the end and pack whole hints from `priority` (separated by `"  "`) while they fit within `width` (mirroring `joinFooterHints`).
  - For Session Switcher (`w = 54` at `60×16`):
    - Full (wide): `j/k move  PgUp/PgDn scroll  enter/click switch  1-9 jump  a add dir  [d close]  esc/x close`
    - Narrow priority order: `enter switch`, `a add dir`, [`d close` when `len(m.sessions) > 1`], `j/k move`, `1-9 jump`, `PgUp/PgDn scroll` + anchor `esc/x close`. At `w = 54`, this cleanly renders `enter switch  a add dir  d close  esc/x close` (47 cells) for 2+ sessions and `enter switch  a add dir  j/k move  esc/x close` (48 cells) for 1 session.
  - For Theme Picker (`w = 54` at `60×16`):
    - Full (wide): `j/k preview  enter/click apply  1-7 pick  esc/t cancel` (58 cells)
    - Narrow priority order: `enter apply`, `1-7 pick`, `j/k preview` + anchor `esc/t cancel`. At `w = 54`, renders `enter apply  1-7 pick  j/k preview  esc/t cancel` (52 cells) — every action fits whole!
- **Why**: Zero mid-token `…` truncation at `60×16` while preserving exact wide-terminal hint wording.

## Risks / Trade-offs

- **Notice slot contention between copy and layout notices** → Reusing `copyNotice` (or a unified transient `notice` field) means pressing `v` clears any active selection and replaces an active copy confirmation with `Layout: ...`, and copying text replaces a layout notice with `Copied ...`. Since `v` already clears selection, showing the latest user action's notice in the single right-aligned footer slot is clean and unambiguous; existing `copyNotice` tests keep working if we keep or share the same notice fields/timer.
- **Unused `focus` parameter in `allocate()`** → If `allocate()` no longer uses `focus`, remove the unused parameter (updating `sideHeights` and `TestAllocateFillsTotal`) so `staticcheck` reports zero unused-parameter issues.
