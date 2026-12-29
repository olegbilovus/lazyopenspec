# Design

## Context

See `proposal.md` for motivation. Today, `internal/ui/view_index.go` builds a per-snapshot index (`snapshotViewIndex`) for `Changes` recency order and `Specs` pending active deltas (`pending map[string][]tab`), recomputed only when the active view snapshot pointer changes. Main specs already render a synthetic `Problems` tab (`internal/ui/problems.go`) using reserved key `!problems`, clickable metadata chips in `internal/ui/mainpane_header.go`, keyboard shortcut `p` in `internal/ui/model_key.go`, and row-hit-mapped cursor navigation (`problemCursor`, `problemRows`, `problemFirst`). In multi-worktree views, `combineWorktrees` (`internal/ui/worktrees.go`) populates `viewSnapshot().Archive` from the opened checkout so `[3] Archive` always matches `viewSnapshot().Archive`.

## Goals / Non-Goals

**Goals:**
- Compute capability-to-archive history once per snapshot swap in `snapshotViewIndex`, with zero extra work on unchanged polls and zero Git or `openspec` CLI invocations.
- Reuse the established `Problems` synthetic-tab, clickable-chip, and line-mapped viewport interaction patterns so `History` feels native and predictable in both landscape and compact 60×16 portrait layouts.
- Preserve per-capability delta counts (even when an archived change modified multiple capabilities) without altering `internal/spec` parsing or validation contracts.

**Non-Goals:**
- Indexing `git log` or diffing historical commits.
- Opening archived deltas as ad-hoc tabs inside `[2] Specs` (activating an entry jumps directly to `[3] Archive`).
- Showing history for `config.yaml`, active Changes, Archive items, or Activity entries.
- Adding list-row badges to `[2] Specs` rows.

## Decisions

### 1. Index archived deltas by capability in `snapshotViewIndex`
- **Choice:** Extend `snapshotViewIndex` (`internal/ui/view_index.go`) with `history map[string][]specHistoryEntry`, keyed by capability ID (`a.Capability()`). Iterate `snapshot.Archive` in its already-sorted newest-first order; for each `KindDelta` artifact `a`, record `{changeID, name, archivedOn, rel, summary, deltas: spec.ParseDelta(a.Content)}`.
- **Rationale:** Computing `spec.ParseDelta(a.Content)` per archived delta only when `snapshot` changes avoids modifying `spec.Artifact` (preserving `slices.Equal(old, c.Artifacts)` in `internal/spec/validate.go`) and gives accurate per-capability counts when one archived change touches multiple specs. Using `snapshot.Archive` directly guarantees every History entry exists in `[3] Archive` in both single-checkout and multi-worktree views.
- **Alternative considered:** Storing `Deltas` on `spec.Artifact` during file loading. Rejected because `snapshotViewIndex` already owns cross-item capability projections (`pending`) and keeping `spec.Artifact` unchanged avoids touching parser/loader structs.

### 2. Synthetic `!history` tab positioned before `Problems`
- **Choice:** Add `history bool` to `tab` (`internal/ui/mainpane.go`) and reserved key `historyTabKey = "!history"`, emitting `History N` on main specs (`t.panel == panelSpecs && t.spec.ID != spec.ConfigID`) only when `len(entries) > 0`. Place it after `spec.md` and pending `Δ` tabs, and before `m.conflictTab` and `Problems`.
- **Rationale:** The `tui-problems` spec requires `Problems` to remain the final tab in the tab bar. Using a synthetic tab with `case tb.history:` ahead of `case m.diffMode:` in `syncMain` cleanly enforces non-selectable, non-TOC, non-diff, non-editor boundaries identically to `Problems`.

### 3. Clickable `History N` header chip and `H` keybinding
- **Choice:** Render `History N` in `specHeaderRow3` (`internal/ui/mainpane_header.go`) using `th.renSt` (matching the existing archive accent color used for `✓` archived events in Activity) with a `headerHit{tabKey: historyTabKey}` between the requirement/scenario counts and `Δ pending:` / `✗ N`. Bind uppercase `H` in `internal/ui/model_key.go` from `panelSpecs` or `panelMain` (when `!m.fromActivity`) to toggle `History` when the selected main spec has history: if `History` is already active, switch back to `spec.md` while keeping the current panel focus; otherwise focus `panelMain` and select `historyTabKey`.
- **Rationale:** Uppercase `H` is unused, avoids conflicting with lowercase `h` (back to list), and mirrors `p` for `Problems`. In compact portrait mode (`60×16`), `History N` remains immediately visible in the tab bar and accessible via `H`, keeping `compactDetailMetadata` reserved for urgent conflict/validation diagnostics.

### 4. Interactive History rendering and Archive jump with filter reveal
- **Choice:** Create `internal/ui/history.go` mirroring `internal/ui/problems.go` with per-session cursor state (`historyFor`, `historyCursor`, `historySelectedID`, `historyRows`, `historyFirst`). Render each entry with date (`YYYY-MM-DD` when present), change name, compact delta counts (`+A ~M -R →N`), and wrapped proposal summary (when present), keeping row-to-entry mapping (`historyRows`) accurate across wrapping so clicking any line of an entry activates it.
- On `Enter` or click (`openHistoryEntry`): locate `entry.changeID` in `panelArchive`; if hidden by an active `/` filter on Archive, set `m.filterReveal[panelArchive] = entry.changeID` and clear `m.filterCache[panelArchive]` (matching `openSearchResult` and `peekEvent`); update `m.cursors[panelArchive]`, `m.selected[panelArchive]`, `m.lastList = panelArchive`, `m.fromActivity = false`, `m.activeActivity = activityRowID{}`, `m.diffMode = false`, `m.tabs[targetKey(panelArchive, entry.changeID)] = entry.rel`, and keep `m.focus = panelMain`.
- **Rationale:** Preserving `historySelectedID` across live snapshot reloads keeps the user anchored to the same historical entry if a new change is archived above it. Clearing `diffMode` on jump avoids landing on `"No uncommitted changes"` for archived files.

## Risks / Trade-offs

- **Spec with many archived changes (e.g., 20+ entries) in narrow/short terminals:** Long lists need smooth keyboard scrolling and accurate click hit-testing after wrapping. → Mitigation: Mirror `revealProblem` and `problemRows` line-to-entry mapping, test wrapped clicks and `60×16` keyboard navigation.
- **Active `/` filter on Archive when jumping from History:** A naive index lookup would silently fail when Archive is filtered. → Mitigation: Use `m.unfilteredView().indexOf(panelArchive, id)` + `m.filterReveal[panelArchive] = id`, matching existing search and Activity jumps, and clear `filterReveal` when the user next moves inside Archive.
- **Tab bar overflow on specs with multiple pending deltas + History + Problems:** Adding another tab increases tab-bar width. → Mitigation: Existing `tabWindowRange` and `‹`/`›` overflow arrows already handle arbitrary tab counts; `H` provides direct access even when `History N` is scrolled off-edge.

## Migration Plan

No persistent data, configuration, or CLI flag changes. Removing the feature requires no migration.
