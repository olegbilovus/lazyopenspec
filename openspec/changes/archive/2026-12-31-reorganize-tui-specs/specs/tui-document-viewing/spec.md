# Spec Delta

## RENAMED Requirements

- FROM: `### Requirement: Project config in Specs`
- TO: `### Requirement: Project and workspace config in Specs`

## MODIFIED Requirements

### Requirement: Project and workspace config in Specs
The Specs list SHALL put a selectable `config.yaml` or `config.yml` row first when present (or `.openspec-workspace/view.yaml` as `view.yaml` in an OpenSpec Workspace when neither project config exists), with no requirement counts, pending-delta markers, or problem/conflict markers. Its read-only YAML SHALL appear in one tab with file name and edited time, supporting scroll memory, `d` diff, `e` editor, `r` reload, selection, and `z` zoom without ever mutating the file.

#### Scenario: Config row is first in Specs
- **WHEN** `openspec/config.yaml` exists and the repository has several main specs
- **THEN** the first row of the Specs list is the `config.yaml` row, followed by the specs in capability order
- **AND** the row shows the freshness and `M`/`+` uncommitted markers that spec rows show

#### Scenario: Config row stays pinned while scrolling
- **WHEN** the Specs list is longer than its panel and the user scrolls to the last spec and back with `j`/`k` or `g`/`G`
- **THEN** pressing `g` or `home` selects the config row, and no other row ever sorts above it

#### Scenario: No config file
- **WHEN** neither `openspec/config.yaml` nor `openspec/config.yml` exists
- **THEN** the Specs list shows only specs, and the legacy `openspec/project.md` does not produce a row

#### Scenario: Only a config file exists
- **WHEN** a config file exists and there are no main specs
- **THEN** the Specs list shows the config row alone instead of the empty-list text

#### Scenario: List position counts the config row
- **WHEN** the config row and three specs exist and the config row is selected
- **THEN** the Specs panel footer reads `1 of 4`

#### Scenario: Open the config
- **WHEN** the user selects the config row and presses `enter`
- **THEN** the main pane shows the config content with a header naming the file and its edited time
- **AND** the tab bar shows one tab and no `Problems` tab

#### Scenario: Live edit keeps reading position
- **WHEN** the config is open, scrolled down, and an agent edits it on disk
- **THEN** the main pane shows the new content at the same scroll offset

#### Scenario: Diff and editor on the config
- **WHEN** the config row is focused in a Git repository with an uncommitted config edit and the user presses `d`
- **THEN** the main pane shows the GitLab MR-style diff of the config against `HEAD`
- **AND** pressing `e` opens the config file in the configured editor

#### Scenario: No validation indicators for config
- **WHEN** the config file has arbitrary or malformed content
- **THEN** no problem chip, list marker, or `Problems` tab appears for it, and it does not change the header error count

#### Scenario: Config disappears while selected
- **WHEN** the config row is selected and the file is deleted
- **THEN** the row disappears and the selection moves to the nearest remaining Specs row without an error

#### Scenario: Opening workspace view.yaml from Specs
- **WHEN** a workspace contains `.openspec-workspace/view.yaml` and no `config.yaml`
- **THEN** `view.yaml` appears first in Specs and opens as read-only syntax-highlighted YAML in the main pane

## REMOVED Requirements

### Requirement: GitLab MR-style diff rendering
**Reason**: Extracted into the dedicated `tui-diff-viewing` specification to keep `tui-document-viewing` focused on document rendering, tabs, and links.
**Migration**: See `openspec/specs/tui-diff-viewing/spec.md` (`GitLab MR-style diff rendering`).

### Requirement: Diff base cycling outside Activity
**Reason**: Extracted into the dedicated `tui-diff-viewing` specification alongside all other main-pane diff modes.
**Migration**: See `openspec/specs/tui-diff-viewing/spec.md` (`Diff base cycling outside Activity`).

### Requirement: Semantic delta projection diff outside Activity
**Reason**: Extracted into the dedicated `tui-diff-viewing` specification alongside all other main-pane diff modes.
**Migration**: See `openspec/specs/tui-diff-viewing/spec.md` (`Semantic delta projection diff outside Activity`).

### Requirement: Diff base scroll memory and discoverability
**Reason**: Consolidated into `Diff base cycling outside Activity` inside the dedicated `tui-diff-viewing` specification.
**Migration**: See `openspec/specs/tui-diff-viewing/spec.md` (`Diff base cycling outside Activity`).

### Requirement: Spec table of contents
**Reason**: Extracted into the dedicated `tui-spec-inspection` specification to separate outline and history tooling from core document rendering.
**Migration**: See `openspec/specs/tui-spec-inspection/spec.md` (`Spec table of contents`).

### Requirement: Collapse and navigate the table
**Reason**: Extracted into the dedicated `tui-spec-inspection` specification.
**Migration**: See `openspec/specs/tui-spec-inspection/spec.md` (`Collapse and navigate the table`).

### Requirement: Preserve table state and document interactions
**Reason**: Extracted into the dedicated `tui-spec-inspection` specification.
**Migration**: See `openspec/specs/tui-spec-inspection/spec.md` (`Preserve table state and document interactions`).

### Requirement: Table controls are discoverable
**Reason**: Consolidated into `Collapse and navigate the table` inside the dedicated `tui-spec-inspection` specification.
**Migration**: See `openspec/specs/tui-spec-inspection/spec.md` (`Collapse and navigate the table`).

### Requirement: Spec history tab and header chip
**Reason**: Extracted into the dedicated `tui-spec-inspection` specification.
**Migration**: See `openspec/specs/tui-spec-inspection/spec.md` (`Spec history tab and header chip`).

### Requirement: Spec history content and Archive navigation
**Reason**: Extracted into the dedicated `tui-spec-inspection` specification.
**Migration**: See `openspec/specs/tui-spec-inspection/spec.md` (`Spec history content and Archive navigation`).

### Requirement: Spec history discoverability and view boundaries
**Reason**: Consolidated into `Spec history tab and header chip` and `Spec history content and Archive navigation` inside `tui-spec-inspection`.
**Migration**: See `openspec/specs/tui-spec-inspection/spec.md`.

### Requirement: Palette-derived Markdown styling
**Reason**: Extracted into the dedicated `tui-theming` specification alongside built-in themes, contrast rules, and OLED mode.
**Migration**: See `openspec/specs/tui-theming/spec.md` (`Palette-derived Markdown styling`).

### Requirement: Workspace view configuration in Specs
**Reason**: Consolidated into `Project and workspace config in Specs` in this specification.
**Migration**: See `Project and workspace config in Specs` in `openspec/specs/tui-document-viewing/spec.md`.
