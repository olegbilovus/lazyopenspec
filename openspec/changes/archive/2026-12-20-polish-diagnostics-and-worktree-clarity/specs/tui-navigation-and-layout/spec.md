## MODIFIED Requirements

### Requirement: Artifact and pending-delta file tabs
The main pane SHALL present one tab per artifact, switchable via `[` and `]`, tab or `‹`/`›` clicks, tab-bar wheel scrolling, or header chip and `Δ pending` clicks. When validation problems or conflicts exist, the tab bar SHALL end with `✗ Problems N` (if any error or conflict exists) or `! Problems N` (warnings only), where `N` is the combined count; otherwise it SHALL be absent. Clicking any header tab target SHALL focus the main pane, switch to the tab, and preserve `d` diff mode.

#### Scenario: Viewing pending deltas from a main spec
- **WHEN** a user selects a main spec targeted by two active changes' delta specs and presses `]`
- **THEN** the main pane switches from `spec.md` to the first active change's `Δ <change-id>` delta tab

#### Scenario: Clicking a file or delta tab in the main pane tab bar
- **WHEN** a change with `proposal.md`, `tasks.md`, and `Δ auth` is shown and the user left-clicks `proposal.md` or `Δ auth` on the tab bar
- **THEN** the main pane switches immediately to that tab, focuses the main pane, and renders the clicked file

#### Scenario: Clicking status chips or pending delta names in the header
- **WHEN** the user left-clicks `✓ proposal` or `✓ specs` on a change header (or a change name under `Δ pending:` on a main spec header)
- **THEN** the main pane switches to `proposal.md`, the first/next delta tab, or that pending change's `Δ <change-id>` tab respectively
- **AND** clicking a missing `○` chip leaves the current tab unchanged

#### Scenario: Scrolling or clicking overflow arrows on the tab bar
- **WHEN** the user scrolls the mouse wheel over the tab bar or clicks a `‹`/`›` overflow arrow
- **THEN** the main pane cycles to the previous or next tab without scrolling the document viewport

#### Scenario: Problems tab appears only when needed
- **WHEN** a change has no validation problems and then an agent writes a delta requirement without a scenario
- **THEN** after the next reload a `Problems` tab appears at the end of that change's tab bar
- **AND** it disappears again once the problem is fixed

#### Scenario: Unified Problems tab label for conflicts and validation problems
- **WHEN** a change has 2 conflicts and no validation problems
- **THEN** the tab bar ends with `✗ Problems 2`
- **WHEN** a change has 1 validation warning and no errors or conflicts
- **THEN** the tab bar ends with `! Problems 1`
- **WHEN** a change has 3 validation problems and 2 conflicts
- **THEN** the tab bar ends with `✗ Problems 5`

### Requirement: Session switcher overlay and session management
Pressing `x` (or clicking the header session badge when 2+ sessions are open) SHALL open a centered floating Session Switcher over the live UI with active (`*`) and unread (`●`) indicators, repo name, path, change count (`N local` in multi-worktree groups, `N active` otherwise), unread count, and last activity. Users SHALL switch via `j`/`k`/arrows + `enter`, `1`–`9`, or click, add a directory via `a`, close a session via `d` (keeping >=1 open), and close via `esc`, `x`, or outside click.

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

### Requirement: Compact detail header
When a stacked layout has limited height, the detail pane SHALL use fewer header rows to give more space to the document. It SHALL retain the item identity, artifact tabs, and applicable Problems and conflict actions. When the Problems tab is open in compact layout for an item that has only conflicts (and no validation problems), the Problems body SHALL omit the redundant top `N conflicts` summary line because the compact detail header already displays it.

#### Scenario: Opening Problems from a compact preview
- **WHEN** a selected change has validation problems or conflicts in a 60×16 stacked layout
- **THEN** the detail pane shows the change identity once, the artifact tab bar, and the applicable diagnostic controls alongside a visible document viewport
- **AND** clicking a visible diagnostic control opens the Problems tab

#### Scenario: Avoiding duplicate conflict summary in compact Problems view
- **WHEN** a change has 1 conflict and no validation problems in a 60×16 stacked layout and the user opens its Problems tab
- **THEN** the compact detail header shows `1 conflict`
- **AND** the Problems body begins directly with the conflict entry rather than repeating a `1 conflict` summary row

### Requirement: Built-in color themes and live-preview Theme Picker
The viewer SHALL provide seven built-in themes (`default`, `matte-industrial`, `catppuccin-mocha`, `tokyo-night`, `gruvbox`, `nord`, `dracula`) inheriting the terminal background across panels, selections, diffs, and markdown, with clear contrast between `<15s` and `<2m` freshness dots. Pressing `t` SHALL open a centered Theme Picker with swatches and `*` marker, live-previewing on `j`/`k`/arrows/wheel, confirming via `enter`/`1`–`7`/click, and reverting on `esc`/`t` or outside click.

#### Scenario: Live preview and confirmation in the Theme Picker
- **WHEN** the user presses `t`, moves to `matte-industrial` with `j`, and presses `enter` (or clicks it)
- **THEN** the viewer previews `matte-industrial` as the cursor moves onto it
- **AND** confirming closes the overlay and keeps `matte-industrial` active, re-rendering markdown and diffs with the new palette

#### Scenario: Canceling the Theme Picker reverts to the prior theme
- **WHEN** the viewer is using `default`, the user presses `t`, moves down to preview `matte-industrial`, and presses `esc` or `t`
- **THEN** the overlay closes and the active theme reverts to `default`

#### Scenario: Quick-jumping to a theme by number
- **WHEN** the Theme Picker is open and the user presses `2`
- **THEN** the viewer applies the second theme (`matte-industrial`) and closes the overlay

#### Scenario: Distinguishable freshness dot contrast in dark themes
- **WHEN** the viewer renders in dark mode using any built-in theme (including `default`, `gruvbox`, and `dracula`)
- **THEN** the `<15s` freshness dot color is noticeably brighter than the `<2m` dot color so recently edited items stand out clearly in lists and the Help legend
