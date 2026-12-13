# Design

## Context

See [proposal.md](proposal.md) for motivation and scope.

In `internal/ui/model.go`:
- `applySnapshot()` prepends newly diffed `spec.Event` values to `m.events` (newest first). Earlier events for an active change hold `Item: spec.ItemChange, ID: <change-id>, Rel: <rel>`.
- When that change is archived, `spec.Diff` emits `Event{Kind: EventArchived, Item: ItemArchive, ID: <YYYY-MM-DD-change-id>}`, but prior `ItemChange` entries in `m.events` remain unchanged.
- `peekEvent(e)` maps `e.Item` directly to a single panel (`panelChanges`, `panelSpecs`, or `panelArchive`) and calls `m.indexOf(p, e.ID)`. Once the change moves out of `m.snap.Changes`, `indexOf` returns `-1` and `peekEvent` does nothing.
- `jumpTo(e)` calls `m.peekEvent(e)` and unconditionally sets `m.focus = m.lastList`, even when `peekEvent` failed to find the item.

## Goals / Non-Goals

**Goals:**
- Keep all historical Activity entries for an archived change linked to its archived entry and exact artifact tab (`e.Rel`).
- Preserve historical accuracy if a new active change later reuses the same name as an already-archived change.
- Fall back gracefully to `Archive` (by matching `Change.Name`) and, for delta specs (`specs/<cap>/spec.md`), to `Specs` (`<cap>`) when an archived delta or change is absent.
- Avoid shifting focus on `jumpTo` when an event target no longer exists anywhere.

**Non-Goals:**
- Changing `spec.Diff` event generation or `spec.Event` fields.
- Adding new UI chrome or indicators on Activity rows (note `renderRow` in `internal/ui/render.go` already strips the `YYYY-MM-DD-` prefix via `spec.ArchiveName` for `ItemArchive` events, so row labels remain visually clean).

## Decisions

### 1. Eagerly re-link prior change events on `EventArchived` in `applySnapshot()`
When `applySnapshot()` processes incoming `events`, before or right after prepending them: for any incoming `e` with `e.Kind == spec.EventArchived` and `e.Item == spec.ItemArchive`, compute `name := spec.ArchiveName(e.ID)` and update existing older entries in `m.events` where `old.Item == spec.ItemChange && old.ID == name` to `old.Item = spec.ItemArchive` and `old.ID = e.ID` (keeping `old.Rel`, `old.Kind`, `old.Time`, and `old.Detail` intact).

- **Why:** If the user later creates a brand-new active change reusing the same name `name`, only events created *before* the archive event were re-linked to `e.ID` in Archive; new events for the new change stay linked to `panelChanges`.
- **Re-peeking while Activity is focused:** If `m.focus == panelActivity` and `m.cursors[panelActivity] < len(m.events)` after applying the snapshot (and an archive re-linked events or `events` arrived), call `m.peekEvent(m.events[m.cursors[panelActivity]])` so the main pane immediately switches to the archived copy rather than staying on a stale/deleted change.

### 2. Fallback resolution in `resolveEvent(e spec.Event) (panelID, string, string, bool)`
Extract target resolution into a pure helper `resolveEvent(e spec.Event) (panel panelID, id string, rel string, ok bool)`:
1. **Direct match:** Map `e.Item` (`ItemChange` → `panelChanges`, `ItemSpec` → `panelSpecs`, `ItemArchive` → `panelArchive`).
   - If found in `panel` by `e.ID`:
     - If `panel == panelArchive` and `e.Rel` is a delta path `specs/<cap>/spec.md` whose artifact is NOT present in that archived change, check whether `<cap>` exists in `panelSpecs`; if so, resolve to `(panelSpecs, cap, "spec.md", true)`.
     - Otherwise return `(panel, e.ID, e.Rel, true)`.
2. **Fallback for missing `ItemChange`:**
   - Search `m.snap.Archive` (already sorted newest-first) for the first entry with `c.Name == e.ID`. If found:
     - If `e.Rel` is a delta path `specs/<cap>/spec.md` not present in that archived change, fall back to `(panelSpecs, cap, "spec.md", true)` when `<cap>` exists in `panelSpecs`.
     - Otherwise return `(panelArchive, c.ID, e.Rel, true)`.
   - If still not found and `e.Rel` is a delta path `specs/<cap>/spec.md` (`deltaCapability(e.Rel)`): if `m.indexOf(panelSpecs, cap) >= 0`, return `(panelSpecs, cap, "spec.md", true)`.
3. **Not found:** Return `(0, "", "", false)`.

`peekEvent(e)` calls `resolveEvent(e)` and returns `bool`: if resolved, it sets `m.cursors[p]`, `m.selected[p]`, `m.lastList = p`, sets `m.tabs[targetKey(p, id)] = rel` when `rel != ""`, calls `m.clampAll()`, and returns `true`.
`jumpTo(e)` sets `m.focus = m.lastList` **only** when `m.peekEvent(e)` returns `true`.

### 3. Delta capability helper
Add a small helper `deltaCapability(rel string) (string, bool)` matching `specs/<cap>/spec.md` (mirroring `spec.Artifact.Capability()` and `classify()` in `internal/spec/load.go`, checking exact single-segment `specs/<cap>/spec.md` or nested capability path under `specs/` ending in `/spec.md`).

## Risks / Trade-offs

- **Archive renamed/deleted after re-linking** → If the archived directory itself is later deleted, `resolveEvent` returns `ok == false` (or falls back to `panelSpecs` for delta specs), so `jumpTo` safely keeps focus in Activity without jumping to a stale panel.
- **Repeated change names across multiple archives** → Eager re-linking on `EventArchived` pins each historical wave of events to the exact archive ID created when that wave was archived, preventing later changes with the same name from hijacking old Activity links.
