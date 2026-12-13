## MODIFIED Requirements

### Requirement: Activity version diff mode
In Activity, `d` SHALL toggle in-memory version diff mode (Step default: `v(K-1) → vK`), and `D` (or clicking the tab-bar `[diff: ...]` badge) SHALL toggle Step vs Total mode (enabling diff in Total mode if diff was off). In Total mode, regular files SHALL diff `v1` (oldest retained) to `vK`, while delta specs targeting an existing main spec SHALL project `vK` onto that main spec without deleting untouched requirements; `v1` of other files SHALL diff against empty content.

#### Scenario: Diffing the latest version against the previous version
- **WHEN** `proposal.md` has captured versions `v1`, `v2`, and `v3` and the user presses `d` on the Activity entry or `v3`
- **THEN** the main pane renders the Step diff from `v2` to `v3` without requiring git

#### Scenario: Toggling Total session diff on a multi-version file
- **WHEN** `proposal.md` has captured versions `v1`, `v2`, and `v3` and the user presses `D` on `v3` (or clicks the `[diff: ...]` badge while diffing)
- **THEN** the main pane renders the cumulative diff from `v1` to `v3`
- **AND** pressing `D` again switches back to the Step diff `v2` to `v3`

#### Scenario: Diffing v1 of a delta spec against an existing main spec
- **WHEN** a change creates `specs/user-auth/spec.md` (`v1`) containing an `ADDED` or `MODIFIED` requirement while `openspec/specs/user-auth/spec.md` has other untouched requirements, and the user presses `d` on that Activity entry
- **THEN** the main pane diffs the existing main spec against the projected spec with the delta applied
- **AND** untouched requirements in the main spec are not shown as deleted

#### Scenario: Toggling Total diff on a multi-version delta spec projects latest version onto main spec
- **WHEN** a delta spec `specs/user-auth/spec.md` has captured versions `v1`, `v2`, and `v3` targeting existing `openspec/specs/user-auth/spec.md`, and the user presses `D` on `v3`
- **THEN** the main pane projects `v3` onto `openspec/specs/user-auth/spec.md` and diffs against it without marking untouched requirements as deleted
