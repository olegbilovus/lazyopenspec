# live-polling-and-activity Specification

## Purpose
Defines live change detection, the Activity feed and its version history, and how users preview, diff, and follow edits.

## Requirements

### Requirement: Stat-based polling and conditional reload
The viewer SHALL poll the `openspec/` directory by scanning file modification times, file sizes, and directory presence without using `fsnotify`. The viewer SHALL use that scan to load the initial snapshot and reuse unchanged files on subsequent polls. A manual reload or a retry after a load error SHALL read the full snapshot.

#### Scenario: An active editing session polls more frequently
- **WHEN** the default adaptive polling detects a change that appears in Activity
- **THEN** that session polls at a 150 ms target interval for up to 1.2 seconds after its most recent change and resumes its quiet cadence afterward
- **AND** other sessions keep their own cadence

#### Scenario: Multiple sessions are quiet
- **WHEN** adaptive polling is enabled and no sessions have recent edits
- **THEN** the active session keeps its 400 ms interval
- **AND** previously loaded background sessions become eligible for a full scan after 750 ms, with staggered dispatch and at most two background scans in flight

#### Scenario: An open file is saved after a quiet period
- **WHEN** the default adaptive polling is between full scans
- **THEN** the viewer checks the open spec or up to four known files from the open change at 100 ms intervals and starts a refresh if their metadata changes
- **AND** the focused check preserves the next full scan for discovering changes elsewhere

#### Scenario: Explicit polling interval
- **WHEN** the viewer starts with `--interval 1s`
- **THEN** sessions poll at the configured fixed interval even during a burst of edits

#### Scenario: No files changed between polls
- **WHEN** a poll tick completes and the scanned fingerprint matches the last loaded fingerprint
- **THEN** the viewer does not re-read or re-parse the markdown files

#### Scenario: An existing artifact is edited
- **WHEN** a poll detects an edited artifact
- **THEN** the viewer reloads that artifact and reuses unchanged files
- **AND** validation is refreshed for affected items, including changes that target an edited main spec

#### Scenario: New empty change directory created
- **WHEN** an agent creates an empty directory under `openspec/changes/`
- **THEN** the fingerprint change detects the new directory presence and triggers a snapshot reload

#### Scenario: Openspec directory appears after startup
- **WHEN** the viewer starts in a repository with no `openspec/` directory and `openspec init` is later run
- **THEN** the next poll detects the new files and loads the repository without restarting the viewer

### Requirement: Snapshot diffing into activity events
When a new snapshot replaces a previous one, the system SHALL emit activity events for created, removed, and archived active changes (matching disappeared changes to archived entries by name, preferring newly added archives), added, edited, or removed change artifacts, task progress transitions (`tasks old → new`), and created, edited, requirement-count-changed, or removed main specs.

#### Scenario: Agent checks off a task
- **WHEN** `tasks.md` changes from 4/10 completed checkboxes to 5/10
- **THEN** the activity feed records a progress event for that change showing `tasks 4/10 → 5/10`

#### Scenario: Agent archives an active change
- **WHEN** an active change disappears from `openspec/changes/` and a matching `YYYY-MM-DD-<id>` entry exists under `openspec/changes/archive/`
- **THEN** the activity feed records an `archived` event pointing to the archived change rather than a `change removed` event

#### Scenario: Main spec requirement count changes
- **WHEN** a main spec is updated and its requirement count changes from 3 to 4
- **THEN** the activity feed records an edit event showing `requirements 3 → 4`

### Requirement: Activity feed ordering, retention, and cursor stability
The viewer SHALL group file-level Activity entries by file (newest-edited first, showing version counts when multiple versions exist) alongside non-file lifecycle events (such as new, archived, or removed items), retain up to 500 entries, and allow clearing the feed and captured versions with `c`. When new events arrive while the Activity cursor is below the top, the viewer SHALL keep the user anchored to the same item or version row.

#### Scenario: New events arrive while reading older activity
- **WHEN** the user has moved the Activity cursor down to an older entry and new events arrive
- **THEN** the Activity cursor stays anchored to the same entry

#### Scenario: Clearing the activity feed
- **WHEN** the user presses `c`
- **THEN** all recorded activity entries and captured file versions are cleared and the Activity cursor resets to the top

