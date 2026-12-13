# Design

## Context

See [proposal.md](proposal.md) for motivation and scope.

Currently in `internal/ui/mainpane.go`, `activityDiffTexts(entry, verIdx)` always diffs `versions[verIdx-1]` -> `versions[verIdx]` whenever `verIdx > 0`, and only projects delta specs onto `openspec/specs/<cap>/spec.md` when `verIdx == 0` (`v1`). `headerHit` already handles Row 4 tab bar clicks in `tabBarLayout(t, w)`.

## Goals / Non-Goals

**Goals:**
- Add a sticky boolean `diffTotal` on `Model` toggling Activity diff base between Step (`false`, default) and Total (`true`).
- Make `D` a zero-friction shortcut in Activity: if `!m.diffMode`, turn `m.diffMode = true` and `m.diffTotal = true`; if `m.diffMode`, flip `m.diffTotal = !m.diffTotal`.
- Reuse `headerHit` on Row 4 so clicking the right-aligned `[diff: ...]` badge in Activity diff mode also flips `m.diffTotal`.
- Ensure scroll memory (`viewKey`) and cache invalidation (`contentKey`) distinguish Step vs Total diff cleanly.

**Non-Goals:**
- Arbitrary base version selection (`vJ -> vK`).
- Affecting `git diff HEAD` in `Changes`, `Specs`, or `Archive`.

## Decisions

### 1. State and keybinding (`diffTotal` + `D`)
Add `diffTotal bool` to `Model`.
In `handleKey`:
```go
case "D":
    if _, _, ok := m.currentActivityVersion(); ok {
        if !m.diffMode {
            m.diffMode = true
            m.diffTotal = true
        } else {
            m.diffTotal = !m.diffTotal
        }
    }
```
Notice this ensures `D` never disrupts `Changes`/`Specs`/`Archive` (`git diff HEAD`) while letting Activity users jump directly into Total diff in one keypress!

### 2. Base selection in `activityDiffTexts(entry, verIdx)`
```go
ver := entry.versions[verIdx]
// Helper: try projecting ver onto an existing main spec if entry is a delta spec.
trySpecProjection := func() (string, string, string, string, bool) {
    if capID, isDelta := deltaCapability(entry.event.Rel); isDelta && m.snap != nil {
        if sp, found := m.snap.FindSpec(capID); found {
            if projected, ok := spec.ApplyDelta(sp.Content, ver.content); ok {
                return sp.Content, projected,
                    fmt.Sprintf("vs specs/%s/spec.md", capID),
                    fmt.Sprintf("spec:%s:%d:%d", capID, sp.ModTime.UnixNano(), len(sp.Content)),
                    true
            }
        }
    }
    return "", "", "", "", false
}

if m.diffTotal {
    if oldT, newT, badge, stamp, ok := trySpecProjection(); ok {
        return oldT, newT, badge, stamp
    }
    if verIdx > 0 {
        base := entry.versions[0]
        return base.content, ver.content,
            fmt.Sprintf("total: v%d → v%d", base.num, ver.num),
            fmt.Sprintf("total:v%d:%d", base.num, len(base.content))
    }
    return "", ver.content, fmt.Sprintf("initial v%d", ver.num), "empty"
}

// Step mode (default):
if verIdx > 0 {
    prev := entry.versions[verIdx-1]
    return prev.content, ver.content,
        fmt.Sprintf("v%d → v%d", prev.num, ver.num),
        fmt.Sprintf("v%d:%d", prev.num, len(prev.content))
}
if oldT, newT, badge, stamp, ok := trySpecProjection(); ok {
    return oldT, newT, badge, stamp
}
return "", ver.content, fmt.Sprintf("initial v%d", ver.num), "empty"
```
And include `m.diffTotal` in `viewKey` inside `syncMainActivity`:
`viewKey := fmt.Sprintf("act:%s|v%d|%t|%t", entry.key, ver.num, m.diffMode, m.diffTotal)`
so switching between Step and Total preserves independent scroll positions and forces an immediate re-render (and cancels any stale text selection via `syncMainActivity`).

### 3. Clickable `[diff: ...]` badge on Row 4
Extend `headerHit` with `toggleDiffTotal bool`.
In `tabBarLayout(t, w)`, when `_, _, ok := m.currentActivityVersion(); ok && m.diffMode` and `right != ""`:
- `rightW := lipgloss.Width(right)` (note `right` ends with a trailing space `" "`).
- Compute `x0 := max(w - rightW, 0)` and `x1 := max(w - 1, x0)` (covering `[diff: ...]`).
- Append `headerHit{x0: x0, x1: x1, toggleDiffTotal: true}`.
In `clickMainHeader`, when `h.toggleDiffTotal` matches: flip `m.diffTotal = !m.diffTotal` WITHOUT clearing `m.fromActivity` or `m.activeActivity`!

### 4. Footer hints and help overlay
- In `renderFooter()`:
  - On `panelActivity` (or `panelMain` when `m.fromActivity && m.diffMode`): show `hint("D", "total")` when `!m.diffTotal` (or `!m.diffMode`), and `hint("D", "step")` when `m.diffMode && m.diffTotal`!
- In `helpText()` and `README.md`: document `D` as toggling Step / Total diff base in Activity.

## Risks / Trade-offs

- **Clicking `[diff: ...]` badge must NOT exit Activity view** → Unlike clicking a file tab (which switches to that live file and clears `fromActivity`), handling `h.toggleDiffTotal` before clearing `fromActivity` keeps the user in Activity version diff mode cleanly.
- **Very narrow terminal where `[diff: ...]` badge overlaps tabs** → `tabBarLayout` already allocates `maxW = w - rightW - 1` for tabs and clamps tab hitboxes to `maxW`, so the right-aligned `[diff: ...]` badge hitbox `[w-rightW, w-1)` never collides with any tab hitbox.
