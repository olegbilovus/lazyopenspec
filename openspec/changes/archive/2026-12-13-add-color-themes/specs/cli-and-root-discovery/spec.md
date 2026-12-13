## MODIFIED Requirements

### Requirement: Command-line flags and argument ordering
The CLI SHALL accept optional flags `--interval` (default `400ms`), `--follow` (default `false`), `--portrait` (default `auto`), `--theme` (default `default`, falling back to `LAZYOPENSPEC_THEME`), and `--version` (default `false`), along with zero or more positional target paths (default `.`), regardless of flag order. Multiple paths resolving to the same OpenSpec root SHALL be deduplicated in argument order.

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
- **THEN** the CLI uses `.` as the target path, `400ms` as the poll interval, follow mode disabled, `auto` portrait mode, and the `default` theme (or `LAZYOPENSPEC_THEME` if set)

## ADDED Requirements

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
