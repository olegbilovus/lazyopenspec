# Design

## Context

Today `Snapshot.Config` is only a path (`internal/spec/inventory.go`) and nothing in `internal/ui` reads it. The Specs list is built from `snapshot.Specs`, and many places index that slice directly: `count`, `idAt`, `target`, `renderRow`, Activity resolution, and the combined worktree view. The main pane, Activity, `d` diff, `e` editor, selection, and scroll memory are all keyed by `panel:id` and a tab key, and they already work for any file path. See proposal.md for scope.

## Goals / Non-Goals

**Goals:**
- Reuse the existing spec-row machinery (target, tab, Activity, diff, editor) so the config needs almost no new rendering code.
- Keep the config out of every spec-specific calculation: requirement counts, pending deltas, validation, conflicts, branch labels.

**Non-Goals:**
- Parsing config fields, a new panel, or any new key or flag.
- Per-worktree configs.

## Decisions

### 1. Config is a snapshot field, not a fake `Spec`
The loader reads the file into a small config value on the snapshot (path, name, content, mod time), replacing the path-only field. It is not appended to `Snapshot.Specs`.

Alternative: a synthetic `Spec` entry. Rejected: every consumer of `Specs` (validation, `FindSpec`, conflict analysis, requirement totals, `Δ` indexing, delta projection in Activity diff) would need an exclusion, and a mistake would silently mis-count or mis-validate the config.

The loader reuses the fingerprint and `loadedFile` path. `config.yaml` is preferred over `config.yml`; `project.md` is no longer a candidate. It is read in the same pass as specs so an unchanged file keeps its previous content. A failed read means the snapshot has no config.

### 2. The row is a UI-level offset in the Specs list
A single helper in `internal/ui` turns a Specs list index into either the config row or `Specs[i-1]`. `count`, `idAt`, `target`, `renderRow`, and selection restore go through it instead of indexing `Specs` directly. The config row has a reserved list ID that no capability path can equal (capability IDs are relative directory paths and never start with `/`; `/config` is used). Because the row is always index 0, "sticky" needs no sorting rule: it is simply not part of the sorted slice.

Alternative: draw the row in the panel chrome outside the scrolling list. Rejected: it would need its own cursor, click, and `g`/`G` handling, and would eat a row in the squashed and portrait layouts.

### 3. The main pane reuses the spec target path
`target()` returns a spec-panel target whose tab list is one tab (the config path, mod time, and content, keyed by file name) and no pending deltas, `Problems`, or conflict tabs. `d`, `e`, selection, scroll memory, and live reload then work unchanged because they key off the tab's path. The detail header shows the file name and edited time only, with no purpose, counts, or `Δ pending` line.

### 4. Activity reuses the spec item kind with the reserved ID
`spec.Diff` emits created, edited, and removed events for the config as `ItemSpec` events with the reserved ID and `Rel` set to the file name. Grouping, `vN` capture, step and total diffs, `resolveEvent`, `followEvent`, and `peekEvent` then reach the config row through their existing spec branches. Two spots need care: version content lookup must resolve the reserved ID to the config content, and the delta-projection diff must not treat it as a delta (it only applies to `specs/<cap>/spec.md` names, so the file name never matches). Startup seeding stays limited to active change artifacts.

Alternative: a new `ItemConfig` kind. Rejected as heavier: it touches every `switch` on item kind for no behavioral gain.

### 5. Combined worktree view copies the opened checkout's config only
`combineWorktrees` already copies the active session's config path. It will copy the active config value and ignore the other members, and the reserved ID is exempt from `qualifiedID` branch qualification and from conflict indexing, so a repository view never has two config rows or a branch label on it. "Main one" is taken as the checkout the user opened (the active session), which is what the existing code treats as authoritative.

## Risks / Trade-offs

- [Off-by-one when the row is present or absent] → One list-index helper, plus tests that cover cursor, click, scroll, restore-after-reload, and the empty-specs case with and without a config.
- [Config appears or disappears while selected] → Selection restore already pins by ID; fall back to the nearest row when the reserved ID vanishes, and test it.
- [Dropping `project.md` changes the recorded `Config` path] → Nothing in the UI consumed it; update the load tests and `docs/openspec-format.md`.
- [Large config file] → Read once per change like any spec; the OpenSpec CLI limits `context` to 50 KB so size is bounded in practice.
- [Reserved ID collides with a real item] → Capability IDs cannot start with `/`, so no collision; assert this in a test.

## Migration Plan

None. This is additive UI behavior with no persisted state. Rollback is reverting the change.
