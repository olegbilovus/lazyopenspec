# Proposal

## Why

Outside `[4] Activity`, pressing `d` exclusively diffs the working tree against `HEAD` and pressing `D` is a no-op. When agents commit tasks on a feature branch or linked worktree, `git diff HEAD` reports no uncommitted changes; and when reviewing a delta spec tab (`Δ <cap>` in Changes or `Δ <change>` on Specs), `git diff HEAD` dumps raw delta sections instead of showing how the delta transforms the existing main spec even though `spec.ApplyDelta` and lock-free `gitx` merge-base utilities already exist in the codebase.

## What Changes

- Enable `D` and clicking the right-aligned tab-bar `[diff: ...]` badge outside Activity (`Changes`, `Specs`, and `Archive`) to cycle diff bases while keeping `d` defaulting to `vs HEAD` for consistency and backward compatibility.
- Add a semantic delta diff base (`vs specs/<cap>/spec.md`) for active delta spec tabs (in `Changes` and pending `Δ` tabs in `Specs`) when a matching main spec exists, projecting the delta onto the main spec in memory via `spec.ApplyDelta` (works both inside and outside Git repositories).
- Add a lock-free Git branch merge-base diff base (`vs <base>`) comparing the current working-tree artifact against the auto-detected repository base commit (`origin/HEAD` → `main` → `master` → shared linked-worktree ancestor) using `GIT_OPTIONAL_LOCKS=0` and in-memory unified diffing.
- Preserve independent scroll offsets per diff base, update footer hints and `?` Help to document `D` outside Activity, and fall back cleanly on ineligible tabs, clean branches, unborn repositories, or non-Git directories.

## Capabilities

### New Capabilities
- *(none)*

### Modified Capabilities
- `git-integration`: Add lock-free branch merge-base detection and working-tree-vs-merge-base diffing alongside existing `HEAD` diffs.
- `tui-document-viewing`: Add diff base cycling (`D` and clickable tab-bar `[diff: ...]` badge) outside Activity across `vs HEAD`, semantic `vs main spec` projection on active delta tabs, and `vs base branch`, with per-base scroll memory and Help/footer discoverability.

## Impact

- **Affected packages**: `internal/gitx` (base-ref detection and commit-blob reading), `internal/ui` (`sessionState` diff base & branch-baseline cache, `mainpane.go`, `mainpane_content.go`, `mainpane_header.go`, `model.go`, `model_key.go`, `render_status.go`, `render_help.go`), and documentation (`README.md`, `docs/fork-changes.md`).
- **Keyboard & mouse shortcuts**: `d` preserves its `vs HEAD` default on `Changes`, `Specs`, and `Archive`; `D` (previously a no-op outside Activity) now enables diff mode on the next eligible base or cycles bases when diff mode is active; clicking the tab-bar `[diff: ...]` badge cycles diff bases whenever multiple bases are available. Activity's `d`/`D` Step vs Total behavior is unchanged.
- **CLI flags**: None added; base-branch resolution is automatic.
- **Cross-platform (macOS, Linux, Windows)**: All Git lookups use `GIT_OPTIONAL_LOCKS=0` with bounded timeouts and no network access; Git tree paths are converted with `filepath.ToSlash` relative to the Git toplevel, and `diffx.Unified` normalizes `\r\n` vs `\n` so Windows CRLF checkouts diff cleanly against LF Git blobs.
- **Out of scope**: Rendered Markdown "Preview Merged Spec" view, combined multi-delta (`Δ2+`) spec preview, a `--base-branch` CLI override flag, `git fetch` or any network/write Git operations, and any mutation of watched `openspec/` files (preserving the strictly read-only viewer model).
