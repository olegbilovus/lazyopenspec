# Proposal

## Why

When an agent edits a file multiple times during a session (`v1` -> `v2` -> `v3` -> ...), pressing `d` in `[4] Activity` currently only shows the single-step diff (`v(K-1) -> vK`). Users cannot see the cumulative session diff (`v1 -> vK`) of a regular file, nor can they see the up-to-date semantic diff of a multi-version delta spec (`vK`) projected onto its existing main spec `openspec/specs/<cap>/spec.md`.

## What Changes

- Add a sticky **Step vs Total** diff base toggle (`D`) for `[4] Activity` version diffs:
  - **Step mode (default):** diffs `v(K-1) -> vK` for `K > 1` (and for `v1`, projects delta specs onto `openspec/specs/<cap>/spec.md` or diffs empty `"" -> v1`).
  - **Total mode (`D`):**
    - For regular files (`proposal.md`, `design.md`, `tasks.md`, main specs, or new-capability delta specs): diffs the oldest retained session version (`v1`, or `vM` if trimmed at 50 versions) against `vK` (`[total: v1 -> vK]`).
    - For delta specs (`specs/<cap>/spec.md`) targeting an existing main spec `openspec/specs/<cap>/spec.md`: projects `vK` onto the main spec via `spec.ApplyDelta` and diffs `mainSpec -> projected` (`[vs specs/<cap>/spec.md]`), even when `K > 1`.
- Pressing `D` while viewing an Activity file with diff mode OFF enables diff mode directly in Total mode; pressing `D` while diff mode is already ON flips between Step and Total. Outside Activity (`Changes`/`Specs`/`Archive`), `d` continues using `git diff HEAD` and `D` does not interfere.
- Make the right-aligned `[diff: ...]` badge on Row 4 (tab bar) clickable when in Activity diff mode to flip between Step and Total with the mouse.
- Update the context-sensitive footer (`D total` / `D step`), `?` help overlay, and `README.md`.

### Out of Scope

- Pinning arbitrary intermediate versions `vJ -> vK` (e.g., `v2 -> v5`).
- Changing `git diff HEAD` behavior in `[1] Changes`, `[2] Specs`, or `[3] Archive`.
- Mutating files in `openspec/` (strictly read-only).

## Capabilities

### New Capabilities

### Modified Capabilities
- `tui-navigation-and-layout`: Update `Activity version diff mode` to support toggling between Step (`v(K-1) -> vK`) and Total (`v1 -> vK`, or semantic projection against `openspec/specs/<cap>/spec.md` for delta specs) via `D` or clicking the tab-bar `[diff: ...]` badge.

## Impact

- **Code:** `internal/ui/model.go`, `internal/ui/mainpane.go`, `internal/ui/render.go`, `README.md`, and unit tests in `internal/ui/`.
- **Keyboard shortcuts:** Adds `D` (toggle Step / Total diff base in Activity; turns diff on in Total mode if diff is currently off).
- **CLI flags:** None.
- **Cross-platform (macOS, Linux, Windows):** Pure in-memory UI state and existing `diffx`/`spec.ApplyDelta` helpers; identical across all platforms.
- **Dependencies:** None.
