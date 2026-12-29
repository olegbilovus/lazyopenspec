# Proposal

## Why

Main specs in `[2] Specs` show only a capability's current requirements and active pending deltas, while `[3] Archive` lists all archived changes flat by date across every capability. Because archived changes retain their delta specs under `openspec/changes/archive/<YYYY-MM-DD>-<name>/specs/<capability>/spec.md`, indexing those archived deltas by capability lets users trace how any spec evolved over time and jump directly to the archived change that shaped it—entirely from files already loaded in memory, with zero Git calls.

## What Changes

- Index archived change delta specs by target capability ID from the active snapshot's archive list, ordered newest-first matching `[3] Archive`.
- Add a synthetic `History N` tab on main specs that have at least one archived delta targeting them (placed after `spec.md` and pending `Δ` tabs, and before any conflict source or `Problems` tab).
- Add a clickable `History N` chip on the main spec detail header row (mirroring `✗ N` / `N conflicts` and `Δ pending:` links) and an `H` keyboard shortcut to toggle `History` from `Specs` or `Main` (opening `History` in `Main`, or returning to `spec.md` when `History` is already active).
- Render the `History` tab as a navigable list of archived changes showing archive date, change name, per-capability delta operation counts (`+added ~modified -removed →renamed`), and proposal summary.
- Let users move through entries with `j`/`k`/arrows/`g`/`G` and open the selected entry with `Enter` or left-click, jumping to `[3] Archive` with that archived change selected and its `Δ <capability>` tab active in the main pane (revealing it even if `[3] Archive` has an active filter).
- Update `History` automatically on live snapshot reloads (such as when a change is archived) and document the shortcut and tab in `?` Help, contextual footer hints, and `README.md`.

## Capabilities

### New Capabilities

### Modified Capabilities

- `tui-document-viewing`: Adds a read-only `History` tab, clickable header chip, `H` shortcut, and Archive jump navigation for main specs with archived deltas.

## Impact

- **Keyboard shortcuts:** Adds `H` (uppercase) from `[2] Specs` or `[0] Main` (when viewing a main spec with archived history outside Activity) to toggle the `History` tab (focusing the main pane and opening `History`, or returning to `spec.md` while preserving focus when `History` is already active). Inside the `History` tab, `j`/`k`/arrows/`g`/`G` select entries and `Enter` opens the selected archived change's delta tab in `[3] Archive`. Lowercase `h` (return to list) is unchanged.
- **CLI flags:** No CLI flags are added or changed.
- **Cross-platform behavior (macOS, Linux, Windows):** Uses only already-loaded snapshot paths and normalized capability IDs, with mouse click, wheel, and keyboard behavior consistent across macOS, Linux, and Windows (including `--read-only --network none` containers).
- **Out of scope:** Mutating any files in `openspec/`, shelling out to `git log` or the `openspec` CLI, opening ad-hoc archived delta preview tabs inside `[2] Specs`, showing history on `config.yaml` / Changes / Archive items, adding list-row badges in `[2] Specs`, or altering OpenSpec parsing/validation counts.
