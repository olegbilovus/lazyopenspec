# Fork Changes & Improvements

This repository is a fork of [FelineStateMachine/lazyopenspec](https://github.com/FelineStateMachine/lazyopenspec).
This document tracks all user-facing features, bug fixes, and infrastructure improvements added in this fork.

---

## Color Themes & Live-Preview Picker (`t`, `--theme`)

- **Seven curated built-in themes:** `default` (adaptive emerald/mint), `matte-industrial` (flat gunmetal, warm industrial amber, oxidized sage, muted rust red, brushed steel blue), `catppuccin-mocha`, `tokyo-night`, `gruvbox`, `nord`, and `dracula`.
- **Inherited terminal background:** Themes style accents, borders, selection bands, GitLab MR diff tints, and `glamour` markdown styles while inheriting your terminal's own background cleanly across both dark and light terminals.
- **CLI & environment configuration:** Set the initial theme via `--theme <name>` or `LAZYOPENSPEC_THEME` (`--theme` takes precedence), with validation exiting with code `2` and listing valid theme names on invalid input. Zero disk persistence keeps `--read-only` container runs completely stateless.
- **Interactive Theme Picker (`t`):** Displays all themes with inline 5-color swatches (`■ ■ ■ ■ ■`) and active `*` marker. Navigating with `j`/`k`/arrows/mouse wheel live-previews each theme immediately; `enter`, `1`–`7`, or left-click confirms; `esc` or `t` cancels and reverts.

---

## Multi-Session Directory Tracking (`x`)

- **Multiple CLI targets:** Pass multiple repository paths on the command line (`lazyopenspec repo-a repo-b --follow`) in any order relative to flags. Paths resolving to the same OpenSpec root are automatically deduplicated while preserving argument order.
- **Per-session isolated state:** Each open directory maintains its own snapshot, git status, Activity version history (`v1..vN`), selected tabs, list cursors, and viewport scroll offsets in memory.
- **Background polling & unread tracking:** Background sessions continue stat-based polling on the shared poll tick. Live edits in background sessions record Activity versions and increment an unread counter without disturbing the active view or triggering Follow mode on the active session. Switching into a session resets its unread count to `0` and updates the terminal window title.
- **Session Switcher modal (`x`) & clickable header pill:**
  - Press `x` (or click the `[active/total]` / `[active/total · +N new]` pill in the top header when 2+ sessions are open) to open the centered floating switcher over the live UI (click outside, `esc`, or `x` to close).
  - Displays active (`*`) and unread (`●`) indicators, repo name and path, active change count, `+N new` unread count, and last activity summary/timestamp.
  - Navigate via `j`/`k`/arrows + `enter`, quick-jump with `1`–`9`, or switch with mouse click/wheel.
  - Add directories at runtime with `a` (inline input supporting `~` expansion, quote trimming, validation, and automatic duplicate-root switching).
  - Close sessions with `d`/`delete`/`backspace` (always keeping at least one session open).

---

## Activity Version History & GitLab MR-Style Diffs (`d`, `D`)

- **Startup seeding of unarchived changes:** Active (unarchived) change artifacts are seeded into `[4] Activity` at startup as `v1` so ongoing changes are immediately readable and diffable even if no edits occurred after launch.
- **Grouped expandable version history (`v1..vN`):** File edits in `[4] Activity` are grouped per file with in-memory snapshots (`v1..vN`). Selecting or clicking an Activity file displays its latest version and expands its captured versions underneath with timestamps so you can inspect any earlier version (`[vK of N]`).
- **GitLab MR-style diff rendering (`d`):**
  - Renders both git diffs (`git diff HEAD` on Specs, Changes, and Archive) and Activity version diffs with a file header (`+added -removed` stats and source badge), dual old/new line-number gutter, theme-adapted tinted red/green row backgrounds, tinted hunk headers, and inline word-level highlights on modified lines.
- **Step vs Total diff base (`D` or clicking `[diff: ...]`):**
  - In Activity, **Step** mode (default) diffs `v(K-1) → vK`.
  - Press `D` (or click the `[diff: ...]` badge in the tab bar) to toggle **Total** mode: diffs `v1 → vK` for regular files, or semantically projects `vK` of a delta spec onto its existing main spec (`openspec/specs/<capability>/spec.md`) so untouched requirements are never shown as deleted.
- **Archived activity link updates:** When a change is archived, its earlier Activity entries and captured versions automatically re-link to `[3] Archive` (opening the exact artifact tab, with fallback to `[2] Specs` if a delta artifact is no longer present).

---

## Project Config Viewer

- **Sticky config row in Specs (`[2]`):** The Specs list begins with the opened checkout’s `openspec/config.yaml` (or `openspec/config.yml`) when present, rendered with syntax-highlighted YAML and soft-wrapped long lines. Its read-only content, Git diff (`d`), external editor (`e`), and live Activity version history are available there; configs from linked worktrees are excluded and no validation markers are shown.

---

## Validation Problems (`✗ N` chip, Problems tab)

- **Live validation without the CLI:** Active changes and main specs are checked in-process on every reload, using only the files already read, so problems show up while agents are still writing. Archived changes are not validated.
- **Lifecycle-aware:** Only files that exist are checked. A change with just a proposal, or no deltas yet, has no problems; missing artifacts keep showing as `○` chips instead. An empty file is a warning and skips other checks, since it may be mid-write.
- **CLI-parity rules (verified against OpenSpec CLI 2.4.1):** requirement without text or scenario, missing `SHALL`/`MUST` (warning), duplicate or clashing delta entries, unpaired `RENAMED` lines, main-spec structure, short or `TBD` Purpose (warning), plus the checks `openspec archive` would fail on: `MODIFIED`/`RENAMED` names not in the main spec, `ADDED` names that already exist, `MODIFIED` blocks that drop existing scenarios, and `MODIFIED`/`RENAMED` against a new capability. See [openspec-format.md](openspec-format.md#81-viewer-side-validation-lazyopenspec-and-cli-241-differences).
- **Where it shows:** a clickable `✗ N` chip on the change and main-spec header (red when any problem is an error, yellow for warnings only), `✗N` / `!N` markers on Changes and Specs list rows, a `Problems` tab at the end of the tab bar, a total `✗ N errors` in the top header, and "ready to archive" now counts only changes with all tasks done **and** no errors.
- **Problems tab:** `j`/`k`/`g`/`G` move the selection, `enter` or a left-click opens the file the problem is about (no scroll-to-line yet). Long messages wrap rather than truncate.
- **Read-only, no new keys or flags.** The `openspec` CLI is used only as a test oracle (`go test` skips the comparison when it is not installed).

---

## Interactive Navigation, Text Selection & Editor Safety

- **Document viewport drag-selection & clipboard copy:**
  - Left-click and drag inside the main pane viewport (ignoring borders and side panels, with edge and wheel drag-scrolling) to highlight and auto-copy plain text (ANSI codes stripped, trailing padding trimmed).
  - Copies via OSC 52 (works inside tmux, SSH, and containers) plus native OS clipboard fallback (Windows Unicode clipboard, `pbcopy`, `wl-copy`/`xclip`/`xsel`).
  - Press `y` to re-copy an active selection and `esc` to clear it; live file reloads automatically cancel stale selections.
- **Clickable main pane header controls:**
  - Left-click any visible file/delta tab or `‹`/`›` overflow arrow on the tab bar, or scroll the mouse wheel over the tab bar to cycle tabs without scrolling the document.
  - Left-click present status chips (`✓ proposal`, `✓ design`, `✓ specs`, `✓ tasks`) on a change header or `Δ pending:` change names on a main spec header to jump straight to that artifact/delta tab.
- **Unified centered floating modals & scrollable Help (`?`):**
  - `x` (Session Switcher), `t` (Theme Picker), and `?` (Help) all render as centered floating modals composited over the live UI with click-outside dismissal.
  - `?` Help supports keyboard (`j`/`k`/arrows/`g`/`G`/`ctrl+d`/`ctrl+u`) and mouse-wheel scrolling with a scroll indicator so every shortcut stays readable in compact split panes (`esc`/`?`/`q`/outside click to close).
- **Safe editor launch & dismissible errors:**
  - Checks `exec.LookPath` on `$VISUAL` → `$EDITOR` → `vi` before suspending the TUI; disables `e` and hides the `e edit` footer hint when no editor executable is available in `PATH` (preventing stuck `executable file not found` errors on Windows or minimal containers).
  - Pressing `esc` dismisses any transient footer error banner.

---

## Containers, SLSA Releases & CI/CD

- **Docker / Podman container support:**
  - Added a multi-stage `Dockerfile` (`golang:1.27-alpine` builder → `alpine:3.25` + `git` with `safe.directory=*`) and `.dockerignore`.
  - Runs strictly read-only with no network (`--read-only --network none -v ...:ro`) for isolated environments and shared AI agent sandbox volumes.
- **Manual SLSA-attested release pipeline:**
  - Replaced GoReleaser with a manual `workflow_dispatch` workflow (`.github/workflows/release.yml`) and a reusable container workflow (`.github/workflows/release-docker.yml`).
  - Cross-compiles static `CGO_ENABLED=0` binaries for `linux` (`amd64`/`arm64`), `darwin` (`arm64` / Apple Silicon), and `windows` (`amd64`/`arm64`) with `checksums.txt`, builds multi-arch GHCR images (`linux/amd64`, `linux/arm64`), and signs both binaries and container images with SLSA build-provenance attestations (`actions/attest-build-provenance`).
- **Streamlined build & CI setup:**
  - Removed `Makefile` in favor of direct `go` commands across workflows and docs.
  - Updated GitHub Actions CI (`.github/workflows/ci.yml`) to run on Linux (`ubuntu-26.04`) with path filters (`**.go`, `go.mod`, `go.sum`, `testdata/**`, `Dockerfile`, `.dockerignore`, `.github/workflows/ci.yml`), including a parallel `security` job running `go tool govulncheck ./...`, Trivy container image vulnerability scanning (`HIGH`/`CRITICAL`), and SPDX SBOM generation (`anchore/sbom-action`, also attached to GitHub Releases). Full Linux/Windows test matrix runs during releases in `.github/workflows/release.yml`.
  - Initialized OpenSpec baseline capability specs under `openspec/specs/` and configured Renovate (`renovate.json`) with `gomodTidy`, SHA-pinned GitHub Actions, and grouped non-major updates.
