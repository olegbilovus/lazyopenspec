# openspec-parsing Specification

## Purpose
Covers reading an `openspec/` directory tree directly from disk into snapshots while preserving count and classification parity with the OpenSpec CLI.

## Requirements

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

### Requirement: Active and archived change discovery
The system SHALL discover active changes from non-hidden subdirectories of `openspec/changes/` (excluding `archive`), sorted lexicographically by directory ID, and SHALL discover archived changes from non-hidden subdirectories of `openspec/changes/archive/`. For archived changes, the system SHALL split a leading `YYYY-MM-DD-` prefix into archive date and display name and sort entries newest-first by archive date, then most recent modification time, then ID.

#### Scenario: Active changes include minimal change directories
- **WHEN** `openspec/changes/add-workspace-invites/` contains only `.openspec.yaml`
- **THEN** `add-workspace-invites` is included in the active changes list
- **AND** its schema is parsed from `.openspec.yaml`

#### Scenario: Same-day archived changes ordering
- **WHEN** two archived changes share the same `YYYY-MM-DD-` date prefix
- **THEN** the archived change with the more recent modification time appears first in the archive list

### Requirement: Change artifact classification and ordering
Within each change directory, the system SHALL load markdown artifacts and classify `proposal.md`, `design.md`, `tasks.md`, and `specs/<capability>/spec.md` (exact single capability nesting) as proposal, design, tasks, and delta artifacts respectively, with all other markdown files classified as other. Artifacts SHALL be ordered as proposal, design, tasks, deltas, then other, and lexicographically by relative path within each kind.

#### Scenario: Standard and custom artifacts in a change
- **WHEN** a change contains `README.md`, `tasks.md`, `specs/auth/spec.md`, `design.md`, and `proposal.md`
- **THEN** the loaded artifacts are ordered `proposal.md`, `design.md`, `tasks.md`, `specs/auth/spec.md` (labeled `Δ auth`), and `README.md`

#### Scenario: Nested non-delta markdown under specs
- **WHEN** a change contains a markdown file under `specs/` that does not match `specs/<capability>/spec.md`
- **THEN** the file is classified as an other artifact rather than a spec delta

### Requirement: Proposal summary extraction
The system SHALL extract a change's summary as the first non-empty, non-HTML-comment prose line under `## Why` in `proposal.md` (outside fenced code blocks, with leading list/blockquote markers stripped), falling back to the first prose line in the document when `## Why` has no prose.

#### Scenario: Proposal with a Why section
- **WHEN** `proposal.md` contains a `## Why` section followed by prose text
- **THEN** the change summary is set to the first prose line under `## Why`

#### Scenario: Proposal without a Why section
- **WHEN** `proposal.md` has no `## Why` section
- **THEN** the change summary falls back to the first non-heading prose line in `proposal.md`

### Requirement: Task checkbox counting with CLI parity
The system SHALL count top-level markdown checkboxes (`- [ ]`, `- [x]`, `- [X]`, `* [ ]`, `* [x]`, `* [X]`) in `tasks.md`—excluding indented sub-tasks and matching checkboxes even inside fenced code blocks—so task completion totals match `openspec list`.

#### Scenario: Top-level tasks and indented sub-tasks
- **WHEN** `tasks.md` has 2 checked top-level items, 1 unchecked top-level item, and 3 indented sub-task checkboxes
- **THEN** the change reports 2 done out of 3 total tasks

### Requirement: Delta requirement counting with CLI parity
The system SHALL count requirement operations in delta specs outside fenced code blocks across `## ADDED Requirements`, `## MODIFIED Requirements`, `## REMOVED Requirements` (supporting both `### Requirement:` headings and bulleted `- ### Requirement:` syntax), and `## RENAMED Requirements` (counting only matched `FROM:`/`TO:` pairs).

#### Scenario: Delta with all four operation types
- **WHEN** a delta spec contains added, modified, removed (heading or bulleted), and `FROM:`/`TO:` renamed requirements
- **THEN** each operation category count matches `openspec show <change> --json`
- **AND** a standalone `FROM:` without a matching `TO:` is not counted as a rename

### Requirement: Main specification parsing with CLI parity
The system SHALL discover main specs at `openspec/specs/**/spec.md` sorted by capability ID, extract the first `# ` title and first line under `## Purpose`, and count `### Requirement:` headings and nested `####` scenarios only within the `## Requirements` section outside fenced code blocks.

#### Scenario: Main spec with requirements and fenced examples
- **WHEN** a main spec contains requirements and scenarios under `## Requirements` plus a fenced code block showing an example `### Requirement:`
- **THEN** only the real requirements and scenarios outside fenced code blocks under `## Requirements` are counted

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

