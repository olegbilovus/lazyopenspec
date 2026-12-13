## ADDED Requirements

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
Pressing `x` (or clicking the header session badge when 2+ sessions are open) SHALL open a Session Switcher overlay listing all sessions with active (`*`) and unread (`●`) indicators, repo name, path, active change count, unread count, and last activity summary/time. Users SHALL switch via `j`/`k`/arrows + `enter`, `1`–`9`, or mouse click, add a directory via `a` (with `~` expansion and validation), close a session via `d` (keeping at least one open), and close the overlay via `esc` or `x`.

#### Scenario: Switching sessions via overlay keyboard or click
- **WHEN** the user opens the Session Switcher with `x` and clicks or presses `enter` on another session
- **THEN** the overlay closes, the viewer switches to that session, and the window title updates to that repository

#### Scenario: Adding a directory session from the overlay
- **WHEN** the user presses `a` inside the Session Switcher, enters a valid directory path (with optional `~`), and presses `enter`
- **THEN** the viewer resolves its OpenSpec root, adds it (or switches to it if already open), begins polling it, and switches to it

#### Scenario: Closing a session keeps at least one open
- **WHEN** two sessions are open and the user presses `d` on a session inside the Session Switcher
- **THEN** that session is removed and the remaining session stays active
- **AND** pressing `d` when only one session remains leaves that session open

## MODIFIED Requirements

### Requirement: Manual reload, external editor, help overlay, and mouse controls
The viewer SHALL support forcing a snapshot and git reload via `r`, opening the active file tab in `$VISUAL`/`$EDITOR`/`vi` via `e`, toggling the Session Switcher via `x` (or clicking the header session pill), toggling the `?` help overlay (dismissed by any key), selecting panels/rows/tabs/chips via left-click, drag-selecting document text, and scrolling panes or cycling tabs via mouse wheel.

#### Scenario: Opening the active artifact in an external editor
- **WHEN** the user presses `e` while a file tab is active
- **THEN** the viewer suspends the TUI and launches `$VISUAL` (or `$EDITOR`, or `vi` if neither is set) with the active tab's file path

#### Scenario: Dismissing help overlay
- **WHEN** the user opens help with `?` and then presses any key
- **THEN** the help overlay closes without executing that key as a navigation command