### Requirement: In-memory file version history in Activity
On initial load, the viewer SHALL seed Activity with all artifacts of active (unarchived) changes as `v1` ordered newest-first by modification time so they are immediately readable and diffable. On subsequent snapshot updates, the viewer SHALL record created or modified files as versioned entries under that file's Activity group (capturing pre-edit `v1` if unseen, then appending `v2..vN` up to a bounded limit). Clearing Activity with `c` SHALL clear all entries and captured versions.

#### Scenario: Startup seeds unarchived change artifacts
- **WHEN** `lazyopenspec` starts on a repository with active unarchived changes and no live edits have occurred yet
- **THEN** Activity lists the artifacts of those active changes as `v1` ordered by most recent modification time
- **AND** archived changes are not seeded into Activity

#### Scenario: First edit to an existing file captures baseline and new version
- **WHEN** an existing `tasks.md` is edited once during a session
- **THEN** its Activity group holds `v1` (the pre-edit content) and `v2` (the edited content)

#### Scenario: Newly created file edited twice during a session
- **WHEN** a new `proposal.md` is created and then edited twice
- **THEN** its Activity group holds `v1`, `v2`, and `v3` in memory
- **AND** pressing `c` clears the Activity entries and their captured versions

### Requirement: Edit freshness indicators
The viewer SHALL visually distinguish recently edited items, tabs, activity timestamps, and header status using a bright `●` indicator for edits within the last 15 seconds and a dim `●` indicator for edits within the last 2 minutes.

#### Scenario: Artifact modified within 15 seconds
- **WHEN** a change artifact's modification time is less than 15 seconds old
- **THEN** both the change row and the artifact's tab display a bright `●` freshness marker

#### Scenario: Change modified between 15 seconds and 2 minutes ago
- **WHEN** a change's latest modification time is 45 seconds old
- **THEN** the change row displays a dim `●` freshness marker

### Requirement: Selection persistence across reloads
When a new snapshot is applied, the viewer SHALL keep each list panel's cursor pinned to the previously selected item ID if that item still exists in the list.

#### Scenario: New change inserted alphabetically above selection
- **WHEN** `add-due-dates` is selected in Changes and `add-auth` is created above it
- **THEN** the Changes cursor moves to keep `add-due-dates` selected

### Requirement: Project config activity
The viewer SHALL record a created, edited, or removed project config as Activity events, grouped as one file entry with captured `vN` versions that support the same `d`/`D` version diffs as other files. Activity SHALL NOT seed the config at startup. Activating its entry (`enter`, `l`, `right`, or click) SHALL jump to the config row in the Specs list. Selecting a child version row SHALL show that version in the main pane.

#### Scenario: Agent edits the config
- **WHEN** the config changes on disk during a session
- **THEN** Activity shows a config entry with `v1` (the pre-edit content) and `v2` (the edited content)
- **AND** `d` on `v2` shows the step diff from `v1`

#### Scenario: Config is not seeded on startup
- **WHEN** `lazyopenspec` starts on a repository with a config and no live edits
- **THEN** Activity does not list the config

#### Scenario: Jump from Activity to the config
- **WHEN** the user presses `enter` on a config Activity entry and the config still exists
- **THEN** focus moves to the Specs list with the config row selected and its tab active

#### Scenario: Config removed
- **WHEN** the config file is deleted during a session
- **THEN** Activity records a removal for the config
- **AND** activating that entry keeps focus in Activity because the target no longer exists

#### Scenario: Follow mode
- **WHEN** follow mode is on and the config is edited
- **THEN** the selection moves to the config row in the Specs list

### Requirement: Preview and open Activity entries
Activity SHALL preview the selected entry while retaining focus. Selecting a file row SHALL preview its latest capture and expand timestamped versions from `vN` to `v1`. Selecting a child SHALL preview that capture with its version indicator. Past entries and captures SHALL resolve to the archived artifact after archiving, or to the main spec when the delta is absent. `enter`, `l`, and `right` SHALL focus the target panel, leaving focus in Activity if the target is gone.

#### Scenario: Peeking and jumping from Activity
- **WHEN** the user selects an activity event for `specs/auth/spec.md` in Activity
- **THEN** the main pane previews that artifact while focus stays on Activity
- **AND** pressing `enter` moves focus to the Changes panel with that change selected

