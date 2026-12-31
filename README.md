# lazyopenspec

> **Fork notice:** This is a fork of [FelineStateMachine/lazyopenspec](https://github.com/FelineStateMachine/lazyopenspec)
> with additional interactive viewing, diffing, multi-session, and container features.
> See [docs/fork-changes.md](docs/fork-changes.md) for the complete list of changes.

A lazygit-style terminal viewer for [OpenSpec](https://github.com/Fission-AI/OpenSpec) repositories, built on
[Bubble Tea v2](https://github.com/charmbracelet/bubbletea). Leave it open in a split while agents work and watch
changes, task progress, spec deltas, and version diffs update live as files land on disk.

![Watching live agents across linked Git worktrees and multiple repos: Follow mode, cross-worktree conflict & validation Problems review, word-wrapped GitLab MR-style diffs, YAML config viewer, Activity v1..vN Step/Total diffs, responsive portrait layout cycling, color themes, and Session Switcher](docs/media/demo.gif)

## Highlights of this fork

- **Multi-session directory switcher (`x`) & linked Git worktrees** — track multiple repositories at once from the CLI or add/close directories on the fly with background polling and unread badges, and view linked Git worktrees together with source branches and cross-worktree conflict detection.
- **Live validation problems & conflict review (`p`)** — surface in-process validation errors/warnings and cross-worktree requirement/scenario conflicts in headers, list rows, and a unified `Problems` tab without shelling out to the `openspec` CLI.
- **Built-in color themes, optional OLED pure-black background, palette-derived Markdown & semantic highlighting (`t` / `--theme` / `--oled-black`)** — switch between 8 contrast-verified light/dark themes (`default`, `matte-industrial`, `catppuccin-mocha`, `tokyo-night`, `gruvbox`, `nord`, `dracula`, `cyber`) via `--theme`, `LAZYOPENSPEC_THEME`, or the live-preview `t` Theme Picker (plus an opt-in `#000000` OLED pure-black background via `--oled-black`, `LAZYOPENSPEC_OLED`, or `b` inside the Theme Picker); Markdown headings, links, blockquotes, and syntax-highlighted code blocks derive directly from the active palette, with OpenSpec semantic highlighting for `tasks.md` (bold green `✓` + dimmed completed prose vs full-contrast `[ ]` items), delta operation headings (`ADDED`/`MODIFIED`/`REMOVED`/`RENAMED`), and normative/scenario keywords (`SHALL`, `MUST`, `WHEN`, `THEN`, `AND`).
- **Activity version history, semantic delta diffs & branch diffs (`d` / `D`)** — inspect expandable `v1..vN` file snapshots in Activity, cycle diff bases outside Activity (`vs HEAD`, semantic `vs specs/<cap>/spec.md` on active delta tabs, and lock-free `vs <base>` branch merge-base diffs via `D` or clicking `[diff: ...]`), and read word-wrapped GitLab MR-style diffs with dual line numbers, inline word highlights, and exact code-only copying.
- **Keyboard & mouse selection (`V`), in-app Markdown links (`L`), and clickable header controls** — drag-select or use keyboard selection (`V`) to copy text directly inside the main pane (`y` to copy), follow tracked OpenSpec links and `#fragment` headings directly in-app via Ctrl+click or the keyboard Link Picker (`L`) with Back/Forward history (`backspace`/`ctrl+o`/`alt+left`/`alt+right`), and click file tabs, `‹`/`›` overflow arrows, status chips, conflict badges, or pending delta links.
- **Docker / Podman support & SLSA-attested releases** — run isolated with `--read-only --network none` against local repos or agent sandbox volumes, with SLSA-verified binaries and multi-arch GHCR images.

For detailed notes on every feature, fix, and workflow addition, see [docs/fork-changes.md](docs/fork-changes.md).

## Install

### With Go (1.27+)

```sh
go install github.com/olegbilovus/lazyopenspec@latest
```

### Prebuilt binaries

Download a static binary for macOS (Apple Silicon), Linux, or Windows from
[Releases](https://github.com/olegbilovus/lazyopenspec/releases), and optionally verify its SLSA provenance:

```sh
gh attestation verify lazyopenspec-<os>-<arch> --repo olegbilovus/lazyopenspec
```

### Container image

Multi-arch images (`linux/amd64`, `linux/arm64`) are published to GHCR at `ghcr.io/olegbilovus/lazyopenspec` — see [Run in a container](#run-in-a-container-docker--podman) below.

## Run

```sh
lazyopenspec                    # finds openspec/ in the current directory or any parent
lazyopenspec ~/code/repo        # point at a specific repo
lazyopenspec ~/code/a ~/code/b  # watch multiple repos; press x to switch sessions
lazyopenspec --follow           # jump to whatever agents touch next
lazyopenspec --theme matte-industrial  # choose a built-in color theme (or set $LAZYOPENSPEC_THEME)
lazyopenspec --oled-black       # paint a pure #000000 OLED black background across all themes (or set $LAZYOPENSPEC_OLED=1)
lazyopenspec --portrait always  # stack panels above the main pane: auto (default), always, never
lazyopenspec --interval 1s      # use a fixed polling interval
lazyopenspec --version          # print version and exit
```

`lazyopenspec` is strictly read-only. `git` is optional; without it you lose branch/uncommitted markers and git diffs (in-memory semantic delta diffs and Activity version diffs still work).

## Run in a container (Docker / Podman)

Run `lazyopenspec` in an isolated, read-only container with no network access — ideal when you don't want a local Go install or when monitoring an AI agent's sandboxed volume. The Alpine image bundles `git` (with `safe.directory=*`) so branch, dirty markers, and `d` diffs work on mounted repos, and OSC 52 text-selection copying passes through `-it` to your terminal.

Both `docker` and `podman` work identically (swap `docker` for `podman` below):

```sh
# Watch the current repository read-only (optional: pass -e LAZYOPENSPEC_THEME=matte-industrial)
docker run --rm -it --read-only --network none \
  -v "$PWD:/workspace:ro" \
  ghcr.io/olegbilovus/lazyopenspec

# Watch multiple repositories (press x inside the TUI to switch sessions)
docker run --rm -it --read-only --network none \
  -v ~/code/repo-a:/repos/repo-a:ro \
  -v ~/code/repo-b:/repos/repo-b:ro \
  ghcr.io/olegbilovus/lazyopenspec /repos/repo-a /repos/repo-b --follow

# Attach read-only to a named volume shared with an agent sandbox container
docker run --rm -it --read-only --network none \
  -v agent-workspace:/workspace:ro \
  ghcr.io/olegbilovus/lazyopenspec --follow
```

On PowerShell, replace `"$PWD:/workspace:ro"` with `"${PWD}:/workspace:ro"`.

Optional shell alias:

```sh
alias lazyopenspec='docker run --rm -it --read-only --network none -v "$PWD:/workspace:ro" ghcr.io/olegbilovus/lazyopenspec'
```

Verify a published image's SLSA provenance or build the image locally:

```sh
gh attestation verify oci://ghcr.io/olegbilovus/lazyopenspec:latest --owner olegbilovus
podman build -t lazyopenspec:local .
```

## What it shows

- **Changes (`[1]`)**: every active change under `openspec/changes/` (or root `changes/` in an OpenSpec Workspace). Schema-derived artifact initials (such as `PDST` for `spec-driven`/`workspace-planning`, or custom initials from project/user `schemas/<name>/schema.yaml`) reflect `done`, `ready`, and `blocked` states, a bold red `BRK` badge marks proposals containing `**BREAKING**` under `## What Changes`, and the progress bar counts top-level checkboxes the same way `openspec list` does. The detail header shows any distinct `# Change: <Title>` heading, a `BREAKING` badge, effective schema, `.openspec.yaml` `goal` / `areas` / `initiative` metadata, and schema-driven chips (`✓` done clickable, `○` ready, `◌` blocked), plus a read-only syntax-highlighted `.openspec.yaml` tab.
- **Specs (`[2]`)**: the opened checkout’s project config (`config.yaml`/`config.yml`, or workspace `.openspec-workspace/view.yaml`), when present, followed by main specs (including workspace `specs/<area>/<cap>/spec.md` area specs) with requirement counts. `Δ2` means two active changes have deltas targeting that spec; open the spec and press `]` (or click a pending change name in the header) to read them side by side. Specs touched by archived changes also show a clickable `History N` header chip and `History N` tab (toggled with `H` to open History or return to `spec.md`) listing those archived changes newest-first with dates, per-capability delta counts, and proposal summaries; press `enter` or click an entry to jump straight to its `Δ <capability>` tab in `[3] Archive`.
- **Archive (`[3]`)**: archived changes, newest first.
- **Activity (`[4]`)**: grouped file edits with in-memory version history (`v1..vN`), task progress (`tasks 4/10 → 5/10`), requirement count changes, and archives, newest first. Selecting or clicking a file expands its captured versions underneath; `enter` jumps to the item (including automatically re-linked archived changes).
- **Problems**: a red `✗ N` (errors) or yellow `! N` (warnings only) chip in a change or spec header, clickable `✗N` / `!N` markers on list rows, and a `Problems` tab (`✗ Problems N` or `! Problems N`, opened directly with `p`) list validation problems in files that exist (same rules as `openspec validate`, plus what `openspec archive` would refuse). `j`/`k` select a row and `enter` or a click opens its file. Changes with errors are not counted as "ready to archive". Nothing is reported for work that is merely incomplete, such as a change with only a proposal.
- **Conflicts**: show up as `N conflicts` in headers (`⇄N` in ultra-narrow headers) and clickable `⇄N` badges on affected Changes and Specs rows across linked worktrees. Click a conflict marker (or press `p`) to see which requirement or scenario overlaps in the `Problems` tab. Select either source with `j`/`k` and `enter`, or click it, to open the artifact in its worktree or the diff for a deleted spec. Different requirements can have pending deltas in the same spec without a conflict.
- **Main pane (`[0]`)**: the selected file rendered as markdown (or syntax-highlighted YAML for project config), one tab per artifact. `d` toggles a word-wrapped GitLab MR-style diff (`vs HEAD` by default on Changes, Specs, and Archive; or in-memory version diff on Activity). Press `D` (or click the right-aligned tab-bar `[diff: ...]` badge) to cycle diff bases outside Activity (`vs HEAD`, semantic `vs specs/<cap>/spec.md` projection on active delta tabs, and lock-free `vs <base>` branch merge-base diff in Git repos) or toggle Step vs Total/semantic diff in Activity.

A bright `●` marks files edited in the last 15 seconds and a dim `●` the last 2 minutes. `M` and `+` mark uncommitted and untracked files. When 2+ sessions are open, the header shows a clickable `[active/total]` (or `[active/total · +N new]`) badge.

## Modes & Layouts

### Color themes, typography & semantic Markdown (`t` / `--theme` / `--oled-black`)

Choose from 8 contrast-verified built-in themes (`default`, `matte-industrial`, `catppuccin-mocha`, `tokyo-night`, `gruvbox`, `nord`, `dracula`, `cyber`) in both dark and light modes using `--theme <name>`, `LAZYOPENSPEC_THEME`, or press `t` in the TUI to open the **Theme Picker** with color swatches and live preview (`j`/`k` previews, `b` toggles an opt-in pure `#000000` OLED black background across all themes, `enter`/`1`–`8`/click confirms, `esc`/`t` reverts). Pass `--oled-black` (or set `LAZYOPENSPEC_OLED=1`) to launch directly with the `#000000` OLED backdrop, which forces dark-palette contrast on light terminals while preserving explicit selection, diff, banner, and inline-code backgrounds. Every theme drives both TUI chrome typography (bold headers/tabs/error badges, italic summaries/purposes/empty states/`@@` diff hunk headers) and palette-derived Markdown rendering (bold `H1`–`H3`, bold italic `H4`, italic blockquotes and code comments, bold code keywords/functions, underlined links). OpenSpec artifacts get semantic highlighting outside code spans/blocks: `tasks.md` renders checked items with a bold green `✓` and dimmed wrapped prose so unchecked `[ ]` items stand out, delta specs tint `## ADDED / MODIFIED / REMOVED / RENAMED Requirements` headings in semantic palette colors, and specs emphasize `SHALL`, `MUST`, `SHALL NOT`, `MUST NOT`, `WHEN`, `THEN`, and `AND`.

### Multi-session tracking (`x`)

Pass multiple paths on startup or press `x` (or click the `[active/total]` header badge) to open the **Session Switcher**. From there you can switch sessions (`j`/`k` + `enter`, `1`–`9`, or mouse click), add directories (`a`, with `tab`/`shift+tab` filesystem directory completion), or close sessions (`d`). Background sessions keep polling and track unread edits (`●` / `+N new`) while preserving each repository's tabs, scroll position, and Activity history.

Open any Git checkout to see active changes and specs from all accessible linked worktrees. Changes and spec variants show their source branches. Open an **OpenSpec Workspace** (a directory containing `.openspec-workspace/view.yaml`) to view workspace-level `changes/`, area specs (`specs/<area>/<cap>/spec.md`), and `view.yaml` while automatically registering existing linked repositories as independent sessions in `x` (respecting manual `d` dismissal). Long directory paths use the last folder name when space is tight. The `x` Session Switcher shows the full directory path, wrapping it onto additional lines. Use `PgUp`/`PgDn` or the mouse wheel to scroll long paths.

### Follow mode (`f` / `--follow`)

Moves the selection to whatever changed most recently in the active session and opens the touched file, keeping your scroll offset per file so edits to what you're reading don't jump back to the top.

### Vertical stack / portrait mode (`v` / `--portrait`)

In Auto mode, the lists stack above the full-width preview at 84 columns or fewer and return to the side when the terminal widens. In short splits, a clickable section switcher and the active list share the screen with the live preview. Use `--portrait always` or `--portrait never` to start with a fixed layout, or press `v` to cycle between pinned portrait, pinned landscape, and `auto` (with a brief footer notice showing the active layout mode).

## Keys & Mouse

| Key | Action |
|---|---|
| `tab` / `shift+tab`, `1`–`4`, `0` | switch panel (`0` is the main pane) |
| `j` `k` / arrows, `g` `G` | move selection, or scroll when main pane is focused |
| `enter` / `l`, `esc` / `h` | focus main pane (or jump from Activity); `esc` clears errors, selection, or an active focused list filter, or returns to list |
| `J` `K`, `ctrl+d` `ctrl+u` | scroll the main pane by half a page from anywhere |
| `[` `]` | previous / next file tab |
| `/` | filter the focused list; Enter keeps the query, Escape cancels editing (or clears a committed filter on the focused list) |
| `ctrl+f` | search rendered repository content; arrows, `pgup`/`pgdn`, or mouse wheel move; Enter or click opens; `esc` or click outside closes |
| `o`, `j` / `k`, `enter`, `esc` | focus the table of contents (pre-selecting the active section), move, jump or toggle, and leave while restoring scroll |
| `O` | collapse or expand the active document's table of contents in place |
| `p` | open Problems for the selected change or spec |
| `H` | toggle History for the selected spec (opens History or returns to `spec.md`; `enter` or click jumps to the archived change's delta in Archive) |
| `L` | open the Markdown Link Picker for links in the active document (`enter`/`1`–`9`/click opens, `esc`/`L` closes) |
| `backspace` / `ctrl+o` / `alt+left`, `alt+right` | navigate back and forward through in-app link and `#heading` history |
| `V`, arrows, `space`, `y`, `esc` | in the main pane, start selection, move the cursor, anchor, copy, and cancel |
| `d` | toggle GitLab MR-style diff (`vs HEAD` by default outside Activity; version diff on Activity) |
| `D` | cycle diff base (`vs HEAD` / semantic `vs main spec` / `vs base branch`) outside Activity; toggle Step / Total in Activity |
| `x` | open session switcher (multi-directory tracking; `a` add dir with `tab`/`shift+tab` directory completion) |
| `t` | open color theme picker (live preview, `b` toggles OLED pure-black background) |
| `f` | toggle follow mode |
| `s` | sort Changes by name or most recently edited |
| `z` | zoom the main pane |
| `<` `>`, `=` | shrink / grow landscape sidebar width (`25%`–`55%`), or reset to default |
| `v` | cycle layout (portrait / landscape / auto) |
| `e` | open current file in `$VISUAL` / `$EDITOR` / `vi` (hidden when no editor is in `PATH`) |
| `y` | re-copy selected document text |
| `c` | clear the activity feed |
| `r` | force reload |
| `?` | toggle help overlay |
| `q` / `ctrl+c` | quit |

List filters are independent per panel and session. Clear an active filter by pressing `esc` on the focused list, clicking `×` on its `/query (N) ×` title badge (click `/query (N)` to re-edit), or pressing `/` and deleting its query. Search covers visible artifact text, including linked worktree sources; press `ctrl+f` again to return to results. Search stays current as files change and pauses Follow navigation while open or highlighting a result.

Eligible Markdown documents show a table of contents separated by a horizontal divider rule above the document body. Main and delta specs default to expanded and annotate affected entries with `✗` (validation error), `!` (validation warning), and `⇄` (worktree conflict). Non-spec Markdown artifacts (`proposal.md`, `design.md`, `tasks.md`, and other `.md` files with `##`/`###` headings) default to collapsed until expanded, with `done/total` counts next to `##` sections in `tasks.md`. Press `O` to collapse or expand in place without losing reading position, press `o` to focus the active section (`esc` restores scroll), or click the header or any entry. Collapsed state is remembered separately per file during the session.

For keyboard selection, press `V` in a Markdown or diff preview, move to the start, and press `space` to anchor. Move with the arrows and press `y` to copy. `esc` clears the selection; a second `esc` returns to the list. View changes and live edits also clear it.

**Mouse:**
- **Left-click** selects panels/rows, clears (`×`) or re-edits (`/query (N)`) active list filter badges in panel titles and compact portrait filter bars, opens results in the `ctrl+f` Search modal (click outside to dismiss), switches file/delta tabs or jumps directly to hidden tabs via `‹`/`›` overflow arrows, jumps via header status chips (`✓ proposal`, `✓ specs`, `History N`, `✗ N` / `! N`, `N conflicts`, etc.), list `⇄N` conflict and `✗N` / `!N` validation badges, and `Δ pending:` links, cycles diff bases via the tab-bar `[diff: ...]` badge (or toggles Activity Step/Total), or opens the Session Switcher via the header `[active/total]` badge.
- **Left-click & drag** on the vertical split border between the sidebar and main pane in landscape mode resizes the sidebar (`25%`–`55%`). Inside the main pane viewport, left-click & drag highlights and auto-copies plain text (`esc` clears the selection). In diff views, both mouse drag and `V` keyboard selection copy only the code text (omitting line numbers, diff signs, and chrome rows, and rejoining soft-wrapped lines cleanly).
- **Ctrl+left-click** (or press `L` to open the keyboard **Link Picker**) a Markdown link to navigate in-app to tracked OpenSpec files (main specs, active/archived change artifacts, or `config.yaml`, including linked worktrees) or scroll directly to same-document and cross-file `#heading` anchors, with Back/Forward history (`backspace`/`ctrl+o`/`alt+left` and `alt+right`). Non-OpenSpec local files open in the configured editor, and HTTP(S) links open in the default browser on the machine hosting the viewer. Terminal support for mouse modifiers varies.
- **Mouse wheel** scrolls the pane or open modal (`ctrl+f` Search, `x` Sessions, `t` Themes, `L` Links, `?` Help) under the pointer, or cycles tabs when hovering the tab bar.

## How it works

- **Stat-based polling.** The active session scans every 400 ms when quiet. Quiet background scans are staggered, with at least 750 ms between scans and up to two background scans in flight. Between full scans, the viewer checks the open spec or up to four files from the open change every 100 ms. After detecting a change, that session targets 150 ms scans for up to 1.2 seconds after its most recent detected change. Set `--interval` to use a fixed cadence. Polling reuses unchanged files, works with atomic file replacements, and avoids holding a descriptor for each watched file.
- **Reads files directly.** Never shells out to the `openspec` CLI (which is slower and cannot read archived changes). Parsers match the CLI's rules; see [docs/openspec-format.md](docs/openspec-format.md).
- **Stays out of git's way.** Runs git with `GIT_OPTIONAL_LOCKS=0`, so the viewer never contends for `.git/index.lock` while agents commit.

## Try it without agents

`scripts/swarm-sim.sh` copies the test fixture to a temp repo and runs three simulated agents that draft changes, check off tasks, add requirements, and archive finished work:

```sh
scripts/swarm-sim.sh /tmp/lazyopenspec-demo   # ctrl+c to stop
lazyopenspec /tmp/lazyopenspec-demo --follow  # in another pane
```

## Development

```sh
gofmt -l .                                              # check formatting
go vet ./...                                            # static analysis
go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...  # lint
go tool govulncheck ./...                               # reachable Go vulnerability scan
go test -race ./...                                     # unit tests
go build -trimpath -o bin/lazyopenspec .                # build binary
scripts/record-demo.sh                                  # re-record docs/media/demo.gif (or .\scripts\record-demo.ps1 on Windows)
```

### Polling performance on Windows

With Node.js 22+ and `ttyd` on PATH, generate one benchmark fixture and reuse it across both builds. The Go benchmark times unchanged filesystem scans and full redraws separately. The terminal benchmark alternates the executables and emits JSON with process CPU time, elapsed idle time, and save-to-screen samples in milliseconds. Divide the sum of `cpuMs` by the sum of `wallMs` for each build to compare its idle share of one logical CPU.

```powershell
node scripts/benchmark-polling.cjs fixture "$env:TEMP/lazyopenspec-bench"
$env:LAZYOPENSPEC_BENCH_FIXTURE = "$env:TEMP/lazyopenspec-bench"
go test ./internal/ui -run '^$' -bench '^BenchmarkIdlePolling$' -benchmem
node scripts/benchmark-polling.cjs compare $env:LAZYOPENSPEC_BENCH_FIXTURE ./before.exe ./after.exe
```

## License

[MIT](LICENSE)
