## MODIFIED Requirements

### Requirement: Activity peeking and jumping
When the user focuses or moves through Activity, the main pane SHALL preview the event's item and artifact without moving focus away from Activity. When a change is archived, its earlier Activity entries SHALL re-link to the archived change (opening the exact artifact tab, or falling back to Specs for a missing delta spec). Pressing `enter`, `l`, or `right` SHALL jump focus to the resolved panel, or keep focus in Activity if the target no longer exists.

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
