# Design

## Context

See `proposal.md` for motivation and scope, and `docs/openspec-format.md` for the authoritative OpenSpec 1.x/2.x on-disk format specification.

Currently:
- `internal/spec/model.go`, `load.go`, `parse.go`, and `inventory.go` load only `<root>/openspec/`, extract only `schema:` from `.openspec.yaml` (discarding the raw file and other fields), parse only `## Why` summaries from `proposal.md`, and assume `spec-driven` (`PDST`) in UI chrome (`render_list_meta.go`, `mainpane_header.go`).
- `go.mod` intentionally has no external YAML library; `internal/ui/yaml.go` already renders syntax-highlighted read-only YAML for `config.yaml`.
- Multi-session management (`main.go`, `internal/ui/session.go`, `internal/ui/worktrees.go`) already supports auto-discovered sessions (linked Git worktrees) with deduplication and `closedWorktrees` tracking for manual `d` dismissal.

## Goals / Non-Goals

**Goals:**
- Parse `schema.yaml`, `.openspec.yaml`, and `.openspec-workspace/view.yaml` purely in Go without adding external dependencies or invoking the `openspec` CLI.
- Compute topological artifact build order and `done` / `ready` / `blocked` readiness states matching OpenSpec CLI rules (`dist/core/artifact-graph/{state,outputs}.js`).
- Keep `Change.Artifacts` strictly Markdown artifacts so existing `load_test.go`, `diff_test.go`, and Activity event expectations remain 100% intact, while storing raw `.openspec.yaml` on `Change.MetaFile` for read-only YAML viewing and diffing.
- Support OpenSpec Workspaces cleanly without walking unrelated directories at the workspace root.

