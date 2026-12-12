# live-polling-and-activity Specification

## Purpose
Covers stat-based change detection in `openspec/`, diffing consecutive snapshots into a live activity feed, freshness indicators, and preserving user selection during live updates.

## Requirements

### Requirement: Stat-based polling and conditional reload
The viewer SHALL poll the `openspec/` directory at the configured interval by scanning file modification times, file sizes, and directory presence without using `fsnotify`. The viewer SHALL reload the full snapshot only on initial load, after a load error, or when the scanned fingerprint differs from the last loaded fingerprint.

#### Scenario: No files changed between polls
- **WHEN** a poll tick completes and the scanned fingerprint matches the last loaded fingerprint
- **THEN** the viewer does not re-read or re-parse the markdown files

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
The viewer SHALL display activity events newest-first, retain at most 500 events, and allow clearing the feed with `c`. When new events arrive while the Activity cursor is scrolled below the top, the viewer SHALL shift the cursor and viewport offset so the user remains on the same event; when at the top, the cursor SHALL remain on the newest event.

#### Scenario: New events arrive while reading older activity
- **WHEN** the user has moved the Activity cursor down to an older event and 2 new events arrive
- **THEN** the Activity cursor shifts down by 2 rows to stay on the same event

#### Scenario: Clearing the activity feed
- **WHEN** the user presses `c`
- **THEN** all recorded activity events are cleared and the Activity cursor resets to the top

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
