# Design

## Context

See [proposal.md](proposal.md) for motivation and scope.

Currently `Model` (`internal/ui/model.go`) holds all repository state (snapshot, fingerprint, git status, Activity entries, tabs, scroll offsets, cursors, diff cache, selection) directly as fields on `Model`, and `main.go` constructs `ui.Options{Root, Display, ...}` from only `positional[0]`.

## Goals / Non-Goals

**Goals:**
- Refactor `Model` cleanly so multi-session state is idiomatic and non-invasive: keep the currently active session's state hot on `Model` (or store a `[]*session` slice with `saveActiveSession()` / `loadSession(idx)` — wait, let's compare both!).
- Tag every async message (`scannedMsg`, `loadedMsg`, `gitMsg`, `diffMsg`) with a stable `sessionID int` so background poll/load/git results always route to the exact session that requested them even after switching or closing sessions.
- Poll all open sessions on `pollMsg` with stat-only `spec.Scan` and update background sessions' `snap`, `activity`, `unreadCount`, and `lastActivity` cleanly without touching the active session's UI state.
- Render the `x` Session Switcher overlay inside `g.body` (the same proven pattern as `m.showHelp`), with exact width/height guarantees (`TestViewFitsTerminal` passes at every size down to 1x1).

**Non-Goals:**
- Persisting sessions to disk.
- Sharing `mdRenderer` cache differently (`mdRenderer` already keys on `path|mod|width|style` and safely serves multiple sessions!).

## Decisions

### 1. Session data model: `session` struct + active swap vs direct pointer
Compare two Go architectures:
- **Direct `sessions []*session` + `active int` with `cur() *session`**, vs
- **Keeping `sessionState` embedded in `Model` and storing inactive sessions in `sessions []session`**.

