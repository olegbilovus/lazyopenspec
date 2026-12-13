## ADDED Requirements

### Requirement: Expandable Activity versions and historical viewing
Selecting or clicking a grouped file entry in Activity SHALL display its latest captured version in the main pane and expand its available versions (`vN` down to `v1`, with timestamps) directly underneath it in the Activity menu. Moving to or clicking a child version row SHALL render that specific historical version in the main pane with a version indicator (such as `[v2 of 3]`).

#### Scenario: Selecting an Activity file expands its versions
- **WHEN** `tasks.md` has 3 captured versions in Activity and the user selects or clicks its Activity row
- **THEN** the main pane shows `v3` (latest)
- **AND** child rows for `v3`, `v2`, and `v1` expand underneath it in the Activity list

#### Scenario: Viewing an older version from the expanded Activity list
- **WHEN** the user moves to or clicks `v2` under an expanded Activity file entry
- **THEN** the main pane renders the captured `v2` content and indicates `[v2 of 3]`

### Requirement: Activity version diff mode
In Activity, pressing `d` SHALL toggle in-memory version diff mode instead of `git diff HEAD`. Version `vK` (`K > 1`) SHALL diff `v(K-1) → vK`. For `v1` of a delta spec targeting an existing main spec, the viewer SHALL project the delta onto that main spec in memory and diff against it without deleting untouched requirements; other `v1` files SHALL diff against empty content.

#### Scenario: Diffing the latest version against the previous version
- **WHEN** `proposal.md` has captured versions `v1`, `v2`, and `v3` and the user presses `d` on the Activity entry or `v3`
- **THEN** the main pane renders the diff from `v2` to `v3` without requiring git

#### Scenario: Diffing v1 of a delta spec against an existing main spec
- **WHEN** a change creates `specs/user-auth/spec.md` (`v1`) containing an `ADDED` or `MODIFIED` requirement while `openspec/specs/user-auth/spec.md` has other untouched requirements, and the user presses `d` on that Activity entry
- **THEN** the main pane diffs the existing main spec against the projected spec with the delta applied
- **AND** untouched requirements in the main spec are not shown as deleted

### Requirement: GitLab MR-style diff rendering
Both git diffs and Activity version diffs SHALL render in GitLab MR style inside the main pane: a file header bar showing the path, `+added -removed` line counts, and diff source badge; a dual old/new line-number gutter; full-width tinted green/red row backgrounds adapted to light and dark themes; tinted hunk headers; and stronger inline word-level highlighting on paired modified lines.

#### Scenario: Rendering modified lines with GitLab MR styling
- **WHEN** diff mode displays a hunk containing an adjacent deletion and addition line
- **THEN** the main pane renders old/new line numbers, tinted red/green line backgrounds, and stronger inline highlighting on the changed words
- **AND** every rendered line fits within the terminal width

## MODIFIED Requirements

### Requirement: Activity peeking and jumping
When the user focuses or moves through Activity, the main pane SHALL preview the selected entry (or expanded child version) without moving focus away from Activity. When a change is archived, its earlier Activity entries and captured versions SHALL re-link to the archived change (opening the exact artifact tab, or falling back to Specs for a missing delta spec). Pressing `enter`, `l`, or `right` SHALL jump focus to the resolved panel, or keep focus in Activity if the target no longer exists.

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
