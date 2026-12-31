## ADDED Requirements

### Requirement: Session directory path autocompletion
While adding a directory (`a`) inside the Session Switcher (`x`), pressing `Tab` (or `Shift+Tab` to cycle backward) SHALL autocomplete and cycle matching subdirectories on disk. Completion SHALL preserve any leading `~` prefix, skip hidden dot-directories unless `.` is typed, append a trailing path separator on a unique match so another `Tab` descends further, and reset the completion cycle on any text edit. The add-directory prompt SHALL advertise `tab complete`.

#### Scenario: Unique directory match completes with trailing separator
- **WHEN** the user opens `x`, presses `a`, types a prefix matching a single subdirectory `alpha-repo`, and presses `Tab`
- **THEN** the input completes to `alpha-repo/` (using the typed or OS path separator) so pressing `Tab` again lists subdirectories inside `alpha-repo`

#### Scenario: Multiple matching directories cycle with Tab and Shift+Tab
- **WHEN** the typed directory prefix matches three subdirectories `app-a`, `app-b`, and `app-c`
- **THEN** successive `Tab` presses cycle through `app-a`, `app-b`, `app-c`, and wrap back to `app-a`
- **AND** `Shift+Tab` cycles backward through the matches

#### Scenario: Preserving tilde prefix and hiding dot-directories by default
- **WHEN** the user types `~/proj` and presses `Tab`
- **THEN** matching completions retain the `~/` prefix rather than expanding to an absolute home path
- **AND** dot-directories such as `.git` are omitted unless the typed basename prefix starts with `.`
