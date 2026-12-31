# Tasks

## 1. Sync Specs and Update Purpose Summaries

- [x] 1.1 Sync all seven delta specs (`tui-diff-viewing`, `tui-spec-inspection`, `tui-theming`, `tui-document-viewing`, `git-integration`, `tui-navigation-and-layout`, `tui-search-and-filter`) into `openspec/specs/` and verify every spec contains 3–12 requirements with zero dropped scenarios
- [x] 1.2 Update `## Purpose` in `openspec/specs/tui-document-viewing/spec.md`, `openspec/specs/git-integration/spec.md`, and `openspec/specs/tui-navigation-and-layout/spec.md` to match their tightened scopes and verify all cross-spec Markdown links resolve to existing files

## 2. Verification

- [x] 2.1 Run `openspec validate --specs --strict` and `openspec validate reorganize-tui-specs --strict` and confirm zero errors or warnings
- [x] 2.2 Run `go test -race ./...` and confirm the full test suite passes (no Go source or TUI behavior changes, so no new unit tests or `ttyd`/Playwright UI integration check are required)

## Workflow follow-up

- Archive `reorganize-tui-specs` after review so `tui-diff-viewing`, `tui-spec-inspection`, and `tui-theming` record this reorganization in their Spec History while `openspec/changes/archive/` remains immutable.
