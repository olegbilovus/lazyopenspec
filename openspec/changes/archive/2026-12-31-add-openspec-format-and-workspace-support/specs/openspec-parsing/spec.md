## ADDED Requirements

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
