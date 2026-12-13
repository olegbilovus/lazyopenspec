## ADDED Requirements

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

## MODIFIED Requirements

### Requirement: Activity feed ordering, retention, and cursor stability
The viewer SHALL group file-level Activity entries by file (newest-edited first, showing version counts when multiple versions exist) alongside non-file lifecycle events (such as new, archived, or removed items), retain up to 500 entries, and allow clearing the feed and captured versions with `c`. When new events arrive while the Activity cursor is below the top, the viewer SHALL keep the user anchored to the same item or version row.

#### Scenario: New events arrive while reading older activity
- **WHEN** the user has moved the Activity cursor down to an older entry and new events arrive
- **THEN** the Activity cursor stays anchored to the same entry

#### Scenario: Clearing the activity feed
- **WHEN** the user presses `c`
- **THEN** all recorded activity entries and captured file versions are cleared and the Activity cursor resets to the top
