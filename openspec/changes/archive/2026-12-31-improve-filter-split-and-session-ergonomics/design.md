# Design

## Context

See `proposal.md` for motivation and scope.

Currently:
- `internal/ui/model_key.go` only handles `Esc` for `m.err != nil`, active selection, or returning from `panelMain` to `m.lastList`; pressing `Esc` on a focused list panel with an active `/` filter does nothing, and `render_list.go` renders `/query (N)` as non-interactive title text.
- `internal/ui/layout.go` computes landscape sidebar width statically as `clamp(m.width*38/100, 34, 60)` (or `m.width/2` under 80 columns), with no user-adjustable split ratio or border drag handler.
- `internal/ui/session.go` handles only `ctrl+c`, `esc`, and `enter` inside `addingSession`, passing all other keys directly to `m.sessionInput.Update(msg)`.

## Goals / Non-Goals

**Goals:**
- Make clearing and re-editing list filters one keypress (`Esc`) or one click (`/query (N) ×`) away while preserving `Esc` cancel-edit semantics inside active `/` editing.
- Allow smooth landscape sidebar resizing (`25%`–`55%`, reset to default) via both keyboard (`<`, `>`, `=`) and mouse border drag without breaking existing default layout tests or collapsing narrow panes.
- Provide clean, cross-platform filesystem `Tab` / `Shift+Tab` directory completion inside `x` → `a` (`Add directory:`) without mutating disk or leaking expanded home paths when `~` is typed.

**Non-Goals:**
- Persisting sidebar width across runs (preserves stateless `--read-only` container runs).
- Completing regular files (Session Switcher only adds directories).

## Decisions

### 1. Filter clearing (`Esc`) and clickable `/query (N) ×` badge
**Decision:**
- In `internal/ui/model_key.go` `case "esc":`: after checking `m.err != nil`, `m.sel.hasRange() || m.sel.dragging`, and `m.focus == panelMain`, add `else if m.focus < numLists && m.filters[m.focus] != "" { m.setFilter(m.focus, "") }`.
- In `internal/ui/render_list.go` and `internal/ui/filter.go`:
  - Add a shared helper `panelTitleParts(p panelID)` (and `filterBadgeRange(p panelID, panelRect rect, compact bool)`) so rendered `/query (N) ×` badge column coordinates and mouse hit-testing (`handleClick` in `model_mouse.go`) stay 100% synchronized.
  - When `m.filters[p] != ""` and `!(m.filterEditing && m.focus == p)`, render ` /<query> (<N>) ×` in the panel title (and compact portrait `filterHeader` row).
  - In `handleClick`: before normal list row handling, check if the click landed on a panel's top title row (`mouse.Y == r.y`, or `g.compactLists && g.filterHeader && p == g.activeList && mouse.Y == r.y`) inside the filter badge range:
    - Click on `×` (the trailing `×` cell and its leading space) → `m.setFocus(p); m.setFilter(p, "")`.
    - Click on `/query (N)` → `m.setFocus(p); return m.editFilter()`.
  - In `internal/ui/render_status.go`: when `m.focus < numLists && !m.filterEditing && m.filters[m.focus] != ""`, include `hint("esc", "clear")` right next to `/ filter`.

### 2. Resizable landscape sidebar split (`<` / `>`, `=`, border drag)
**Decision:**
- Add `sidebarPct int` (`0` = automatic default; `25..55` = explicit percentage) and `resizingSplit bool` to `Model`.
- Constants in `internal/ui/layout.go`: `minSidebarPct = 25`, `maxSidebarPct = 55`, `sidebarStepPct = 3`.
- In `geometry()`:
  - When `m.sidebarPct == 0`: keep the exact existing formula (`clamp(m.width*38/100, 34, 60)`, or `m.width/2` when `m.width < 80`) so default layout behavior is 100% unchanged.
  - When `m.sidebarPct > 0`: compute `sideW := clamp(m.width*m.sidebarPct/100, minSideW, maxSideW)` with safe bounds (`minSideW = min(20, max(m.width/4, 1))`, `maxSideW = max(m.width-24, minSideW)`) so neither sidebar nor main pane collapses on resize.
- Keyboard (`model_key.go`):
  - `<` / `>`: no-op when `m.portrait() || m.zoom`. Otherwise initialize from current effective percentage (`clamp(g.main.x*100/max(m.width, 1), minSidebarPct, maxSidebarPct)`) if `m.sidebarPct == 0`, step by `-sidebarStepPct` / `+sidebarStepPct`, clamp to `[minSidebarPct, maxSidebarPct]`, call `m.clearSelection()` and `m.clampAll()`, and return `m.setFooterNotice(fmt.Sprintf("Sidebar: %d%%", m.sidebarPct))`.
  - `=`: no-op when `m.portrait() || m.zoom`. Reset `m.sidebarPct = 0`, `m.clearSelection()`, `m.clampAll()`, return `m.setFooterNotice("Sidebar: default")`.
