# tui-sessions Specification

## Purpose
Defines independent directory sessions, background activity and unread counts, and switching between sessions.

## Requirements

### Requirement: Multi-session background polling and unread tracking
The viewer SHALL support multiple open directory sessions in memory, each maintaining independent snapshots, git status, Activity version history, tabs, and scroll positions. Background sessions SHALL continue stat-based polling so live edits update their Activity history and increment an unread counter and last-activity summary without moving focus or triggering Follow mode on the active session. Switching to a session SHALL clear its unread counter.

#### Scenario: Background session receives edits while viewing another session
- **WHEN** sessions A and B are open, the user is viewing session A, and an agent edits `tasks.md` in session B
- **THEN** session B records the edit in its Activity version history and increments its unread count
- **AND** the active view stays on session A while the header indicates unread activity in other sessions

#### Scenario: Switching to a session clears its unread count
- **WHEN** session B has 3 unread edits and the user switches to session B
- **THEN** session B's unread count resets to 0 and its preserved tabs, scroll state, and Activity history are shown

### Requirement: Session switcher overlay and session management
Pressing `x` (or clicking the header session badge with 2+ sessions) SHALL open a centered Session Switcher showing active (`*`), unread (`●`), repo name, path, change count (`N local` in multi-worktree groups, `N active` otherwise), unread count, and last activity. Users SHALL switch via `j`/`k`/arrows + `enter`, `1`–`9`, or click, add via `a`, close via `d` (keeping >=1 open), and close via `esc`/`x`/outside click. Narrow widths SHALL fit whole footer hints in priority order.

#### Scenario: Switching sessions via overlay keyboard or click
- **WHEN** the user opens the Session Switcher with `x` and clicks or presses `enter` on another session
- **THEN** the modal closes, the viewer switches to that session, and the window title updates to that repository

#### Scenario: Adding a directory session from the overlay
- **WHEN** the user presses `a` inside the Session Switcher, enters a valid directory path (with optional `~`), and presses `enter`
- **THEN** the viewer resolves its OpenSpec root, adds it (or switches to it if already open), begins polling it, and switches to it

#### Scenario: Closing a session keeps at least one open
- **WHEN** two sessions are open and the user presses `d` on a session inside the Session Switcher
- **THEN** that session is removed and the remaining session stays active
- **AND** pressing `d` when only one session remains leaves that session open

#### Scenario: Clicking outside the Session Switcher closes it
- **WHEN** the Session Switcher modal is open over the live UI and the user left-clicks outside its bounds
- **THEN** the Session Switcher closes without changing the active session

#### Scenario: Local change counts on linked worktree sessions
- **WHEN** a repository has linked worktrees alongside a separate single-checkout repository and the user opens the Session Switcher with `x`
- **THEN** each linked worktree row displays its per-worktree count as `N local`
- **AND** the single-checkout repository row displays its count as `N active`

#### Scenario: Whole footer hints in narrow Session Switcher
- **WHEN** the user opens the Session Switcher with `x` in a 60×16 terminal
- **THEN** the modal footer shows whole hints without mid-token ellipsis truncation, retaining `enter switch`, `a add dir`, `d close` (when 2+ sessions are open), and `esc/x close`
