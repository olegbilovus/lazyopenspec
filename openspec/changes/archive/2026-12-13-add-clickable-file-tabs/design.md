# Design

## Context

See [proposal.md](proposal.md) for motivation and scope.

In `internal/ui/mainpane.go`, inside the 1-cell border of `g.main`:
- `g.main.y`: top border
- `g.main.y + 1`: header line 1 (name / title)
- `g.main.y + 2`: header line 2 (summary / purpose)
- `g.main.y + 3`: header line 3 (`✓ proposal  ✓ design  ✓ specs  ✓ tasks  ...` on Changes/Archive, or `<N> requirements  <M> scenarios  Δ pending: <id1>, <id2>` on Specs)
- `g.main.y + 4`: header line 4 (tab bar: `proposal.md + │ design.md + │ ...`)
- `g.main.y + 5`: horizontal rule
- `g.main.y + 6..`: viewport content

Currently `handleClick` and `handleWheel` in `internal/ui/model.go` treat the entire `g.main` header identically (focusing `panelMain` on click, scrolling `m.vp` on wheel).

## Goals / Non-Goals

**Goals:**
- Compute row 3 (`headerRow3Layout`) and row 4 (`tabBarLayout`) hitboxes from the exact same rendering pass so rendered cell positions and mouse hitboxes can never diverge (including wide glyphs `✓`, `○`, `Δ`, `●`, `‹`, `›`, git marks, and truncation on narrow panes).
- Handle row 3 clicks, row 4 clicks, and row 4 mouse-wheel events across landscape, portrait, and zoomed layouts.

**Non-Goals:**
- Making row 1 or row 2 clickable, or opening files externally on click.

## Decisions

### 1. Shared hitbox type `headerHit` in `internal/ui/mainpane.go`
```go
type headerHit struct {
    x0, x1    int    // half-open display columns relative to g.main.x + 1, clamped to [0, w)
    tabKey    string // direct tab key to select (e.g. "proposal.md", "Δ add-foo")
    delta     int    // -1 / +1 for overflow arrows '‹' / '›'
    cycleSpec bool   // true for '✓ specs' chip: open first delta tab or cycle to next delta tab
}
```

### 2. Row 4 (`tabBarLayout`) shared between `tabBar()` and click handling
`tabBarLayout(t target, w int) (rendered string, hits []headerHit)`:
- Builds each styled tab string `parts[i]` and computes the visible window `[lo, hi)` fitting inside `maxW = w - lipgloss.Width(right) - 1`.
- Walks `col` in display cells (`lipgloss.Width`) starting at `1` (leading space):
  - If `lo > 0`: adds `{x0: 0, x1: min(col+2, maxW), delta: -1}` for `"‹ "`, advances `col += 2`.
  - For `i := lo; i < hi; i++`: `pw := lipgloss.Width(parts[i])`, adds `{x0: col, x1: min(col+pw, maxW), tabKey: tabs[i].key}`, advances `col += pw` (+3 for `" │ "` if `i < hi-1`).
  - If `hi < len(parts)`: adds `{x0: col, x1: min(col+2, maxW), delta: +1}` for `" ›"`.
- `tabBar(t, w)` simply returns the `rendered` string from `tabBarLayout(t, w)`.

### 3. Row 3 (`changeHeaderRow3` / `specHeaderRow3`) shared between header rendering and click handling
- **Change / Archive (`changeHeaderRow3(c spec.Change, w int) (string, []headerHit)`):**
  - Builds line 3 left-to-right starting at `col = 1` (leading space), separating parts by `"  "` (2 cells):
    - `proposal` chip: if `c.Has(spec.KindProposal)` -> hitbox with `tabKey: "proposal.md"`.
    - `design` chip: if `c.Has(spec.KindDesign)` -> hitbox with `tabKey: "design.md"`.
    - `specs` chip: if `c.Has(spec.KindDelta)` -> hitbox with `cycleSpec: true`.
    - `tasks` chip: if `c.Has(spec.KindTasks)` -> hitbox with `tabKey: "tasks.md"`.
    - Missing `○` chips, progress bar, task count, and delta summary have no hitbox.
  - Every hitbox clamps `x1 = min(x1, w)` and is omitted if `x0 >= w`.
- **Main Spec (`specHeaderRow3(s spec.Spec, w int) (string, []headerHit)`):**
  - Renders `<N> requirements  <M> scenarios`, then if `pending := m.pendingDeltas(s.ID); len(pending) > 0`, renders `"  Δ pending: "` followed by comma-separated change IDs, recording a hitbox `{x0, x1, tabKey: p.key}` (`"Δ " + changeID`) for each pending change ID!
- **`cycleSpec` activation (`m.selectSpecDeltaTab(t target)`):**
  - Collects delta tabs (`specs/.../spec.md`) in `m.tabsFor(t)`. If the current tab is already one of them at index `k`, selects `(k + 1) % len(deltas)`; otherwise selects `deltas[0]`.

### 4. Mouse click and wheel routing in `internal/ui/model.go`
- In `handleClick`, when `g.main.contains(mouse.X, mouse.Y)`:
  - `relX := mouse.X - (g.main.x + 1)`
  - If `mouse.Y == g.main.y + 3`: check row 3 hits via `m.clickMainHeader(3, relX)`.
  - Else if `mouse.Y == g.main.y + 4`: check row 4 hits via `m.clickMainHeader(4, relX)`.
  - On any hit: clear `m.fromActivity` / `m.activeActivity`, apply `tabKey` / `delta` / `cycleSpec` while preserving `m.diffMode`, clear any text selection, focus `panelMain`, and return without starting a drag.
- In `handleWheel`:
  - If `!m.sel.dragging && g.main.contains(mouse.X, mouse.Y) && mouse.Y == g.main.y + 4`:
    - Clear `m.fromActivity` / `m.activeActivity` and call `m.cycleTab(delta)` (`MouseWheelDown` -> `+1`, `MouseWheelUp` -> `-1`) instead of scrolling `m.vp`!

## Risks / Trade-offs

- **Wide glyphs (`Δ`, `✓`) and truncation on narrow terminals** → Computing hitboxes via `lipgloss.Width` on the exact rendered chunks and clamping `x0 < x1 <= w` ensures accurate clicks even on narrow or portrait layouts.
- **Wheel while dragging document text** → Checking `!m.sel.dragging` ensures a user mid-drag who scrolls the wheel while their pointer crosses row 4 continues scrolling the document cleanly instead of switching tabs mid-drag.
