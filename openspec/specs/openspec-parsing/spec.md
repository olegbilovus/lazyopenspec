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
- **WHEN** `openspec/config.yaml` or legacy `openspec/project.md` exists
- **THEN** the snapshot records the config path, preferring `config.yaml` over `project.md`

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
