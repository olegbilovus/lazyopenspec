## MODIFIED Requirements

### Requirement: Change list indicators and sorting
Each row in Changes and Archive SHALL display schema-derived artifact presence initials (such as `PDST` for `spec-driven`, distinguishing `done`, `ready`, and `blocked` states), a compact bold red `BRK` badge left of the initials when marked `**BREAKING**`, task progress counts (and a compact bar when width permits), and archive dates (`MM-DD`) on archived rows. Pressing `s` SHALL toggle Changes sorting between name and recent order while keeping selection and showing `(recent)`.

#### Scenario: Toggling sort order preserves selection
- **WHEN** a change is selected in the Changes panel and the user presses `s`
- **THEN** the Changes list re-sorts by most recent modification time, the title shows `[1] Changes (recent)`, and the same change remains selected

#### Scenario: Breaking badge preserves right-column indicator alignment
- **WHEN** one change in the Changes panel contains `**BREAKING**` under `## What Changes` and another does not
- **THEN** the breaking change row displays a bold red `BRK` badge to the left of `PDST`
- **AND** the `PDST` columns stay aligned across both rows

#### Scenario: Custom schema artifact initials on list rows
- **WHEN** a change uses a custom project schema defining artifacts `rfc`, `design`, and `tasks`
- **THEN** its row displays `RDT` with distinct styling for `done`, `ready`, and `blocked` artifacts

## ADDED Requirements

### Requirement: Workspace status header indicator and Help legend
When the active session is an OpenSpec Workspace, the top status header SHALL indicate workspace mode (using the workspace name when present and space permits), and the `?` Help legend SHALL document the `BRK` breaking marker and `✓` / `○` / `◌` artifact readiness states.

#### Scenario: Viewing an OpenSpec Workspace displays workspace status
- **WHEN** the active session is an OpenSpec Workspace named `platform`
- **THEN** the status header indicates workspace `platform` when space permits
- **AND** opening `?` Help describes `BRK` and the `✓` done, `○` ready, and `◌` blocked artifact chips
