## MODIFIED Requirements

### Requirement: Direct resilient file loading
The system SHALL read the `openspec/` tree directly from disk without invoking the `openspec` CLI, SHALL treat a missing `openspec/` directory as an empty non-existent snapshot rather than an error, and SHALL skip unreadable, vanished, or non-regular entries (such as FIFOs or sockets) without aborting the load of remaining items.

#### Scenario: Missing openspec directory
- **WHEN** `openspec/` does not exist under the repository root
- **THEN** the loader returns a snapshot marked as not existing with empty change, archive, and spec lists and no error

#### Scenario: Unreadable subdirectory during scan
- **WHEN** one capability directory under `openspec/specs/` cannot be read due to permissions
- **THEN** the loader skips that unreadable directory
- **AND** loads all other readable specs and changes normally

#### Scenario: Project configuration detection
- **WHEN** `openspec/config.yaml` or `openspec/config.yml` exists
- **THEN** the snapshot records the config path, preferring `config.yaml` over `config.yml`
- **AND** a legacy `openspec/project.md` alone is not recorded as the project config

## ADDED Requirements

### Requirement: Project config content loading
The system SHALL load the content and modification time of the recorded project config file into the snapshot, reading it through the same stat-based change detection as other files so an unchanged file is not re-read. It SHALL NOT interpret or validate the content. An unreadable, vanished, or non-regular config SHALL be treated as absent without failing the load.

#### Scenario: Config content is in the snapshot
- **WHEN** `openspec/config.yaml` contains `schema: spec-driven`
- **THEN** the snapshot's config content equals the file's text and its modification time equals the file's

#### Scenario: Config edited between polls
- **WHEN** the file's size or modification time changes between two polls
- **THEN** the next snapshot contains the new content
- **AND** an unchanged config is not re-read on a poll that touches other files

#### Scenario: Config replaced by atomic rename
- **WHEN** an editor saves the config by writing a temp file and renaming it over the original
- **THEN** the next snapshot contains the new content

#### Scenario: Both config extensions exist
- **WHEN** `config.yaml` and `config.yml` both exist
- **THEN** only `config.yaml` is loaded as the project config

#### Scenario: Unreadable config
- **WHEN** the config file cannot be read due to permissions
- **THEN** the snapshot has no config and all changes and specs still load
