# Design

## Context

See `proposal.md` for motivation. Relevant current state:

- `spec.Load` already reads every change artifact and main spec into a `Snapshot`, keeping each file's full `Content`. It runs inside a Bubble Tea command, so work done there is off the UI thread.
- `ParseDelta` and `ParseSpec` only produce counts. They deliberately mirror the CLI's counting rules and drop names and line numbers, so they can't drive diagnostics.
- `ApplyDelta` (used for diffing) is intentionally forgiving: a MODIFIED requirement with no match is appended, and a REMOVED or RENAMED one with no match is ignored. The CLI fails on each of these at archive time.
- The change header's third row (`changeHeaderRow3`) and the spec equivalent render chips with click hit-boxes (`headerHit`), and `tabsFor(target)` defines the tab set. Both are extension points.
- `docs/openspec-format.md` §8 documents the CLI's validation rules as observed in OpenSpec 1.4.1.

## Goals / Non-Goals

**Goals:**
- One pure function from `*Snapshot` to a problem list, cheap enough to run on every reload.
- Zero false "error" results relative to `openspec validate` on files the CLI would also check, including the apply-time checks it performs at archive.
- Reuse the existing chip and tab machinery instead of adding a new panel or modal.

**Non-Goals:**
- Reproducing every CLI message verbatim or every CLI warning/info rule (for example the 500-character requirement-length note).
- Cross-change conflict detection (two changes touching the same requirement).
- Anything that writes, fixes, or shells out.

## Decisions

### D1: Validate inside `Load`, store results on the `Snapshot`

`Load` calls `Validate` after specs and changes are loaded and stores a flat `Problems` slice on the snapshot, with each problem tagged by subject (change ID or spec ID). UI code asks the snapshot for the problems of the selected item.

*Alternatives:* computing in `Update` on each snapshot swap (puts parsing work on the UI thread; rejected), or lazily on selection (the header count needs all items anyway; rejected). Because `Load` already holds all content, there is no extra I/O.

### D2: A separate structural parser, not the count parsers

Add a tolerant parser that yields, per section, requirement blocks with name, line number, first body line, and scenario count. It shares the fence-masking logic with `lines()` (extended to report line numbers) and the same name normalization as `ApplyDelta`, but it does not replace `ParseDelta` / `ParseSpec`, so count parity and their existing tests are untouched.

*Alternative:* extend `parseDeltaOps` in `apply.go`. Rejected: it discards line numbers and its leniency is exactly what we need to detect.

### D3: Rule matching and severity follow the installed CLI

Rules were checked against OpenSpec CLI 2.4.1 with a scratch repository, which is newer than the 1.4.1 recorded in `docs/openspec-format.md`:

- `SHALL`/`MUST` is matched as a whole upper-case word in both delta and main specs, and its absence is a **warning**. The 1.4.1 notes (error, substring match in main specs) are out of date.
- A requirement with no text, or no scenario, is an error.
- The CLI reports apply-time failures (name not found, name already exists, new-capability misuse) as `INFO` with "Archive would refuse this delta". They are errors here, because the level reflects consequence: archive will fail, and "ready to archive" must not count the change.
- A missing REMOVED target is harmless to the CLI, so only a case or spacing near-miss is reported. REMOVED on a new capability is allowed.
- A MODIFIED block that omits scenarios present in the main spec is an error in the CLI itself; the real fixture exercises it.

Names are compared exactly after trimming whitespace and any closing `###`, as the CLI does; a case-only difference gets a "did you mean" hint.

### D4: Apply-time checks are a dedicated comparison, not a dry-run of `ApplyDelta`

For each delta file, look up the main spec for its capability and compare names. Each change is checked independently against the current main spec. Because a name list comparison is all that's needed, this avoids coupling diagnostics to the diff projection code.

### D5: Lifecycle-aware scoping lives in the rules themselves

Rules iterate only over artifacts that exist. There is no "missing artifact" rule at all, so nothing needs to be suppressed. A change with zero deltas simply has no delta rules to run. Archived changes are skipped by `Validate` entirely.

### D6: Problems tab is a synthetic tab

`tabsFor` appends a tab with a reserved key when the item has problems. Its content is rendered as plain styled rows (not markdown) from the problem list, with a row-to-problem map for click and `enter`. Selecting a row switches to the problem's file tab using the existing tab-selection path, so diff mode, scroll memory and focus rules continue to apply. Scroll-to-line is deferred because rendered markdown rows do not map to source lines.

### D7: Chip and header semantics

- The `✗ N` chip counts all problems for the item and takes the error style if any are errors, otherwise the warning style. It is appended to row 3 after the existing chips and registers a `headerHit` for the Problems tab.
- The top header shows total errors only (warnings are not shouted at the project level) and "ready to archive" requires no errors.

### D8: CLI as a test oracle only

A test runs `openspec validate --all --json` (with `OPENSPEC_TELEMETRY=0`) against a temporary copy of `testdata/fixture` plus a table of generated valid and invalid cases, and compares per item whether the CLI considers it broken (an `ERROR`, or an `INFO` saying archive would refuse) with whether `Validate` reports an error. The table also records the expected verdict, so drift in either the CLI or the viewer fails the test. It skips when the CLI is not on `PATH`. The one deliberate difference, the CLI's "Change must have at least one delta" error, is excluded in the test. Messages are not compared.

## Risks / Trade-offs

- [Our rules drift from the CLI as it evolves] → The oracle test catches regressions on the fixture, and `docs/openspec-format.md` records the CLI version the rules were verified against.
- [False errors erode trust] → Only the rules listed in the specs are implemented, and subjective checks stay as warnings. Lifecycle-aware scoping removes the largest source of noise.
- [Reporting an apply-time failure for a change whose main spec later changes] → Problems are recomputed on every reload, so they track the files as they are now.
- [Large repositories] → Validation is linear in content already in memory and runs in the load command, not on the UI thread.
- [Problems tab content is not markdown] → Selection and copy still work on the rendered text; rows are kept to one logical line each.

## Open Questions

- How to treat a change that sets `skip_specs` in `.openspec.yaml` while also containing delta specs (the CLI reports an error). Not covered in v1.
