## ADDED Requirements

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