**Non-Goals:**
- Full YAML 1.2 specification compliance (anchors, tags, complex multi-line keys beyond what OpenSpec's `schema.yaml`, `.openspec.yaml`, and `view.yaml` use).
- Loading external context stores or initiative files from `~/.local/share/openspec/context-stores/`.
- Modifying any file on disk.

## Decisions

### 1. Dependency-free structured YAML metadata parser (`internal/spec/yaml_meta.go`)
**Decision:** Add a focused, CRLF-safe, indentation-aware YAML reader in `internal/spec/yaml_meta.go` covering the exact structures used by OpenSpec:
- `.openspec.yaml`: top-level scalars (`schema`, `created`, `goal`), string lists (`affected_areas` in both inline `[a, b]` and block `- a` forms), and nested or inline-flow map `initiative: { store: ..., id: ... }`.
- `schema.yaml`: `name`, `description`, `artifacts:` sequence of maps (`id`, `generates`, `requires` inline or block list), and `apply: { requires, tracks }`.
- `.openspec-workspace/view.yaml`: `version`, `name`, `links:` mapping of `<name>: <path | null>` (supporting quoted paths, relative paths, and inline comments `#`).
- `config.yaml`: lightweight extraction of top-level `schema:` so changes without `.openspec.yaml schema:` inherit project default schema cleanly while keeping `Snapshot.Config` unvalidated and raw.

**Alternative considered:** Adding `gopkg.in/yaml.v3` to `go.mod`. Rejected because `lazyopenspec` stays dependency-lean, `config.yaml` is intentionally parsed leniently field-by-field (malformed unrelated lines must never fail snapshot loads), and a small ~200-line targeted parser is simpler to audit and fuzz-test.

### 2. Custom schema resolution & artifact readiness graph (`internal/spec/schema.go`)
**Decision:**
- Define `SchemaSpec`, `ArtifactSpec{ID, Generates, Requires}`, `ArtifactState` (`StateDone`, `StateReady`, `StateBlocked`), and `ArtifactStatus{ID, Generates, State, MissingDeps, FirstMatch, MatchCount}`.
- Built-in definitions for `spec-driven` and `workspace-planning` (identical 4-artifact graph: `proposal`, `specs`, `design`, `tasks`).
- Resolution order per change: `.openspec.yaml schema` > `config.yaml schema` > (`workspace-planning` if workspace else `spec-driven`).
- Schema file lookup order: `<openspecOrWorkspaceDir>/schemas/<name>/schema.yaml` (then `.yml`) > `$XDG_DATA_HOME/openspec/schemas/<name>/schema.yaml` (default `~/.local/share/openspec/schemas/<name>/schema.yaml`, then `.yml`) > built-in fallback. Unknown schemas with no file on disk gracefully fall back to `spec-driven` (recording the declared schema name on `Change.Schema` and `Change.EffectiveSchema`).
- Topological order uses Kahn's algorithm with alphabetical tie-breaking on the ready set (matching OpenSpec CLI: `proposal, design, specs, tasks`), appending any remaining cycle members in declaration order so malformed custom schemas never hang.
- Glob matching for `generates` checks regular files in the change's fingerprint (excluding dotfiles/dot-dirs for glob patterns like `specs/**/*.md`), supporting `*`, `?`, and `**/` path segments cross-platform on slash-normalized relative paths.
- Reloading: include `<dir>/schemas/` in the fingerprint scan so live edits to a project-local `schema.yaml` invalidate cached changes and refresh artifact readiness immediately on the next poll!

### 3. `.openspec.yaml` stored on `Change.MetaFile` instead of `Change.Artifacts`
**Decision:** Keep `Change.Artifacts` strictly for Markdown files (preserving all existing `openspec-parsing` counts, `Diff` events, and `load_test.go`/`diff_test.go` contracts) and add:
- `Change.Meta ChangeMeta` (`Schema`, `Created`, `Goal`, `AffectedAreas`, `Initiative`)
- `Change.MetaFile *Config` (reusing `Config{Path, Name, Content, ModTime}` with `Name: ".openspec.yaml"`).
- In `internal/ui/mainpane.go` (`tabsFor`), append a `.openspec.yaml` tab (with `yaml: true` flag on `tab`) after Markdown artifacts when `t.change.MetaFile != nil`, rendered via `renderYAML` (no TOC, supports `d`/`D` diff, `e` editor, text selection, and F5 in-app link resolution via `resolveOpenSpecTarget`).

**Alternative considered:** Adding `.openspec.yaml` to `Change.Artifacts` with a new `KindMeta`. Rejected because `docs/openspec-format.md` and `load_test.go`/`diff_test.go` explicitly define `.openspec.yaml` as change metadata rather than a Markdown artifact.

### 4. Proposal `# Change: <Title>` and `**BREAKING**` parsing
**Decision:** Add `ParseProposalTitle(src string) string` and `ParseProposalBreaking(src string) bool` in `internal/spec/parse.go` using the existing fence-aware `lines()` scanner:
- Title: first `# ` heading outside fences, stripping optional case-insensitive `Change:` prefix (`/^#\s+(?:Change:\s+)?(.+)$/i`). Stored on `Change.Title` while keeping `Change.Name` as the directory/archive-stripped ID so sorting, filtering, and link routing never break.
- Breaking: scan lines inside any `What Changes` heading (`##`/`###` case-insensitive) up to the next heading of equal or higher level, outside fenced code blocks, matching case-insensitive `**BREAKING**`. Stored on `Change.Breaking`.
- UI: bold red `BREAKING` chip in `changeHeader` row 1 and compact bold red `BRK` segment placed immediately left of artifact initials (`PDST`) in `changeListRight` / `listRowRight` (keeping right-edge column alignment of `PDST` intact across breaking and non-breaking rows).

### 5. Scoped Workspace scanning & linked-repo session reconciliation
**Decision:**
- **Root discovery (`internal/spec/load.go`):** In `FindRoot`, at each ancestor `dir` (skipping `isGlobalAppDataDir`), check `filepath.Join(dir, ".openspec-workspace", "view.yaml")` (regular file) BEFORE `filepath.Join(dir, "openspec")` (directory). Thus a workspace wins at equal or greater depth than `openspec/`.
- **Workspace inventory (`internal/spec/fingerprint.go`, `inventory.go`):** Detect workspace mode when `.openspec-workspace/view.yaml` is a regular file at `root` (and `openspec/` does not exist, or workspace marker is present at `root`). Instead of walking the entire `root` directory (which may contain unrelated git repos or `node_modules/`), `walkWorkspaceInventory(root)` stats only:
  - `<root>` (dir marker)
  - `<root>/.openspec-workspace/view.yaml`
  - `<root>/config.yaml` and `<root>/config.yml`
  - `<root>/changes/` (recursively)
  - `<root>/specs/` (recursively)
  - `<root>/schemas/` (recursively)
- **Area specs:** Notice `inventory.go` ALREADY derives spec ID from `strings.TrimSuffix(strings.TrimPrefix(rel, "specs/"), "/spec.md")` — so `specs/web/auth/spec.md` naturally produces capability ID `"web/auth"`! Ensure delta matching (`classify` / `deltaCapability`) and validation handle nested area paths cleanly if present, while preserving `specs/<cap>/spec.md` behavior for standard repos.
- **Workspace `view.yaml` in `Specs`:** When `s.Workspace != nil` and `s.Config == nil`, expose `.openspec-workspace/view.yaml` via `s.Config` (`Name: "view.yaml"`) so it opens seamlessly in `Specs` with zero duplicate UI plumbing!
- **Auto-loading linked sessions (`internal/ui/session.go`, `model.go`, `main.go`):**
  - When a session loads a snapshot with `snap.Workspace != nil`, reconcile its `Workspace.Links` in `Model.reconcileWorkspaceLinks(s, snap.Workspace)` (analogous to `reconcileWorktrees`): for each link with a non-empty existing directory path, resolve `spec.FindRoot(link.Path)`, deduplicate by `normRootKey(root)`, skip if present in `m.closedWorktrees` (renamed or shared with `m.closedSessions`), and append a new `sessionState` with `workspaceLink: link.Name` (and `discovered: true`), kicking off `loadCmd` + `refreshGitFor`.
  - Do NOT merge workspace-linked repos into `repositoryView` (unlike Git worktrees of the same repo, linked workspace repos are separate repositories with independent changes/specs and belong as separate sessions in `x`).

## Risks / Trade-offs

- **Workspace root containing both `.openspec-workspace/view.yaml` and `openspec/`** → Giving `.openspec-workspace/view.yaml` priority matches `docs/openspec-format.md` §11 ("a workspace wins if it is at least as deep as the nearest repo `openspec/`").
- **Custom schema changes invalidating cached changes** → Including `schemas/` in the fingerprint scan and invalidating `clean` changes whenever any `schemas/` path or `config.yaml` appears in `changed` guarantees live `schema.yaml` edits immediately recompute artifact readiness for all changes without re-reading unchanged files unnecessarily.
- **Wide custom schema chip lists or long `areas`/`initiative` metadata in narrow headers** → Truncate/omit lower-priority metadata gracefully at constrained widths and keep `compactDetailMetadata` clean in 60×16 stacked layouts.
- **User global schema directory leaking into unit tests** → Provide an unexported or env-controlled `XDG_DATA_HOME` lookup so tests isolate global schemas with `t.Setenv("XDG_DATA_HOME", t.TempDir())`.
