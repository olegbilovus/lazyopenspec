# openspec-validation Specification

## Purpose

Defines which problems the viewer reports about active changes and main specs, how they match the OpenSpec CLI's validation rules, and how reporting stays quiet about work that is merely incomplete.

## Requirements

### Requirement: Read-only in-process validation
The system SHALL compute validation problems from the files it has already read, without invoking the `openspec` CLI and without writing to disk. Problems SHALL cover active changes and main specs, SHALL be recomputed on every snapshot reload, and SHALL NOT be reported for archived changes.

#### Scenario: Problems appear without the CLI installed
- **WHEN** the `openspec` CLI is not in `PATH` and a delta requirement in an active change lacks a scenario
- **THEN** the viewer still reports that problem for the change

#### Scenario: Problems clear when the file is fixed
- **WHEN** an agent edits the offending file so the defect is gone and the next reload completes
- **THEN** the problem is no longer reported

#### Scenario: Archived changes are not validated
- **WHEN** an archived change contains a requirement without a scenario
- **THEN** no problem is reported for it

### Requirement: Lifecycle-aware scoping
The system SHALL check only files that exist and SHALL NOT report a missing artifact as a problem. A change with no delta specs, or with only a proposal, SHALL produce no problems on that basis, because incomplete work is not a defect.

#### Scenario: Change that only has a proposal
- **WHEN** an active change contains only `proposal.md` with well-formed content
- **THEN** the change has no problems, even though `openspec validate` would reject it for having no delta

#### Scenario: Empty change directory
- **WHEN** an active change directory contains only `.openspec.yaml`
- **THEN** the change has no problems

### Requirement: Delta requirement content rules
For each requirement under an ADDED or MODIFIED section of a delta spec, the system SHALL report an error when it has no text or no `####` scenario, and a warning when its first body line does not contain `SHALL` or `MUST` as a whole upper-case word. Requirement and scenario headers inside fenced code blocks SHALL be ignored.

#### Scenario: Requirement without normative keyword
- **WHEN** an ADDED requirement's first body line reads "Users can export data"
- **THEN** a warning is reported at that requirement's line saying it should contain SHALL or MUST

#### Scenario: Look-alike words do not count
- **WHEN** a requirement's first body line contains only "SHALLOW" or a lower-case "shall"
- **THEN** the same warning is reported

#### Scenario: Requirement without scenario
- **WHEN** a MODIFIED requirement has no `####` header beneath it
- **THEN** an error is reported at that requirement's line saying it must have at least one scenario

#### Scenario: Requirement without text
- **WHEN** an ADDED requirement header is followed directly by a scenario
- **THEN** an error is reported at that requirement's line saying it has no text

#### Scenario: Example inside a code fence
- **WHEN** a requirement header appears only inside a fenced code block
- **THEN** it is not treated as a requirement and produces no problem

### Requirement: Delta structure rules
The system SHALL report an error for a delta spec file with no recognized ADDED, MODIFIED, REMOVED, or RENAMED section, for a recognized section with no entries, for a requirement name repeated within a section, for a name used in clashing sections (ADDED, MODIFIED, REMOVED, or RENAMED FROM), for a MODIFIED entry using a renamed requirement's old name, for a RENAMED TO that collides with an ADDED name, and for a RENAMED FROM or TO without its partner.

#### Scenario: Delta file without operations
- **WHEN** `specs/auth/spec.md` in a change contains prose but no delta section header
- **THEN** an error is reported for that file saying no delta operations were found

#### Scenario: Duplicate requirement in one section
- **WHEN** two ADDED requirements in the same delta have the same name
- **THEN** an error is reported at the second one

#### Scenario: Same requirement modified and removed
- **WHEN** one requirement name appears under both MODIFIED and REMOVED
- **THEN** an error is reported naming both sections

#### Scenario: Unpaired rename entry
- **WHEN** a RENAMED section has a FROM line with no TO line after it
- **THEN** an error is reported at the FROM line saying it has no matching TO

