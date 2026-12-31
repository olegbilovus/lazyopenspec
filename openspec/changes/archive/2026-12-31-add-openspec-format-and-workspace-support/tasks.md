# Tasks

## 1. YAML Metadata, Proposal Indicators & Custom Schema Engine (`internal/spec`)

- [x] 1.1 Implement dependency-free YAML metadata parsing in `internal/spec/yaml_meta.go` for `.openspec.yaml` (`schema`, `created`, `goal`, `affected_areas`, `initiative: {store, id}`), `config.yaml` (`schema`), `schema.yaml` (`name`, `description`, `artifacts[].{id, generates, requires}`, `apply`), and `.openspec-workspace/view.yaml` (`version`, `name`, `links`), and verify with CRLF/LF unit tests in `internal/spec/yaml_meta_test.go`.
- [x] 1.2 Add `ParseProposalTitle` (`# Change: <Title>` / `# <Title>`) and `ParseProposalBreaking` (`**BREAKING**` under `## What Changes` outside fences) in `internal/spec/parse.go`, attach `Title`, `Breaking`, `Meta`, `MetaFile`, `EffectiveSchema`, and `ArtifactStatuses` to `spec.Change` in `internal/spec/model.go` & `inventory.go` (preserving `Change.Artifacts` as Markdown-only), and verify with unit tests in `internal/spec/parse_test.go` and `internal/spec/load_test.go`.
- [x] 1.3 Implement schema resolution (`.openspec.yaml` > `config.yaml` > default), schema file loading (`<dir>/schemas/<name>/schema.yaml|.yml` > `$XDG_DATA_HOME/openspec/schemas/...` > built-in `spec-driven`/`workspace-planning`), topological artifact ordering, glob matching, and `done` / `ready` / `blocked` readiness computation in `internal/spec/schema.go`, invalidating cached changes when `schemas/` or `config.yaml` changes on poll; verify with unit tests in `internal/spec/schema_test.go`.

## 2. OpenSpec Workspace Root Discovery & Scoped Loading (`internal/spec`)

- [x] 2.1 Update `FindRoot` in `internal/spec/load.go` so `.openspec-workspace/view.yaml` wins whenever it is at least as deep as the nearest `openspec/` (while skipping global app-data dirs), and verify with unit tests covering nested workspace paths, shallower repo `openspec/`, and global app-data exclusion.
- [x] 2.2 Implement scoped workspace inventory scanning (`walkWorkspaceInventory` scanning only `.openspec-workspace/view.yaml`, `config.yaml`/`.yml`, `changes/`, `specs/`, and `schemas/` without walking unrelated directories), nested area spec loading (`specs/<area>/<cap>/spec.md`), `WorkspaceInfo` link resolution, and `view.yaml` fallback config exposure in `internal/spec/fingerprint.go` & `inventory.go`; verify with unit tests in `internal/spec/workspace_test.go`.

## 3. Schema-Driven UI, `.openspec.yaml` Tab, `BREAKING` Badges & Workspace Sessions (`internal/ui`, `main.go`)

- [x] 3.1 Update `internal/ui/mainpane_header.go`, `internal/ui/render_list_meta.go`, `internal/ui/conflicts.go`, and `internal/ui/problems.go` to render schema-driven header chips (`✓` done clickable, `○` ready, `◌` blocked, including custom schema artifacts), schema-derived list initials with readiness styling, proposal title, bold red `BREAKING` header badge and `BRK` list badge (preserving right-column alignment), and `.openspec.yaml` metadata (`goal` summary fallback, `areas`, `initiative`); verify with unit tests in `internal/ui/`.
- [x] 3.2 Expose `.openspec.yaml` as a read-only syntax-highlighted YAML tab in `internal/ui/mainpane.go` (supporting scroll memory, `d`/`D` diff, `e` editor, text selection, and F5 in-app link resolution without a TOC) and verify with unit tests including scaffold-only changes.
- [x] 3.3 Wire workspace status indicator in `internal/ui/render_status.go`, auto-registration of existing linked workspace repositories as sessions in `internal/ui/session.go` & `internal/ui/model.go` (displaying `workspace` / link badges in `x`, deduplicating, and respecting manual `d` dismissal), and update `?` Help (`internal/ui/render_help.go`), `README.md`, and `docs/fork-changes.md`; verify with unit tests in `internal/ui/`.

## 4. Verification

- [x] 4.1 Run `gofmt`, `go vet ./...`, and `go test -race ./...` and confirm all packages compile cleanly and pass with zero race warnings.
- [x] 4.2 Run an end-to-end terminal UI integration check using writable loopback `ttyd` and Playwright MCP at `1280 × 720` (`TERM=xterm-256color`, `COLORTERM=truecolor`, `NO_COLOR` unset) against temporary fixtures covering a custom project schema (`done`/`ready`/`blocked` chips + custom initials), a `**BREAKING**` proposal with `# Change:` title and rich `.openspec.yaml` tab (`goal`, `affected_areas`, `initiative`), and an OpenSpec Workspace with linked repositories auto-loaded in `x`: capture `1280 × 720` verification screenshots for review and PR attachment, then stop `ttyd` and remove temp directories.