- Mouse drag (`model_mouse.go`):
  - Split border hit zone in non-zoomed landscape mode: `g.body.contains(mouse.X, mouse.Y) && (mouse.X == g.main.x-1 || mouse.X == g.main.x)` (checked BEFORE `g.main.contains` and panel clicks so grabbing either adjacent border cell starts `m.resizingSplit = true` without triggering selection or row clicks!).
  - `handleMotion`: if `m.resizingSplit`, update `m.sidebarPct = clamp(mouse.X*100/max(m.width, 1), minSidebarPct, maxSidebarPct)` and `m.clampAll()` (and return early before text-selection drag logic).
  - `handleRelease`: if `m.resizingSplit`, clear `m.resizingSplit = false` and return `m.setFooterNotice(fmt.Sprintf("Sidebar: %d%%", m.sidebarPct))`.
  - Clear `m.resizingSplit = false` when switching layout (`v`), toggling zoom (`z`), or opening overlays.

### 3. Cross-platform filesystem `Tab` directory completion (`internal/ui/session.go`)
**Decision:**
- Add transient completion state on `Model`: `sessionTabMatches []string`, `sessionTabIdx int`. Reset whenever closing/opening `addingSession` or whenever any non-`tab`/`shift+tab` key updates `m.sessionInput`.
- Extract pure helper `completeDirectoryCandidates(raw string) []string`:
  1. Preserve leading `~` (`~/` or `~\`) and user-chosen separator (`/` if typed `/` without `\`, otherwise `string(filepath.Separator)`).
  2. Split `raw` at the last `/` or `\` into `(displayDir, prefix)` (handling bare `~` → `displayDir="~/"`, `prefix=""`; empty string → `displayDir=""`, `prefix=""`, scanning `"."`; Windows drive root `W:\` → `displayDir="W:\"`, `prefix=""`).
  3. Expand `displayDir` via `expandUserPath` to `fsDir` (default `"."` if empty).
  4. `os.ReadDir(fsDir)`: keep entries where `entry.IsDir()` OR (`entry.Type()&os.ModeSymlink != 0` and `os.Stat(filepath.Join(fsDir, name))` is a dir).
  5. Skip hidden dot-directories (`strings.HasPrefix(name, ".")`) unless `strings.HasPrefix(prefix, ".")`.
  6. Match `name` against `prefix` (case-insensitive on `windows` and `darwin`, case-sensitive on other OSes).
  7. Sort matching names lexicographically and reconstruct each candidate using `displayDir + name` (preserving `~/` and separator style).
- On `tab` / `shift+tab` inside `addingSession`:
  - If `len(m.sessionTabMatches) == 0`: compute `matches := completeDirectoryCandidates(m.sessionInput.Value())`.
    - `0` matches: no-op.
    - `1` match: append trailing separator (`sep`) and set `m.sessionInput.SetValue(match + sep)` + `CursorEnd()` (leaving `sessionTabMatches = nil` so the next `Tab` descends inside that directory!).
    - `2+` matches: store `m.sessionTabMatches = matches`, set `m.sessionTabIdx = 0` (or `len(matches)-1` on `shift+tab`), fill `matches[idx]` + `CursorEnd()`.
  - If `len(m.sessionTabMatches) > 0`: advance `m.sessionTabIdx = (m.sessionTabIdx + delta + len) % len`, fill `matches[idx]` + `CursorEnd()`.
- Update `renderSessionsOverlay` `addingSession` footer hints via `fitModalHints` to include `tab complete`, `enter add & switch`, and `esc cancel` (and when cycling multiple matches, optionally show a subtle match index like `2/4` or keep hints crisp).

## Risks / Trade-offs

- **Clicking `×` in a truncated narrow panel title** → `boxWithMethod` truncates titles longer than `innerW - 2`; computing badge coordinates against the exact truncated title string ensures clicks never trigger outside visible bounds.
- **Border drag overlapping `g.main`'s left border (`x == g.main.x`)** → Checking split-border drag before `g.main.contains` only captures the 1-cell box border (`g.main.x`, which is outside `detail.viewport` and `detail.tabRow`), so document text selection and header clicks remain 100% unaffected.
- **Unreadable or non-existent directory typed before pressing `Tab`** → `os.ReadDir` error returns nil candidates cleanly without surfacing a spurious error until the user presses `Enter`.
