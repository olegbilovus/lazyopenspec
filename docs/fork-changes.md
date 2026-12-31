# Fork Changes & Improvements

This repository is a fork of [FelineStateMachine/lazyopenspec](https://github.com/FelineStateMachine/lazyopenspec).
This document tracks all user-facing features, bug fixes, and infrastructure improvements added in this fork.

---

## OpenSpec Format Parity, Custom Workflow Schemas & Multi-Repo Workspaces

- **Custom workflow schemas & artifact readiness graphs:** Resolves each change's effective schema (`.openspec.yaml schema` > `config.yaml schema` > `workspace-planning` in workspaces or `spec-driven` in standard repos), loads custom `schema.yaml`/`.yml` files from `<dir>/schemas/<name>/` and `$XDG_DATA_HOME/openspec/schemas/<name>/` (with built-in `spec-driven`/`workspace-planning` fallbacks, zero external YAML dependencies, and live poll invalidation when `schemas/` or `config.yaml` changes), computes topological artifact order and `done` / `ready` / `blocked` states matching OpenSpec CLI rules, renders clickable `✓` (done), `○` (ready), and `◌` (blocked) chips in the detail header, and displays schema-derived initials with readiness styling on Changes and Archive rows.
- **Full `.openspec.yaml` metadata & viewable YAML tab:** Parses `schema`, `created`, `goal`, `affected_areas`, and `initiative: {store, id}` from `.openspec.yaml` while preserving `Change.Artifacts` Markdown/Activity parity; uses `goal` as summary fallback when no `proposal.md` summary exists, surfaces compact `areas` and `initiative` metadata in the change header when width permits, and exposes `.openspec.yaml` as a read-only syntax-highlighted YAML tab (with scroll memory, `d`/`D` diffing, `e` editor launch, text selection, and in-app link resolution, and immediate visibility on scaffold-only changes).
- **Proposal `# Change: <Title>` & `**BREAKING**` badges:** Extracts optional H1 titles (`# Change: <Title>` / `# <Title>`) and `**BREAKING**` markers under `## What Changes` (outside fenced code blocks) from `proposal.md`, displaying the distinct title and bold red `BREAKING` badge in the change header and a compact bold red `BRK` badge to the left of artifact initials on Changes and Archive rows without shifting right-column alignment.
- **OpenSpec Workspaces (`.openspec-workspace/view.yaml`):** Upward root discovery recognizes `.openspec-workspace/view.yaml` (winning whenever it is at least as deep as the nearest `openspec/`, while skipping global app-data dirs). Workspace loading scans only OpenSpec workspace paths (`.openspec-workspace/view.yaml`, `config.yaml`/`.yml`, `changes/`, `specs/`, `schemas/`) without walking unrelated sibling directories, loads nested area specs (`specs/<area>/<cap>/spec.md`), exposes `view.yaml` first in `Specs` when no `config.yaml` exists, displays a workspace indicator in the status header and `[workspace]` / `[link: <name>]` badges in `x`, and auto-registers existing linked repositories from `view.yaml` as independent sessions (deduplicated and respecting manual `d` dismissal).

---

## Color Themes, OLED Pure-Black Background, Palette-Derived Markdown & Semantic Highlighting (`t`, `--theme`, `--oled-black`)

- **Eight contrast-verified built-in themes:** `default` (adaptive emerald/mint), `matte-industrial` (flat gunmetal, warm industrial amber, oxidized sage, muted rust red, brushed steel blue), `catppuccin-mocha`, `tokyo-night`, `gruvbox`, `nord`, `dracula`, and `cyber` (electric cyan, neon magenta, cyber mint, and ultraviolet) — each tuned in both dark and light modes for WCAG-safe foreground contrast (`≥ 4.5:1` primary text, `≥ 4.0:1` muted, accent, and semantic status tokens) while preserving clear `<15s` vs `<2m` freshness dot contrast across all dark themes.
- **TUI chrome typography & inherited terminal background:** Themes inherit your terminal's own background cleanly across both dark and light modes while establishing clear typographic hierarchy: bold active headers, panel titles, active underlined tabs, and high-severity error/conflict badges (`✗ N`, `N conflicts`, `⇄N`), paired with italic proposal summaries, spec purposes, empty-state/clean-diff placeholders, and `@@` diff hunk bars.
- **Palette-derived Markdown styling for all 16 theme × polarity combinations:** Replaces stock Glamour presets with theme-derived `StyleConfig` palettes (using truecolor Chroma formatting) across all 8 themes in light and dark modes — bold `H1`–`H3`, bold italic `H4` (`#### Scenario:`), italic blockquotes and code comments, bold code keywords/functions/errors, underlined links, and tinted inline code.
- **OpenSpec semantic Markdown highlighting:**
  - **`tasks.md`:** Checked tasks (`- [x]` / `- [X]`) display a bold green `✓` marker with dimmed prose across wrapped lines while unchecked `[ ]` items and nested unchecked subtasks stay full contrast.
  - **Main specs and delta specs:** `## ADDED / MODIFIED / REMOVED / RENAMED Requirements` headings render bold in their corresponding semantic palette colors (`added`, `modified`, `removed`, `renamed`), and normative/scenario keywords (`SHALL`, `MUST`, `SHALL NOT`, `MUST NOT`, `WHEN`, `THEN`, `AND`) are emphasized in bold palette colors outside code blocks, inline code spans, headings, and links — preserving OSC-8 links, table-of-contents row jumps, `Ctrl+F` search alignment, and clean plain-text copy.
- **Opt-in pure `#000000` OLED black background (`--oled-black`, `LAZYOPENSPEC_OLED`, Theme Picker `b`):** Keeps terminal-background inheritance as the default, while letting any of the 8 built-in themes render on a uniform pure `#000000` backdrop via SGR truecolor frame fill (`\x1b[48;2;0;0;0m`) without mutating terminal profiles (no OSC 11). Preserves every explicit surface background (selection bars, diff row/word/hunk/header tints, H1 banners, and inline-code chips) and automatically forces dark-palette polarity on light terminals (restoring terminal polarity when turned off).
- **CLI & environment configuration:** Set the initial theme via `--theme <name>` or `LAZYOPENSPEC_THEME` (`--theme` takes precedence), and enable the OLED black backdrop via `--oled-black` or `LAZYOPENSPEC_OLED` (`1`/`true`/`0`/`false`, with explicit CLI flags such as `--oled-black=false` overriding the env var), with invalid values exiting with code `2`. Zero disk persistence keeps `--read-only` container runs completely stateless.
- **Interactive Theme Picker (`t`):** Displays all themes with inline 5-color swatches (`■ ■ ■ ■ ■`) and active `*` marker, sized to fit cleanly and showing whole priority footer hints (`b oled: on/off`) at narrow widths. Navigating with `j`/`k`/arrows/mouse wheel live-previews each theme and its palette-derived Markdown rendering immediately, and pressing `b` live-toggles the pure `#000000` OLED background; `enter`, `1`–`8`, or left-click confirms both theme and OLED state; `esc`, `t`, or clicking outside cancels and reverts both.

---

## Multi-Session Directory Tracking (`x`)

- **Multiple CLI targets:** Pass multiple repository paths on the command line (`lazyopenspec repo-a repo-b --follow`) in any order relative to flags. Paths resolving to the same OpenSpec root are automatically deduplicated while preserving argument order.
- **Per-session isolated state:** Each open directory maintains its own snapshot, git status, Activity version history (`v1..vN`), selected tabs, list cursors, and viewport scroll offsets in memory.
- **Background polling & unread tracking:** Background sessions continue stat-based polling on the shared poll tick. Live edits in background sessions record Activity versions and increment an unread counter without disturbing the active view or triggering Follow mode on the active session. Switching into a session resets its unread count to `0` and updates the terminal window title.
- **Session Switcher modal (`x`) & clickable header pill:**
  - Press `x` (or click the `[active/total]` / `[active/total · +N new]` pill in the top header when 2+ sessions are open) to open the centered floating switcher over the live UI (click outside, `esc`, or `x` to close).
  - Displays active (`*`) and unread (`●`) indicators, repo name, full wrapped directory path (scrollable with `PgUp`/`PgDn` or mouse wheel), change count (`N local` for linked worktree sessions, `N active` for single-checkout repos), `+N new` unread count, and last activity summary/timestamp, with whole priority footer hints at narrow widths.
  - Navigate via `j`/`k`/arrows + `enter`, quick-jump with `1`–`9`, or switch with mouse click/wheel.
  - Add directories at runtime with `a` (inline input supporting `Tab` / `Shift+Tab` cross-platform filesystem directory completion preserving `~`, skipping hidden dot-dirs unless `.` is typed, and descending on unique matches, plus `~` expansion, quote trimming, validation, and automatic duplicate-root switching).
  - Close sessions with `d`/`delete`/`backspace` (always keeping at least one session open).

---

## Linked Git Worktrees & Cross-Worktree Conflict Detection

- **Combined worktree view:** Opening any Git checkout automatically discovers accessible linked worktrees sharing the same repository and merges their active changes and specs into a unified view, identifying each item's source branch (or detached commit) and worktree directory (shortened to the final folder name in tight views, with full wrapped paths in the `x` Session Switcher).
- **Active delta & direct spec conflict detection:** Checks active spec deltas across worktrees for overlapping operations on the same requirement or scenario (competing additions, edits, removals, renames, dropped scenarios, and full-replacement overwrites), and uses a shared Git ancestor baseline to detect overlapping committed or working-tree direct edits and main-spec deletions.
- **Live conflict indicators & source navigation:**
  - Displays distinct conflict counts in the top header (`N conflicts`, or `⇄N` in ultra-narrow headers) and detail headers, plus clickable compact `⇄N` badges on affected Changes and Specs rows aligned to the left of validation markers and `PDST` / requirement counts so list columns stay vertically aligned.
  - Lists both sides (operation, branch/commit, worktree, file, line) inside the unified `✗ Problems N` tab; pressing `enter` or clicking a source opens that artifact in its own worktree (or a deletion diff) on a capability-qualified ad-hoc tab.

---

## Activity Version History & GitLab MR-Style Diffs (`d`, `D`)

- **Startup seeding of unarchived changes:** Active (unarchived) change artifacts are seeded into `[4] Activity` at startup as `v1` so ongoing changes are immediately readable and diffable even if no edits occurred after launch.
- **Grouped expandable version history (`v1..vN`):** File edits in `[4] Activity` are grouped per file with in-memory snapshots (`v1..vN`). Selecting or clicking an Activity file displays its latest version and expands its captured versions underneath with timestamps so you can inspect any earlier version (`[vK of N]`).
- **GitLab MR-style diff rendering (`d`):**
  - Renders both git diffs (`git diff HEAD` on Specs, Changes, and Archive, with normalized forward slashes in paths across platforms) and Activity version diffs with a file header (`+added -removed` stats and source badge), dual old/new line-number gutter, theme-adapted tinted red/green row backgrounds, tinted hunk headers, and inline word-level highlights on paired lines.
  - Soft-wraps long diff lines at whitespace boundaries (moving oversized whitespace-free tokens onto a fresh row before falling back to grapheme wrapping) while keeping inline word highlights intact.
  - Selection and copying in diff views covers code text only—skipping line numbers, `│`, `+`/`-` signs, file headers, dividers, and `@@` hunk bars, and rejoining soft-wrapped rows cleanly as a single line without right-hand background padding.
- **Diff base cycling outside Activity (`D` or clicking `[diff: ...]`):**
  - `d` continues to default to `vs HEAD` (`[diff vs HEAD]`) on Changes, Specs, and Archive.
  - Press `D` (or click the right-aligned tab-bar `[diff: ...]` badge) outside Activity to enable diff mode on the first alternate base or cycle through eligible bases:
    - **Semantic delta projection (`vs specs/<cap>/spec.md`, shortened to `[diff: vs main spec]` on narrow tab bars):** available on active delta spec tabs in Changes and pending `Δ <change>` tabs in Specs whenever a matching main spec exists (works even outside Git). Projects `RENAMED`, `REMOVED`, `MODIFIED`, and `ADDED` delta operations onto the main spec in memory without marking untouched requirements as deleted, and refreshes live when either file changes.
    - **Branch merge-base diff (`vs <base>`):** available on file tabs inside Git repositories. Auto-detects the local merge-base commit with `GIT_OPTIONAL_LOCKS=0` and no network access (`origin/HEAD` → `main`/`origin/main` → `master`/`origin/master` → shared linked-worktree ancestor) and diffs the merge-base blob against the live working-tree file in memory (covering committed branch changes, uncommitted edits, and newly added/untracked files against `/dev/null`).
  - Each diff base keeps an independent scroll offset per file tab, and switching from an eligible delta tab to a non-delta tab falls back gracefully to `vs HEAD` until returning to a delta tab.
- **Step vs Total diff base in Activity (`D` or clicking `[diff: ...]`):**
  - In Activity, **Step** mode (default) diffs `v(K-1) → vK`.
  - Press `D` (or click the `[diff: ...]` badge in the tab bar) to toggle **Total** mode: diffs `v1 → vK` for regular files, or semantically projects `vK` of a delta spec onto its existing main spec (`openspec/specs/<capability>/spec.md`) so untouched requirements are never shown as deleted.
- **Archived activity link updates:** When a change is archived, its earlier Activity entries and captured versions automatically re-link to `[3] Archive` (opening the exact artifact tab, with fallback to `[2] Specs` if a delta artifact is no longer present).

---

## Project Config Viewer & Spec Evolution History (`H`, History tab)

- **Sticky config row in Specs (`[2]`):** The Specs list begins with the opened checkout’s `openspec/config.yaml` (or `openspec/config.yml`) when present, rendered with syntax-highlighted YAML and soft-wrapped long lines. Its read-only content, Git diff (`d`), external editor (`e`), and live Activity version history are available there; configs from linked worktrees are excluded and no validation markers are shown.
- **Per-spec archived history (`H`, `History N` chip & tab):** Main specs targeted by archived deltas under `openspec/changes/archive/` index those archived changes in memory (no Git calls) and display a clickable `History N` header chip and `History N` tab (placed after `spec.md` and pending `Δ` tabs, before conflicts/`Problems`). Press `H` from Specs or Main to toggle History open or return to `spec.md` (or click the chip to open History) and browse archived changes newest-first with archive dates, per-capability delta counts (`+added ~modified -removed →renamed`), and proposal summaries; press `enter` or left-click any entry to jump straight to that archived change's `Δ <capability>` tab in `[3] Archive` (revealing it even when Archive has an active `/` filter). Updates automatically on live reloads when changes are archived.

---

## Validation Problems (`✗ N` / `! N` chip, `p`, Problems tab)

- **Live validation without the CLI:** Active changes and main specs are checked in-process on every reload, using only the files already read, so problems show up while agents are still writing. Archived changes are not validated.
- **Lifecycle-aware:** Only files that exist are checked. A change with just a proposal, or no deltas yet, has no problems; missing artifacts keep showing as `○` chips instead. An empty file is a warning and skips other checks, since it may be mid-write.
- **CLI-parity rules (verified against OpenSpec CLI 2.4.1):** requirement without text or scenario, missing `SHALL`/`MUST` (warning), duplicate or clashing delta entries, unpaired `RENAMED` lines, main-spec structure, short or `TBD` Purpose (warning), plus the checks `openspec archive` would fail on: `MODIFIED`/`RENAMED` names not in the main spec, `ADDED` names that already exist, `MODIFIED` blocks that drop existing scenarios, and `MODIFIED`/`RENAMED` against a new capability. See [openspec-format.md](openspec-format.md#81-viewer-side-validation-lazyopenspec-and-cli-241-differences).
- **Where it shows:** a clickable `✗ N` (red, when any problem is an error) or `! N` (yellow, warnings only) chip on the change and main-spec header, clickable `✗N` / `!N` markers on Changes and Specs list rows, a unified `✗ Problems N` / `! Problems N` tab at the end of the tab bar (combining validation problems and cross-worktree conflicts), a total `✗ N errors` in the top header, and "ready to archive" now counts only changes with all tasks done **and** no errors.
- **Problems tab & direct shortcut (`p`):** Press `p` from Changes, Specs, or the main pane (or click a problem/conflict chip) to jump straight to the `Problems` tab. Inside `Problems`, `j`/`k`/`g`/`G` move the selection and `enter` or a left-click opens the referenced file or conflict source (no scroll-to-line yet). Long messages wrap rather than truncate.
- **Read-only, no new CLI flags.** The `openspec` CLI is used only as a test oracle (`go test` skips the comparison when it is not installed).

---

## Responsive Layout, Layout Cycling (`v`) & Adaptive Polling

- **Responsive portrait & compact splits:** Under `--portrait auto`, list panels stack above the full-width preview at 84 columns or fewer and return side-by-side above 84 columns. Short stacked splits automatically switch to a clickable 4-section switcher with one active list and a compact detail header (omitting duplicate conflict summaries in compact Problems views).
- **3-state layout cycle (`v`) & resizable landscape sidebar split (`<`, `>`, `=`, border drag):** Pressing `v` cycles through pinned portrait, pinned landscape, and `auto` (flipping away from the current `auto` orientation on the first press) with a brief footer notice (`Layout: portrait`, `Layout: landscape`, or `Layout: auto`). In non-zoomed landscape mode, `<` and `>` adjust the sidebar width ratio between `25%` and `55%` in `3%` steps (`=` resets to default), and left-clicking and dragging the vertical split border resizes the sidebar smoothly without triggering text selection or row clicks.
- **Focus-stable sidebar heights & compact chrome:** At normal terminal heights, surplus sidebar rows are apportioned proportionally across Changes, Specs, Archive, and Activity so panel heights stay stable across focus changes. Narrow headers shorten paths to the repository name and prioritize identity, conflicts, errors, and the session pill; footers across the main view and modals fit whole priority hints without mid-token truncation.
- **Adaptive stat-based polling & benchmark tooling:** Scans the active session every 400 ms while quiet, checks the open spec or up to four files of the open change every 100 ms between full scans, bursts to 150 ms for up to 1.2 s after a detected change, and staggers quiet background sessions (≥750 ms apart, up to 2 in flight) while reusing unchanged files across polls. Includes `BenchmarkIdlePolling` and `scripts/benchmark-polling.cjs` for measuring Windows idle CPU and save-to-screen latency.

---

## Interactive Navigation, Text Selection & Editor Safety

- **In-app OpenSpec Markdown link navigation, `#fragment` heading anchors & Link Picker (`L`):**
  - Relative Markdown links pointing to tracked OpenSpec files in the active repository view (main specs, active or archived change artifacts, or `config.yaml`, including linked Git worktrees) open directly inside the viewer in Markdown view (revealing filter-hidden items when needed) without requiring an external editor; local files outside tracked OpenSpec artifacts continue opening in `$VISUAL`/`$EDITOR`/`vi`, and HTTP/HTTPS URLs continue opening in the host browser.
  - Supports both same-document (`#heading`) and cross-file (`../other/spec.md#heading`) Markdown heading anchors using Goldmark auto-generated heading IDs (case-insensitive, including duplicate `-1`/`-2` suffixes) and scrolling to the exact rendered viewport row after any prepended Table of Contents.
  - Maintains a per-session Back/Forward navigation stack (up to 64 entries) restoring panel, item, tab, Activity version, diff mode, and exact scroll offset via `backspace`, `ctrl+o`, or `alt+left` (Back) and `alt+right` (Forward), gracefully skipping deleted targets.
  - Press `L` on any Markdown document containing links to open the centered **Link Picker** overlay showing each link's visible label, destination, and kind badge (`spec`, `change`, `archive`, `config`, `anchor`, `editor`, `web`, `missing`), pre-selecting the first link in or after the visible viewport, with `j`/`k`/arrows/`g`/`G`/wheel navigation, `enter`/`l`/`right`/`1`–`9`/click activation, `esc`/`L`/outside click dismissal, and contextual `L links` / `backspace back` footer hints.
- **Enhanced Table of Contents (`o`, `O`, markers, and Markdown outlines):**
  - Renders a full-width subtle horizontal divider rule (`─`) beneath the Table of Contents (both expanded and collapsed, excluded from text selection, link coordinates, and content search).
  - Adds `O` to collapse or expand the active document's Table of Contents in place without changing focus or losing the current reading scroll position, and enhances `o` to pre-select the currently visible section when scrolled partway down an expanded document with `esc` restoring the prior viewport scroll offset.
  - Annotates affected entries in active main spec and delta spec (including pending `Δ <change>` tabs) outlines with distinct inline markers: `✗` (validation error), `!` (validation warning), and `⇄` (cross-worktree conflict), keeping markers readable under narrow truncation.
  - Extends collapsed-by-default Markdown heading outlines (`##` sections and indented `###` subsections, ignoring fenced code blocks) to `proposal.md`, `design.md`, `tasks.md`, and other Markdown artifacts containing headings, displaying CLI-parity `done/total` top-level task counts next to `##` sections in `tasks.md`.
- **Document viewport mouse & keyboard selection (`V`) + clipboard copy:**
  - Left-click and drag inside the main pane viewport (ignoring borders and side panels, with edge and wheel drag-scrolling) to highlight and auto-copy plain text (ANSI codes stripped, trailing padding trimmed). Drags covering only diff gutters, chrome rows, or blank cells clear cleanly on release without modifying the clipboard.
  - Press `V` in a focused Markdown or diff preview for keyboard-only selection: move the cursor with arrow keys (auto-scrolling the viewport), press `space` to set the anchor, `y` to copy, and `esc` to clear.
  - Copies via OSC 52 (works inside tmux, SSH, and containers) plus native OS clipboard fallback (Windows Unicode clipboard without stray UTF-16 BOM, `pbcopy`, `wl-copy`/`xclip`/`xsel`).
  - Press `y` to re-copy an active selection and `esc` to clear it; live file reloads, tab switches, and resizes automatically cancel stale selections.
- **Clickable main pane header controls:**
  - Left-click any visible file/delta tab, click `‹`/`›` overflow arrows to jump directly to the first hidden tab off that edge, or scroll the mouse wheel over the tab bar to cycle tabs without scrolling the document.
  - Left-click present status chips (`✓ proposal`, `✓ design`, `✓ specs`, `✓ tasks`, `✗ N` / `! N`, `N conflicts`) on a change/spec header or `Δ pending:` change names on a main spec header to jump straight to that artifact, delta, or Problems tab.
- **Frictionless list filter clearing (`Esc` & clickable `/query (N) ×` title badge):** Pressing `Esc` on a focused list panel with an active `/` filter (when not editing, clearing an error/selection, or in another mode) clears the filter and restores the pre-filter selection, advertised with a contextual `esc clear` footer hint. List panel titles and compact portrait filter headers render an interactive `/query (N) ×` badge where left-clicking `×` clears the filter immediately and left-clicking `/query (N)` focuses the panel and re-opens filter editing.
- **Unified centered floating modals, themed Repository Search (`ctrl+f`) & scrollable Help (`?`):**
  - `ctrl+f` (Repository Search), `L` (Link Picker), `x` (Session Switcher), `t` (Theme Picker), and `?` (Help) all render as centered floating modals composited over the live UI with click-outside dismissal, mouse-wheel scrolling, and responsive whole-token footer hints (`fitModalHints`).
  - `ctrl+f` Repository Search renders result rows with the active theme's selection bar (`th.selBg` + accent `▌` cursor), styled item/artifact/source labels, italic empty/loading states, and `i of N` counter, while highlighting only the matched substring inside each result's excerpt (on both selected and unselected rows, trimming leading context when narrow so the match stays visible, with underline fallback for `NO_COLOR`/ASCII profiles). Supports `up`/`down`, `pgup`/`pgdown`, mouse wheel scrolling, left-clicking a result row to open it, and clicking outside or pressing `esc` to dismiss.
  - `?` Help supports keyboard (`j`/`k`/arrows/`g`/`G`/`ctrl+d`/`ctrl+u`/`pgup`/`pgdown`) and mouse-wheel scrolling with a scroll indicator so every shortcut stays readable in compact split panes (`esc`/`?`/`q`/outside click to close).
- **Safe editor launch, dismissible errors & root discovery hardening:**
  - Checks `exec.LookPath` on `$VISUAL` → `$EDITOR` → `vi` before suspending the TUI; disables `e` and hides the `e edit` footer hint when no editor executable is available in `PATH` (preventing stuck `executable file not found` errors on Windows or minimal containers).
  - Pressing `esc` dismisses any transient footer error banner.
  - Upward `openspec/` root discovery skips OS and XDG global app-data/config/cache parent directories (such as `%LOCALAPPDATA%\openspec`, `~/.config/openspec`, `~/.local/share/openspec`, and `~/.cache/openspec`) so global OpenSpec CLI state folders are never treated as project roots.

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
