# Proposal

## Why

Users running agents across multiple repositories or git worktrees currently have to launch a separate `lazyopenspec` process in a separate terminal split for every directory. Supporting multiple tracked directories ("sessions") inside a single `lazyopenspec` instance—with a Copilot/Claude-CLI-style `x` session switcher showing live activity and unread changes—lets users monitor and jump between all active workspaces from one terminal pane.

## What Changes

- Accept multiple positional target paths on the CLI (`lazyopenspec [flags] [path...]`), resolving each via `spec.FindRoot` / `spec.DisplayRoot` and deduplicating paths that resolve to the same repository root.
- Refactor `internal/ui` to manage multiple per-run in-memory sessions, each preserving its own snapshot, git status, Activity version history (`v1..vN`), active tabs, cursors, and scroll positions.
- Poll all open sessions in the background on the normal poll interval (stat-only `spec.Scan`), recording Activity versions and incrementing an `unreadCount` + `lastActivity` summary whenever an inactive session receives live edits; switching into a session clears its unread count. Follow mode (`f`) stays scoped to the active session.
- Add an `x` **Session Switcher** overlay (also opened by clicking the `[N/M]` session pill in the top header when 2+ sessions are open):
  - Displays each session's active/unread marker (`*` / `●`), repo name + tilde path, active change count, unread count (`+N new`), and last activity detail + relative time.
  - Supports `j`/`k`/arrows + `enter`, `1`–`9` quick-jump, and mouse click/wheel to switch sessions; `a` to add a new directory via inline text input (with `~` expansion, paste support, and existence validation); `d` to close/remove a session (keeping at least 1 session open); and `esc` or `x` to close the overlay.
- Update the top header bar (showing a clickable `[1/3]` or `[1/3 · +4 new]` badge when 2+ sessions exist), window title, footer hints, `?` help overlay, and `README.md`.

### Out of Scope

- Persisting the session list to disk across restarts (sessions are strictly per-run in memory; zero disk writes).
- Auto-scanning parent directories or discovering git worktrees automatically.
- Auto-switching sessions in Follow mode (`f`) when a background session changes.
- Mutating files in any watched `openspec/` directory.

## Capabilities

### New Capabilities

### Modified Capabilities
- `cli-and-root-discovery`: Accept one or more positional target paths (`lazyopenspec [flags] [path...]`), resolving and deduplicating them into initial sessions.
- `tui-navigation-and-layout`: Add multi-session background polling with unread tracking, header session badge, and the `x` Session Switcher overlay (navigate, click, `1`–`9` jump, `a` add directory, `d` close session).

## Impact

- **Code:** `main.go`, `internal/ui` (`model.go`, `render.go`, `mainpane.go`, `activity.go`, plus a new `session.go` and unit tests), `README.md`.
- **Keyboard shortcuts:** Adds `x` (toggle Session Switcher overlay); inside the overlay: `j`/`k`/arrows, `enter`, `1`–`9`, `a` (add path), `d` (remove session), `esc`/`x` (close).
- **CLI flags:** None; positional arguments expand from `[path]` to `[path...]`.
- **Cross-platform (macOS, Linux, Windows):** Uses existing `spec.FindRoot`, `os.UserHomeDir` (`~` expansion), and `charm.land/bubbles/v2/textinput` (already in `go.mod`); works identically on macOS, Linux, and Windows.
- **Dependencies:** None (reuses `charm.land/bubbles/v2/textinput`).
