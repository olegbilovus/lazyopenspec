# live-polling-and-activity Specification

## Purpose
Covers stat-based change detection in `openspec/`, diffing consecutive snapshots into a live activity feed, freshness indicators, and preserving user selection during live updates.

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