### Requirement: Delta checks against the main spec
When the target main spec exists, the system SHALL report an error for a MODIFIED requirement or RENAMED FROM name that is absent from it, for an ADDED or RENAMED TO name already present, and for a MODIFIED block that omits scenarios the main spec still has. A REMOVED name that is absent SHALL be reported only when it differs from an existing name by case or spacing. Without a main spec, MODIFIED and RENAMED SHALL be errors. Names SHALL be compared ignoring surrounding whitespace.

#### Scenario: MODIFIED requirement missing from the main spec
- **WHEN** a change's MODIFIED requirement "Session expiry" has no matching requirement in `openspec/specs/user-auth/spec.md`
- **THEN** an error is reported at that requirement saying it was not found in the main spec

#### Scenario: Header differs only by case
- **WHEN** a MODIFIED or REMOVED header reads "session expiry" and the main spec has "Session expiry"
- **THEN** an error is reported suggesting the exact name

#### Scenario: Removing a requirement that is not there
- **WHEN** a REMOVED header matches nothing in the main spec, even ignoring case
- **THEN** no problem is reported

#### Scenario: ADDED requirement already exists
- **WHEN** a change's ADDED requirement has the same name as one in the target main spec
- **THEN** an error is reported saying it already exists and should use MODIFIED

#### Scenario: MODIFIED block drops scenarios
- **WHEN** a MODIFIED block has none of the scenario names the main spec's requirement has
- **THEN** an error is reported at that requirement listing the omitted scenarios
- **AND** adding new scenarios or reordering existing ones is not reported

#### Scenario: New capability uses MODIFIED
- **WHEN** a delta targets a capability with no main spec and contains a MODIFIED or RENAMED section
- **THEN** an error is reported saying only ADDED is allowed for a new capability

#### Scenario: New capability uses ADDED or REMOVED
- **WHEN** a delta targets a capability with no main spec and contains only ADDED or REMOVED requirements
- **THEN** no problem is reported on that basis

### Requirement: Main spec content rules
For each main spec, the system SHALL report an error when `## Purpose` or `## Requirements` is missing or its Purpose is empty, when there are no requirements, when a requirement has no text or no scenario, and when a requirement or delta header sits outside `## Requirements`. It SHALL report a warning for a requirement without `SHALL`/`MUST`, and for a Purpose under 50 characters or still a placeholder such as "TBD".

#### Scenario: Requirement without scenario in a main spec
- **WHEN** a main spec requirement has no `####` scenario
- **THEN** an error is reported at that requirement's line

#### Scenario: Placeholder purpose after archive
- **WHEN** a main spec's Purpose reads "TBD - created by archiving change add-x. Update Purpose after archive."
- **THEN** a warning is reported for that spec

#### Scenario: Delta header in a main spec
- **WHEN** a main spec contains a `## ADDED Requirements` header
- **THEN** an error is reported saying delta sections belong in a change

### Requirement: Empty artifact warnings
The system SHALL report a warning for a proposal, design, tasks, delta spec, or main spec file that exists but contains only whitespace, and SHALL skip all other checks on that file, because a file being written looks empty for a moment.

#### Scenario: Zero-byte design file
- **WHEN** an active change contains a zero-byte `design.md`
- **THEN** a warning is reported for `design.md` saying the file is empty

#### Scenario: Empty delta spec
- **WHEN** a delta spec file is empty
- **THEN** only the empty-file warning is reported for it, not a missing-operations error

### Requirement: Problem report contents and ordering
Each problem SHALL carry a level (`error` or `warning`), the file path relative to its change or spec directory using forward slashes on every platform, a 1-based line number when it is tied to a line, and a short message. Problems for an item SHALL be ordered errors before warnings, then by file, then by line.

#### Scenario: Ordering within a change
- **WHEN** a change has a warning in `design.md` and errors at lines 12 and 4 of `specs/auth/spec.md`
- **THEN** the errors are listed first, line 4 before line 12, followed by the warning

#### Scenario: Paths on Windows
- **WHEN** the viewer runs on Windows and reports a problem in a delta spec
- **THEN** its file path is shown as `specs/auth/spec.md` with forward slashes
