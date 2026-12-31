## MODIFIED Requirements

### Requirement: Upward OpenSpec root discovery
The system SHALL resolve symlinks on the starting path and walk upward through parent directories until it finds a directory containing `.openspec-workspace/view.yaml` (an OpenSpec Workspace) or an `openspec/` subdirectory, skipping OS and XDG global app-data, config, and cache parent directories. A workspace root SHALL win whenever it is at least as deep as the nearest `openspec/`. If no qualifying ancestor matches, the system SHALL use the resolved starting path itself.

#### Scenario: Nested directory inside a repository
- **WHEN** the user starts `lazyopenspec` from `repo/src/pkg/deep` where `repo/openspec/` exists
- **THEN** the system resolves `repo` as the repository root

#### Scenario: Path inside an active change directory
- **WHEN** the user starts `lazyopenspec` from `repo/openspec/changes/add-feature`
- **THEN** the system resolves `repo` as the repository root

#### Scenario: Global app-data directory containing openspec state is skipped
- **WHEN** the user starts `lazyopenspec` from a directory under an OS or XDG config/data/cache directory (such as `%LOCALAPPDATA%`, `~/.config`, or `~/.local/share`) that contains an `openspec/` CLI state folder and has no closer project `openspec/`
- **THEN** the system skips that global app-data directory and uses the resolved starting path itself

#### Scenario: Directory with no openspec ancestor
- **WHEN** the user starts `lazyopenspec` in a directory whose ancestors contain no `openspec/` directory or `.openspec-workspace/view.yaml`
- **THEN** the system uses that resolved directory as the root so the viewer can wait for `openspec/` to appear

#### Scenario: Starting inside an OpenSpec Workspace
- **WHEN** the user starts `lazyopenspec` from `ws/changes/add-sso` where `ws/.openspec-workspace/view.yaml` exists without `ws/openspec/`
- **THEN** the system resolves `ws` as the workspace root

#### Scenario: Workspace wins over shallower openspec directory
- **WHEN** `parent/openspec/` exists and `parent/ws/.openspec-workspace/view.yaml` exists, and the user starts `lazyopenspec` inside `parent/ws/changes/demo`
- **THEN** the system resolves `parent/ws` as the root
