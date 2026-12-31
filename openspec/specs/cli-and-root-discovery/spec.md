# cli-and-root-discovery Specification

## Purpose
Covers command-line flags, argument handling, version reporting, and locating the target OpenSpec repository root from a user-supplied path.

## Requirements

### Requirement: Command-line flags and argument ordering
The CLI SHALL accept optional flags `--interval` (adaptive polling when omitted), `--follow`, `--portrait` (`auto`), `--theme` (`default` / `LAZYOPENSPEC_THEME`), `--oled-black` (`false` / `LAZYOPENSPEC_OLED`), and `--version`, plus zero or more target paths (default `.`) in any flag order. Duplicate paths resolving to the same OpenSpec root SHALL be deduplicated in argument order.

#### Scenario: Flags provided after positional path
- **WHEN** the user runs `lazyopenspec ~/code/repo --follow --interval 1s`
- **THEN** the CLI parses `~/code/repo` as the target path
- **AND** starts in follow mode with a 1-second polling interval

#### Scenario: Multiple positional paths open multiple sessions
- **WHEN** the user runs `lazyopenspec ~/code/repo-a ~/code/repo-b --follow`
- **THEN** the CLI resolves both paths and starts with two sessions, focused on `repo-a`

#### Scenario: Duplicate paths resolving to the same root are deduplicated
- **WHEN** the user runs `lazyopenspec ~/code/repo ~/code/repo/internal`
- **THEN** both paths resolve to `~/code/repo` and only one session is opened

#### Scenario: Default invocation with no arguments
- **WHEN** the user runs `lazyopenspec` with no arguments
- **THEN** the CLI uses `.` as the target path, adaptive polling with a `400ms` idle interval for the active session, follow mode disabled, `auto` portrait mode, OLED black background disabled (unless `LAZYOPENSPEC_OLED` enables it), and the `default` theme (or `LAZYOPENSPEC_THEME` if set)

### Requirement: OLED black background flag and environment variable
The CLI SHALL resolve the initial OLED pure-black background setting from `--oled-black` when explicitly passed on the command line, otherwise from `LAZYOPENSPEC_OLED` (accepting standard boolean values such as `1`/`true` and `0`/`false`), otherwise `false`. An invalid non-empty `LAZYOPENSPEC_OLED` value MUST print an error to stderr and exit with status code 2.

#### Scenario: Starting with --oled-black flag
- **WHEN** the user runs `lazyopenspec --oled-black`
- **THEN** the CLI starts the viewer with pure-black OLED background mode enabled

#### Scenario: Falling back to LAZYOPENSPEC_OLED
- **WHEN** `LAZYOPENSPEC_OLED=1` is set and `--oled-black` is omitted
- **THEN** the CLI starts the viewer with pure-black OLED background mode enabled

#### Scenario: Explicit CLI flag overrides environment variable
- **WHEN** `LAZYOPENSPEC_OLED=1` is set and the user runs `lazyopenspec --oled-black=false`
- **THEN** the CLI starts the viewer with pure-black OLED background mode disabled

#### Scenario: Rejecting an invalid LAZYOPENSPEC_OLED value
- **WHEN** `LAZYOPENSPEC_OLED=maybe` is set and `--oled-black` is omitted
- **THEN** the CLI prints an error stating `LAZYOPENSPEC_OLED` must be a boolean to stderr and exits with status code 2

### Requirement: Theme flag and environment variable validation
The CLI SHALL resolve the initial theme from `--theme` when provided, otherwise from `LAZYOPENSPEC_THEME`, otherwise `default`. If the resolved theme name is not a built-in theme, the CLI MUST print an error listing the valid themes to stderr and exit with status code 2.

#### Scenario: Starting with a valid theme flag
- **WHEN** the user runs `lazyopenspec --theme matte-industrial`
- **THEN** the CLI starts the viewer using the `matte-industrial` theme

#### Scenario: Falling back to LAZYOPENSPEC_THEME
- **WHEN** `LAZYOPENSPEC_THEME=nord` is set and `--theme` is omitted
- **THEN** the CLI starts the viewer using the `nord` theme

#### Scenario: Rejecting an unknown theme name
- **WHEN** the user runs `lazyopenspec --theme neon-vapor`
- **THEN** the CLI prints an error listing valid theme names to stderr and exits with status code 2

### Requirement: Portrait mode flag validation
The CLI SHALL accept only `auto`, `always`, or `never` for `--portrait`, and MUST exit with status code 2 and an error message on stderr for any other value.

#### Scenario: Valid portrait mode
- **WHEN** the user runs `lazyopenspec --portrait always`
- **THEN** the CLI starts the viewer configured with portrait mode set to `always`

#### Scenario: Invalid portrait mode
- **WHEN** the user runs `lazyopenspec --portrait sideways`
- **THEN** the CLI prints an error stating `--portrait must be auto, always, or never` to stderr
- **AND** exits with status code 2

### Requirement: Version reporting
The CLI SHALL print `lazyopenspec <version>` and exit with status code 0 when `--version` is passed, resolving `<version>` from release build metadata, Go module build info, or `dev` when unavailable.

#### Scenario: Print version flag
- **WHEN** the user runs `lazyopenspec --version`
- **THEN** the CLI prints `lazyopenspec` followed by the resolved version string to stdout
- **AND** exits immediately without launching the terminal UI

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

### Requirement: Symlink-preserving display path
While internal file and git operations SHALL use the symlink-resolved repository root, the viewer header SHALL display the unresolved user-facing path corresponding to that root (abbreviating the user's home directory prefix as `~`).

#### Scenario: Starting from a symlinked repository path
- **WHEN** the user runs `lazyopenspec /tmp/repo-link/src/pkg` where `/tmp/repo-link` symlinks to the real repository root
- **THEN** the viewer displays `/tmp/repo-link` in the header while reading files and running git against the resolved root
