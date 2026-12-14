# Tasks

## 1. Structural parsing

- [x] 1.1 Extend fence-masked line iteration to report 1-based line numbers, keeping `ParseDelta` and `ParseSpec` behavior unchanged; verify the existing parse tests still pass
- [x] 1.2 Add a tolerant structural parser for delta and main specs returning sections, requirement blocks (name, line, first body line, scenario count), and RENAMED pairs; verify with unit tests covering code fences, `**Key**:` metadata lines, REMOVED alternate form, CRLF input, and a `SHALLOW` non-match

## 2. Validation rules

- [x] 2.1 Add the `Problem` type (level, subject, file, line, message), ordering helper, and `Snapshot.Problems`, and call `Validate` at the end of `Load` for active changes and main specs only; verify with a test that archived changes produce no problems
- [x] 2.2 Implement delta content and structure rules (SHALL/MUST, scenario, no operations, empty section, duplicates, conflicting sections); verify with one unit test per rule and a test that a proposal-only change and an empty change directory yield no problems
- [x] 2.3 Implement delta-vs-main-spec checks (MODIFIED/REMOVED/RENAMED-FROM not found, ADDED/RENAMED-TO exists, new capability allows only ADDED, whitespace-insensitive names); verify with unit tests for each case
- [x] 2.4 Implement main spec rules (missing Purpose or Requirements, no requirements, SHALL/MUST, scenario, short or `TBD` Purpose warning) and empty-artifact warnings; verify with unit tests
- [x] 2.5 Add the oracle parity test comparing per-item error status with `openspec validate --all --json` on a temporary copy of `testdata/fixture` (child env `OPENSPEC_TELEMETRY=0`, skipped when the CLI is absent, lifecycle-only differences listed explicitly); verify it passes locally and skips cleanly without the CLI
- [x] 2.6 Add a validation note to `docs/openspec-format.md` recording the rules, the CLI version they were checked against, and the intentional lifecycle-aware differences; verify the rules table matches the specs

## 3. UI surfaces

- [x] 3.1 Add a `✗ N` chip with a click target to the change and main-spec header rows, styled by worst level; verify with a model test that the chip appears only when problems exist and that clicking it focuses the main pane and selects the Problems tab
- [x] 3.2 Add the synthetic `Problems` tab to `tabsFor`, rendering one row per problem (level, `file:line`, message) with wrapping or truncation on narrow widths; verify with rendering tests at normal and narrow widths and that the tab is absent without problems
- [x] 3.3 Wire row click and `enter` in the Problems tab to switch to the problem's file tab (no-op for files without a tab), preserving diff mode and scroll memory; verify with model tests for a delta file, a main spec file, and a missing file
- [x] 3.4 Show the total error count in the top header and redefine "ready to archive" as tasks complete with no errors; verify with a header rendering test covering errors only, warnings only, and complete tasks with an error
- [x] 3.5 Add the chip and Problems tab to the Help legend and the README (What it shows, Keys & Mouse), and note in `docs/fork-changes.md`; verify the help modal renders the new lines and that no new keys are listed

- [x] 3.6 Show `✗N` / `!N` markers on Changes and Specs list rows; verify with a row rendering test covering an error, a warning-only spec, and a clean change

## 4. Verification

- [x] 4.1 Run `gofmt -l .`, `go vet ./...`, and `go test -race ./...` and verify all pass
- [x] 4.2 Run the viewer against `scripts/swarm-sim.sh` output and a hand-broken change and verify the chip, tab, top-header count, and "ready to archive" behave as specified, and that proposal-only changes stay clean

## Workflow follow-up

- Archive the change after review and sync the delta specs into `openspec/specs/`.
