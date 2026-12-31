## MODIFIED Requirements

### Requirement: Main pane metadata and Markdown
The full detail header SHALL show the change name (and distinct proposal title when present), breaking badge, effective schema, edited or archived time, proposal summary (falling back to `.openspec.yaml` `goal`), optional `areas` and `initiative` metadata, schema-driven artifact chips (`✓` done, `○` ready, `◌` blocked), task progress, and delta counts. For specs it SHALL show title, edited time, purpose, counts, and pending deltas. Markdown SHALL render for light or dark polarity.

#### Scenario: Viewing a selected change
- **WHEN** a change with `proposal.md` and `tasks.md` is selected
- **THEN** the main pane displays its metadata header and renders the active artifact as terminal markdown

#### Scenario: Distinguishing done, ready, and blocked artifact chips
- **WHEN** an active `spec-driven` change has `proposal.md` only
- **THEN** the detail header displays `✓ proposal` (clickable), `○ design` and `○ specs` as ready next steps, and `◌ tasks` as blocked
- **AND** clicking a ready (`○`) or blocked (`◌`) chip leaves the active tab unchanged

#### Scenario: Custom schema chips and clickable artifacts
- **WHEN** a change uses a custom project schema defining `rfc`, `architecture`, and `rollout` and `rfc.md` exists
- **THEN** the detail header displays `✓ rfc`, `○ architecture`, and `◌ rollout` in topological order
- **AND** clicking `✓ rfc` switches to the `rfc.md` tab

#### Scenario: Displaying proposal title, BREAKING badge, and .openspec.yaml metadata
- **WHEN** a change has proposal title `Full-text task search`, a `**BREAKING**` change marker, `affected_areas: [web, api]`, and `initiative: { store: core, id: search }`
- **THEN** the change header displays the distinct title, a bold red `BREAKING` badge, and compact `areas` / `initiative` metadata
- **AND** when a scaffolded change has no `proposal.md` summary but defines `goal` in `.openspec.yaml`, the header shows `goal` in place of `(no proposal yet)`

## ADDED Requirements

### Requirement: Change metadata YAML tab
When a change has a readable `.openspec.yaml`, the main pane SHALL include a `.openspec.yaml` tab after its Markdown artifacts (and before any `Problems` tab) rendered as read-only syntax-highlighted YAML with no table of contents. The tab SHALL support scroll memory, `d`/`D` diffing, `e` external editor launch, mouse/keyboard selection, and in-app link targeting without mutating the file.

#### Scenario: Viewing and diffing .openspec.yaml
- **WHEN** a change has `.openspec.yaml` and the user cycles to or clicks the `.openspec.yaml` tab
- **THEN** the main pane renders `.openspec.yaml` with YAML syntax highlighting and no table of contents
- **AND** pressing `d` in a Git repository with uncommitted edits to `.openspec.yaml` displays its GitLab MR-style diff

#### Scenario: Scaffold-only change with only .openspec.yaml
- **WHEN** a newly scaffolded change contains only `.openspec.yaml` and no Markdown artifacts yet
- **THEN** the main pane shows the `.openspec.yaml` tab immediately instead of an empty-artifacts placeholder

### Requirement: Workspace view configuration in Specs
In an OpenSpec Workspace where `.openspec-workspace/view.yaml` exists and no `config.yaml` or `config.yml` exists, the Specs list SHALL expose `view.yaml` first as the workspace configuration row with read-only YAML rendering, scroll memory, diffing, and editor support matching project `config.yaml`.

#### Scenario: Opening workspace view.yaml from Specs
- **WHEN** a workspace contains `.openspec-workspace/view.yaml` and no `config.yaml`
- **THEN** `view.yaml` appears first in Specs and opens as read-only syntax-highlighted YAML in the main pane
