# Spec Delta

## MODIFIED Requirements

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

## ADDED Requirements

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
