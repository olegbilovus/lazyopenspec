## MODIFIED Requirements

### Requirement: Command-line flags and argument ordering
The CLI SHALL accept optional flags `--interval` (default `400ms`), `--follow` (default `false`), `--portrait` (default `auto`), and `--version` (default `false`), along with zero or more positional target paths (default `.`), regardless of whether flags appear before, between, or after positional paths. Multiple paths resolving to the same OpenSpec root SHALL be deduplicated in argument order.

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
- **THEN** the CLI uses `.` as the target path, `400ms` as the poll interval, follow mode disabled, and `auto` portrait mode