### Requirement: Custom workflow schema resolution and artifact readiness
The system SHALL resolve each change's effective schema from `.openspec.yaml` `schema`, then project `config.yaml` `schema`, then `workspace-planning` (in workspaces) or `spec-driven`. It SHALL load custom schemas from `<openspec-dir>/schemas/<name>/schema.yaml` (or `.yml`) and user XDG schema directories with built-in fallbacks, and compute topological artifact build order and `done`, `ready`, or `blocked` readiness states from each artifact's `generates` glob and `requires` edges.

#### Scenario: Standard spec-driven readiness states
- **WHEN** an active `spec-driven` change has `proposal.md` on disk and no `design.md`, `specs/`, or `tasks.md`
- **THEN** its artifact readiness reports `proposal` as `done`, `design` and `specs` as `ready`, and `tasks` as `blocked` with missing dependencies `design` and `specs`

#### Scenario: Dependencies do not gate done status
- **WHEN** an active `spec-driven` change has `proposal.md`, `specs/data-export/spec.md`, and `tasks.md`, but no `design.md`
- **THEN** its artifact readiness reports `proposal`, `specs`, and `tasks` as `done` and `design` as `ready`

#### Scenario: Loading a project-local custom schema
- **WHEN** `openspec/schemas/rfc-flow/schema.yaml` defines artifacts `rfc` (`rfc.md`), `architecture` (`architecture.md`, requires `rfc`), and `rollout` (`rollout.md`, requires `architecture`) and a change selects `schema: rfc-flow`
- **THEN** the loader resolves those three artifacts in topological order and computes `done`, `ready`, and `blocked` from matching files in the change directory

#### Scenario: Falling back to project config schema
- **WHEN** a change has no `schema` field in `.openspec.yaml` and `openspec/config.yaml` declares `schema: rfc-flow`
- **THEN** the change resolves `rfc-flow` as its effective schema

### Requirement: Full change metadata parsing and raw metadata file
The system SHALL parse `schema`, `created`, `goal`, `affected_areas`, and `initiative` (`store` and `id`) from each change's `.openspec.yaml` without invoking the `openspec` CLI, and SHALL preserve the raw `.openspec.yaml` path, content, and modification time separately from Markdown `Artifacts` so artifact lists and Activity event parity remain intact.

#### Scenario: Parsing rich .openspec.yaml fields
- **WHEN** a change's `.openspec.yaml` contains `schema`, `created`, `goal`, `affected_areas: [web, api]`, and `initiative: { store: core, id: q4-search }`
- **THEN** the change records all parsed metadata fields alongside the raw `.openspec.yaml` file content and modification time
- **AND** `.openspec.yaml` is not added to the change's Markdown artifact list

#### Scenario: Missing or minimal .openspec.yaml
- **WHEN** a change directory has no `.openspec.yaml` or only specifies `schema: spec-driven`
- **THEN** the change loads cleanly with optional metadata fields empty and no error

### Requirement: Proposal title and breaking change detection
When a change has `proposal.md`, the system SHALL extract an optional title from the first `# Change: <Title>` or `# <Title>` heading outside fenced code blocks and SHALL flag the change as breaking when `**BREAKING**` appears under `## What Changes` outside fenced code blocks.

#### Scenario: Extracting title and breaking marker from proposal.md
- **WHEN** `proposal.md` starts with `# Change: Full-text task search` and lists a bullet containing `**BREAKING**` under `## What Changes`
- **THEN** the change records title `Full-text task search` and marks the change as breaking

#### Scenario: Ignoring breaking text inside fenced code or other sections
- **WHEN** `proposal.md` mentions `**BREAKING**` only inside a fenced code block or outside `## What Changes`
- **THEN** the change is not flagged as breaking

### Requirement: OpenSpec Workspace tree and area spec loading
When loading a workspace root containing `.openspec-workspace/view.yaml`, the system SHALL parse the workspace name and repository `links` (resolving relative paths against the workspace root and ignoring `null` entries) and SHALL load `changes/`, `specs/` (including nested `specs/<area>/<cap>/spec.md` area specs), `schemas/`, and optional `config.yaml`/`config.yml` directly from the workspace root without walking unrelated sibling directories.

#### Scenario: Loading workspace changes, area specs, and links
- **WHEN** a workspace root contains `.openspec-workspace/view.yaml` with `name: platform` and `links: { web: ./repos/web, legacy: null }`, a root-level `changes/add-sso/proposal.md`, and `specs/web/auth/spec.md`
- **THEN** the snapshot marks the root as existing workspace `platform`, loads change `add-sso` (defaulting to schema `workspace-planning`), loads main spec `web/auth`, and records the resolved `web` repository link while skipping `legacy`

#### Scenario: Unrelated workspace subdirectories are not walked
- **WHEN** a workspace root contains unrelated directories such as `repos/` or `node_modules/` alongside `changes/`
- **THEN** stat-based polling inspects only OpenSpec workspace paths and does not recursively walk unrelated subdirectories
