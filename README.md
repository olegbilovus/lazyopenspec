# lazyopenspec

> **Fork notice:** This is a fork of [FelineStateMachine/lazyopenspec](https://github.com/FelineStateMachine/lazyopenspec) with additional interactive viewing, diffing, and navigation features listed below.

A lazygit-style terminal viewer for [OpenSpec](https://github.com/Fission-AI/OpenSpec) repos, built on
[Bubble Tea v2](https://github.com/charmbracelet/bubbletea). Leave it open in a split while agents work and watch
changes, task progress, and spec deltas update as files land on disk, with a running feed of what was touched.

![Following a swarm of simulated agents: tasks checked off, new changes drafted, a change archived](docs/media/demo.gif)

## Changes in this fork

- **Multi-session directory switcher (`x`)**: Pass multiple paths on the CLI (`lazyopenspec repo-a repo-b`) or add/remove directories on the fly inside the `x` session switcher (`a` to add, `d` to close, `1`–`9`/click/`enter` to switch). Background sessions keep polling and track unread edits (`●` and `+N new` in the switcher and clickable `[active/total · +N new]` header pill) while preserving independent tabs, scroll, and Activity history per repo.
- **Document text selection & clipboard copy**: Left-click and drag directly inside the main pane viewport (ignoring borders and side panels, with edge/wheel drag scrolling) to select and auto-copy plain text via OSC 52 plus native OS clipboard fallback (`clip`, `pbcopy`, `wl-copy`/`xclip`/`xsel`). Press `y` to re-copy and `esc` to clear the selection; live file edits automatically cancel stale selections.
- **Activity version history, semantic delta diffs, and GitLab MR-style diff view**:
  - Active (unarchived) change artifacts are seeded into `[4] Activity` at startup as `v1` so they are immediately readable and diffable.
  - File edits in Activity are grouped per file with in-memory version history (`v1..vN`) that expands underneath when clicked or selected.
  - Pressing `d` renders a GitLab MR-style diff (file header with `+N -M` stats, dual old/new line numbers, tinted red/green row backgrounds, and inline word-level highlights) — showing `git diff HEAD` on Specs/Changes/Archive, and in-memory version diffs (`v(K-1) → vK`) on Activity. Press `D` (or click the `[diff: ...]` badge) in Activity to toggle between **Step** (`v(K-1) → vK`) and **Total** (`v1 → vK` for regular files, or projecting `vK` onto `openspec/specs/<cap>/spec.md` for delta specs so untouched requirements are never shown as deleted).
- **Clickable main pane header tabs, status chips, and pending deltas**: Left-click any visible file/delta tab or `‹`/`›` overflow arrow on the tab bar, scroll the mouse wheel over the tab bar to cycle tabs, or click status chips (`✓ proposal`, `✓ design`, `✓ specs`, `✓ tasks`) and `Δ pending:` change names on main specs.
- **Archived activity link updates**: Archiving a change automatically re-links its earlier Activity entries to `Archive` (opening the exact artifact tab, with fallback to `Specs` for missing delta specs).
- **Docker / Podman container support & SLSA releases**: Added a multi-stage Alpine + `git` `Dockerfile` (`--read-only --network none` friendly for isolated environments and agent sandbox volumes), a manual `workflow_dispatch` release pipeline with SLSA build-provenance attestations for both static binaries and multi-arch GHCR container images (`linux/amd64`, `linux/arm64`), and path-filtered CI.
- **OpenSpec specs & branch CI**: Initialized OpenSpec baseline capability specs in this repository and updated GitHub Actions CI to run on every branch push when source/test files change.

## Install

```sh
go install github.com/olegbilovus/lazyopenspec@latest   # needs Go 1.27+
```

Or download a binary for macOS, Linux, or Windows from
[Releases](https://github.com/olegbilovus/lazyopenspec/releases) and verify its SLSA provenance:

```sh
gh attestation verify lazyopenspec-<os>-<arch> --repo olegbilovus/lazyopenspec
```

## Run

```sh
lazyopenspec                    # finds openspec/ in the current directory or any parent
lazyopenspec ~/code/repo        # or point it at a repo
lazyopenspec ~/code/a ~/code/b  # watch multiple repos; press x to switch
lazyopenspec --follow           # jump to whatever the agents touch next
lazyopenspec --portrait always  # stack panels above the main pane: auto (default), always, never
lazyopenspec --interval 1s      # poll less often (default 400ms)
```

It only reads files. `git` is optional; without it you lose the uncommitted markers and the diff view.

## Run in a container (Docker / Podman)

You can run `lazyopenspec` in an isolated, read-only container with no network access — useful when you don't want a local Go install or when watching an AI agent's sandboxed volume. The container image bundles `git` (with `safe.directory=*`) so branch, dirty markers, and `d` diffs keep working on mounted repos.

Both `docker` and `podman` work identically (swap `docker` for `podman` below):

```sh
# Watch the current repository read-only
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

- **Changes**: every active change under `openspec/changes/`. `PDST` lights up as the proposal, design, spec
  deltas, and tasks appear. The progress bar counts top-level checkboxes the way `openspec list` does, so the
  numbers match the CLI.
- **Specs**: the main specs with requirement counts. `Δ2` means two active changes have a delta against that spec;
  open the spec and press `]` to read them next to it.
- **Archive**: archived changes, newest first.
- **Activity**: grouped file edits with in-memory version history (`v1..vN`), task progress (`tasks 4/10 → 5/10`), requirement count changes, and archives, newest first. Clicking or selecting a file expands its captured versions underneath; `enter` jumps to the item.
- **Main pane**: the selected file rendered as markdown, one tab per artifact. `d` toggles a GitLab MR-style diff (`git diff HEAD` on Specs, Changes, and Archive; or in-memory version diff `v(N-1) → vN` / delta-vs-main-spec diff on Activity).

A bright `●` means edited in the last 15 seconds and a dim one the last 2 minutes. `M` and `+` mark uncommitted and
untracked files.

## Follow mode

`f` (or `--follow`) moves the selection to whatever changed most recently and opens the file that changed, so the
main pane always shows what the agents are doing right now. Scroll position is kept per file, so an edit to the
file you're reading doesn't send you back to the top.

## Vertical stack (portrait) mode

This works like lazygit's `portraitMode`. In a tall, narrow pane (84 columns or fewer and 46 rows or more,
lazygit's defaults), the panels stack on top and take a third of the height, and the main pane gets the rest at
full width. `--portrait always` or `never` overrides that, and `v` flips the layout while it runs.

When the panels are short on space, the focused one expands and the others shrink to their selected row, or to
just their title if space is very tight. Tab between panels to open each one in turn.

## Keys

| Key | Action |
|---|---|
| `tab` / `shift+tab`, `1`-`4`, `0` | switch panel (`0` is the main pane) |
| `j` `k` / arrows, `g` `G` | move the selection, or scroll when the main pane is focused |
| `enter` / `l`, `esc` / `h` | focus the main pane, back to the list |
| `J` `K`, `ctrl+d` `ctrl+u` | scroll the main pane from anywhere |
| `[` `]` | previous / next file tab |
| `d` | toggle diff (`git diff HEAD` on Specs/Changes; version diff on Activity) |
| `D` | toggle step / total diff base in Activity |
| `f` | follow mode |
| `s` | sort changes by name or by most recent edit |
| `z` | zoom the main pane |
| `v` | toggle the vertical stack layout |
| `e` | open the file in `$VISUAL` or `$EDITOR` |
| `y` | copy selected document text |
| `c` | clear the activity feed |
| `x` | open session switcher (multi-directory tracking) |
| `r` | reload |
| `?` | help |
| `q` | quit |

The mouse wheel scrolls the pane under the pointer (or cycles tabs when hovering the tab bar), clicking selects rows or file/delta tabs and header chips, and dragging inside the main pane selects and copies document text (`esc` clears the selection).

## How it works

- **Polling, not fsnotify.** It stats every file under `openspec/` every `--interval` and re-parses only when
  something changed. On macOS, fsnotify holds a file descriptor open per watched file, and agents save files by
  writing a temp file and renaming it, which polling handles without special cases.
- **Reads the files directly.** It doesn't call the `openspec` CLI, which takes about 100 ms per call and can't read
  archived changes. The parsers follow the CLI's rules; [docs/openspec-format.md](docs/openspec-format.md) has the
  format notes they're based on.
- **Stays out of git's way.** Git runs with `GIT_OPTIONAL_LOCKS=0`, so the viewer never takes `.git/index.lock`
  while agents are committing.

## Try it without agents

`scripts/swarm-sim.sh` copies the test fixture to a temp repo and runs three simulated agents that draft changes,
check off tasks, add requirements, and archive finished work:

```sh
scripts/swarm-sim.sh /tmp/lazyopenspec-demo   # ctrl+c to stop
lazyopenspec /tmp/lazyopenspec-demo --follow  # in another pane
```

## Development

```sh
gofmt -l .                                              # check formatting
go vet ./...                                            # static analysis
go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...  # lint
go test -race ./...                                     # unit tests
go build -trimpath -o bin/lazyopenspec .                # build binary
vhs demo/demo.tape                                      # re-record docs/media/demo.gif
```

## License

[MIT](LICENSE)