#### Scenario: Peeking and jumping to a prior event after the change is archived
- **WHEN** an active change has earlier Activity entries (such as `tasks.md` or `specs/auth/spec.md`) and is subsequently archived
- **THEN** selecting one of those earlier entries previews the archived change in the main pane with that artifact tab open
- **AND** pressing `enter` moves focus to the Archive panel with the archived change selected

#### Scenario: Fallback to main spec when delta artifact is absent from Changes and Archive
- **WHEN** an Activity entry references a delta spec `specs/auth/spec.md` whose change or archived delta artifact is no longer present, while `openspec/specs/auth/spec.md` exists
- **THEN** selecting that entry previews `auth` in Specs and pressing `enter` jumps focus to the Specs panel

#### Scenario: Jumping on an entry whose target was removed
- **WHEN** an Activity entry references a removed change or spec that exists in neither Changes, Archive, nor Specs and the user presses `enter`
- **THEN** focus remains in the Activity panel instead of jumping to an unrelated list

#### Scenario: Selecting an Activity file expands its versions
- **WHEN** `tasks.md` has 3 captured versions in Activity and the user selects or clicks its Activity row
- **THEN** the main pane shows `v3` (latest)
- **AND** child rows for `v3`, `v2`, and `v1` expand underneath it in the Activity list

#### Scenario: Viewing an older version from the expanded Activity list
- **WHEN** the user moves to or clicks `v2` under an expanded Activity file entry
- **THEN** the main pane renders the captured `v2` content and indicates `[v2 of 3]`

### Requirement: Activity version diff mode
In Activity, `d` SHALL toggle in-memory version diff mode (Step default: `v(K-1) → vK`), and `D` (or clicking the tab-bar `[diff: ...]` badge) SHALL toggle Step vs Total mode (enabling diff in Total mode if diff was off). In Total mode, regular files SHALL diff `v1` (oldest retained) to `vK`, while delta specs targeting an existing main spec SHALL project `vK` onto that main spec without deleting untouched requirements; `v1` of other files SHALL diff against empty content.

#### Scenario: Diffing the latest version against the previous version
- **WHEN** `proposal.md` has captured versions `v1`, `v2`, and `v3` and the user presses `d` on the Activity entry or `v3`
- **THEN** the main pane renders the Step diff from `v2` to `v3` without requiring git

#### Scenario: Toggling Total session diff on a multi-version file
- **WHEN** `proposal.md` has captured versions `v1`, `v2`, and `v3` and the user presses `D` on `v3` (or clicks the `[diff: ...]` badge while diffing)
- **THEN** the main pane renders the cumulative diff from `v1` to `v3`
- **AND** pressing `D` again switches back to the Step diff `v2` to `v3`

#### Scenario: Diffing v1 of a delta spec against an existing main spec
- **WHEN** a change creates `specs/user-auth/spec.md` (`v1`) containing an `ADDED` or `MODIFIED` requirement while `openspec/specs/user-auth/spec.md` has other untouched requirements, and the user presses `d` on that Activity entry
- **THEN** the main pane diffs the existing main spec against the projected spec with the delta applied
- **AND** untouched requirements in the main spec are not shown as deleted

#### Scenario: Toggling Total diff on a multi-version delta spec projects latest version onto main spec
- **WHEN** a delta spec `specs/user-auth/spec.md` has captured versions `v1`, `v2`, and `v3` targeting existing `openspec/specs/user-auth/spec.md`, and the user presses `D` on `v3`
- **THEN** the main pane projects `v3` onto `openspec/specs/user-auth/spec.md` and diffs against it without marking untouched requirements as deleted

### Requirement: Follow mode
When follow mode is enabled (via `--follow` or toggled with `f`/`F`), the header SHALL show `FOLLOW` and each incoming snapshot containing events SHALL move the selection and active tab to the most recent event's item and artifact. Follow mode SHALL preserve main pane focus if the user is already focused on the main pane.

#### Scenario: Agent edits an artifact while follow mode is active
- **WHEN** follow mode is enabled and an agent edits `tasks.md` in a different change
- **THEN** the viewer selects that change in the Changes panel and opens its `tasks.md` tab in the main pane
