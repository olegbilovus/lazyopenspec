## MODIFIED Requirements

### Requirement: Session switcher overlay and session management
Pressing `x` (or clicking the header session badge when 2+ sessions are open) SHALL open a centered floating Session Switcher modal over the live UI with active (`*`) and unread (`●`) indicators, repo name, path, active change count, unread count, and last activity summary/time. Users SHALL switch via `j`/`k`/arrows + `enter`, `1`–`9`, or click, add a directory via `a`, close a session via `d` (keeping >=1 open), and close via `esc`, `x`, or outside click.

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

### Requirement: Manual reload, external editor, help overlay, and mouse controls
The viewer SHALL support forcing reload via `r`, opening the active file in `$VISUAL`/`$EDITOR`/`vi` via `e` when in `PATH`, toggling the centered Session Switcher (`x` or header pill), Theme Picker (`t`), and scrollable Help modal (`?`), left-clicking panels/rows/tabs/chips, drag-selecting text, and wheel scrolling or tab cycling. The `?` Help modal SHALL scroll via `j`/`k`/arrows/`g`/`G`/`ctrl+d`/`ctrl+u`/wheel and close via `esc`, `?`, `q`, or outside click.

#### Scenario: Opening the active artifact in an external editor
- **WHEN** the user presses `e` while a file tab is active and an editor is available in `PATH`
- **THEN** the viewer suspends the TUI and launches `$VISUAL` (or `$EDITOR`, or `vi` if neither is set) with the active tab's file path

#### Scenario: Dismissing help overlay
- **WHEN** the user opens help with `?` and presses `esc`, `?`, `q`, or left-clicks outside the centered modal
- **THEN** the help modal closes without executing another navigation command

#### Scenario: Scrolling the help modal in a short terminal
- **WHEN** the user opens `?` Help in a short terminal where not all keybindings fit and presses `j` or scrolls the mouse wheel down
- **THEN** the help modal scrolls downward to reveal the remaining keybindings and legend while keeping the underlying UI visible around it