**Choice: Store `sessions []*session` with `active int` AND embed `session` fields in `Model`? Wait — even cleaner: `session` struct holding all per-repo fields, with `Model` holding `sessions []*session` and `active int`, OR `sessionState` embedded in `Model` and swapped on switch!**
Wait — think carefully about Bubble Tea's value receiver `Update(msg tea.Msg) (tea.Model, tea.Cmd)` and all the existing unit tests (`model_test.go`, `activity_test.go`, `selection_test.go`, `tabs_test.go`)!
- Existing unit tests directly access `m.snap`, `m.activity`, `m.cursors`, `m.selected`, `m.focus`, `m.diffMode`, `m.fromActivity`, `m.sel`, `m.vp`, etc.!
- If we embed `sessionState` anonymously in `Model` (`type Model struct { sessionState; ... }` — wait: if `Model` holds `sessions []*sessionState` where `m.sessions[m.active]` IS synced on switch, OR even cleaner: `Model` embeds `*sessionState`!!):
  - **THINK ABOUT `Model` EMBEDDING `*sessionState`!**
    - `m.snap`, `m.activity`, `m.cursors`, `m.selected`, `m.focus`, `m.diffMode`, `m.vp`, `m.sel`, etc. ALL continue working verbatim with ZERO breaking churn across `model.go`, `mainpane.go`, `render.go`, `activity.go`, and ALL 4 test files!
    - `m.sessions` is `[]*sessionState` and `m.sessionState = m.sessions[m.active]`!
    - Switching to session `idx` is literally:
      1. `m.active = idx`
      2. `m.sessionState = m.sessions[idx]`
      3. `m.sessionState.unreadCount = 0`
      4. `m.sessionState.lastViewedAt = m.now`
      5. `m.mainKey = ""` (force `syncMain()` to refresh viewport for newly active session)
      6. `m.clampAll()`
    - Updating a background session `s` (when `scannedMsg{sessionID}`, `loadedMsg{sessionID}`, or `gitMsg{sessionID}` arrives for `s != m.sessionState`):
      - Route directly to `s`!
      - Apply `s.applySnapshot(next, isActive, m.now)` — when `!isActive`, it updates `s.snap`, calls `s.recordActivity(...)`, increments `s.unreadCount += len(events)`, updates `s.lastActivityAt` / `s.lastActivityDetail`, and does NOT trigger `followEvent` or touch the active viewport!
    - Wait: check Bubble Tea value-copy safety with `*sessionState` in tests!
      Look at `activity_test.go` lines 163–164 (`m2 := m; m2.activity = ...`) — in Go, if `m2 := m` copies a pointer `*sessionState`, mutating `m2.activity` would mutate `m.activity`! Only `TestResolveEventFallbacksAndRemovedTarget` does `m2 := m` (and doesn't reuse `m.activity` afterwards), AND `Model.Update` is sequential on Bubble Tea's event loop, so `*sessionState` is 100% race-free (background goroutines NEVER read/write `*sessionState`; they only return `scannedMsg` / `loadedMsg` / `gitMsg` / `diffMsg` carrying `sessionID`!).
      Even safer: in `syncMain()`, `m.vp` lives on `sessionState`, so every session keeps its own exact viewport scroll state, tabs, diffs, Activity versions, and selection!

### 2. Async message routing by `sessionID int`
Assign each session a monotonically increasing `id int` (`nextSessionID++`):
- `scannedMsg{sessionID int, fp spec.Fingerprint}`
- `loadedMsg{sessionID int, snap *spec.Snapshot, err error}`
- `gitMsg{sessionID int, status gitx.Status}`
- `diffMsg{sessionID int, path, key, text string, err error}`

On `Init()`:
- Batch `tea.RequestBackgroundColor`, `m.pollCmd()`, and `m.scanCmd(s)` for every initial session `s`!
On `pollMsg`:
- Only ONE poll timer runs globally (`m.pollCmd()` rescheduled once per `pollMsg`, NOT per `scannedMsg`, so N sessions don't multiply poll ticks!).
- For each session `s` in `m.sessions`:
  - Schedule `m.scanCmd(s)` (if `!s.scanning`)
  - If `m.now.Sub(s.gitAt) >= gitEvery`, schedule `m.refreshGit(s)`
On `scannedMsg`:
- Look up session `s := m.sessionByID(msg.sessionID)`. If closed (`s == nil`), ignore!
- If `!s.loading && (s.fp == nil || len(s.fp.Changed(msg.fp)) > 0)`, record `s.fp = msg.fp`, set `s.loading = true`, return `m.loadCmd(s)`.
On `loadedMsg`:
- Look up `s := m.sessionByID(msg.sessionID)`. If nil, ignore!
- Apply snapshot to `s` (if `s == m.sessionState`, run active UI updates + follow mode; if background, increment `s.unreadCount += len(events)` when `prev != nil && len(events) > 0`, and record `s.lastActivityAt` / `s.lastActivityDetail`).

### 3. CLI Options (`ui.SessionTarget`)
In `internal/ui/model.go`:
```go
type SessionTarget struct {
    Root    string // symlink-resolved repository root
    Display string // unresolved user-facing path
}
```
Add `Sessions []SessionTarget` to `ui.Options` (keeping `Root` and `Display` backward-compatible so existing callers/tests using `ui.Options{Root: root}` continue working unchanged by seeding a single session from `Root`/`Display` when `len(opts.Sessions) == 0`!).
In `main.go`:
- Default `positional = []string{"."}` when empty.
- Resolve each path via `spec.FindRoot` + `spec.DisplayRoot`, deduplicating by resolved `Root` in argument order, and pass `Sessions` to `ui.New(...)`.

### 4. Session Switcher Overlay (`x`) and Header Badge
- **Header pill (`renderHeader`):**
  - When `len(m.sessions) > 1`, render a badge next to the repo path: `[<active+1>/<total>]` or `[<active+1>/<total> · +<otherUnread> new]` (styled with accent/fresh when `otherUnread > 0`).
  - Record its horizontal bounds `[x0, x1)` on row 0 (`y == 0`) so clicking it in `handleClick` opens `m.showSessions = true`!
- **Overlay rendering (`renderSessionsOverlay`):**
  - Rendered inside `box(...)` filling `g.body` (just like `m.showHelp`), guaranteeing exact terminal fit at every size!
  - Lists each session row with:
    - Cursor bar `▌` on `sessionCursor`
    - Active/unread icon: `*` (accent) if active, `●` (fresh) if `unreadCount > 0`, space otherwise
    - Number `1.`..`9.` (muted) for quick-jump discoverability
    - Repo basename (bold) + `tildePath(s.display)` (muted)
    - Active changes count (`2 active`)
    - Right-aligned status: `viewing` / `+N new` (fresh) + last activity detail + `ago(m.now, lastAt)` (falling back to latest active change `ModTime` if no live edit yet, or `no edits yet`).
  - When `m.addingSession` is true: render an inline `Add directory: <textinput>` prompt (using `bubbles/v2/textinput`) + any validation error (e.g. `not a directory` / `path not found`) at the bottom of the overlay!
  - Mouse click inside the overlay:
    - Clicking a session row (`y` inside the list area) switches immediately to that session and closes the overlay!
    - Mouse wheel scrolls/moves `sessionCursor`.
  - Adding a directory (`a` -> type path -> `enter`):
    - Expand leading `~` via `os.UserHomeDir()`.
    - Validate `os.Stat(path)` exists and is a directory; if invalid, keep input open and show error message.
    - Resolve via `spec.FindRoot` / `spec.DisplayRoot`.
    - If a session with the same resolved `Root` already exists, switch directly to it and close the overlay!
    - Otherwise append new session, switch to it, close overlay, and kick off initial `scanCmd(s)`!
  - Closing a session (`d`):
    - Only when `len(m.sessions) > 1`. Remove `m.sessions[m.sessionCursor]`. Adjust `m.active` and `m.sessionState` cleanly if the active or an earlier session was removed!

## Risks / Trade-offs

- **Global poll timer vs per-session poll timer** → Moving `m.pollCmd()` scheduling to `Init()` + `pollMsg` (instead of `scannedMsg`) ensures polling stays strictly once per `--interval` regardless of how many sessions are open.
- **Stale async messages after closing a session** → Tagging every async message with `sessionID` and ignoring unknown IDs prevents closed sessions from ever corrupting active state.
- **Windows paths with spaces or backslashes in `a` add-dir prompt** → Trimming surrounding quotes (`"C:\path\with spaces"`) and expanding `~` with `filepath.Join(home, rest)` makes pasting paths from Windows Explorer / terminals seamless.
